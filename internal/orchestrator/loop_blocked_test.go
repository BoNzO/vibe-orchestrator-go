package orchestrator_test

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/ids"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// repoSchema points at a real repo schema file. Since containSchema
// actually reads the schema now (it used to be only a prompt string),
// loop fixtures must reference files that exist.
func repoSchema(name string) string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		panic("runtime.Caller")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "internal", "contracts", "schema", name)
}

func loopCfg(runID, runDir, workDir string) orchestrator.LoopConfig {
	return orchestrator.LoopConfig{
		RunID: runID, RunDir: runDir, WorkspaceRoot: workDir, WorkDir: workDir,
		Executable: "fake", CLIVersion: "9.9.9",
		ArchitectAgent: "architect", ArchitectModel: "m",
		DeveloperAgent: "developer", DeveloperModel: "m",
		ReviewerEnabled: false,
		Env:             []string{"PATH=/usr/bin:/bin"},
		GateCommand:     []string{"./scripts/check"},
		SchemaPlan:      repoSchema("plan.schema.json"),
		SchemaDeveloper: repoSchema("developer.schema.json"),
		SchemaReview:    repoSchema("review.schema.json"),
		TimeoutAttempt:  time.Minute, TimeoutGate: time.Minute,
		TimeoutReview: time.Minute, TimeoutPlan: time.Minute,
		MaxOutputBytes: 1 << 20, MaxAttempts: 3, MaxReplans: 3,
		CorrelationID: "corr",
	}
}

// seedVerifying seeds a running run whose single task already passed
// its gates (verifying + succeeded attempt + green gate row).
func seedVerifying(t *testing.T, db *storage.DB, prd string) (contracts.Plan, string) {
	t.Helper()
	ctx := context.Background()
	plan := devTaskPlan()
	planID := "pv-1"
	err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, "run-1", "running", contracts.SnapshotHash(prd), "prd.md"); err != nil {
			return err
		}
		if err := db.CreatePlanVersion(ctx, conn, planID, "run-1", 1, plan); err != nil {
			return err
		}
		if err := db.UpdateRun(ctx, conn, "run-1", "running", planID, ""); err != nil {
			return err
		}
		if err := db.CreateTasks(ctx, conn, "run-1", planID, "verifying", plan.Tasks[:1]); err != nil {
			return err
		}
		if err := db.CreateAttempt(ctx, conn, storage.Attempt{
			ID: "att-1", RunID: "run-1", TaskID: "t1", N: 1,
			Status: "running", LeaseToken: 1,
		}); err != nil {
			return err
		}
		exit := 0
		if err := db.FinishAttempt(ctx, conn, "att-1", "succeeded", &exit, "outhash", storage.AttemptAudit{}); err != nil {
			return err
		}
		gid, err := ids.New("gate")
		if err != nil {
			return err
		}
		return db.CreateGateResult(ctx, conn, storage.GateResult{
			ID: gid, RunID: "run-1", TaskID: "t1", AttemptID: "att-1",
			CommandJSON: `["./scripts/check"]`, ExitCode: 0,
			OutputHash: "h", OutputExcerpt: "ok", Passed: true,
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	return plan, planID
}

// A supervisor BLOCKED/REJECT verdict must stop the loop with the run
// blocked and the reason persisted (covers stopBlocked).
func TestLoopBlocksWhenSupervisorBlocks(t *testing.T) {
	t.Parallel()
	workDir := initTaskRepo(t)
	db := plannerDB(t)
	seedVerifying(t, db, plannerPRD)
	stub := &queueStub{outcomes: []opencode.Outcome{
		reviewOutcomeFor(t, contracts.VerdictBlocked, "t1", nil),
	}}
	out, err := orchestrator.Loop(context.Background(), db, stub, loopCfg("run-1", t.TempDir(), workDir))
	if err != nil {
		t.Fatalf("loop: %v", err)
	}
	if out.Completed || out.RunStatus != string(orchestrator.RunBlocked) {
		t.Fatalf("blocked verdict must block the run: %+v", out)
	}
	run, err := db.GetRun(context.Background(), db, "run-1")
	if err != nil || run.Status != "blocked" {
		t.Fatalf("run status: %+v %v", run, err)
	}
}

// A supervisor REPLAN verdict must block the task, block the run, then
// plan a new version awaiting approval (covers replanStep).
func TestLoopReplansWhenSupervisorReplans(t *testing.T) {
	t.Parallel()
	workDir := initTaskRepo(t)
	db := plannerDB(t)
	plan, _ := seedVerifying(t, db, plannerPRD)
	runDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(runDir, "prd.md"), []byte(plannerPRD), 0o600); err != nil {
		t.Fatal(err)
	}
	stub := &queueStub{outcomes: []opencode.Outcome{
		reviewOutcomeFor(t, contracts.VerdictReplan, "t1", nil),
		okOutcome(plannerPlan),
	}}
	out, err := orchestrator.Loop(context.Background(), db, stub, loopCfg("run-1", runDir, workDir))
	if err != nil {
		t.Fatalf("loop: %v", err)
	}
	if out.RunStatus != string(orchestrator.RunAwaitingPlanApproval) {
		t.Fatalf("replan must await approval: %+v", out)
	}
	if out.ApprovalPending != true {
		t.Fatalf("approval must be pending: %+v", out)
	}
	_, _, version, err := orchestrator.LatestPlan(context.Background(), db, "run-1")
	if err != nil || version != 2 {
		t.Fatalf("expected plan v2, got v%d (%v)", version, err)
	}
	_ = plan
}

// Recovery must block a task stuck in running without an attempt, and a
// task whose latest attempt already finished (stale running flag)
// without inventing an outcome.
func TestRecoverRunStaleRunningStates(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		attempt *storage.Attempt
		reason  string
	}{
		{name: "no attempt", attempt: nil, reason: "running without attempt"},
		{name: "finished attempt", attempt: &storage.Attempt{
			ID: "att-1", RunID: "run-1", TaskID: "t1", N: 1, Status: "failed", LeaseToken: 1,
		}, reason: "already failed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			db, ctx := setupEngineRun(t, "running", "running")
			if tc.attempt != nil {
				if err := db.CreateAttempt(ctx, db, *tc.attempt); err != nil {
					t.Fatal(err)
				}
			}
			if err := orchestrator.RecoverRun(ctx, db, "run-1", t.TempDir(), "eng", "owner", "corr"); err != nil {
				t.Fatalf("recover: %v", err)
			}
			task, err := db.GetTask(ctx, db, "t1")
			if err != nil || task.Status != "blocked" {
				t.Fatalf("task must be blocked: %+v %v", task, err)
			}
			run, err := db.GetRun(ctx, db, "run-1")
			if err != nil || run.Status != "blocked" {
				t.Fatalf("run must be blocked: %+v %v", run, err)
			}
			if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
				events, err := db.ListEventsAfter(ctx, conn, "run-1", 0, 100)
				if err != nil {
					return err
				}
				for _, e := range events {
					if e.TaskID == "t1" && e.Type == orchestrator.EventTaskBlocked && len(e.Payload) > 0 {
						return nil
					}
				}
				return context.DeadlineExceeded
			}); err != nil {
				t.Fatalf("block must be audited: %v", err)
			}
		})
	}
}

// Recovery is idempotent: a second run after reconciliation changes
// nothing and must not fail (I8).
func TestRecoverRunIdempotent(t *testing.T) {
	t.Parallel()
	db, ctx := setupEngineRun(t, "running", "running")
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateAttempt(ctx, conn, storage.Attempt{
			ID: "att-1", RunID: "run-1", TaskID: "t1", N: 1, Status: "running", LeaseToken: 1,
		}); err != nil {
			return err
		}
		return db.AcquireLease(ctx, conn, "t1", "att-1", "engine", 1, time.Hour)
	}); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := orchestrator.RecoverRun(ctx, db, "run-1", dir, "eng", "owner", "corr"); err != nil {
		t.Fatalf("first recover: %v", err)
	}
	first, err := db.GetRun(ctx, db, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.RecoverRun(ctx, db, "run-1", dir, "eng", "owner", "corr"); err != nil {
		t.Fatalf("second recover must be a no-op, got %v", err)
	}
	second, err := db.GetRun(ctx, db, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	again, err := db.GetTask(ctx, db, "t1")
	if err != nil {
		t.Fatal(err)
	}
	if first.Status != second.Status || task.Status != again.Status || task.AttemptCount != again.AttemptCount {
		t.Fatalf("recovery not idempotent: run %s/%s task %s/%s", first.Status, second.Status, task.Status, again.Status)
	}
	if n, err := db.CountAttempts(ctx, db, "t1"); err != nil || n != 1 {
		t.Fatalf("recovery must not add attempts: %d %v", n, err)
	}
}

// I2 (authz): a task with a pending skip decision must not be scheduled —
// running it would silently invalidate the human decision. With nothing
// else runnable the run parks for the decision instead of blocking.
func TestLoopDefersTaskWithPendingSkip(t *testing.T) {
	t.Parallel()
	db, ctx := setupEngineRun(t, "running", "ready")
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateApproval(ctx, conn, storage.Approval{
			ID: "ap-skip", RunID: "run-1", TaskID: "t1", Kind: orchestrator.ApprovalKindSkip,
			Payload: `{"task_id":"t1"}`, Risk: "low",
			ExpiresAt: db.Now().Add(time.Hour).UTC().Format(time.RFC3339Nano),
		})
	}); err != nil {
		t.Fatal(err)
	}
	out, err := orchestrator.Loop(ctx, db, &queueStub{}, loopCfg("run-1", t.TempDir(), t.TempDir()))
	if err != nil {
		t.Fatalf("loop: %v", err)
	}
	if out.RunStatus != string(orchestrator.RunAwaitingHuman) || !out.ApprovalPending {
		t.Fatalf("pending skip must park the run for the decision: %+v", out)
	}
	if n, err := db.CountRunAttempts(ctx, db, "run-1"); err != nil || n != 0 {
		t.Fatalf("no attempt may start while the skip is pending: %d %v", n, err)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != "ready" {
		t.Fatalf("task must stay ready: %+v %v", task, err)
	}
}

// I9/I5: the attempt count is append-only — a transition that would move
// it backwards is refused instead of silently rewriting history.
func TestApplyTaskTransitionRejectsCountRegression(t *testing.T) {
	t.Parallel()
	db, ctx := setupEngineRun(t, "running", "ready")
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.UpdateTaskStatus(ctx, conn, "t1", "ready", 2)
	}); err != nil {
		t.Fatal(err)
	}
	err := orchestrator.ApplyTaskTransition(ctx, db, "t1", orchestrator.TaskBlocked, 1,
		"engine", orchestrator.EventTaskBlocked, `{}`, "corr")
	if err == nil || !strings.Contains(err.Error(), "cannot regress") {
		t.Fatalf("count regression must be refused, got %v", err)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != "ready" || task.AttemptCount != 2 {
		t.Fatalf("refused transition must not change state: %+v %v", task, err)
	}
}

// I6: a failing final gate blocks the run instead of completing it.
func TestLoopBlocksWhenFinalGateFails(t *testing.T) {
	t.Parallel()
	requireSh(t)
	workDir := initTaskRepo(t)
	db, ctx := setupEngineRun(t, "verifying", "approved")
	cfg := loopCfg("run-1", t.TempDir(), workDir)
	cfg.Env = append(cfg.Env, "VIBE_TEST_GATE_MODE=fail")
	out, err := orchestrator.Loop(ctx, db, &queueStub{}, cfg)
	if err != nil {
		t.Fatalf("loop: %v", err)
	}
	if out.Completed || out.RunStatus != string(orchestrator.RunBlocked) {
		t.Fatalf("red final gate must block: %+v", out)
	}
	run, err := db.GetRun(ctx, db, "run-1")
	if err != nil || run.Status != "blocked" {
		t.Fatalf("run: %+v %v", run, err)
	}
}

// I5: a REPLAN verdict with no PRD snapshot blocks loudly instead of
// panicking or looping.
func TestLoopBlocksReplanWithoutPRDSnapshot(t *testing.T) {
	t.Parallel()
	workDir := initTaskRepo(t)
	db := plannerDB(t)
	seedVerifying(t, db, plannerPRD)
	// RunDir intentionally has no prd.md.
	stub := &queueStub{outcomes: []opencode.Outcome{
		reviewOutcomeFor(t, contracts.VerdictReplan, "t1", nil),
	}}
	out, err := orchestrator.Loop(context.Background(), db, stub, loopCfg("run-1", t.TempDir(), workDir))
	if err != nil {
		t.Fatalf("loop: %v", err)
	}
	if out.RunStatus != string(orchestrator.RunBlocked) || out.Reason != "replan without PRD snapshot" {
		t.Fatalf("missing PRD must block with a reason: %+v", out)
	}
}

// I2/I8: an expired skip decision is undecidable (both DecideApproval and
// applySkipTask refuse it). It must not park the run forever: the loop
// expires it and blocks with an explicit reason.
func TestLoopBlocksOnExpiredSkip(t *testing.T) {
	t.Parallel()
	db, ctx := setupEngineRun(t, "running", "ready")
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateApproval(ctx, conn, storage.Approval{
			ID: "ap-old", RunID: "run-1", TaskID: "t1", Kind: orchestrator.ApprovalKindSkip,
			Payload: `{"task_id":"t1"}`, Risk: "low",
			ExpiresAt: db.Now().Add(-time.Minute).UTC().Format(time.RFC3339Nano),
		})
	}); err != nil {
		t.Fatal(err)
	}
	out, err := orchestrator.Loop(ctx, db, &queueStub{}, loopCfg("run-1", t.TempDir(), t.TempDir()))
	if err != nil {
		t.Fatalf("loop: %v", err)
	}
	if out.RunStatus != string(orchestrator.RunBlocked) || out.Reason != "skip approval expired" {
		t.Fatalf("expired skip must block the run: %+v", out)
	}
	appr, err := db.GetApproval(ctx, db, "ap-old")
	if err != nil {
		t.Fatal(err)
	}
	if appr.Status != storage.ApprovalExpired {
		t.Fatalf("approval status = %q, want expired", appr.Status)
	}
	if n, err := db.CountRunAttempts(ctx, db, "run-1"); err != nil || n != 0 {
		t.Fatalf("no attempt may start: %d %v", n, err)
	}
}

// A run with no schedulable work and an unverifiable state must block
// loudly instead of completing or erroring: finishOrBlock is the last
// guard before completion, and its refusal branch is the one that has
// to hold when a task dead-ended outside the scheduler.
func TestLoopBlocksWhenNothingVerifiable(t *testing.T) {
	t.Parallel()
	workDir := initTaskRepo(t)
	db, ctx := setupEngineRun(t, "running", "blocked")
	out, err := orchestrator.Loop(ctx, db, &queueStub{}, loopCfg("run-1", t.TempDir(), workDir))
	if err != nil {
		t.Fatalf("loop: %v", err)
	}
	if out.RunStatus != string(orchestrator.RunBlocked) || out.Reason != "no eligible tasks" {
		t.Fatalf("unverifiable run must block: %+v", out)
	}
	run, err := db.GetRun(ctx, db, "run-1")
	if err != nil || run.Status != "blocked" {
		t.Fatalf("run: %+v %v", run, err)
	}
}

type replanReviewJournal struct {
	*orchestrator.LocalLoopJournal
}

func (r *replanReviewJournal) Review(_ context.Context, _ orchestrator.AgentRunner, _ orchestrator.ReviewRequest) (orchestrator.ReviewOutcome, error) {
	return orchestrator.ReviewOutcome{Action: orchestrator.ReviewActionReplan, Reason: "supervisor requested replan"}, nil
}

// A guest loop has no local database or runner: a REPLAN verdict must stop
// blocked cleanly instead of attempting a local replan that fails on empty
// schema/database handles.
func TestGuestLoopReplanBlocksWithoutLocalReplan(t *testing.T) {
	t.Parallel()
	workDir := initTaskRepo(t)
	db := plannerDB(t)
	seedVerifying(t, db, plannerPRD)
	runDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(runDir, "prd.md"), []byte(plannerPRD), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := loopCfg("run-1", runDir, workDir)
	cfg.SchemaPlan = ""
	var journal orchestrator.LoopJournal = &replanReviewJournal{LocalLoopJournal: orchestrator.NewLocalLoopJournal(db)}
	out, err := orchestrator.LoopWithJournal(context.Background(), nil, journal, nil, cfg)
	if err != nil {
		t.Fatalf("guest replan must stop cleanly, got error: %v", err)
	}
	if out.RunStatus != string(orchestrator.RunBlocked) || !strings.Contains(out.Reason, "replan") {
		t.Fatalf("guest replan outcome = %+v, want blocked replan reason", out)
	}
	run, err := db.GetRun(context.Background(), db, "run-1")
	if err != nil || run.Status != "blocked" {
		t.Fatalf("run status = %+v err=%v", run, err)
	}
}
