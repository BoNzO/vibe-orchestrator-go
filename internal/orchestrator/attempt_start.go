package orchestrator

import (
	"context"
	"fmt"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/ids"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// beginTaskAttempt shares the existing budget, skip, lease and audit protocol
// across execution backends. It grants no runtime admission or task approval.
func beginTaskAttempt(ctx context.Context, db *storage.DB, req TaskAttemptRequest, ttl time.Duration) (attemptID string, n int, task contracts.PlanTask, forcedAttempt bool, err error) {
	err = db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		run, err := db.GetRun(ctx, conn, req.RunID)
		if err != nil {
			return err
		}
		if RunStatus(run.Status) != RunRunning {
			return fmt.Errorf("orchestrator: run %s is %s, attempts require a running run", req.RunID, run.Status)
		}
		if err := checkPersistedBudget(ctx, db, conn, req.RunID, budgetAttempt); err != nil {
			return err
		}
		stored, err := db.GetTask(ctx, conn, req.TaskID)
		if err != nil {
			return err
		}
		if stored.RunID != req.RunID {
			return fmt.Errorf("orchestrator: task %s does not belong to run %s", req.TaskID, req.RunID)
		}
		if TaskStatus(stored.Status) != TaskReady && TaskStatus(stored.Status) != TaskRework {
			return fmt.Errorf("orchestrator: task %s is %s, an attempt requires ready or rework", req.TaskID, stored.Status)
		}
		// A skip requested after the scheduler's pending-skip check must
		// still stop the attempt: the engine schedules in one process
		// while the human decides in another, so the loop's check-then-act
		// is a race. The transaction rolls back, the human decision wins,
		// and the loop parks for it on the next step.
		skip, err := pendingSkipApproval(ctx, db, conn, req.RunID, req.TaskID)
		if err != nil {
			return err
		}
		if skip {
			return ErrSkipPending
		}
		cur := TaskStatus(stored.Status)
		if cur == TaskRework {
			// Rework re-enters the scheduler visibly: mark ready first so
			// the audit shows the retry loop instead of a silent restart.
			if err := TransitionTask(TaskRework, TaskReady); err != nil {
				return err
			}
			if err := db.UpdateTaskStatus(ctx, conn, req.TaskID, string(TaskReady), stored.AttemptCount); err != nil {
				return err
			}
			if err := db.AppendEvent(ctx, conn, req.RunID, req.TaskID, EventTaskReady, ActorOrchestrator,
				`{"attempt_budget_left":`+itoa(req.MaxAttempts-stored.AttemptCount)+`}`, req.CorrelationID); err != nil {
				return err
			}
			cur = TaskReady
		}
		n, err = db.CountAttempts(ctx, conn, req.TaskID)
		if err != nil {
			return err
		}
		n++
		forced := stored.ForceNextAttempt
		if forced {
			// Consume the one-shot grant from an explicit human retry:
			// every grant authorizes exactly the next attempt, whether
			// or not it ends up past the budget, so a stale grant can
			// never authorize a later attempt on its own.
			if err := db.SetTaskForced(ctx, conn, req.TaskID, false); err != nil {
				return err
			}
			forcedAttempt = true
		}
		// Contained aborted attempts have status "unknown": they consume an
		// audit row but not the productive attempt budget. The total rows stay
		// bounded because contained rework only requeues while N < MaxAttempts.
		var productive int
		if err := conn.QueryRowContext(ctx, `SELECT count(*) FROM attempts WHERE task_id=? AND status<>'unknown'`, req.TaskID).Scan(&productive); err != nil {
			return err
		}
		if productive >= req.MaxAttempts && !forced {
			if err := TransitionTask(cur, TaskBlocked); err != nil {
				return err
			}
			if err := db.UpdateTaskStatus(ctx, conn, req.TaskID, string(TaskBlocked), stored.AttemptCount); err != nil {
				return err
			}
			return db.AppendEvent(ctx, conn, req.RunID, req.TaskID, EventTaskBlocked, ActorOrchestrator,
				`{"reason":"attempt budget exhausted"}`, req.CorrelationID)
		}
		task = contracts.PlanTask{
			ID: stored.ID, Title: stored.Title, Description: stored.Description,
			RequirementIDs: stored.RequirementIDs, AcceptanceCriteria: stored.AcceptanceCriteria,
			ExpectedFiles: stored.ExpectedFiles, Verification: stored.Verification,
		}
		attemptID, err = ids.New("att")
		if err != nil {
			return err
		}
		if err := db.CreateAttempt(ctx, conn, storage.Attempt{
			ID: attemptID, RunID: req.RunID, TaskID: req.TaskID, N: n,
			Status: "running", LeaseToken: int64(n),
		}); err != nil {
			return err
		}
		if err := db.AcquireLease(ctx, conn, req.TaskID, attemptID, EngineOwner, int64(n), ttl); err != nil {
			return err
		}
		if err := TransitionTask(cur, TaskRunning); err != nil {
			return err
		}
		if err := db.UpdateTaskStatus(ctx, conn, req.TaskID, string(TaskRunning), n); err != nil {
			return err
		}
		return db.AppendEvent(ctx, conn, req.RunID, req.TaskID, EventTaskRunning, ActorOrchestrator,
			`{"attempt_id":"`+attemptID+`","n":`+itoa(n)+`}`, req.CorrelationID)
	})
	return
}
