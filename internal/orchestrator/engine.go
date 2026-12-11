package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/ids"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// Run event types for the E8 engine services. Strings are audit
// contract: dashboards match on them.
const (
	EventRunStarted       = "run.started"
	EventRunPaused        = "run.paused"
	EventRunResumed       = "run.resumed"
	EventRunVerifying     = "run.verifying"
	EventRunRecovered     = "run.recovered"
	EventRunPlanningReset = "run.planning_reset"
	EventRunAwaitingHuman = "run.awaiting_human"
)

// DefaultSkipApprovalTTL bounds how long a scope-skip decision stays
// applicable. A skip approved today must not silently drop in-scope
// work weeks later.
const DefaultSkipApprovalTTL = 24 * time.Hour

// StartRun moves a ready run to running and ensures its budget row
// exists. Caps come from validated config; zero replans means none.
// The run and the budget commit atomically so execution
// never starts untracked.
func StartRun(ctx context.Context, db *storage.DB, runID string, lim Limits, engineOwner, actor, corrID string) error {
	if engineOwner == "" {
		return fmt.Errorf("orchestrator: engine owner is required")
	}
	return db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		run, err := db.GetRun(ctx, conn, runID)
		if err != nil {
			return err
		}
		if err := TransitionRun(RunStatus(run.Status), RunRunning); err != nil {
			return err
		}
		if err := ensureBudget(ctx, db, conn, runID, lim); err != nil {
			return err
		}
		if err := db.UpdateRun(ctx, conn, runID, string(RunRunning), run.PlanVersionID, engineOwner); err != nil {
			return err
		}
		return db.AppendEvent(ctx, conn, runID, "", EventRunStarted, actor,
			`{"engine_owner":"`+jsonEscape(engineOwner)+`"}`, corrID)
	})
}

// PauseRun parks a running run. Attempts in flight keep their leases;
// the engine loop must stop scheduling new attempts while paused.
func PauseRun(ctx context.Context, db *storage.DB, runID, actor, reason, corrID string) error {
	return ApplyRunTransition(ctx, db, runID, RunPaused, "", "", actor,
		EventRunPaused, `{"reason":"`+jsonEscape(reason)+`"}`, corrID)
}

func hasStrandedWork(ctx context.Context, db *storage.DB, conn storage.Conn, runID string) (bool, error) {
	run, err := db.GetRun(ctx, conn, runID)
	if err != nil {
		return false, err
	}
	tasks, err := db.ListTasks(ctx, conn, runID)
	if err != nil {
		return false, err
	}
	for _, t := range tasks {
		if t.PlanVersionID != run.PlanVersionID {
			continue
		}
		if TaskStatus(t.Status) == TaskRunning {
			return true, nil
		}
		lease, err := db.GetLease(ctx, conn, t.ID)
		if err == nil && lease.ReleasedAt == "" {
			return true, nil
		} else if err != nil && err != storage.ErrNotFound {
			return false, err
		}
	}
	return false, nil
}

// ResumeRun returns a paused or human-waiting run to running. A blocked
// run resumes only when nothing is stranded mid-attempt: stranded work
// means recovery (vibe recover) must reconcile it first. Pausing is for
// clean stops; blocking is for incidents.
func ResumeRun(ctx context.Context, db *storage.DB, runID, actor, corrID string) error {
	return db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		run, err := db.GetRun(ctx, conn, runID)
		if err != nil {
			return err
		}
		from := RunStatus(run.Status)
		switch from {
		case RunPaused, RunAwaitingHuman:
		case RunBlocked:
			stranded, err := hasStrandedWork(ctx, db, conn, runID)
			if err != nil {
				return err
			}
			if stranded {
				return fmt.Errorf("orchestrator: run %s has stranded work, recover it first (vibe recover)", runID)
			}
		default:
			return fmt.Errorf("orchestrator: run %s is %s, resume requires a parked run", runID, run.Status)
		}
		if err := TransitionRun(from, RunRunning); err != nil {
			return err
		}
		if err := db.UpdateRun(ctx, conn, runID, string(RunRunning), run.PlanVersionID, run.EngineOwner); err != nil {
			return err
		}
		return db.AppendEvent(ctx, conn, runID, "", EventRunResumed, actor,
			`{"from":"`+string(from)+`"}`, corrID)
	})
}

// RequestHuman parks a running run waiting for a human decision. Unlike
// pausing, it records that the engine is stuck on a judgment call, not
// on an operator stop.
func RequestHuman(ctx context.Context, db *storage.DB, runID, actor, reason, corrID string) error {
	return ApplyRunTransition(ctx, db, runID, RunAwaitingHuman, "", "", actor,
		EventRunAwaitingHuman, `{"reason":"`+jsonEscape(reason)+`"}`, corrID)
}

// ApplyRunVerifying moves a running run to verifying once every task of
// the active plan is approved or skipped with an explicit decision. It
// is the only engine path that arms ApplyRunCompletion.
func ApplyRunVerifying(ctx context.Context, db *storage.DB, runID, actor, corrID string) error {
	return db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		run, err := db.GetRun(ctx, conn, runID)
		if err != nil {
			return err
		}
		tasks, err := db.ListTasks(ctx, conn, runID)
		if err != nil {
			return err
		}
		if run.PlanVersionID == "" {
			return fmt.Errorf("orchestrator: run %s has no active plan", runID)
		}
		allDone := true
		activeCount := 0
		for _, t := range tasks {
			if t.PlanVersionID != run.PlanVersionID {
				continue
			}
			activeCount++
			if TaskStatus(t.Status) != TaskApproved && TaskStatus(t.Status) != TaskSkipped {
				allDone = false
				break
			}
		}
		if activeCount == 0 {
			return fmt.Errorf("orchestrator: run %s has no tasks in active plan", runID)
		}
		if !allDone {
			return fmt.Errorf("orchestrator: run %s still has open tasks", runID)
		}
		if err := TransitionRun(RunStatus(run.Status), RunVerifying); err != nil {
			return err
		}
		if err := db.UpdateRun(ctx, conn, runID, string(RunVerifying), run.PlanVersionID, run.EngineOwner); err != nil {
			return err
		}
		return db.AppendEvent(ctx, conn, runID, "", EventRunVerifying, actor, `{}`, corrID)
	})
}

// RecoverRun reconciles a run after a crash or a dead engine. Every task
// still marked running has its latest attempt examined: a running
// attempt is marked unknown (never blindly replayed), its lease is
// released with the stored fencing token, and the task moves to blocked
// for an explicit decision. A running run with reconciled work moves to
// blocked; a running run with nothing to reconcile is parked as paused
// so a plain resume restarts it instead of deadlocking it. A run
// stranded mid-planning returns to created when no plan version exists
// (so `vibe plan` can retry) or to blocked otherwise (so `vibe replan`
// or resume can proceed). A paused or awaiting run keeps its status but
// still gets its tasks reconciled. Verifying tasks are left alone: the
// loop resumes their reviews.
// Recovery assumes the previous engine is dead, and enforces it: the
// run lock check fails closed when another engine holds it, because
// the fencing token cannot prove liveness (leases are never renewed
// mid-attempt).
func RecoverRun(ctx context.Context, db *storage.DB, runID, runDir, engineOwner, actor, corrID string) error {
	// Hold the run lock for the whole recovery: a probe-then-act check
	// let a live engine start between the probe and the first write.
	unlock, err := acquireRunLock(runDir, runID)
	if err != nil {
		return err
	}
	defer unlock()
	var recovered, unknown int
	err = db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		run, err := db.GetRun(ctx, conn, runID)
		if err != nil {
			return err
		}
		if IsTerminalRun(RunStatus(run.Status)) {
			return fmt.Errorf("orchestrator: run %s is terminal (%s), nothing to recover", runID, run.Status)
		}
		tasks, err := db.ListTasks(ctx, conn, runID)
		if err != nil {
			return err
		}
		for _, t := range tasks {
			if TaskStatus(t.Status) != TaskRunning {
				continue
			}
			n, err := db.CountAttempts(ctx, conn, t.ID)
			if err != nil {
				return err
			}
			if n == 0 {
				// Running with no attempt: no work to mark, just block.
				if err := TransitionTask(TaskRunning, TaskBlocked); err != nil {
					return err
				}
				if err := db.UpdateTaskStatus(ctx, conn, t.ID, string(TaskBlocked), t.AttemptCount); err != nil {
					return err
				}
				if err := db.AppendEvent(ctx, conn, runID, t.ID, EventTaskBlocked, actor,
					`{"reason":"recovered: running without attempt"}`, corrID); err != nil {
					return err
				}
				recovered++
				continue
			}
			att, err := db.GetAttempt(ctx, conn, t.ID, n)
			if err != nil {
				return err
			}
			if att.Status != "running" {
				// A finished attempt with a stale running flag: block
				// without inventing an outcome.
				if err := TransitionTask(TaskRunning, TaskBlocked); err != nil {
					return err
				}
				if err := db.UpdateTaskStatus(ctx, conn, t.ID, string(TaskBlocked), t.AttemptCount); err != nil {
					return err
				}
				if err := db.AppendEvent(ctx, conn, runID, t.ID, EventTaskBlocked, actor,
					`{"reason":"recovered: attempt `+att.ID+` already `+att.Status+`"}`, corrID); err != nil {
					return err
				}
				recovered++
				continue
			}
			if err := db.FinishAttempt(ctx, conn, att.ID, "unknown", nil, "", storage.AttemptAudit{}); err != nil {
				return err
			}
			unknown++
			// Release with the stored fencing token: if a live engine
			// advanced the lease, the mismatch fails closed instead of
			// releasing a newer attempt's claim.
			if lease, lerr := db.GetLease(ctx, conn, t.ID); lerr == nil && lease.ReleasedAt == "" {
				if lease.AttemptID != att.ID || lease.Token != att.LeaseToken {
					return fmt.Errorf("orchestrator: recovery lease conflict on task %s: %w", t.ID, storage.ErrLeaseMismatch)
				}
				if rerr := db.ReleaseLease(ctx, conn, t.ID, att.LeaseToken); rerr != nil {
					return fmt.Errorf("orchestrator: recovery lease conflict on task %s: %w", t.ID, rerr)
				}
			} else if lerr != nil && lerr != storage.ErrNotFound {
				return lerr
			}
			if err := TransitionTask(TaskRunning, TaskBlocked); err != nil {
				return err
			}
			if err := db.UpdateTaskStatus(ctx, conn, t.ID, string(TaskBlocked), t.AttemptCount); err != nil {
				return err
			}
			if err := db.AppendEvent(ctx, conn, runID, t.ID, EventTaskBlocked, actor,
				`{"reason":"recovered: attempt `+att.ID+` marked unknown"}`, corrID); err != nil {
				return err
			}
			recovered++
		}
		if RunStatus(run.Status) == RunPlanning {
			// A crash during planning leaves no usable state: no
			// command accepts a planning run. With no plan version
			// the initial plan never landed, so reset to created and
			// let `vibe plan` retry; otherwise block, so `vibe
			// replan` (which requires a version to revise) or resume
			// can proceed.
			versions, err := db.CountPlanVersions(ctx, conn, runID)
			if err != nil {
				return err
			}
			if versions == 0 {
				if err := TransitionRun(RunPlanning, RunCreated); err != nil {
					return err
				}
				if err := db.UpdateRun(ctx, conn, runID, string(RunCreated), run.PlanVersionID, run.EngineOwner); err != nil {
					return err
				}
				if err := db.AppendEvent(ctx, conn, runID, "", EventRunPlanningReset, actor,
					`{"reason":"recovered: planning interrupted before any plan version"}`, corrID); err != nil {
					return err
				}
			} else {
				if err := TransitionRun(RunPlanning, RunBlocked); err != nil {
					return err
				}
				if err := db.UpdateRun(ctx, conn, runID, string(RunBlocked), run.PlanVersionID, run.EngineOwner); err != nil {
					return err
				}
				if err := db.AppendEvent(ctx, conn, runID, "", EventRunBlocked, ActorOrchestrator,
					`{"reason":"recovered: planning interrupted with a plan to revise"}`, corrID); err != nil {
					return err
				}
			}
		} else if RunStatus(run.Status) != RunRunning {
			// Parked or blocked runs keep their status: recovery only
			// reconciles tasks, it never resumes work by itself.
		} else if recovered > 0 {
			if err := TransitionRun(RunRunning, RunBlocked); err != nil {
				return err
			}
			owner := run.EngineOwner
			if engineOwner != "" {
				owner = engineOwner
			}
			if err := db.UpdateRun(ctx, conn, runID, string(RunBlocked), run.PlanVersionID, owner); err != nil {
				return err
			}
		} else {
			// Nothing to reconcile and nothing in flight: park the run
			// instead of blocking it, so a plain resume restarts the
			// loop. Blocking with zero recovered tasks used to strand
			// the run with no path forward.
			if err := TransitionRun(RunRunning, RunPaused); err != nil {
				return err
			}
			if err := db.UpdateRun(ctx, conn, runID, string(RunPaused), run.PlanVersionID, run.EngineOwner); err != nil {
				return err
			}
			if err := db.AppendEvent(ctx, conn, runID, "", EventRunPaused, actor,
				`{"reason":"recovered: nothing to reconcile"}`, corrID); err != nil {
				return err
			}
		}
		return db.AppendEvent(ctx, conn, runID, "", EventRunRecovered, actor,
			`{"tasks_recovered":`+itoa(recovered)+`,"attempts_unknown":`+itoa(unknown)+`}`, corrID)
	})
	return err
}

// RetryRecoveredTask lets a human explicitly retry a blocked task.
// Without force it only retries an uncertain (recovered) attempt within
// the attempt budget. With force (explicit human override, audited) it
// also retries a failed attempt past the per-task budget and raises the
// run-level budget by one attempt so the loop can schedule it. A
// succeeded or still-running attempt can never be retried, and an
// active lease always blocks: force overrides budgets, never fencing.
// If the run itself is blocked, the same explicit decision returns it
// to running. A paused run stays paused.
func RetryRecoveredTask(ctx context.Context, db *storage.DB, runID, taskID string, maxAttempts int, actor string, force bool, corrID string) error {
	if maxAttempts < 1 {
		return fmt.Errorf("orchestrator: max attempts must be >= 1")
	}
	return db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		run, err := db.GetRun(ctx, conn, runID)
		if err != nil {
			return err
		}
		switch RunStatus(run.Status) {
		case RunBlocked, RunPaused, RunAwaitingHuman:
		default:
			return fmt.Errorf("orchestrator: retry requires a blocked or parked run")
		}
		task, err := db.GetTask(ctx, conn, taskID)
		if err != nil {
			return err
		}
		if task.RunID != runID || task.PlanVersionID != run.PlanVersionID || TaskStatus(task.Status) != TaskBlocked {
			return fmt.Errorf("orchestrator: task %s is not blocked in the active plan of run %s", taskID, runID)
		}
		n, err := db.CountAttempts(ctx, conn, taskID)
		if err != nil {
			return err
		}
		if n == 0 {
			return fmt.Errorf("orchestrator: task %s has no attempt to retry", taskID)
		}
		att, err := db.GetAttempt(ctx, conn, taskID, n)
		if err != nil {
			return err
		}
		switch att.Status {
		case "unknown":
			// Recovered crash: retryable, within budget unless forced.
		case "failed":
			if !force {
				return fmt.Errorf("orchestrator: task %s failed its last attempt; use --force to explicitly override", taskID)
			}
		default:
			return fmt.Errorf("orchestrator: task %s has no retryable attempt (last: %s)", taskID, att.Status)
		}
		if n >= maxAttempts && !force {
			return fmt.Errorf("orchestrator: no retry available for task %s (%d/%d); use --force to explicitly override", taskID, n, maxAttempts)
		}
		if lease, err := db.GetLease(ctx, conn, taskID); err == nil && lease.ReleasedAt == "" {
			return fmt.Errorf("orchestrator: task %s still has an active lease", taskID)
		} else if err != nil && err != storage.ErrNotFound {
			return err
		}
		forced := ""
		if force {
			// Grant exactly one more run-level attempt so the loop can
			// schedule the forced retry: max() keeps it a no-op when
			// the cap still has headroom.
			if used, err := db.CountRunAttempts(ctx, conn, runID); err != nil {
				return err
			} else if err := db.BumpAttemptCap(ctx, conn, runID, int64(used+1)); err != nil {
				return err
			}
			if err := db.SetTaskForced(ctx, conn, taskID, true); err != nil {
				return err
			}
			forced = `,"forced":true`
		}
		if err := TransitionTask(TaskBlocked, TaskReady); err != nil {
			return err
		}
		if err := db.UpdateTaskStatus(ctx, conn, taskID, string(TaskReady), n); err != nil {
			return err
		}
		if err := db.AppendEvent(ctx, conn, runID, taskID, EventTaskReady, actor,
			`{"reason":"explicit retry after recovery"`+forced+`}`, corrID); err != nil {
			return err
		}
		if RunStatus(run.Status) == RunBlocked {
			if err := TransitionRun(RunBlocked, RunRunning); err != nil {
				return err
			}
			if err := db.UpdateRun(ctx, conn, runID, string(RunRunning), run.PlanVersionID, run.EngineOwner); err != nil {
				return err
			}
			return db.AppendEvent(ctx, conn, runID, "", EventRunResumed, actor,
				`{"from":"blocked","by":"retry"}`, corrID)
		}
		return nil
	})
}

// ensureBudget creates the run budget row when missing. Caps come from
// validated config; zero replans means none. Existing rows are
// never rewritten: caps are decided at start, not mid-run.
func ensureBudget(ctx context.Context, db *storage.DB, conn storage.Conn, runID string, lim Limits) error {
	if _, err := db.GetBudget(ctx, conn, runID); err == nil {
		return nil
	} else if err != storage.ErrNotFound {
		return err
	}
	return db.CreateBudget(ctx, conn, storage.Budget{
		RunID: runID, MaxAttempts: int64(lim.MaxAttempts),
		MaxReplans: int64(lim.MaxReplans), MaxWallSeconds: lim.MaxWallSeconds,
		MaxInputTokens: lim.MaxInputTokens, MaxOutputTokens: lim.MaxOutputTokens,
		MaxCostUSD: lim.MaxCostUSD, RecoveryReserveUSD: lim.RecoveryReserveUSD, WallSemantics: lim.WallSemantics,
	})
}

// CheckRunBudget checks persisted caps and current usage before more work.

type budgetOperation int

const (
	budgetAttempt budgetOperation = iota
	budgetReplan
)

// checkPersistedBudget runs in the same transaction as the operation it
// guards, so two callers cannot both pass a stale count.
func checkPersistedBudget(ctx context.Context, db *storage.DB, conn storage.Conn, runID string, operation budgetOperation) error {
	b, err := db.GetBudget(ctx, conn, runID)
	if err == storage.ErrNotFound {
		return nil // Runs created before StartRun have no configured caps.
	}
	if err != nil {
		return err
	}
	run, err := db.GetRun(ctx, conn, runID)
	if err != nil {
		return err
	}
	if b.MaxWallSeconds > 0 {
		if b.WallSemantics == storage.WallSemanticsActiveV2 {
			accounted, err := db.AccountWall(ctx, conn, runID, db.Now())
			if err != nil {
				return err
			}
			if accounted.WallConsumedSeconds >= b.MaxWallSeconds {
				return fmt.Errorf("orchestrator: wall-time budget exhausted")
			}
		} else {
			created, err := time.Parse(time.RFC3339Nano, run.CreatedAt)
			if err != nil {
				return fmt.Errorf("orchestrator: run %s has an unreadable creation time: %w", runID, err)
			}
			if db.Now().Sub(created) >= time.Duration(b.MaxWallSeconds)*time.Second {
				return fmt.Errorf("orchestrator: wall-time budget exhausted")
			}
		}
	}
	switch operation {
	case budgetAttempt:
		if b.MaxAttempts > 0 {
			n, err := db.CountRunAttempts(ctx, conn, runID)
			if err != nil {
				return err
			}
			if int64(n) >= b.MaxAttempts {
				return fmt.Errorf("orchestrator: attempt budget exhausted (%d/%d)", n, b.MaxAttempts)
			}
		}
	case budgetReplan:
		if b.MaxReplans >= 0 {
			n, err := db.CountPlanVersions(ctx, conn, runID)
			if err != nil {
				return err
			}
			if int64(n-1) >= b.MaxReplans {
				return fmt.Errorf("orchestrator: replan budget exhausted (%d/%d)", n-1, b.MaxReplans)
			}
		}
	}
	return nil
}

// CheckRunBudget checks persisted attempt and wall-time caps before more
// work. The replan allowance is deliberately excluded: it is enforced
// when a replan is requested (ApplyReplanTransition), and an exhausted
// replan budget must never strand a run that can still proceed on its
// approved plan.
func CheckRunBudget(ctx context.Context, db *storage.DB, runID string) error {
	return db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return checkPersistedBudget(ctx, db, conn, runID, budgetAttempt)
	})
}

// recordAttemptUsage is the engine-internal hook the developer executor
// calls when an attempt finishes: usage lands in the same transaction
// story as the attempt itself, never as an afterthought.
func recordAttemptUsage(ctx context.Context, db *storage.DB, conn storage.Conn, runID string, audit storage.AttemptAudit) error {
	if err := ensureBudget(ctx, db, conn, runID, Limits{}); err != nil {
		return err
	}
	return db.AddUsage(ctx, conn, runID, audit.InputTokens, audit.OutputTokens, audit.Cost)
}

// RequestSkipApproval opens a human scope decision to drop one in-scope
// task. The approval binds the exact task id, carries a risk note and an
// expiry; ApplySkipTask enforces all three. Requesting is allowed from
// pending, ready or blocked: the same states ApplySkipTask accepts.
func RequestSkipApproval(ctx context.Context, db *storage.DB, runID, taskID, risk, reason string, ttl time.Duration, requester, corrID string) (string, error) {
	var approvalID string
	err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		run, err := db.GetRun(ctx, conn, runID)
		if err != nil {
			return err
		}
		if IsTerminalRun(RunStatus(run.Status)) {
			return fmt.Errorf("orchestrator: run %s is terminal (%s), no scope changes", runID, run.Status)
		}
		task, err := db.GetTask(ctx, conn, taskID)
		if err != nil {
			return err
		}
		if task.RunID != runID {
			return fmt.Errorf("orchestrator: task %s does not belong to run %s", taskID, runID)
		}
		switch TaskStatus(task.Status) {
		case TaskPending, TaskReady, TaskBlocked:
		default:
			return fmt.Errorf("orchestrator: task %s is %s, only pending/ready/blocked work can be skipped", taskID, task.Status)
		}
		if ttl <= 0 {
			ttl = DefaultSkipApprovalTTL
		}
		id, err := ids.New("appr")
		if err != nil {
			return err
		}
		expires := db.Now().Add(ttl).UTC().Format(time.RFC3339Nano)
		// The requester's reason is evidence for the human decision:
		// persisting it keeps the CLI flag from being silently dropped.
		payload, err := json.Marshal(skipTaskPayload{TaskID: taskID, Reason: reason})
		if err != nil {
			return err
		}
		if err := db.CreateApproval(ctx, conn, storage.Approval{
			ID: id, RunID: runID, TaskID: taskID, Kind: ApprovalKindSkip,
			Payload: string(payload), Risk: risk, ExpiresAt: expires,
		}); err != nil {
			return err
		}
		approvalID = id
		eventPayload, err := json.Marshal(map[string]string{"approval_id": id, "reason": reason})
		if err != nil {
			return err
		}
		return db.AppendEvent(ctx, conn, runID, taskID, "task.skip_requested", requester,
			string(eventPayload), corrID)
	})
	if err != nil {
		return "", err
	}
	return approvalID, nil
}
