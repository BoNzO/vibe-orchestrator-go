package orchestrator_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/ids"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func seedVerifyingTask(t *testing.T, db *storage.DB, plan contracts.Plan, planID string) string {
	t.Helper()
	ctx := context.Background()
	err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, "run-1", "running", "h", "p"); err != nil {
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
		if err := db.UpdateTaskStatus(ctx, conn, "t1", "verifying", 1); err != nil {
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
	var gate string
	if err := db.QueryRowContext(ctx, `SELECT id FROM gate_results WHERE attempt_id='att-1' ORDER BY rowid DESC LIMIT 1`).Scan(&gate); err != nil {
		t.Fatal(err)
	}
	return gate
}

func TestLoopResumesVerifyingTask(t *testing.T) {
	t.Parallel()
	requireSh(t)
	workDir := initTaskRepo(t)
	db := plannerDB(t)
	plan := devTaskPlan()
	seedVerifyingTask(t, db, plan, "pv-1")
	orchestrator.SeedLocalCheck(t, db, "run-1", "t1", "att-1", "g-local", "y.txt")
	stub := &queueStub{outcomes: []opencode.Outcome{
		reviewOutcomeFor(t, contracts.VerdictApprove, "t1", claimEvidence("Write Y", "y.txt", "ref:y.txt", "gate:g-local", "scripts/check")),
	}}
	cfg := orchestrator.LoopConfig{
		RunID: "run-1", RunDir: t.TempDir(), WorkspaceRoot: workDir, WorkDir: workDir,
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
		MaxOutputBytes: 1 << 20, MaxAttempts: 3, MaxReplans: 1,
		CorrelationID: "corr",
	}
	out, err := orchestrator.Loop(context.Background(), db, stub, cfg)
	if err != nil {
		t.Fatalf("loop: %v", err)
	}
	if !out.Completed || out.RunStatus != "completed" {
		t.Fatalf("run should complete after resumed review: %+v", out)
	}
	task, err := db.GetTask(context.Background(), db, "t1")
	if err != nil || task.Status != "approved" {
		t.Fatalf("task: %+v %v", task, err)
	}
}

func TestLoopCompletesVerifyingRun(t *testing.T) {
	t.Parallel()
	requireSh(t)
	workDir := initTaskRepo(t)
	db := plannerDB(t)
	ctx := context.Background()
	plan := devTaskPlan()
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, "run-1", "verifying", "h", "p"); err != nil {
			return err
		}
		if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, plan); err != nil {
			return err
		}
		if err := db.UpdateRun(ctx, conn, "run-1", "verifying", "pv-1", ""); err != nil {
			return err
		}
		return db.CreateTasks(ctx, conn, "run-1", "pv-1", "approved", plan.Tasks[:1])
	}); err != nil {
		t.Fatal(err)
	}
	stub := &queueStub{}
	cfg := orchestrator.LoopConfig{
		RunID: "run-1", RunDir: t.TempDir(), WorkspaceRoot: workDir, WorkDir: workDir,
		Executable: "fake", CLIVersion: "9.9.9",
		ArchitectAgent: "architect", ArchitectModel: "m",
		DeveloperAgent: "developer", DeveloperModel: "m",
		ReviewerEnabled: false,
		Env:             []string{"PATH=/usr/bin:/bin"},
		GateCommand:     []string{"./scripts/check"},
		TimeoutAttempt:  time.Minute, TimeoutGate: time.Minute,
		TimeoutReview: time.Minute, TimeoutPlan: time.Minute,
		MaxOutputBytes: 1 << 20, MaxAttempts: 3, MaxReplans: 1,
		CorrelationID: "corr",
	}
	out, err := orchestrator.Loop(ctx, db, stub, cfg)
	if err != nil {
		t.Fatalf("loop: %v", err)
	}
	if !out.Completed || out.RunStatus != "completed" {
		t.Fatalf("verifying run should complete: %+v", out)
	}
	if stub.calls != 0 {
		t.Fatalf("no agent calls expected, got %d", stub.calls)
	}
}

func TestLoopEnforcesAttemptBudget(t *testing.T) {
	t.Parallel()
	requireSh(t)
	workDir := initTaskRepo(t)
	if err := os.WriteFile(filepath.Join(workDir, ".gitignore"), []byte(".vibe/\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(workDir, ".vibe", "state.db")
	db, err := storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	plan := devTaskPlan()
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, "run-1", "ready", "h", "p"); err != nil {
			return err
		}
		if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, plan); err != nil {
			return err
		}
		if err := db.UpdateRun(ctx, conn, "run-1", "ready", "pv-1", ""); err != nil {
			return err
		}
		if err := db.CreateBudget(ctx, conn, storage.Budget{RunID: "run-1", MaxAttempts: 1, MaxReplans: 1}); err != nil {
			return err
		}
		return db.CreateTasks(ctx, conn, "run-1", "pv-1", "pending", plan.Tasks[:1])
	}); err != nil {
		t.Fatal(err)
	}
	// The stub never runs: the attempt budget is already exhausted by
	// the seeded attempt below.
	stub := &queueStub{}
	cfg := orchestrator.LoopConfig{
		RunID: "run-1", RunDir: t.TempDir(), WorkspaceRoot: workDir, WorkDir: workDir,
		Executable: "fake", CLIVersion: "9.9.9",
		ArchitectAgent: "architect", ArchitectModel: "m",
		DeveloperAgent: "developer", DeveloperModel: "m",
		ReviewerEnabled: false,
		Env:             []string{"PATH=/usr/bin:/bin"},
		GateCommand:     []string{"./scripts/check"},
		TimeoutAttempt:  time.Minute, TimeoutGate: time.Minute,
		TimeoutReview: time.Minute, TimeoutPlan: time.Minute,
		MaxOutputBytes: 1 << 20, MaxAttempts: 3, MaxReplans: 1,
		CorrelationID: "corr",
	}
	// One started attempt exhausts the persisted run-level budget of 1.
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateAttempt(ctx, conn, storage.Attempt{
			ID: "att-1", RunID: "run-1", TaskID: "t1", N: 1, Status: "failed",
		})
	}); err != nil {
		t.Fatal(err)
	}
	out, err := orchestrator.Loop(ctx, db, stub, cfg)
	if err != nil {
		t.Fatalf("loop: %v", err)
	}
	if out.Completed || out.RunStatus != "blocked" {
		t.Fatalf("exhausted run budget must block the run: %+v", out)
	}
	if out.Reason != "budget exhausted" {
		t.Fatalf("reason: %+v", out)
	}
}
