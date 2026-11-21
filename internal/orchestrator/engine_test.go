package orchestrator_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func setupEngineRun(t *testing.T, runStatus, taskStatus string) (*storage.DB, context.Context) {
	t.Helper()
	db := plannerDB(t)
	ctx := context.Background()
	plan := samplePlanForTransition()
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, "run-1", runStatus, "h", "p"); err != nil {
			return err
		}
		if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, plan); err != nil {
			return err
		}
		if err := db.UpdateRun(ctx, conn, "run-1", runStatus, "pv-1", ""); err != nil {
			return err
		}
		return db.CreateTasks(ctx, conn, "run-1", "pv-1", taskStatus, plan.Tasks[:1])
	}); err != nil {
		t.Fatal(err)
	}
	return db, ctx
}

func TestStartRun(t *testing.T) {
	t.Parallel()
	db, ctx := setupEngineRun(t, "ready", "pending")
	lim := orchestrator.Limits{MaxAttempts: 10, MaxReplans: 2, MaxWallSeconds: 3600}
	if err := orchestrator.StartRun(ctx, db, "run-1", lim, "eng-1", "owner", "corr"); err != nil {
		t.Fatal(err)
	}
	run, err := db.GetRun(ctx, db, "run-1")
	if err != nil || run.Status != "running" || run.EngineOwner != "eng-1" {
		t.Fatalf("run: %+v %v", run, err)
	}
	b, err := db.GetBudget(ctx, db, "run-1")
	if err != nil || b.MaxAttempts != 10 || b.MaxReplans != 2 || b.MaxWallSeconds != 3600 {
		t.Fatalf("budget: %+v %v", b, err)
	}
	// Starting twice must fail: running is not ready.
	if err := orchestrator.StartRun(ctx, db, "run-1", lim, "eng-1", "owner", "corr"); err == nil {
		t.Fatal("expected second start to fail")
	}
	// Existing budgets are never rewritten mid-run.
	if err := orchestrator.StartRun(ctx, db, "run-1", orchestrator.Limits{MaxAttempts: 1}, "eng-1", "owner", "corr"); err == nil {
		t.Fatal("expected start from running to fail before budget checks")
	}
}

func TestStartRunRequiresOwner(t *testing.T) {
	t.Parallel()
	db, ctx := setupEngineRun(t, "ready", "pending")
	if err := orchestrator.StartRun(ctx, db, "run-1", orchestrator.Limits{}, "", "owner", "corr"); err == nil {
		t.Fatal("expected empty engine owner to fail")
	}
}

func TestPauseResume(t *testing.T) {
	t.Parallel()
	db, ctx := setupEngineRun(t, "running", "pending")
	if err := orchestrator.PauseRun(ctx, db, "run-1", "owner", "operator stop", "corr"); err != nil {
		t.Fatal(err)
	}
	run, _ := db.GetRun(ctx, db, "run-1")
	if run.Status != "paused" {
		t.Fatalf("run: %s", run.Status)
	}
	if err := orchestrator.ResumeRun(ctx, db, "run-1", "owner", "corr"); err != nil {
		t.Fatal(err)
	}
	run, _ = db.GetRun(ctx, db, "run-1")
	if run.Status != "running" {
		t.Fatalf("run: %s", run.Status)
	}
	if err := orchestrator.ResumeRun(ctx, db, "run-1", "owner", "corr"); err == nil {
		t.Fatal("expected resume from running to fail")
	}
}

func TestRequestHumanAndResume(t *testing.T) {
	t.Parallel()
	db, ctx := setupEngineRun(t, "running", "pending")
	if err := orchestrator.RequestHuman(ctx, db, "run-1", "engine", "need judgment", "corr"); err != nil {
		t.Fatal(err)
	}
	run, _ := db.GetRun(ctx, db, "run-1")
	if run.Status != "awaiting_human" {
		t.Fatalf("run: %s", run.Status)
	}
	if err := orchestrator.ResumeRun(ctx, db, "run-1", "owner", "corr"); err != nil {
		t.Fatal(err)
	}
	run, _ = db.GetRun(ctx, db, "run-1")
	if run.Status != "running" {
		t.Fatalf("run: %s", run.Status)
	}
}

func TestApplyRunVerifying(t *testing.T) {
	t.Parallel()
	db, ctx := setupEngineRun(t, "running", "pending")
	if err := orchestrator.ApplyRunVerifying(ctx, db, "run-1", "engine", "corr"); err == nil {
		t.Fatal("expected verifying with open tasks to fail")
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.UpdateTaskStatus(ctx, conn, "t1", "approved", 1)
	}); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.ApplyRunVerifying(ctx, db, "run-1", "engine", "corr"); err != nil {
		t.Fatal(err)
	}
	run, _ := db.GetRun(ctx, db, "run-1")
	if run.Status != "verifying" {
		t.Fatalf("run: %s", run.Status)
	}
}

func TestRecoverRunMarksUnknown(t *testing.T) {
	t.Parallel()
	db, ctx := setupEngineRun(t, "running", "running")
	// Simulate a crashed attempt: running attempt + unreleased lease.
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateAttempt(ctx, conn, storage.Attempt{
			ID: "att-1", RunID: "run-1", TaskID: "t1", N: 1,
			Status: "running", LeaseToken: 1,
		}); err != nil {
			return err
		}
		if err := db.UpdateTaskStatus(ctx, conn, "t1", "running", 1); err != nil {
			return err
		}
		return db.AcquireLease(ctx, conn, "t1", "att-1", "engine", 1, time.Hour)
	}); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.RecoverRun(ctx, db, "run-1", t.TempDir(), "eng-2", "owner", "corr"); err != nil {
		t.Fatal(err)
	}
	att, err := db.GetAttemptByID(ctx, db, "att-1")
	if err != nil || att.Status != "unknown" {
		t.Fatalf("attempt: %+v %v", att, err)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != "blocked" {
		t.Fatalf("task: %+v %v", task, err)
	}
	run, err := db.GetRun(ctx, db, "run-1")
	if err != nil || run.Status != "blocked" {
		t.Fatalf("run: %+v %v", run, err)
	}
	events, err := db.ListEvents(ctx, db, "run-1", 100)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range events {
		if e.Type == "run.recovered" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected run.recovered event")
	}
}

func TestRecoverRunRefusesTerminal(t *testing.T) {
	t.Parallel()
	db, ctx := setupEngineRun(t, "completed", "approved")
	if err := orchestrator.RecoverRun(ctx, db, "run-1", t.TempDir(), "eng-2", "owner", "corr"); err == nil {
		t.Fatal("expected recovery of a terminal run to fail")
	}
}

func TestRetryRecoveredTaskFromPausedRun(t *testing.T) {
	t.Parallel()
	db, ctx := setupEngineRun(t, "paused", "blocked")
	if err := db.CreateAttempt(ctx, db, storage.Attempt{
		ID: "att-1", RunID: "run-1", TaskID: "t1", N: 1,
		Status: "unknown", LeaseToken: 1,
	}); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.RetryRecoveredTask(ctx, db, "run-1", "t1", 3, "owner", false, "corr"); err != nil {
		t.Fatal(err)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != "ready" {
		t.Fatalf("paused recovered task was not made ready: %+v %v", task, err)
	}
}

func TestRecoverRunPreservesNewerLease(t *testing.T) {
	t.Parallel()
	db, ctx := setupEngineRun(t, "running", "running")
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateAttempt(ctx, conn, storage.Attempt{ID: "att-1", RunID: "run-1", TaskID: "t1", N: 1, Status: "running", LeaseToken: 1}); err != nil {
			return err
		}
		if err := db.UpdateTaskStatus(ctx, conn, "t1", "running", 1); err != nil {
			return err
		}
		if err := db.AcquireLease(ctx, conn, "t1", "att-1", "old", 1, time.Hour); err != nil {
			return err
		}
		if err := db.ReleaseLease(ctx, conn, "t1", 1); err != nil {
			return err
		}
		return db.AcquireLease(ctx, conn, "t1", "att-new", "new", 2, time.Hour)
	}); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.RecoverRun(ctx, db, "run-1", t.TempDir(), "recovery", "owner", "corr"); err == nil {
		t.Fatal("recovery must fail when a newer lease owns the task")
	}
	lease, err := db.GetLease(ctx, db, "t1")
	if err != nil || lease.AttemptID != "att-new" || lease.ReleasedAt != "" {
		t.Fatalf("newer lease was released: %+v %v", lease, err)
	}
	att, err := db.GetAttemptByID(ctx, db, "att-1")
	if err != nil || att.Status != "running" {
		t.Fatalf("failed recovery must roll back: %+v %v", att, err)
	}
}

func TestBudgetEnforceAndRecord(t *testing.T) {
	t.Parallel()
	db, ctx := setupEngineRun(t, "ready", "pending")
	lim := orchestrator.Limits{MaxAttempts: 2, MaxReplans: 1, MaxWallSeconds: 3600}
	// StartRun persists the caps; usage is derived from persisted rows,
	// never supplied by callers.
	if err := orchestrator.StartRun(ctx, db, "run-1", lim, "eng", "owner", "corr"); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.CheckRunBudget(ctx, db, "run-1"); err != nil {
		t.Fatalf("fresh run should be within budget: %v", err)
	}
	// Two started attempts exhaust the budget.
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		n := 0
		for _, id := range []string{"a1", "a2"} {
			n++
			if err := db.CreateAttempt(ctx, conn, storage.Attempt{
				ID: id, RunID: "run-1", TaskID: "t1", N: n, Status: "failed",
			}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.CheckRunBudget(ctx, db, "run-1"); err == nil {
		t.Fatal("expected exhausted attempt budget to fail")
	}
	b, err := db.GetBudget(ctx, db, "run-1")
	if err != nil || b.MaxAttempts != 2 || b.MaxReplans != 1 || b.MaxWallSeconds != 3600 {
		t.Fatalf("budget caps: %+v %v", b, err)
	}
}

func TestDecideApprovalRefusesExpired(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateRun(ctx, conn, "run-1", "awaiting_plan_approval", "h", "p")
	}); err != nil {
		t.Fatal(err)
	}
	past := db.Now().Add(-time.Hour).UTC().Format(time.RFC3339Nano)
	a := storage.Approval{ID: "ap-1", RunID: "run-1", Kind: "plan_approval",
		Payload: `{}`, Risk: "low", ExpiresAt: past}
	if err := db.CreateApproval(ctx, db, a); err != nil {
		t.Fatal(err)
	}
	if err := db.DecideApproval(ctx, db, "ap-1", storage.ApprovalApproved, "owner", "late"); err == nil {
		t.Fatal("expected expired approval decision to fail")
	}
	got, err := db.GetApproval(ctx, db, "ap-1")
	if err != nil || got.Status != storage.ApprovalPending {
		t.Fatalf("expired approval must stay pending: %+v %v", got, err)
	}
}

func TestSkipApprovalFlow(t *testing.T) {
	t.Parallel()
	db, ctx := setupEngineRun(t, "running", "ready")
	apprID, err := orchestrator.RequestSkipApproval(ctx, db, "run-1", "t1", "low value", "out of scope", 0, "owner", "corr")
	if err != nil || apprID == "" {
		t.Fatalf("request: %v %q", err, apprID)
	}
	appr, err := db.GetApproval(ctx, db, apprID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(appr.Payload, `"reason":"out of scope"`) {
		t.Fatalf("the requester's reason must be persisted, got payload %s", appr.Payload)
	}
	if err := db.DecideApproval(ctx, db, apprID, storage.ApprovalApproved, "owner", "ok"); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.ApplySkipTask(ctx, db, "t1", apprID, "owner", "low value", "corr"); err != nil {
		t.Fatal(err)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != "skipped" {
		t.Fatalf("task: %+v %v", task, err)
	}
}

func TestSkipApprovalWrongTask(t *testing.T) {
	t.Parallel()
	db, ctx := setupEngineRun(t, "running", "ready")
	if _, err := orchestrator.RequestSkipApproval(ctx, db, "run-1", "nope", "x", "", 0, "owner", "corr"); err == nil {
		t.Fatal("expected skip request for unknown task to fail")
	}
}

func TestSkipApprovalStaleApply(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	plan := samplePlanForTransition()
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, "run-1", "running", "h", "p"); err != nil {
			return err
		}
		if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, plan); err != nil {
			return err
		}
		return db.CreateTasks(ctx, conn, "run-1", "pv-1", "ready", plan.Tasks[:1])
	}); err != nil {
		t.Fatal(err)
	}
	// Approve fast, apply after the TTL: the stale decision must fail.
	apprID, err := orchestrator.RequestSkipApproval(ctx, db, "run-1", "t1", "low", "", time.Minute, "owner", "corr")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.DecideApproval(ctx, db, apprID, storage.ApprovalApproved, "owner", "ok"); err != nil {
		t.Fatal(err)
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		past := db.Now().Add(-time.Second).UTC().Format(time.RFC3339Nano)
		_, err := conn.ExecContext(ctx, `UPDATE approvals SET expires_at = ? WHERE id = ?`, past, apprID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.ApplySkipTask(ctx, db, "t1", apprID, "owner", "stale", "corr"); err == nil {
		t.Fatal("expected stale skip approval to fail")
	}
}

func TestResumeBlockedCleanRun(t *testing.T) {
	t.Parallel()
	db, ctx := setupEngineRun(t, "blocked", "pending")
	if err := orchestrator.ResumeRun(ctx, db, "run-1", "owner", "corr"); err != nil {
		t.Fatalf("clean blocked run should resume: %v", err)
	}
	run, _ := db.GetRun(ctx, db, "run-1")
	if run.Status != "running" {
		t.Fatalf("run: %s", run.Status)
	}
}

func TestResumeBlockedStrandedNeedsRecover(t *testing.T) {
	t.Parallel()
	db, ctx := setupEngineRun(t, "blocked", "running")
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateAttempt(ctx, conn, storage.Attempt{
			ID: "att-1", RunID: "run-1", TaskID: "t1", N: 1,
			Status: "running", LeaseToken: 1,
		}); err != nil {
			return err
		}
		if err := db.UpdateTaskStatus(ctx, conn, "t1", "running", 1); err != nil {
			return err
		}
		return db.AcquireLease(ctx, conn, "t1", "att-1", "engine", 1, time.Hour)
	}); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.ResumeRun(ctx, db, "run-1", "owner", "corr"); err == nil {
		t.Fatal("expected resume with stranded work to fail: recover first")
	} else if got := err.Error(); !strings.Contains(got, "recover") {
		t.Fatalf("expected a recover hint, got: %v", err)
	}
	run, _ := db.GetRun(ctx, db, "run-1")
	if run.Status != "blocked" {
		t.Fatalf("run must stay blocked: %s", run.Status)
	}
}

func TestRecoverParksCleanRunAsPaused(t *testing.T) {
	t.Parallel()
	db, ctx := setupEngineRun(t, "running", "pending")
	if err := orchestrator.RecoverRun(ctx, db, "run-1", t.TempDir(), "eng", "owner", "corr"); err != nil {
		t.Fatalf("recover: %v", err)
	}
	run, err := db.GetRun(ctx, db, "run-1")
	if err != nil || run.Status != "paused" {
		t.Fatalf("clean run must park as paused, got %+v %v", run, err)
	}
	if err := orchestrator.ResumeRun(ctx, db, "run-1", "owner", "corr"); err != nil {
		t.Fatalf("parked run must resume: %v", err)
	}
	run, _ = db.GetRun(ctx, db, "run-1")
	if run.Status != "running" {
		t.Fatalf("run: %s", run.Status)
	}
}

func TestRetryRecoveredTaskResumesBlockedRun(t *testing.T) {
	t.Parallel()
	db, ctx := setupEngineRun(t, "blocked", "blocked")
	if err := db.CreateAttempt(ctx, db, storage.Attempt{
		ID: "att-1", RunID: "run-1", TaskID: "t1", N: 1,
		Status: "unknown", LeaseToken: 1,
	}); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.RetryRecoveredTask(ctx, db, "run-1", "t1", 3, "owner", false, "corr"); err != nil {
		t.Fatal(err)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != "ready" {
		t.Fatalf("task: %+v %v", task, err)
	}
	run, err := db.GetRun(ctx, db, "run-1")
	if err != nil || run.Status != "running" {
		t.Fatalf("explicit retry must return a blocked run to running: %+v %v", run, err)
	}
}

// seedFailedAttempts records n finished failed attempts for t1.
func seedFailedAttempts(t *testing.T, db *storage.DB, ctx context.Context, n int) {
	t.Helper()
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		for i := 1; i <= n; i++ {
			if err := db.CreateAttempt(ctx, conn, storage.Attempt{
				ID: "att-f" + fmt.Sprint(i), RunID: "run-1", TaskID: "t1", N: i,
				Status: "failed", LeaseToken: int64(i),
			}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestRetryForcedOverridesExhaustedBudget(t *testing.T) {
	t.Parallel()
	db, ctx := setupEngineRun(t, "blocked", "blocked")
	seedFailedAttempts(t, db, ctx, 3)
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateBudget(ctx, conn, storage.Budget{RunID: "run-1", MaxAttempts: 3, MaxReplans: 1, MaxWallSeconds: 60})
	}); err != nil {
		t.Fatal(err)
	}
	plain := orchestrator.RetryRecoveredTask(ctx, db, "run-1", "t1", 3, "owner", false, "corr")
	if plain == nil || !strings.Contains(plain.Error(), "use --force") {
		t.Fatalf("expected budget refusal pointing at --force, got %v", plain)
	}
	if err := orchestrator.RetryRecoveredTask(ctx, db, "run-1", "t1", 3, "owner", true, "corr"); err != nil {
		t.Fatalf("forced retry: %v", err)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != "ready" || !task.ForceNextAttempt {
		t.Fatalf("forced task must be ready with the grant set: %+v %v", task, err)
	}
	run, err := db.GetRun(ctx, db, "run-1")
	if err != nil || run.Status != "running" {
		t.Fatalf("run: %+v %v", run, err)
	}
	b, err := db.GetBudget(ctx, db, "run-1")
	if err != nil || b.MaxAttempts != 4 {
		t.Fatalf("forced retry must buy exactly one run-level attempt: %+v %v", b, err)
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		events, err := db.ListEventsAfter(ctx, conn, "run-1", 0, 100)
		if err != nil {
			return err
		}
		for _, e := range events {
			if e.TaskID == "t1" && e.Type == orchestrator.EventTaskReady &&
				strings.Contains(e.Payload, `"forced":true`) {
				return nil
			}
		}
		return context.DeadlineExceeded
	}); err != nil {
		t.Fatalf("forced decision must be audited on the ready event: %v", err)
	}
}

func TestRetryForcedRefusesNonRetryable(t *testing.T) {
	t.Parallel()
	for _, status := range []string{"succeeded", "running"} {
		t.Run(status, func(t *testing.T) {
			t.Parallel()
			db, ctx := setupEngineRun(t, "blocked", "blocked")
			if err := db.CreateAttempt(ctx, db, storage.Attempt{
				ID: "att-1", RunID: "run-1", TaskID: "t1", N: 1,
				Status: status, LeaseToken: 1,
			}); err != nil {
				t.Fatal(err)
			}
			if err := orchestrator.RetryRecoveredTask(ctx, db, "run-1", "t1", 3, "owner", true, "corr"); err == nil {
				t.Fatalf("forced retry must refuse a %s attempt", status)
			}
		})
	}
}

func TestRetryForcedRefusesActiveLease(t *testing.T) {
	t.Parallel()
	db, ctx := setupEngineRun(t, "blocked", "blocked")
	if err := db.CreateAttempt(ctx, db, storage.Attempt{
		ID: "att-1", RunID: "run-1", TaskID: "t1", N: 1,
		Status: "unknown", LeaseToken: 1,
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.AcquireLease(ctx, conn, "t1", "att-1", "engine", 1, time.Hour)
	}); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.RetryRecoveredTask(ctx, db, "run-1", "t1", 3, "owner", true, "corr"); err == nil {
		t.Fatal("forced retry must refuse an active lease: force overrides budgets, never fencing")
	}
}

func TestRecoverPlanningRunWithoutVersionsResetsCreated(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateRun(ctx, conn, "run-1", "planning", "h", "p")
	}); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.RecoverRun(ctx, db, "run-1", t.TempDir(), "eng", "owner", "corr"); err != nil {
		t.Fatalf("recover planning: %v", err)
	}
	run, err := db.GetRun(ctx, db, "run-1")
	if err != nil || run.Status != "created" {
		t.Fatalf("planning without versions must reset to created: %+v %v", run, err)
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		events, err := db.ListEventsAfter(ctx, conn, "run-1", 0, 100)
		if err != nil {
			return err
		}
		for _, e := range events {
			if e.Type == orchestrator.EventRunPlanningReset {
				return nil
			}
		}
		return context.DeadlineExceeded
	}); err != nil {
		t.Fatalf("planning reset must be audited: %v", err)
	}
}

func TestRecoverPlanningRunWithVersionsBlocks(t *testing.T) {
	t.Parallel()
	db, ctx := setupEngineRun(t, "planning", "pending")
	if err := orchestrator.RecoverRun(ctx, db, "run-1", t.TempDir(), "eng", "owner", "corr"); err != nil {
		t.Fatalf("recover planning: %v", err)
	}
	run, err := db.GetRun(ctx, db, "run-1")
	if err != nil || run.Status != "blocked" {
		t.Fatalf("planning with versions must block for replan: %+v %v", run, err)
	}
}
