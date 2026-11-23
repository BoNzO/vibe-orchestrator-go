package storage_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func fixedClock() clock.Clock {
	return clock.Fixed{T: time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)}
}

func openMigrated(t *testing.T) (*storage.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "state.db")
	db, err := storage.Open(path, fixedClock())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	// Migrating twice must be a no-op.
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	return db, path
}

func samplePlan() contracts.Plan {
	return contracts.Plan{
		SchemaVersion: contracts.SchemaVersion,
		Requirements: []contracts.Requirement{
			{ID: "FR-01", Text: "Setup", AcceptanceCriteria: "doctor green"},
		},
		Tasks: []contracts.PlanTask{
			{ID: "t1", Title: "Setup", Description: "d",
				RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"a"},
				ExpectedFiles: []string{"vibe.yaml"}, Verification: []string{"vibe doctor"}},
			{ID: "t2", Title: "Build", Description: "d", DependsOn: []string{"t1"},
				RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"a"},
				ExpectedFiles: []string{"bin/vibe"}, Verification: []string{"go build"}},
		},
	}
}

func TestMigrateAndRunLifecycle(t *testing.T) {
	t.Parallel()
	db, _ := openMigrated(t)
	ctx := context.Background()

	err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, "run-1", "created", "hash1", ".vibe/runs/run-1/prd.md"); err != nil {
			return err
		}
		plan := samplePlan()
		if err := db.UpsertRequirements(ctx, conn, "run-1", plan.Requirements); err != nil {
			return err
		}
		if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, plan); err != nil {
			return err
		}
		if err := db.CreateTasks(ctx, conn, "run-1", "pv-1", "pending", plan.Tasks); err != nil {
			return err
		}
		return db.AppendEvent(ctx, conn, "run-1", "", "run.created", "orchestrator", `{}`, "corr-1")
	})
	if err != nil {
		t.Fatal(err)
	}

	r, err := db.GetRun(ctx, db, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != "created" || r.PRDHash != "hash1" {
		t.Fatalf("unexpected run: %+v", r)
	}
	tasks, err := db.ListTasks(ctx, db, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 2 || tasks[0].ID != "t1" || tasks[1].ID != "t2" {
		t.Fatalf("tasks out of order: %+v", tasks)
	}
	deps, err := db.TaskDependencies(ctx, db, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(deps["t2"]) != 1 || deps["t2"][0] != "t1" {
		t.Fatalf("unexpected deps: %v", deps)
	}
	ids, err := db.RequirementIDs(ctx, db, "run-1")
	if err != nil || len(ids) != 1 || ids[0] != "FR-01" {
		t.Fatalf("unexpected requirement ids: %v %v", ids, err)
	}
	events, err := db.ListEvents(ctx, db, "run-1", 10)
	if err != nil || len(events) != 1 || events[0].Type != "run.created" {
		t.Fatalf("unexpected events: %+v %v", events, err)
	}
}

func TestTransactRollsBack(t *testing.T) {
	t.Parallel()
	db, _ := openMigrated(t)
	ctx := context.Background()

	err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, "run-x", "created", "h", "p"); err != nil {
			return err
		}
		return errBoom
	})
	if err != errBoom {
		t.Fatalf("expected sentinel, got %v", err)
	}
	if _, err := db.GetRun(ctx, db, "run-x"); err != storage.ErrNotFound {
		t.Fatalf("expected rollback, got %v", err)
	}
}

var errBoom = errSentinel("boom")

type errSentinel string

func (e errSentinel) Error() string { return string(e) }

func TestEventsAreAppendOnly(t *testing.T) {
	t.Parallel()
	db, _ := openMigrated(t)
	ctx := context.Background()

	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateRun(ctx, conn, "run-1", "created", "h", "p")
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.AppendEvent(ctx, db, "run-1", "", "x", "actor", `{}`, ""); err != nil {
		t.Fatal(err)
	}
	updateBlocked := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		_, err := conn.ExecContext(ctx, `UPDATE events SET type = 'y'`)
		return err
	})
	if updateBlocked == nil {
		t.Fatal("expected UPDATE on events to fail")
	}
	deleteBlocked := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		_, err := conn.ExecContext(ctx, `DELETE FROM events`)
		return err
	})
	if deleteBlocked == nil {
		t.Fatal("expected DELETE on events to fail")
	}
}

func TestLeaseLifecycleAndFencing(t *testing.T) {
	t.Parallel()
	db, _ := openMigrated(t)
	ctx := context.Background()

	setup := func(ctx context.Context, conn storage.Conn) error {
		plan := samplePlan()
		if err := db.CreateRun(ctx, conn, "run-1", "running", "h", "p"); err != nil {
			return err
		}
		if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, plan); err != nil {
			return err
		}
		return db.CreateTasks(ctx, conn, "run-1", "pv-1", "running", plan.Tasks[:1])
	}
	if err := db.Transact(ctx, setup); err != nil {
		t.Fatal(err)
	}

	// First claim wins.
	if err := db.AcquireLease(ctx, db, "t1", "att-1", "engine", 1, time.Hour); err != nil {
		t.Fatal(err)
	}
	// Live lease blocks a second attempt.
	if err := db.AcquireLease(ctx, db, "t1", "att-2", "engine", 2, time.Hour); err != storage.ErrLeaseHeld {
		t.Fatalf("expected ErrLeaseHeld, got %v", err)
	}
	// Releasing with a stale token fails: fencing.
	if err := db.ReleaseLease(ctx, db, "t1", 2); err != storage.ErrLeaseMismatch {
		t.Fatalf("expected ErrLeaseMismatch, got %v", err)
	}
	// The lease still belongs to the owner: a stale worker comparing its
	// own attempt and token against this record detects the mismatch
	// itself, which is exactly what the engine does before acting.
	l, err := db.GetLease(ctx, db, "t1")
	if err != nil {
		t.Fatalf("owner check: %v", err)
	}
	if l.AttemptID != "att-1" || l.Token != 1 {
		t.Fatalf("lease must still belong to att-1 with token 1: %+v", l)
	}
	if err := db.ReleaseLease(ctx, db, "t1", 1); err != nil {
		t.Fatal(err)
	}
	// Released lease can be claimed by the next attempt.
	if err := db.AcquireLease(ctx, db, "t1", "att-2", "engine", 2, time.Hour); err != nil {
		t.Fatal(err)
	}
}

func TestLeaseExpiryTakeover(t *testing.T) {
	t.Parallel()
	db, _ := openMigrated(t)
	ctx := context.Background()

	setup := func(ctx context.Context, conn storage.Conn) error {
		plan := samplePlan()
		if err := db.CreateRun(ctx, conn, "run-1", "running", "h", "p"); err != nil {
			return err
		}
		if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, plan); err != nil {
			return err
		}
		return db.CreateTasks(ctx, conn, "run-1", "pv-1", "running", plan.Tasks[:1])
	}
	if err := db.Transact(ctx, setup); err != nil {
		t.Fatal(err)
	}

	// A lease that is already expired on acquisition can be taken over.
	if err := db.AcquireLease(ctx, db, "t1", "att-1", "engine", 1, -time.Second); err != nil {
		t.Fatal(err)
	}
	if err := db.AcquireLease(ctx, db, "t1", "att-2", "engine", 2, time.Hour); err != nil {
		t.Fatalf("expected takeover of expired lease: %v", err)
	}
}

func TestApprovalDecisionOnce(t *testing.T) {
	t.Parallel()
	db, _ := openMigrated(t)
	ctx := context.Background()

	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateRun(ctx, conn, "run-1", "awaiting_plan_approval", "h", "p")
	}); err != nil {
		t.Fatal(err)
	}
	a := storage.Approval{ID: "ap-1", RunID: "run-1", Kind: "plan_approval", Payload: `{}`, Risk: "low"}
	if err := db.CreateApproval(ctx, db, a); err != nil {
		t.Fatal(err)
	}
	if err := db.DecideApproval(ctx, db, "ap-1", storage.ApprovalApproved, "owner", "lgtm"); err != nil {
		t.Fatal(err)
	}
	if err := db.DecideApproval(ctx, db, "ap-1", storage.ApprovalRejected, "owner", "twice"); err == nil {
		t.Fatal("expected second decision to fail")
	}
	got, err := db.GetApproval(ctx, db, "ap-1")
	if err != nil || got.Status != storage.ApprovalApproved || got.DecidedBy != "owner" {
		t.Fatalf("unexpected approval: %+v %v", got, err)
	}
}

func TestAttemptGateReviewBudgetFlow(t *testing.T) {
	t.Parallel()
	db, _ := openMigrated(t)
	ctx := context.Background()

	plan := samplePlan()
	err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, "run-1", "running", "h", "p"); err != nil {
			return err
		}
		if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, plan); err != nil {
			return err
		}
		if err := db.CreateTasks(ctx, conn, "run-1", "pv-1", "running", plan.Tasks[:1]); err != nil {
			return err
		}
		if err := db.CreateBudget(ctx, conn, storage.Budget{RunID: "run-1", MaxAttempts: 3, MaxReplans: 1, MaxWallSeconds: 3600}); err != nil {
			return err
		}
		return db.CreateAttempt(ctx, conn, storage.Attempt{
			ID: "att-1", RunID: "run-1", TaskID: "t1", N: 1,
			Status: "running", LeaseToken: 1, SessionID: "ses_1",
			PromptHash: "ph", CLIVersion: "1.18.34",
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if n, err := db.CountAttempts(ctx, db, "t1"); err != nil || n != 1 {
		t.Fatalf("expected 1 attempt, got %d %v", n, err)
	}
	exit := 0
	if err := db.FinishAttempt(ctx, db, "att-1", "succeeded", &exit, "outhash", storage.AttemptAudit{
		PromptHash: "ph", CLIVersion: "1.18.34", SessionID: "ses_1", PID: 4242,
		InputTokens: 100, OutputTokens: 50, Cost: 0.01,
	}); err != nil {
		t.Fatal(err)
	}
	att, err := db.GetAttempt(ctx, db, "t1", 1)
	if err != nil {
		t.Fatal(err)
	}
	if att.PromptHash != "ph" || att.CLIVersion != "1.18.34" || att.SessionID != "ses_1" {
		t.Fatalf("audit not persisted: %+v", att)
	}
	if att.PID != 4242 || att.InputTokens != 100 || att.OutputTokens != 50 || att.Cost != 0.01 {
		t.Fatalf("usage not persisted: %+v", att)
	}
	if err := db.CreateGateResult(ctx, db, storage.GateResult{
		ID: "g-1", RunID: "run-1", TaskID: "t1", AttemptID: "att-1",
		CommandJSON: `["./scripts/check"]`, ExitCode: 0,
		OutputHash: "outhash", OutputExcerpt: "GATE GREEN", Passed: true,
	}); err != nil {
		t.Fatal(err)
	}
	review := contracts.Review{
		SchemaVersion: contracts.SchemaVersion, TaskID: "t1",
		Verdict:             contracts.VerdictApprove,
		RequirementEvidence: map[string]string{"FR-01": "gate green"},
		Rationale:           "clean",
	}
	if err := db.CreateReview(ctx, db, "rev-1", "run-1", "t1", "att-1", "X", review); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateSession(ctx, db, "s-1", "run-1", "t1", "ses_1", "developer", "provider/model"); err != nil {
		t.Fatal(err)
	}
	if err := db.AddUsage(ctx, db, "run-1", 100, 50, 0.01); err != nil {
		t.Fatal(err)
	}
	b, err := db.GetBudget(ctx, db, "run-1")
	if err != nil || b.UsedInputTokens != 100 || b.UsedCost != 0.01 {
		t.Fatalf("unexpected budget: %+v %v", b, err)
	}
	if err := db.UpdateTaskStatus(ctx, db, "t1", "approved", 1); err != nil {
		t.Fatal(err)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != "approved" || task.AttemptCount != 1 {
		t.Fatalf("unexpected task: %+v %v", task, err)
	}
}

func TestForwardDependenciesPersist(t *testing.T) {
	t.Parallel()
	db, _ := openMigrated(t)
	ctx := context.Background()

	plan := samplePlan()
	// t1 depends on t2, declared later: legal in a plan, must persist.
	plan.Tasks[0].DependsOn = []string{"t2"}
	err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, "run-1", "created", "h", "p"); err != nil {
			return err
		}
		if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, plan); err != nil {
			return err
		}
		return db.CreateTasks(ctx, conn, "run-1", "pv-1", "pending", plan.Tasks)
	})
	if err != nil {
		t.Fatalf("forward dependency must persist: %v", err)
	}
	deps, err := db.TaskDependencies(ctx, db, "run-1")
	if err != nil || len(deps["t1"]) != 1 || deps["t1"][0] != "t2" {
		t.Fatalf("deps: %v %v", deps, err)
	}
}

func TestLeaseTokenMonotonic(t *testing.T) {
	t.Parallel()
	db, _ := openMigrated(t)
	ctx := context.Background()

	setup := func(ctx context.Context, conn storage.Conn) error {
		plan := samplePlan()
		if err := db.CreateRun(ctx, conn, "run-1", "running", "h", "p"); err != nil {
			return err
		}
		if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, plan); err != nil {
			return err
		}
		return db.CreateTasks(ctx, conn, "run-1", "pv-1", "running", plan.Tasks[:1])
	}
	if err := db.Transact(ctx, setup); err != nil {
		t.Fatal(err)
	}
	if err := db.AcquireLease(ctx, db, "t1", "att-1", "engine", 2, time.Hour); err != nil {
		t.Fatal(err)
	}
	if err := db.ReleaseLease(ctx, db, "t1", 2); err != nil {
		t.Fatal(err)
	}
	// A stale worker with an equal or lower token cannot take over.
	for _, token := range []int64{2, 1} {
		if err := db.AcquireLease(ctx, db, "t1", "att-stale", "engine", token, time.Hour); err == nil {
			t.Fatalf("token %d must be rejected after token 2", token)
		}
	}
	if err := db.AcquireLease(ctx, db, "t1", "att-2", "engine", 3, time.Hour); err != nil {
		t.Fatalf("higher token must win: %v", err)
	}
}

func TestMigrationVersionsAndBackup(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "state.db")
	db, err := storage.Open(path, fixedClock())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	// A pre-upgrade backup must exist and be a usable database.
	matches, err := filepath.Glob(path + ".bak.*")
	if err != nil || len(matches) != 1 {
		t.Fatalf("expected one backup, got %v %v", matches, err)
	}
	backup := matches[0]
	bdb, err := storage.Open(backup, fixedClock())
	if err != nil {
		t.Fatalf("backup missing or unusable: %v", err)
	}
	defer func() { _ = bdb.Close() }()
	var tables int
	if err := bdb.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'schema_migrations'`).Scan(&tables); err != nil || tables != 1 {
		t.Fatalf("backup is not a usable database: %d %v", tables, err)
	}
	// Review evidence round-trips through migration 0002.
	ctx := context.Background()
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		plan := samplePlan()
		if err := db.CreateRun(ctx, conn, "run-1", "running", "h", "p"); err != nil {
			return err
		}
		if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, plan); err != nil {
			return err
		}
		return db.CreateTasks(ctx, conn, "run-1", "pv-1", "running", plan.Tasks[:1])
	}); err != nil {
		t.Fatal(err)
	}
	review := contracts.Review{
		SchemaVersion: contracts.SchemaVersion, TaskID: "t1",
		Verdict:             contracts.VerdictRework,
		RequirementEvidence: map[string]string{"FR-01": "missing test"},
		Rationale:           "add TestX",
	}
	if err := db.CreateReview(ctx, db, "rev-1", "run-1", "t1", "att-1", "R", review); err != nil {
		t.Fatal(err)
	}
	var evidence string
	err = db.QueryRowContext(ctx,
		`SELECT requirement_evidence_json FROM reviews WHERE id = 'rev-1'`).Scan(&evidence)
	if err != nil || evidence != `{"FR-01":"missing test"}` {
		t.Fatalf("evidence: %q %v", evidence, err)
	}
}

func TestOpenEscapedPath(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "we?ird #name.db")
	db, err := storage.Open(path, fixedClock())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatalf("escaped path must migrate: %v", err)
	}
}

func TestDatabaseFilesAreOwnerOnly(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "state.db")
	db, err := storage.Open(path, fixedClock())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(filepath.Join(dir, "nested")); err != nil || fi.Mode().Perm() != 0o700 {
		t.Fatalf("run dir perms: %v %v", fi, err)
	}
	if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("db perms: %v %v", fi, err)
	}
}

func TestBumpAttemptCap(t *testing.T) {
	t.Parallel()
	db, _ := openMigrated(t)
	ctx := context.Background()
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, "run-1", "ready", "h", "p"); err != nil {
			return err
		}
		return db.CreateBudget(ctx, conn, storage.Budget{RunID: "run-1", MaxAttempts: 3, MaxReplans: 1, MaxWallSeconds: 60})
	}); err != nil {
		t.Fatal(err)
	}
	bump := func(cap int64) int64 {
		t.Helper()
		if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			return db.BumpAttemptCap(ctx, conn, "run-1", cap)
		}); err != nil {
			t.Fatal(err)
		}
		b, err := db.GetBudget(ctx, db, "run-1")
		if err != nil {
			t.Fatal(err)
		}
		return b.MaxAttempts
	}
	if got := bump(6); got != 6 {
		t.Fatalf("bump should raise the cap: got %d", got)
	}
	if got := bump(2); got != 6 {
		t.Fatalf("bump must never lower the cap: got %d", got)
	}
	if got := bump(0); got != 6 {
		t.Fatalf("non-positive bump must be a no-op: got %d", got)
	}
}

func TestDeleteRunCascades(t *testing.T) {
	t.Parallel()
	db, _ := openMigrated(t)
	ctx := context.Background()
	plan := samplePlan()

	seed := func(runID string) {
		t.Helper()
		// Task ids are global: prefix them per run.
		tasks := []contracts.PlanTask{
			{ID: runID + "-t1", Title: "Setup", Description: "d",
				RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"a"},
				ExpectedFiles: []string{"vibe.yaml"}, Verification: []string{"vibe doctor"}},
			{ID: runID + "-t2", Title: "Build", Description: "d", DependsOn: []string{runID + "-t1"},
				RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"a"},
				ExpectedFiles: []string{"bin/vibe"}, Verification: []string{"go build"}},
		}
		t1 := runID + "-t1"
		err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			if err := db.CreateRun(ctx, conn, runID, "completed", "hash", ".vibe/runs/"+runID+"/prd.md"); err != nil {
				return err
			}
			if err := db.UpsertRequirements(ctx, conn, runID, plan.Requirements); err != nil {
				return err
			}
			if err := db.CreatePlanVersion(ctx, conn, "pv-"+runID, runID, 1, plan); err != nil {
				return err
			}
			if err := db.CreateTasks(ctx, conn, runID, "pv-"+runID, "approved", tasks); err != nil {
				return err
			}
			if err := db.CreateAttempt(ctx, conn, storage.Attempt{ID: "a-" + runID, RunID: runID, TaskID: t1, N: 1, Status: "succeeded"}); err != nil {
				return err
			}
			if err := db.CreateSession(ctx, conn, "s-"+runID, runID, t1, "sess", "developer", "m"); err != nil {
				return err
			}
			if err := db.CreateGateResult(ctx, conn, storage.GateResult{ID: "g-" + runID, RunID: runID, TaskID: t1, AttemptID: "a-" + runID, Passed: true}); err != nil {
				return err
			}
			if err := db.CreateReview(ctx, conn, "r-"+runID, runID, t1, "a-"+runID, "reviewer", contracts.Review{}); err != nil {
				return err
			}
			if err := db.CreateApproval(ctx, conn, storage.Approval{ID: "ap-" + runID, RunID: runID, TaskID: t1, Kind: "skip", Risk: "low", Status: storage.ApprovalPending}); err != nil {
				return err
			}
			return db.AppendEvent(ctx, conn, runID, t1, "agent.tool", "orchestrator", `{"tool":"bash"}`, "")
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	seed("run-del")
	seed("run-keep")

	err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		gone, err := db.DeleteRun(ctx, conn, "run-del")
		if err != nil || !gone {
			t.Fatalf("delete run-del: removed=%v err=%v", gone, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	err = db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		t.Helper()
		if _, err := db.GetRun(ctx, conn, "run-del"); err != storage.ErrNotFound {
			t.Fatalf("run-del must be gone: %v", err)
		}
		checks := map[string]func() (int, error){
			"tasks":        func() (int, error) { ts, err := db.ListTasks(ctx, conn, "run-del"); return len(ts), err },
			"attempts":     func() (int, error) { return db.CountRunAttempts(ctx, conn, "run-del") },
			"approvals":    func() (int, error) { as, err := db.ListApprovals(ctx, conn, "run-del"); return len(as), err },
			"requirements": func() (int, error) { rs, err := db.RequirementIDs(ctx, conn, "run-del"); return len(rs), err },
			"reviews":      func() (int, error) { rs, err := db.ListReviews(ctx, conn, "a-run-del"); return len(rs), err },
			"gates":        func() (int, error) { gs, err := db.ListGateResults(ctx, conn, "a-run-del"); return len(gs), err },
			"dependencies": func() (int, error) { ds, err := db.TaskDependencies(ctx, conn, "run-del"); return len(ds), err },
		}
		for name, count := range checks {
			n, err := count()
			if err != nil || n != 0 {
				t.Fatalf("%s: got %d, err %v, want 0", name, n, err)
			}
		}
		// The append-only audit trail survives by design (ADR 0019).
		if n, err := db.CountEvents(ctx, conn, "run-del"); err != nil || n != 1 {
			t.Fatalf("run-del events: got %d, err %v, want 1", n, err)
		}
		if _, err := db.GetPlanVersion(ctx, conn, "run-del", 1); err != storage.ErrNotFound {
			t.Fatalf("plan version must be gone: %v", err)
		}
		// The sibling run is untouched.
		if _, err := db.GetRun(ctx, conn, "run-keep"); err != nil {
			t.Fatalf("run-keep must survive: %v", err)
		}
		if ts, err := db.ListTasks(ctx, conn, "run-keep"); err != nil || len(ts) != 2 {
			t.Fatalf("run-keep tasks: %d, %v", len(ts), err)
		}
		if n, err := db.CountEvents(ctx, conn, "run-keep"); err != nil || n != 1 {
			t.Fatalf("run-keep events: %d, %v", n, err)
		}
		// Unknown ids report false, not an error.
		gone, err := db.DeleteRun(ctx, conn, "run-missing")
		if err != nil || gone {
			t.Fatalf("delete missing: removed=%v err=%v", gone, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
