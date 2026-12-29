package orchestrator

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/ids"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/admission"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
	"os"
	"path/filepath"
)

// OfflineScope is owner input persisted with run creation, before plan approval.
type OfflineScope struct{ Workspace, Baseline string }

func (s OfflineScope) validate() error {
	resolved, err := filepath.EvalSymlinks(s.Workspace)
	_, hexErr := hex.DecodeString(s.Baseline)
	if err != nil || !filepath.IsAbs(s.Workspace) || resolved != s.Workspace || filepath.Clean(s.Workspace) != s.Workspace || hexErr != nil || (len(s.Baseline) != 40 && len(s.Baseline) != 64) {
		return fmt.Errorf("orchestrator: invalid offline execution scope")
	}
	return nil
}

// OfflinePipeline is implemented by the trusted M1 pipeline. AgentRunner is
// deliberately not a substitute: it cannot supply admission or durable results.
type OfflinePipeline interface {
	Quiesce(context.Context) error
	RecoverResult(context.Context, string, string) (storage.ExecutionResult, error)
	Execute(context.Context, admission.Request, opencode.RunConfig, []workspace.CandidateChange, string) (opencode.Outcome, storage.ExecutionResult, error)
}

// OfflineExecution carries trusted dependencies, never caller-selected task scope.
type OfflineExecution struct {
	Pipeline   OfflinePipeline
	Invocation opencode.RunConfig
	// Hardened verification dependencies. They are intentionally explicit: a
	// hardened offline run without a runtime, protected root or dependency
	// identity fails closed. Production has no admitted runtime in this build.
	Runtime         verification.Runtime
	ProtectedRoot   string
	DependencyPaths []string
	// WorkspacePath is a trusted host-only mapping for candidate reads.
	WorkspacePath func(string) (string, error)
	Authority     interface {
		ValidateGuest(runtimeauthority.Guest) error
	}
	Guest runtimeauthority.Guest
	Scope *OfflineScope
}

func executionScope(ctx context.Context, journal LoopJournal, cfg LoopConfig) (OfflineScope, error) {
	if cfg.Offline != nil && cfg.Offline.Scope != nil {
		scope := *cfg.Offline.Scope
		return scope, scope.validate()
	}
	scope, err := journal.OfflineScope(ctx, cfg.RunID)
	if err != nil {
		return OfflineScope{}, err
	}
	return scope, scope.validate()
}

func buildOfflineTaskPrompt(task contracts.PlanTask, requirements []contracts.Requirement, feedback []TaskReviewFeedback, baseMessages ...string) string {
	return buildOfflineTaskPromptBase(task, requirements, feedback, baseMessages...)
}

func buildOfflineTaskPromptProject(project, variant string, task contracts.PlanTask, requirements []contracts.Requirement, feedback []TaskReviewFeedback, baseMessages ...string) (string, error) {
	prompt, _, err := composeDeveloperWithBudget(project, task, requirements, feedback, baseMessages, "", variant, true)
	return prompt, err
}

func buildOfflineTaskPromptBase(task contracts.PlanTask, requirements []contracts.Requirement, feedback []TaskReviewFeedback, baseMessages ...string) string {
	a := buildDeveloperAssembler(task, requirements, feedback, baseMessages, "", "", true)
	return a.prompt()
}

var (
	errOfflineAttemptRequeued = errors.New("orchestrator: contained task execution requeued for bounded rework")
	errOfflineAttemptBlocked  = errors.New("orchestrator: contained task execution blocked")
)

func executeOfflineTask(ctx context.Context, journal LoopJournal, cfg LoopConfig, taskID string, snap LoopSnapshot) (AttemptStart, error) {
	var zero AttemptStart
	scope, err := executionScope(ctx, journal, cfg)
	if err != nil {
		return zero, err
	}
	stored, ok := snap.Task(taskID)
	if !ok {
		return zero, storage.ErrNotFound
	}
	run := snap.Run
	if stored.PlanVersionID != run.PlanVersionID || len(stored.ExpectedFiles) == 0 {
		return zero, fmt.Errorf("orchestrator: missing authorized candidate scope")
	}
	changes := make([]workspace.CandidateChange, 0, len(stored.ExpectedFiles))
	for _, p := range stored.ExpectedFiles {
		changes = append(changes, workspace.CandidateChange{Path: p})
	}
	if err := workspace.ValidateCandidateChanges(changes); err != nil {
		return zero, fmt.Errorf("orchestrator: offline candidate requires explicit relative file paths: %w", err)
	}
	pre, ok := cfg.Offline.Pipeline.(interface{ Preflight(context.Context) error })
	if !ok {
		if run.Hardened {
			return zero, fmt.Errorf("orchestrator: hardened offline pipeline lacks admission preflight")
		}
	} else if err := pre.Preflight(ctx); err != nil {
		return zero, err
	}
	variant := ""
	switch snap.WorkerLengthStreak[stored.ID] {
	case 1:
		variant = offlineLengthRetry
	case 2:
		variant = offlineLengthRetryFinal
	}
	promptText, err := buildOfflineTaskPromptProject(cfg.Project, variant, contracts.PlanTask{
		ID: stored.ID, Title: stored.Title, Description: stored.Description,
		RequirementIDs: stored.RequirementIDs, AcceptanceCriteria: stored.AcceptanceCriteria,
		ExpectedFiles: stored.ExpectedFiles, Verification: stored.Verification,
	}, snap.Plan.Requirements, snap.TaskFeedback[stored.ID], cfg.Offline.Invocation.Message)
	if err != nil {
		return zero, fmt.Errorf("orchestrator: offline recipe: %w", err)
	}
	start, err := journal.BeginTaskAttempt(ctx, TaskAttemptRequest{RunID: cfg.RunID, TaskID: taskID, MaxAttempts: cfg.MaxAttempts, CorrelationID: cfg.CorrelationID})
	if err != nil {
		return zero, err
	}
	if start.AttemptID == "" {
		return zero, fmt.Errorf("orchestrator: offline attempt budget exhausted")
	}
	intentID, err := ids.New("intent")
	if err != nil {
		return zero, err
	}
	executionWorkspace, executionBase := scope.Workspace, scope.Baseline
	if run.Hardened {
		executionBase = scope.Baseline
		if head, herr := journal.IntegratedHead(ctx, cfg.RunID); herr == nil {
			executionBase = head.Commit
		} else if !errors.Is(herr, storage.ErrNotFound) {
			return zero, herr
		}
		intents, err := journal.ExecutionIntentsForRun(ctx, cfg.RunID)
		if err != nil {
			return zero, err
		}
		for _, pending := range intents {
			if pending.Phase != "settled" {
				return zero, fmt.Errorf("orchestrator: unresolved execution effect blocks execution clone")
			}
		}
		executionWorkspace = filepath.Join(cfg.RunDir, "execution-repo")
		if _, statErr := os.Lstat(executionWorkspace); errors.Is(statErr, os.ErrNotExist) {
			sourceLease, err := workspace.Acquire(scope.Workspace)
			if err != nil {
				return zero, err
			}
			if err := workspace.VerifyCleanBaseline(ctx, sourceLease, scope.Baseline); err != nil {
				_ = sourceLease.Release()
				return zero, err
			}
			err = workspace.CreateExecutionClone(ctx, scope.Workspace, executionWorkspace, executionBase)
			err = errors.Join(err, sourceLease.Release())
			if err != nil {
				return zero, err
			}
		} else if statErr != nil {
			return zero, statErr
		} else {
			cloneLease, err := workspace.Acquire(executionWorkspace)
			if err != nil {
				return zero, err
			}
			err = workspace.CheckoutExecutionBase(ctx, executionWorkspace, executionBase)
			if err == nil {
				err = workspace.VerifyCleanBaseline(ctx, cloneLease, executionBase)
			}
			err = errors.Join(err, cloneLease.Release())
			if err != nil {
				return zero, err
			}
		}
	}
	invocation := cfg.Offline.Invocation
	invocation.Message = promptText
	_, result, err := cfg.Offline.Pipeline.Execute(ctx, admission.Request{IntentID: intentID, RunID: cfg.RunID, AttemptID: start.AttemptID, Workspace: executionWorkspace, Baseline: executionBase}, invocation, changes, start.AttemptID)
	if err != nil {
		if podmanruntime.IsContainedFailure(err) {
			att, aerr := journal.Attempt(ctx, taskID, start.N)
			if aerr == nil {
				aerr = journal.FinishOfflineAbort(ctx, FinishOfflineAbortRequest{
					RunID: cfg.RunID, Task: storage.Task{ID: stored.ID, RunID: cfg.RunID}, Attempt: att,
					IntentID: intentID, MaxAttempts: cfg.MaxAttempts, CorrelationID: cfg.CorrelationID, WorkerLength: errors.Is(err, podmanruntime.ErrWorkerLength),
				})
			}
			if aerr == nil {
				fresh, ferr := journal.LoadSnapshot(ctx, cfg.RunID)
				if ferr == nil {
					if taskNow, ok := fresh.Task(stored.ID); ok && TaskStatus(taskNow.Status) == TaskRework {
						return zero, errOfflineAttemptRequeued
					}
				}
				return zero, errOfflineAttemptBlocked
			}
			return zero, errors.Join(err, aerr)
		}
		return zero, err
	} // Preserve running attempt and durable intent; never replay.
	if result.IntentID != intentID || result.AttemptID != start.AttemptID {
		return zero, storage.ErrIntentConflict
	}
	if err := journal.FinishOfflineTask(ctx, FinishOfflineTaskRequest{
		RunID: cfg.RunID, TaskID: taskID, AttemptID: start.AttemptID,
		N: start.N, Result: result, CorrelationID: cfg.CorrelationID,
	}); err != nil {
		return zero, err
	}
	return start, nil
}

func finishOfflineTask(ctx context.Context, db *storage.DB, runID, taskID, attemptID string, n int, result storage.ExecutionResult, corrID string) error {
	recovery.Transition(ctx, "before.bookkeeping")
	err := db.Transact(ctx, func(ctx context.Context, c storage.Conn) error {
		var count int
		if err := c.QueryRowContext(ctx, `SELECT count(*) FROM execution_results r JOIN execution_intents i ON i.id=r.intent_id JOIN execution_attempt_claims a ON a.intent_id=i.id WHERE r.intent_id=? AND r.attempt_id=? AND a.attempt_id=r.attempt_id AND i.run_id=? AND i.phase='settled' AND i.outcome='completed' AND r.candidate_ref=? AND r.candidate_commit=? AND r.output_hash=? AND r.evidence=?`, result.IntentID, attemptID, runID, result.CandidateRef, result.CandidateCommit, result.OutputHash, result.Evidence).Scan(&count); err != nil {
			return err
		}
		if count != 1 {
			return storage.ErrIntentConflict
		}
		task, err := db.GetTask(ctx, c, taskID)
		if err != nil {
			return err
		}
		att, err := db.GetAttempt(ctx, c, taskID, n)
		if err != nil {
			return err
		}
		if task.RunID != runID || att.ID != attemptID || att.Status != "running" || task.Status != string(TaskRunning) {
			return storage.ErrIntentConflict
		}
		if err := TransitionTask(TaskRunning, TaskVerifying); err != nil {
			return err
		}
		exit := 0
		if err := db.FinishAttempt(ctx, c, attemptID, "succeeded", &exit, result.OutputHash, storage.AttemptAudit{OutputHash: result.OutputHash}); err != nil {
			return err
		}
		if err := db.ReleaseLease(ctx, c, taskID, int64(n)); err != nil {
			return err
		}
		if err := db.UpdateTaskStatus(ctx, c, taskID, string(TaskVerifying), n); err != nil {
			return err
		}
		return db.AppendEvent(ctx, c, runID, taskID, EventTaskVerifying, ActorOrchestrator, `{"execution_only":true}`, corrID)
	})
	if err == nil {
		recovery.Transition(ctx, "after.bookkeeping")
	}
	return err
}

func stopOfflineReview(out *LoopResult) (bool, error) {
	out.RunStatus = string(RunRunning)
	out.Reason = "offline execution retained; isolated verification and review require M2"
	return true, nil
}

// recoverOfflineTask never launches: the durable claim selects the existing
// intent and the pipeline revalidates external artifacts before bookkeeping.
func recoverOfflineTask(ctx context.Context, journal LoopJournal, cfg LoopConfig, task storage.Task) error {
	att, err := journal.Attempt(ctx, task.ID, task.AttemptCount)
	if err != nil {
		return err
	}
	intentID, found, err := journal.AttemptClaim(ctx, cfg.RunID, att.ID)
	if err != nil {
		return err
	}
	if !found {
		aborter, ok := cfg.Offline.Pipeline.(interface {
			AbortUnclaimed(context.Context, string, string, string, string) (string, error)
		})
		if !ok {
			return fmt.Errorf("offline recovery: attempt has no recoverable durable claim: %w", storage.ErrNotFound)
		}
		scope, err := executionScope(ctx, journal, cfg)
		if err != nil {
			return err
		}
		intentID, err = aborter.AbortUnclaimed(ctx, cfg.RunID, scope.Workspace, scope.Baseline, att.ID)
		if err != nil {
			return err
		}
	}
	result, err := cfg.Offline.Pipeline.RecoverResult(ctx, intentID, att.ID)
	if errors.Is(err, recovery.ErrExecutionAborted) {
		return journal.FinishOfflineAbort(ctx, FinishOfflineAbortRequest{
			RunID: cfg.RunID, Task: task, Attempt: att, IntentID: intentID,
			MaxAttempts: cfg.MaxAttempts, CorrelationID: cfg.CorrelationID,
		})
	}
	if err != nil {
		return err
	}
	if result.IntentID != intentID || result.AttemptID != att.ID {
		return storage.ErrIntentConflict
	}
	if task.Status == string(TaskVerifying) && att.Status == "succeeded" {
		return nil
	}
	return journal.FinishOfflineTask(ctx, FinishOfflineTaskRequest{
		RunID: cfg.RunID, TaskID: task.ID, AttemptID: att.ID,
		N: task.AttemptCount, Result: result, CorrelationID: cfg.CorrelationID,
	})
}

func finishOfflineAbort(ctx context.Context, db *storage.DB, runID string, task storage.Task, att storage.Attempt, intentID string, maxAttempts int, corrID string, workerLength bool) error {
	return db.Transact(ctx, func(ctx context.Context, c storage.Conn) error {
		var count int
		if err := c.QueryRowContext(ctx, `SELECT count(*) FROM execution_intents i JOIN execution_attempt_claims a ON a.intent_id=i.id WHERE i.id=? AND i.run_id=? AND i.phase='settled' AND i.outcome='aborted' AND a.attempt_id=? AND i.evidence<>''`, intentID, runID, att.ID).Scan(&count); err != nil {
			return err
		}
		if count != 1 {
			return storage.ErrIntentConflict
		}
		currentTask, err := db.GetTask(ctx, c, task.ID)
		if err != nil {
			return err
		}
		current, err := db.GetAttempt(ctx, c, task.ID, att.N)
		if err != nil {
			return err
		}
		if current.ID != att.ID {
			return storage.ErrIntentConflict
		}
		if currentTask.RunID != runID {
			return storage.ErrIntentConflict
		}
		if current.Status == "unknown" && (TaskStatus(currentTask.Status) == TaskBlocked || TaskStatus(currentTask.Status) == TaskRework) {
			return nil
		}
		if current.Status != "running" || TaskStatus(currentTask.Status) != TaskRunning {
			return storage.ErrIntentConflict
		}
		if err := db.FinishAttempt(ctx, c, att.ID, "unknown", nil, "", storage.AttemptAudit{}); err != nil {
			return err
		}
		if err := db.ReleaseLease(ctx, c, task.ID, current.LeaseToken); err != nil {
			return err
		}
		if workerLength {
			payload, err := json.Marshal(map[string]string{"attempt_id": current.ID})
			if err != nil {
				return err
			}
			if err := db.AppendEvent(ctx, c, runID, task.ID, "execution.worker_length", ActorOrchestrator, string(payload), corrID); err != nil {
				return err
			}
		}
		reason := "offline execution aborted with preservation evidence"
		var productive, contained int
		if err := c.QueryRowContext(ctx, `SELECT COALESCE(SUM(CASE WHEN status<>'unknown' THEN 1 ELSE 0 END),0), COALESCE(SUM(CASE WHEN status='unknown' THEN 1 ELSE 0 END),0) FROM attempts WHERE task_id=?`, task.ID).Scan(&productive, &contained); err != nil {
			return err
		}
		reworkAllowed := maxAttempts > 1 && productive < maxAttempts && contained <= maxAttempts
		if workerLength {
			used := contained - 1
			if used < 0 {
				used = 0
			}
			decision, derr := RecoveryDecisionFor(ErrLongOutput, RecoveryRequest{
				TaskID: task.ID, AttemptsUsed: used, MaxAttempts: maxAttempts,
				ReplansUsed: 0, MaxReplans: 0, EvidenceRef: intentID,
			})
			if derr != nil {
				return derr
			}
			payload, merr := json.Marshal(decision)
			if merr != nil {
				return merr
			}
			if err := db.AppendEvent(ctx, c, runID, task.ID, "execution.recovery_decision", ActorOrchestrator, string(payload), corrID); err != nil {
				return err
			}
			if decision.Stop || decision.Escalate || decision.Replan {
				reworkAllowed = false
			}
		}
		if reworkAllowed {
			if err := TransitionTask(TaskRunning, TaskRework); err != nil {
				return err
			}
			if err := db.UpdateTaskStatus(ctx, c, task.ID, string(TaskRework), current.N); err != nil {
				return err
			}
			return db.AppendEvent(ctx, c, runID, task.ID, EventTaskRework, ActorOrchestrator, `{"reason":"`+reason+`"}`, corrID)
		}
		if err := TransitionTask(TaskRunning, TaskBlocked); err != nil {
			return err
		}
		if err := db.UpdateTaskStatus(ctx, c, task.ID, string(TaskBlocked), current.N); err != nil {
			return err
		}
		return db.AppendEvent(ctx, c, runID, task.ID, EventTaskBlocked, ActorOrchestrator, `{"reason":"`+reason+`"}`, corrID)
	})
}
