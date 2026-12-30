package orchestrator

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

// LoopJournal is the local-first boundary between the serial scheduler and a
// journal. Each method is one composite command: the caller never sees a raw
// table handle, and every mutating command commits its state and audit event
// in one storage transaction.
//
// The local adapter below delegates to the existing storage/orchestrator
// functions. A remote or offline adapter can reuse the same typed commands
// without duplicating scheduling logic.
type LoopJournal interface {
	// LoadSnapshot returns the immutable scheduling inputs in one read: run,
	// latest plan/version, tasks, dependencies, approvals and the journal clock.
	LoadSnapshot(ctx context.Context, runID string) (LoopSnapshot, error)
	// StartRun moves a ready run to running and persists its budget.
	StartRun(ctx context.Context, runID string, limits Limits, engineOwner, actor, corrID string) error
	// CheckRunBudget enforces persisted attempt and wall-time caps.
	CheckRunBudget(ctx context.Context, runID string) error
	// MarkTaskReady moves pending work to ready, idempotently for ready/rework.
	MarkTaskReady(ctx context.Context, taskID, actor, corrID string) error
	// ExpireApproval marks a pending approval expired.
	ExpireApproval(ctx context.Context, approvalID, actor, reason string) error
	// BeginTaskAttempt validates budgets, skip decisions and leases, then
	// records the attempt and running transition atomically.
	BeginTaskAttempt(ctx context.Context, req TaskAttemptRequest) (AttemptStart, error)
	// OfflineScope returns the persisted owner scope of an offline run.
	OfflineScope(ctx context.Context, runID string) (OfflineScope, error)
	// CountAttempts returns how many attempts a task has recorded.
	CountAttempts(ctx context.Context, taskID string) (int, error)
	// Attempt returns one durable attempt by task and attempt number.
	Attempt(ctx context.Context, taskID string, n int) (storage.Attempt, error)
	// AttemptClaim returns the durable execution intent claimed by an attempt.
	AttemptClaim(ctx context.Context, runID, attemptID string) (string, bool, error)
	// IntegratedHead returns the latest authorized integrated candidate.
	IntegratedHead(ctx context.Context, runID string) (storage.IntegratedHeadRecord, error)
	// ExecutionIntentsForRun returns every execution intent of a run.
	ExecutionIntentsForRun(ctx context.Context, runID string) ([]storage.ExecutionIntent, error)
	// FinishOfflineTask reconciles a trusted execution result into verifying.
	FinishOfflineTask(ctx context.Context, req FinishOfflineTaskRequest) error
	// FinishOfflineAbort reconciles a preserved aborted execution into blocked.
	FinishOfflineAbort(ctx context.Context, req FinishOfflineAbortRequest) error
	// Plan accepts an offline deterministic plan; it always requires approval.
	Plan(ctx context.Context, req PlanRequest) (PlanResult, error)
	// ApprovePlan records a human decision on an offline plan approval.
	ApprovePlan(ctx context.Context, clk clock.Clock, runID, approvalID, approver string, approve bool, reason, corrID string) error
	// Review runs the existing reviewer pipeline and persists its verdicts.
	Review(ctx context.Context, runner AgentRunner, req ReviewRequest) (ReviewOutcome, error)
	// VerifyTask produces the trusted verification manifest for one task.
	VerifyTask(ctx context.Context, cfg LoopConfig, taskID, attemptID string) error
	// VerifyRun produces the trusted final verification manifest for a run.
	VerifyRun(ctx context.Context, cfg LoopConfig) error
	// RepairRun creates one bounded run-level repair task from a failed
	// run-scope verification manifest, using the union of the plan's
	// authorized expected files. It creates no task once the repair budget is
	// exhausted or the latest run manifest is not failed.
	RepairRun(ctx context.Context, cfg LoopConfig) (bool, error)
	// BlockRun parks a run with a redacted reason.
	BlockRun(ctx context.Context, runID, reason, corrID string) error
	// ApplyRunVerifying arms final completion once every active task is done.
	ApplyRunVerifying(ctx context.Context, runID, actor, corrID string) error
	// CompleteRun runs the final gate and records completion.
	CompleteRun(ctx context.Context, cfg LoopConfig, actor, corrID string) error
}

// LoopSnapshot is the scheduling view of one run. It is read-only data: no
// method on it mutates state.
type LoopSnapshot struct {
	Run                storage.Run
	Plan               contracts.Plan
	PlanVersionID      string
	PlanVersion        int
	HasPlan            bool
	Tasks              []storage.Task
	Dependencies       map[string][]string
	Approvals          []storage.Approval
	TaskFeedback       map[string][]TaskReviewFeedback
	WorkerLengthStreak map[string]int
	Clock              time.Time
}

// runRepairTaskPrefix identifies engine-generated run-level repair tasks. They
// belong to the current plan version and use the union of the plan's
// authorized expected files; they never expand scope beyond the plan.
const runRepairTaskPrefix = "run-repair-"

// runRepairTaskID namespaces engine repair tasks by run so two runs sharing a
// campaign database never collide on the global tasks primary key.
func runRepairTaskID(runID string, n int) string {
	return fmt.Sprintf("%s%s-%d", runRepairTaskPrefix, runID, n)
}

// Task returns the snapshot task with the given id.
func (s LoopSnapshot) Task(id string) (storage.Task, bool) {
	for _, task := range s.Tasks {
		if task.ID == id {
			return task, true
		}
	}
	return storage.Task{}, false
}

// AttemptStart is the durable identity of a started attempt.
type AttemptStart struct {
	AttemptID string
	N         int
	Task      contracts.PlanTask
	Forced    bool
}

// FinishOfflineTaskRequest is one atomic execution-to-verifying bookkeeping.
type FinishOfflineTaskRequest struct {
	RunID         string
	TaskID        string
	AttemptID     string
	N             int
	Result        storage.ExecutionResult
	CorrelationID string
}

// FinishOfflineAbortRequest is one atomic aborted-execution bookkeeping.
type FinishOfflineAbortRequest struct {
	WorkerLength  bool
	RunID         string
	Task          storage.Task
	Attempt       storage.Attempt
	IntentID      string
	MaxAttempts   int
	CorrelationID string
}

// LocalLoopJournal adapts a *storage.DB to the LoopJournal boundary. It owns
// no scheduling logic: every command delegates to the existing storage or
// orchestrator function.
type LocalLoopJournal struct {
	db *storage.DB
}

// NewLocalLoopJournal returns the local-first journal backed by db.
func NewLocalLoopJournal(db *storage.DB) *LocalLoopJournal {
	return &LocalLoopJournal{db: db}
}

var _ LoopJournal = (*LocalLoopJournal)(nil)

// LoadSnapshot reads the scheduling view of a run.
func (j *LocalLoopJournal) LoadSnapshot(ctx context.Context, runID string) (LoopSnapshot, error) {
	var snap LoopSnapshot
	run, err := j.db.GetRun(ctx, j.db, runID)
	if err != nil {
		return snap, err
	}
	snap.Run = run
	snap.Clock = j.db.Now()

	switch RunStatus(run.Status) {
	case RunReady, RunRunning, RunVerifying:
		plan, planID, version, err := LatestPlan(ctx, j.db, runID)
		if err != nil {
			// A ready run is started before scheduling needs its plan. Keep
			// that historical ordering: the running step will surface a
			// missing or corrupt plan.
			if RunStatus(run.Status) != RunReady {
				return snap, err
			}
		} else {
			snap.Plan = plan
			snap.PlanVersionID = planID
			snap.PlanVersion = version
			snap.HasPlan = true
		}
	}

	if snap.Tasks, err = j.db.ListTasks(ctx, j.db, runID); err != nil {
		return snap, err
	}
	if snap.Dependencies, err = j.db.TaskDependencies(ctx, j.db, runID); err != nil {
		return snap, err
	}
	if snap.Approvals, err = j.db.ListApprovals(ctx, j.db, runID); err != nil {
		return snap, err
	}
	if snap.TaskFeedback, err = loadTaskReviewFeedback(ctx, j.db, runID, run.PlanVersionID); err != nil {
		return snap, err
	}
	gateFeedback, err := loadTaskGateFeedback(ctx, j.db, runID, run.PlanVersionID)
	if err != nil {
		return snap, err
	}
	for taskID, items := range gateFeedback {
		snap.TaskFeedback[taskID] = append(snap.TaskFeedback[taskID], items...)
	}
	snap.WorkerLengthStreak, err = workerLengthStreaks(ctx, j.db, runID, snap.PlanVersionID)
	return snap, err
}

// Only the latest two consecutive, journal-proven aborts can influence
// guidance. A productive attempt or another failure resets the sequence.
func workerLengthStreaks(ctx context.Context, db *storage.DB, runID, planID string) (map[string]int, error) {
	rows, err := db.QueryContext(ctx, `SELECT t.id, t.attempt_count-a.n FROM tasks t
    JOIN attempts a ON a.task_id=t.id AND a.run_id=t.run_id
    JOIN execution_attempt_claims c ON c.attempt_id=a.id AND c.run_id=t.run_id
    JOIN execution_intents i ON i.id=c.intent_id AND i.run_id=t.run_id
    WHERE t.run_id=? AND t.plan_version_id=? AND t.attempt_count-a.n IN (0,1)
      AND a.status='unknown' AND i.phase='settled' AND i.outcome='aborted' AND i.evidence<>''
      AND EXISTS (SELECT 1 FROM events e WHERE e.run_id=t.run_id AND e.task_id=t.id
        AND e.type='execution.worker_length' AND json_extract(e.payload_json,'$.attempt_id')=a.id)
    ORDER BY t.id,a.n DESC`, runID, planID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	streaks := make(map[string]int)
	for rows.Next() {
		var task string
		var distance int
		if err := rows.Scan(&task, &distance); err != nil {
			return nil, err
		}
		if streaks[task] == distance {
			streaks[task]++
		}
	}
	return streaks, rows.Err()
}

// StartRun delegates to the existing run-start command.
func (j *LocalLoopJournal) StartRun(ctx context.Context, runID string, limits Limits, engineOwner, actor, corrID string) error {
	return StartRun(ctx, j.db, runID, limits, engineOwner, actor, corrID)
}

// CheckRunBudget delegates to the existing persisted budget check.
func (j *LocalLoopJournal) CheckRunBudget(ctx context.Context, runID string) error {
	return CheckRunBudget(ctx, j.db, runID)
}

// MarkTaskReady moves pending work to ready and is a no-op for ready/rework.
// The fresh read and the write share one transaction.
func (j *LocalLoopJournal) MarkTaskReady(ctx context.Context, taskID, actor, corrID string) error {
	return j.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		task, err := j.db.GetTask(ctx, conn, taskID)
		if err != nil {
			return err
		}
		switch TaskStatus(task.Status) {
		case TaskPending:
			if err := TransitionTask(TaskPending, TaskReady); err != nil {
				return err
			}
			if err := j.db.UpdateTaskStatus(ctx, conn, taskID, string(TaskReady), task.AttemptCount); err != nil {
				return err
			}
			return j.db.AppendEvent(ctx, conn, task.RunID, taskID, EventTaskReady, actor, `{}`, corrID)
		case TaskReady, TaskRework:
			return nil
		default:
			return fmt.Errorf("orchestrator: task %s is %s, scheduler error", taskID, task.Status)
		}
	})
}

// ExpireApproval marks a pending approval expired in one transaction.
func (j *LocalLoopJournal) ExpireApproval(ctx context.Context, approvalID, actor, reason string) error {
	return j.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return j.db.ExpireApproval(ctx, conn, approvalID, actor, reason)
	})
}

// BeginTaskAttempt delegates to the shared attempt-start protocol.
func (j *LocalLoopJournal) BeginTaskAttempt(ctx context.Context, req TaskAttemptRequest) (AttemptStart, error) {
	attemptID, n, task, forced, err := beginTaskAttempt(ctx, j.db, req, DefaultLeaseTTL)
	if err != nil {
		return AttemptStart{}, err
	}
	return AttemptStart{AttemptID: attemptID, N: n, Task: task, Forced: forced}, nil
}

// OfflineScope returns the owner-provided offline workspace and baseline.
func (j *LocalLoopJournal) OfflineScope(ctx context.Context, runID string) (OfflineScope, error) {
	var scope OfflineScope
	err := j.db.QueryRowContext(ctx, `SELECT workspace,baseline FROM offline_run_scopes WHERE run_id=?`, runID).Scan(&scope.Workspace, &scope.Baseline)
	return scope, err
}

// CountAttempts delegates to the durable attempt counter.
func (j *LocalLoopJournal) CountAttempts(ctx context.Context, taskID string) (int, error) {
	return j.db.CountAttempts(ctx, j.db, taskID)
}

// Attempt returns one durable attempt by task and attempt number.
func (j *LocalLoopJournal) Attempt(ctx context.Context, taskID string, n int) (storage.Attempt, error) {
	return j.db.GetAttempt(ctx, j.db, taskID, n)
}

// AttemptClaim returns the intent claimed by an attempt and whether one
// exists. A missing claim is not an error: recovery decides how to handle it.
func (j *LocalLoopJournal) AttemptClaim(ctx context.Context, runID, attemptID string) (string, bool, error) {
	var intentID string
	err := j.db.QueryRowContext(ctx, `SELECT intent_id FROM execution_attempt_claims WHERE attempt_id=? AND run_id=?`, attemptID, runID).Scan(&intentID)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return intentID, true, nil
}

// IntegratedHead returns the latest authorized integrated candidate.
func (j *LocalLoopJournal) IntegratedHead(ctx context.Context, runID string) (storage.IntegratedHeadRecord, error) {
	return j.db.IntegratedHead(ctx, j.db, runID)
}

// ExecutionIntentsForRun returns every execution intent of one run.
func (j *LocalLoopJournal) ExecutionIntentsForRun(ctx context.Context, runID string) ([]storage.ExecutionIntent, error) {
	return j.db.ExecutionIntentsForRun(ctx, runID)
}

// FinishOfflineTask delegates to the existing atomic bookkeeping transaction.
func (j *LocalLoopJournal) FinishOfflineTask(ctx context.Context, req FinishOfflineTaskRequest) error {
	return finishOfflineTask(ctx, j.db, req.RunID, req.TaskID, req.AttemptID, req.N, req.Result, req.CorrelationID)
}

// FinishOfflineAbort delegates to the existing atomic abort transaction.
func (j *LocalLoopJournal) FinishOfflineAbort(ctx context.Context, req FinishOfflineAbortRequest) error {
	return finishOfflineAbort(ctx, j.db, req.RunID, req.Task, req.Attempt, req.IntentID, req.MaxAttempts, req.CorrelationID, req.WorkerLength)
}

// Plan accepts an offline deterministic plan; it always requires approval.
func (j *LocalLoopJournal) Plan(ctx context.Context, req PlanRequest) (PlanResult, error) {
	return PlanRun(ctx, j.db, nil, req)
}

// ApprovePlan delegates to the existing guarded plan decision.
func (j *LocalLoopJournal) ApprovePlan(ctx context.Context, clk clock.Clock, runID, approvalID, approver string, approve bool, reason, corrID string) error {
	return ApprovePlan(ctx, j.db, clk, runID, approvalID, approver, approve, reason, corrID)
}

// Review delegates to the existing reviewer pipeline.
func (j *LocalLoopJournal) Review(ctx context.Context, runner AgentRunner, req ReviewRequest) (ReviewOutcome, error) {
	return RunTaskReviews(ctx, j.db, runner, req)
}

// VerifyTask delegates to the existing trusted task verification.
func (j *LocalLoopJournal) VerifyTask(ctx context.Context, cfg LoopConfig, taskID, attemptID string) error {
	return verifyHardenedTask(ctx, j.db, cfg, taskID, attemptID)
}

// VerifyRun delegates to the existing trusted run verification.
func (j *LocalLoopJournal) VerifyRun(ctx context.Context, cfg LoopConfig) error {
	return verifyHardenedRunScope(ctx, j.db, cfg)
}

// RepairRun creates a bounded engine repair task after a failed run-scope
// verification. The task is scoped to the union of the plan tasks' authorized
// expected files and maps all plan requirements, so the agent can repair the
// integrated candidate without widening authority beyond the approved plan.
// The repair budget is cfg.MaxAttempts repair cycles (at least one), and the
// task itself runs through the normal attempt/review/verification machinery.
func (j *LocalLoopJournal) RepairRun(ctx context.Context, cfg LoopConfig) (bool, error) {
	created := false
	err := j.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		run, err := j.db.GetRun(ctx, conn, cfg.RunID)
		if err != nil {
			return err
		}
		if RunStatus(run.Status) != RunRunning || run.PlanVersionID == "" {
			return nil
		}
		var raw string
		err = conn.QueryRowContext(ctx,
			`SELECT manifest_json FROM verification_manifests WHERE run_id=? AND scope=? ORDER BY created_at DESC, rowid DESC LIMIT 1`,
			cfg.RunID, verification.ScopeRun).Scan(&raw)
		if err == sql.ErrNoRows {
			return nil
		}
		if err != nil {
			return err
		}
		var manifest verification.Manifest
		if err := json.Unmarshal([]byte(raw), &manifest); err != nil {
			return fmt.Errorf("orchestrator: repair manifest: %w", err)
		}
		if manifest.Status != verification.StatusFailed || manifest.Scope != verification.ScopeRun ||
			manifest.RunID != run.ID || manifest.ID == "" || !run.Hardened {
			return nil
		}
		head, err := j.db.IntegratedHead(ctx, conn, run.ID)
		if err != nil {
			return err
		}
		if head.Commit != manifest.CandidateCommit {
			return nil
		}
		tasks, err := j.db.ListTasks(ctx, conn, cfg.RunID)
		if err != nil {
			return err
		}
		count := 0
		maxSeq := 0
		seenReq := map[string]bool{}
		seenFiles := map[string]bool{}
		var reqs, files []string
		for _, task := range tasks {
			if task.PlanVersionID != run.PlanVersionID {
				continue
			}
			if task.Status != string(TaskApproved) && task.Status != string(TaskSkipped) {
				return nil
			}
			if strings.HasPrefix(task.ID, runRepairTaskPrefix) {
				count++
				continue
			}
			if task.Seq > maxSeq {
				maxSeq = task.Seq
			}
			for _, id := range task.RequirementIDs {
				if !seenReq[id] {
					seenReq[id] = true
					reqs = append(reqs, id)
				}
			}
			for _, path := range task.ExpectedFiles {
				if !seenFiles[path] {
					seenFiles[path] = true
					files = append(files, path)
				}
			}
		}
		limit := cfg.MaxAttempts
		if limit < 1 {
			limit = 1
		}
		if count >= limit || len(files) == 0 || len(reqs) == 0 {
			return nil
		}
		taskID := runRepairTaskID(cfg.RunID, count+1)
		finding := manifestFinding(manifest)
		if len([]rune(finding)) > 8000 {
			finding = string([]rune(finding)[:8000]) + "…"
		}
		task := contracts.PlanTask{
			ID: taskID, Title: "Repair final public acceptance",
			Description:    "Final run verification failed. Repair the integrated candidate so the mandatory verification checks pass. Keep changes within the authorized expected files.\nRun-only protected public test files are intentionally absent from this task snapshot and must not be edited; the host re-runs the trusted run-scope public check after approval. Judge the authorized files against the finding and do not block solely because that protected test file is unavailable.\nFinding:\n" + finding,
			RequirementIDs: reqs, AcceptanceCriteria: []string{"finding addressed within the authorized task files; the host re-runs trusted run-scope verification"},
			ExpectedFiles: files, Verification: []string{"go build ./...", "go vet ./..."},
		}
		if err := j.db.CreateEngineTask(ctx, conn, cfg.RunID, run.PlanVersionID, maxSeq+1, task, string(TaskPending)); err != nil {
			return err
		}
		// ADR 0016 applied to one new engine task. Do not renew unused
		// headroom or any wall, provider, replan or per-task allowance.
		cap, err := j.reserveRepairAttempts(ctx, conn, cfg, manifest.ID)
		if err != nil {
			return err
		}
		body, rerr := json.Marshal(map[string]any{"task_id": taskID, "repair_number": count + 1, "finding": finding, "manifest_id": manifest.ID, "run_attempt_cap": cap})
		if rerr != nil {
			return rerr
		}
		if err := j.db.AppendEvent(ctx, conn, cfg.RunID, taskID, "run.repair_requested", ActorOrchestrator, string(body), cfg.CorrelationID); err != nil {
			return err
		}
		created = true
		return nil
	})
	return created, err
}

// BlockRun parks a run with a redacted reason.
func (j *LocalLoopJournal) BlockRun(ctx context.Context, runID, reason, corrID string) error {
	return ApplyRunTransition(ctx, j.db, runID, RunBlocked, "", "", ActorOrchestrator,
		EventRunBlocked, `{"reason":"`+jsonEscape(reason)+`"}`, corrID)
}

// ApplyRunVerifying delegates to the existing verifying transition.
func (j *LocalLoopJournal) ApplyRunVerifying(ctx context.Context, runID, actor, corrID string) error {
	return ApplyRunVerifying(ctx, j.db, runID, actor, corrID)
}

// CompleteRun delegates to the existing final gate and completion command.
func (j *LocalLoopJournal) CompleteRun(ctx context.Context, cfg LoopConfig, actor, corrID string) error {
	return ApplyRunCompletion(ctx, j.db, cfg.RunID, FinalGate{
		Command: cfg.GateCommand, WorkDir: cfg.WorkDir,
		Timeout: cfg.TimeoutGate, Env: cfg.Env,
	}, actor, corrID)
}

// reserveRepairAttempts runs in the task creation transaction. A replay of
// the same failed manifest cannot authorize another task or another grant.
func (j *LocalLoopJournal) reserveRepairAttempts(ctx context.Context, conn storage.Conn, cfg LoopConfig, manifestID string) (int64, error) {
	var fingerprint string
	var replay bool
	err := conn.QueryRowContext(ctx, `SELECT fingerprint, EXISTS (
 SELECT 1 FROM events WHERE run_id=? AND type='run.repair_requested'
 AND json_extract(payload_json,'$.manifest_id')=?) FROM run_configs WHERE run_id=?`, cfg.RunID, manifestID, cfg.RunID).Scan(&fingerprint, &replay)
	if err != nil {
		return 0, err
	}
	if replay || cfg.MaxAttempts < 1 || fingerprint != ConfigFingerprint(cfg) {
		return 0, fmt.Errorf("orchestrator: invalid repair budget binding")
	}
	b, err := j.db.GetBudget(ctx, conn, cfg.RunID)
	if err != nil {
		return 0, err
	}
	used, err := j.db.CountRunAttempts(ctx, conn, cfg.RunID)
	if err != nil {
		return 0, err
	}
	target := int64(used) + int64(cfg.MaxAttempts)
	if target <= int64(used) || b.MaxAttempts <= 0 || int64(used) > b.MaxAttempts {
		return 0, fmt.Errorf("orchestrator: invalid repair attempt cap")
	}
	if target <= b.MaxAttempts {
		return b.MaxAttempts, nil
	}
	return target, j.db.BumpAttemptCap(ctx, conn, cfg.RunID, target)
}
