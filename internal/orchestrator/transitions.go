package orchestrator

import (
	"context"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// ApplyRunTransition validates a run move, persists it and appends the
// audit event in one transaction. State updates without an event cannot
// happen through this path: storage-level updaters stay available for
// tests and migrations, but engine code must come here.
func ApplyRunTransition(ctx context.Context, db *storage.DB, runID string, to RunStatus, planVersionID, engineOwner, actor, eventType, payload, corrID string) error {
	return db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		run, err := db.GetRun(ctx, conn, runID)
		if err != nil {
			return err
		}
		if err := TransitionRun(RunStatus(run.Status), to); err != nil {
			return err
		}
		if planVersionID == "" {
			planVersionID = run.PlanVersionID
		}
		if engineOwner == "" {
			engineOwner = run.EngineOwner
		}
		if err := db.UpdateRun(ctx, conn, runID, string(to), planVersionID, engineOwner); err != nil {
			return err
		}
		return db.AppendEvent(ctx, conn, runID, "", eventType, actor, payload, corrID)
	})
}

// ApplyTaskTransition validates a task move, persists it with the attempt
// count and appends the audit event in one transaction.
func ApplyTaskTransition(ctx context.Context, db *storage.DB, taskID string, to TaskStatus, attemptCount int, actor, eventType, payload, corrID string) error {
	return db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		task, err := db.GetTask(ctx, conn, taskID)
		if err != nil {
			return err
		}
		if err := TransitionTask(TaskStatus(task.Status), to); err != nil {
			return err
		}
		if err := db.UpdateTaskStatus(ctx, conn, taskID, string(to), attemptCount); err != nil {
			return err
		}
		return db.AppendEvent(ctx, conn, task.RunID, taskID, eventType, actor, payload, corrID)
	})
}

// ApplyTaskApproval is the only engine path to TaskApproved: it enforces
// the independent gate, persists the approval and emits the event in one
// transaction.
func ApplyTaskApproval(ctx context.Context, db *storage.DB, taskID string, attemptCount int, in ApprovalInput, actor, corrID string) error {
	return db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		task, err := db.GetTask(ctx, conn, taskID)
		if err != nil {
			return err
		}
		if err := ApproveTaskTransition(TaskStatus(task.Status), in); err != nil {
			return err
		}
		if err := db.UpdateTaskStatus(ctx, conn, taskID, string(TaskApproved), attemptCount); err != nil {
			return err
		}
		return db.AppendEvent(ctx, conn, task.RunID, taskID, "task.approved", actor, `{}`, corrID)
	})
}

// ApplyRunCompletion is the only engine path to RunCompleted.
func ApplyRunCompletion(ctx context.Context, db *storage.DB, runID string, allApproved, finalGatePassed bool, actor, corrID string) error {
	return db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		run, err := db.GetRun(ctx, conn, runID)
		if err != nil {
			return err
		}
		if err := CompleteRunTransition(RunStatus(run.Status), allApproved, finalGatePassed); err != nil {
			return err
		}
		if err := db.UpdateRun(ctx, conn, runID, string(RunCompleted), run.PlanVersionID, run.EngineOwner); err != nil {
			return err
		}
		return db.AppendEvent(ctx, conn, runID, "", "run.completed", actor, `{}`, corrID)
	})
}
