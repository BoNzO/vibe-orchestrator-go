package orchestrator

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/logging"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// LoopConfig is everything the serial engine loop needs. Paths resolve
// against the workspace; schemas are the agent-readable files the CLI
// materializes from the embedded contracts.
type LoopConfig struct {
	RunID           string
	RunDir          string
	WorkspaceRoot   string
	WorkDir         string
	Executable      string
	CLIVersion      string
	ArchitectAgent  string
	ArchitectModel  string
	DeveloperAgent  string
	DeveloperModel  string
	ReviewerAgent   string
	ReviewerModel   string
	ReviewerEnabled bool
	EngineOwner     string
	Env             []string
	GateCommand     []string
	SchemaPlan      string
	SchemaDeveloper string
	SchemaReview    string
	TimeoutAttempt  time.Duration
	TimeoutGate     time.Duration
	TimeoutReview   time.Duration
	TimeoutPlan     time.Duration
	MaxOutputBytes  int64
	MaxAttempts     int
	MaxReplans      int
	MaxWallSeconds  int64
	MaxIterations   int
	CorrelationID   string
	Log             *logging.Logger
}

// LoopResult reports where the loop stopped. Completed means the run
// reached completed; otherwise Reason explains the stop and the CLI maps
// the final run status to its exit code.
type LoopResult struct {
	RunStatus       string
	Completed       bool
	ApprovalPending bool
	Iterations      int
	Reason          string
}

// DefaultLoopIterations bounds the engine loop as a backstop: budgets
// stop it long before this, but a bug must never spin forever.
const DefaultLoopIterations = 1000

// Loop drives one run to completion: pick the next eligible task,
// attempt it, review it, and repeat. Bounded rework retries implicitly;
// blocked tasks block the run; replan verdicts trigger a versioned
// replan; approvals pause the loop for a human decision.
func Loop(ctx context.Context, db *storage.DB, runner AgentRunner, cfg LoopConfig) (LoopResult, error) {
	var out LoopResult
	if cfg.RunID == "" {
		return out, fmt.Errorf("orchestrator: run id is required")
	}
	if cfg.Executable == "" || cfg.DeveloperAgent == "" || cfg.ArchitectAgent == "" {
		return out, fmt.Errorf("orchestrator: opencode executable and X/Y agents are required")
	}
	if cfg.ReviewerEnabled && cfg.ReviewerAgent == "" {
		return out, fmt.Errorf("orchestrator: reviewer enabled but no reviewer agent named")
	}
	if cfg.MaxAttempts < 1 {
		return out, fmt.Errorf("orchestrator: max attempts must be >= 1")
	}
	if cfg.MaxReplans < 0 {
		return out, fmt.Errorf("orchestrator: max replans must be >= 0")
	}
	maxIter := cfg.MaxIterations
	if maxIter <= 0 {
		maxIter = DefaultLoopIterations
	}
	owner := cfg.EngineOwner
	if owner == "" {
		owner = EngineOwner
	}
	limits := Limits{MaxReplans: cfg.MaxReplans, MaxWallSeconds: cfg.MaxWallSeconds}
	log := loggerOrDiscard(cfg.Log).WithCorrelation(cfg.CorrelationID)

	run, err := db.GetRun(ctx, db, cfg.RunID)
	if err != nil {
		return out, err
	}
	switch RunStatus(run.Status) {
	case RunReady:
		if err := StartRun(ctx, db, cfg.RunID, limits, owner, ActorOrchestrator, cfg.CorrelationID); err != nil {
			return out, err
		}
	case RunRunning:
	case RunPaused, RunAwaitingHuman:
		// A parked run is a resting state, not an error: the loop
		// stops and the CLI signals the human.
		out.RunStatus = run.Status
		out.Reason = "run " + run.Status
		out.ApprovalPending = RunStatus(run.Status) == RunAwaitingHuman
		return out, nil
	default:
		return out, fmt.Errorf("orchestrator: run %s is %s, loop requires ready or running", cfg.RunID, run.Status)
	}

	for i := 0; i < maxIter; i++ {
		out.Iterations = i + 1
		if err := ctx.Err(); err != nil {
			return out, err
		}
		if err := CheckRunWallBudget(ctx, db, cfg.RunID); err != nil {
			blockRunReason(ctx, db, cfg.RunID, "budget exhausted: "+logging.Redact(err.Error()), cfg.CorrelationID)
			out.Reason = "budget exhausted"
			out.RunStatus = string(RunBlocked)
			return out, nil
		}
		stop, err := loopStep(ctx, db, runner, cfg, limits, log, &out)
		if err != nil {
			return out, err
		}
		if stop {
			return out, nil
		}
	}
	return out, fmt.Errorf("orchestrator: loop iteration budget exhausted (%d)", maxIter)
}

// loopStep executes one scheduling step. It reports whether the run
// reached a resting state (completed, blocked, or awaiting a human).
func loopStep(ctx context.Context, db *storage.DB, runner AgentRunner, cfg LoopConfig, limits Limits, log *logging.Logger, out *LoopResult) (bool, error) {
	run, err := db.GetRun(ctx, db, cfg.RunID)
	if err != nil {
		return false, err
	}
	switch RunStatus(run.Status) {
	case RunPaused, RunAwaitingHuman:
		out.RunStatus = run.Status
		out.Reason = "run " + run.Status
		out.ApprovalPending = RunStatus(run.Status) == RunAwaitingHuman
		return true, nil
	case RunRunning:
	default:
		out.RunStatus = run.Status
		out.Reason = "run left running (" + run.Status + ")"
		out.ApprovalPending = RunStatus(run.Status) == RunAwaitingPlanApproval
		return true, nil
	}

	plan, _, _, err := LatestPlan(ctx, db, cfg.RunID)
	if err != nil {
		return false, err
	}
	tasks, err := db.ListTasks(ctx, db, cfg.RunID)
	if err != nil {
		return false, err
	}
	statuses := map[string]TaskStatus{}
	for _, t := range tasks {
		statuses[t.ID] = TaskStatus(t.Status)
	}
	nodes, err := NodesFromPlan(plan.Tasks, statuses)
	if err != nil {
		return false, err
	}
	deps, err := db.TaskDependencies(ctx, db, cfg.RunID)
	if err != nil {
		return false, err
	}
	satisfied := map[string]bool{}
	for id, st := range statuses {
		satisfied[id] = st == TaskApproved || st == TaskSkipped
	}
	eligible := Eligible(nodes, deps, satisfied)
	if len(eligible) == 0 {
		return finishOrBlock(ctx, db, cfg, out)
	}
	next := eligible[0]
	stored, err := db.GetTask(ctx, db, next.ID)
	if err != nil {
		return false, err
	}
	switch TaskStatus(stored.Status) {
	case TaskPending:
		if err := ApplyTaskTransition(ctx, db, next.ID, TaskReady,
			stored.AttemptCount, ActorOrchestrator, EventTaskReady, `{}`, cfg.CorrelationID); err != nil {
			return false, err
		}
	case TaskReady, TaskRework:
	default:
		return false, fmt.Errorf("orchestrator: task %s is %s, scheduler error", next.ID, stored.Status)
	}

	attempt, err := ExecuteTaskAttempt(ctx, db, runner, TaskAttemptRequest{
		RunID: cfg.RunID, TaskID: next.ID, RunDir: cfg.RunDir,
		WorkspaceRoot: cfg.WorkspaceRoot, WorkDir: cfg.WorkDir,
		Agent: cfg.DeveloperAgent, Model: cfg.DeveloperModel,
		Executable: cfg.Executable, CLIVersion: cfg.CLIVersion,
		SchemaRef: cfg.SchemaDeveloper, Timeout: cfg.TimeoutAttempt,
		GateTimeout: cfg.TimeoutGate, MaxOutputBytes: cfg.MaxOutputBytes,
		Env: cfg.Env, GateCommand: cfg.GateCommand,
		MaxAttempts: cfg.MaxAttempts, CorrelationID: cfg.CorrelationID, Log: log,
	})
	if err != nil {
		return false, err
	}
	switch attempt.TaskStatus {
	case TaskVerifying:
		return reviewStep(ctx, db, runner, cfg, next.ID, attempt.AttemptID, out)
	case TaskRework:
		log.Info("task rework", map[string]any{"run": cfg.RunID, "task": next.ID})
		return false, nil
	case TaskBlocked:
		return stopBlocked(ctx, db, cfg, "task "+next.ID+" blocked", out)
	default:
		return false, fmt.Errorf("orchestrator: unexpected attempt outcome %s for task %s", attempt.TaskStatus, next.ID)
	}
}

// reviewStep runs R/X on a verifying attempt and applies the verdict.
func reviewStep(ctx context.Context, db *storage.DB, runner AgentRunner, cfg LoopConfig, taskID, attemptID string, out *LoopResult) (bool, error) {
	rev, err := RunTaskReviews(ctx, db, runner, ReviewRequest{
		RunID: cfg.RunID, TaskID: taskID, AttemptID: attemptID,
		RunDir: cfg.RunDir, WorkspaceRoot: cfg.WorkspaceRoot, WorkDir: cfg.WorkDir,
		ReviewerAgent: cfg.ReviewerAgent, ReviewerModel: cfg.ReviewerModel,
		ReviewerEnabled: cfg.ReviewerEnabled, SupervisorAgent: cfg.ArchitectAgent,
		SupervisorModel: cfg.ArchitectModel, Executable: cfg.Executable,
		CLIVersion: cfg.CLIVersion, SchemaRef: cfg.SchemaReview,
		Timeout: cfg.TimeoutReview, MaxOutputBytes: cfg.MaxOutputBytes,
		Env: cfg.Env, MaxAttempts: cfg.MaxAttempts, CorrelationID: cfg.CorrelationID,
	})
	if err != nil {
		return false, err
	}
	switch rev.Action {
	case ReviewActionApprove:
		return false, nil
	case ReviewActionRework:
		return false, nil
	case ReviewActionReplan:
		return replanStep(ctx, db, runner, cfg, out)
	case ReviewActionBlocked:
		return stopBlocked(ctx, db, cfg, "task "+taskID+" blocked: "+rev.Reason, out)
	default:
		return false, fmt.Errorf("orchestrator: unknown review action %q", rev.Action)
	}
}

// replanStep triggers a versioned replan after an X REPLAN verdict. The
// pipeline always requires approval, so the loop stops for a human.
func replanStep(ctx context.Context, db *storage.DB, runner AgentRunner, cfg LoopConfig, out *LoopResult) (bool, error) {
	raw, err := os.ReadFile(filepath.Join(cfg.RunDir, "prd.md"))
	if err != nil {
		blockRunReason(ctx, db, cfg.RunID, "replan without PRD snapshot: "+logging.Redact(err.Error()), cfg.CorrelationID)
		out.RunStatus = string(RunBlocked)
		out.Reason = "replan without PRD snapshot"
		return true, nil
	}
	res, err := RequestReplan(ctx, db, runner, ReplanRequest{
		RunID: cfg.RunID, PRDMarkdown: string(raw), RunDir: cfg.RunDir,
		WorkspaceRoot: cfg.WorkspaceRoot, Agent: cfg.ArchitectAgent,
		Model: cfg.ArchitectModel, Executable: cfg.Executable,
		CLIVersion: cfg.CLIVersion, SchemaRef: cfg.SchemaPlan,
		Timeout: cfg.TimeoutPlan, MaxOutputBytes: cfg.MaxOutputBytes,
		Env: cfg.Env, MaxReplans: cfg.MaxReplans,
		Reason: "supervisor requested replan", CorrelationID: cfg.CorrelationID,
	})
	if err != nil {
		return false, err
	}
	out.RunStatus = string(RunAwaitingPlanApproval)
	out.Reason = "replan v" + itoa(res.Version) + " awaits approval"
	out.ApprovalPending = res.ApprovalID != ""
	return true, nil
}

// finishOrBlock completes a run with no eligible tasks left, or blocks
// it when open work remains but nothing can proceed.
func finishOrBlock(ctx context.Context, db *storage.DB, cfg LoopConfig, out *LoopResult) (bool, error) {
	if err := ApplyRunVerifying(ctx, db, cfg.RunID, ActorOrchestrator, cfg.CorrelationID); err != nil {
		blockRunReason(ctx, db, cfg.RunID, "no eligible tasks: "+logging.Redact(err.Error()), cfg.CorrelationID)
		out.RunStatus = string(RunBlocked)
		out.Reason = "no eligible tasks"
		return true, nil
	}
	if err := ApplyRunCompletion(ctx, db, cfg.RunID, FinalGate{
		Command: cfg.GateCommand, WorkDir: cfg.WorkDir,
		Timeout: cfg.TimeoutGate, Env: cfg.Env,
	}, ActorOrchestrator, cfg.CorrelationID); err != nil {
		blockRunReason(ctx, db, cfg.RunID, "completion failed: "+logging.Redact(err.Error()), cfg.CorrelationID)
		out.RunStatus = string(RunBlocked)
		out.Reason = "completion failed"
		return true, nil
	}
	out.RunStatus = string(RunCompleted)
	out.Completed = true
	out.Reason = "all tasks approved, final gate green"
	return true, nil
}

// stopBlocked parks a run whose task dead-ended. Recovery is explicit:
// a human inspects, then resumes, replans or skips.
func stopBlocked(ctx context.Context, db *storage.DB, cfg LoopConfig, reason string, out *LoopResult) (bool, error) {
	blockRunReason(ctx, db, cfg.RunID, reason, cfg.CorrelationID)
	out.RunStatus = string(RunBlocked)
	out.Reason = reason
	return true, nil
}

// blockRunReason moves a running run to blocked with a redacted reason.
// Failures here are reported, never silent: the loop stops either way.
func blockRunReason(ctx context.Context, db *storage.DB, runID, reason, corrID string) {
	if err := ApplyRunTransition(ctx, db, runID, RunBlocked, "", "", ActorOrchestrator,
		EventRunBlocked, `{"reason":"`+jsonEscape(reason)+`"}`, corrID); err != nil {
		log := loggerOrDiscard(nil).WithCorrelation(corrID)
		log.Error("loop block failed", map[string]any{"run": runID, "block_error": err.Error()})
	}
}
