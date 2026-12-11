package storage_test

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func TestExecutionAttemptClaimIsUniqueAndDurable(t *testing.T) {
	ctx := context.Background()
	db, path := openMigrated(t)
	err := db.Transact(ctx, func(ctx context.Context, c storage.Conn) error {
		if err := db.CreateRun(ctx, c, "claim-run", "running", "hash", "prd.md"); err != nil {
			return err
		}
		task := contracts.PlanTask{ID: "claim-task", Title: "Claim", RequirementIDs: []string{"FR-01"}}
		plan := contracts.Plan{SchemaVersion: contracts.SchemaVersion, Requirements: []contracts.Requirement{{ID: "FR-01", Text: "Claim", AcceptanceCriteria: "done"}}, Tasks: []contracts.PlanTask{task}}
		if err := db.CreatePlanVersion(ctx, c, "claim-plan", "claim-run", 1, plan); err != nil {
			return err
		}
		if err := db.CreateTasks(ctx, c, "claim-run", "claim-plan", "running", []contracts.PlanTask{task}); err != nil {
			return err
		}
		return db.CreateAttempt(ctx, c, storage.Attempt{ID: "claim-attempt", RunID: "claim-run", TaskID: "claim-task", N: 1, Status: "running", LeaseToken: 1})
	})
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	i, err := db.PrepareExecutionIntentForAttempt(ctx, "claim-first", "claim-run", root, "claim-attempt")
	if err != nil || i.Phase != "prepared" {
		t.Fatalf("first claim: %+v %v", i, err)
	}
	if _, err := db.SettleExecutionIntent(ctx, i.ID, i.Revision, "prepared", "aborted", "preserved"); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateAttempt(ctx, db, storage.Attempt{ID: "claim-attempt-two", RunID: "claim-run", TaskID: "claim-task", N: 2, Status: "running", LeaseToken: 2}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `CREATE TRIGGER reject_claim_audit BEFORE INSERT ON events BEGIN SELECT RAISE(ABORT,'injected audit failure'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PrepareExecutionIntentForAttempt(ctx, "claim-audit-fail", "claim-run", root, "claim-attempt-two"); err == nil {
		t.Fatal("claim committed without audit")
	}
	if _, err := db.GetExecutionIntent(ctx, "claim-audit-fail"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("failed audit left an intent: %v", err)
	}
	var claims int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM execution_attempt_claims WHERE attempt_id='claim-attempt-two'`).Scan(&claims); err != nil || claims != 0 {
		t.Fatalf("failed audit left a claim: %d %v", claims, err)
	}
	if _, err := db.ExecContext(ctx, `DROP TRIGGER reject_claim_audit`); err != nil {
		t.Fatal(err)
	}
	reopened, err := storage.Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reopened.Close() }()
	if err := reopened.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := reopened.PrepareExecutionIntentForAttempt(ctx, "claim-second", "claim-run", root, "claim-attempt"); !errors.Is(err, storage.ErrIntentConflict) {
		t.Fatalf("reused attempt admitted after restart: %v", err)
	}
	if _, err := reopened.GetExecutionIntent(ctx, "claim-second"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("failed claim left an intent: %v", err)
	}
}

func TestExecutionAttemptClaimMigrationPreservesVersionSevenIntent(t *testing.T) {
	ctx := context.Background()
	db, path := openMigrated(t)
	if err := db.CreateRun(ctx, db, "old-run", "created", "hash", "prd.md"); err != nil {
		t.Fatal(err)
	}
	i, err := db.PrepareExecutionIntent(ctx, "old-intent", "old-run", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{`DROP TABLE gateway_requests`, `DROP TABLE gateway_authorizations`, `DROP TABLE offline_run_invocations`, `DROP TABLE offline_run_scopes`, `DROP TABLE execution_attempt_claims`, `DROP TRIGGER IF EXISTS runs_hardened_immutable`, `DROP TABLE IF EXISTS run_integrated_heads`, `DROP TABLE IF EXISTS verification_admissions`, `DROP TABLE IF EXISTS verification_decisions`, `DROP TABLE IF EXISTS verification_manifests`, `DROP TABLE IF EXISTS verification_policies`, `DROP TABLE IF EXISTS verification_criteria`, `ALTER TABLE runs DROP COLUMN hardened`, `ALTER TABLE budgets DROP COLUMN wall_semantics`, `ALTER TABLE budgets DROP COLUMN wall_consumed_seconds`, `ALTER TABLE budgets DROP COLUMN wall_accounted_at`, `ALTER TABLE budgets DROP COLUMN wall_paused`, `DELETE FROM schema_migrations WHERE version >= 8`} {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := storage.Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reopened.Close() }()
	if err := reopened.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	got, err := reopened.GetExecutionIntent(ctx, i.ID)
	if err != nil || got != i {
		t.Fatalf("version-seven intent changed: %+v %v", got, err)
	}
	var claims int
	if err := reopened.QueryRowContext(ctx, `SELECT COUNT(*) FROM execution_attempt_claims`).Scan(&claims); err != nil || claims != 0 {
		t.Fatalf("new claim table unavailable after upgrade: %d %v", claims, err)
	}
}

func TestExecutionIntentLifecycle(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, path := openMigrated(t)
	if err := db.CreateRun(ctx, db, "intent-run", "created", "hash", "prd.md"); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	i, err := db.PrepareExecutionIntent(ctx, "i1", "intent-run", root)
	if err != nil || i.Phase != "prepared" || i.Revision != 1 {
		t.Fatalf("prepare: %+v %v", i, err)
	}
	again, err := db.PrepareExecutionIntent(ctx, "i1", "intent-run", root)
	if err != nil || again != i {
		t.Fatalf("repeat: %+v %v", again, err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "i1", "intent-run", filepath.Join(root, "other")); !errors.Is(err, storage.ErrIntentConflict) {
		t.Fatalf("identity: %v", err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "i2", "intent-run", root); err == nil {
		t.Fatal("second unresolved intent allowed")
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, i.ID, i.Revision); !errors.Is(err, storage.ErrIntentConflict) {
		t.Fatalf("early authorization: %v", err)
	}
	if _, err := db.RecordIntentCheckpoint(ctx, i.ID, i.Revision, "refs/heads/main", "bad"); err == nil {
		t.Fatal("invalid checkpoint allowed")
	}
	i, err = db.RecordIntentCheckpoint(ctx, i.ID, i.Revision, "refs/vibe/checkpoints/intent-run/c1", strings.Repeat("a", 40))
	if err != nil || i.Phase != "checkpointed" {
		t.Fatalf("checkpoint: %+v %v", i, err)
	}
	// Independent connection sees committed intent and competes for the CAS.
	other, err := storage.Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = other.Close() })
	if err := other.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	var won atomic.Int32
	var wg sync.WaitGroup
	for _, handle := range []*storage.DB{db, other} {
		wg.Add(1)
		go func(h *storage.DB) {
			defer wg.Done()
			_, err := h.AuthorizeExecutionIntent(ctx, i.ID, i.Revision)
			if err == nil {
				won.Add(1)
			} else if !errors.Is(err, storage.ErrIntentConflict) {
				t.Errorf("CAS: %v", err)
			}
		}(handle)
	}
	wg.Wait()
	if won.Load() != 1 {
		t.Fatalf("authorization winners: %d", won.Load())
	}
	pending, err := other.PendingExecutionIntents(ctx)
	if err != nil || len(pending) != 1 || pending[0].Phase != "authorized" {
		t.Fatalf("pending: %+v %v", pending, err)
	}
	i = pending[0]
	if _, err := db.SettleExecutionIntent(ctx, i.ID, i.Revision, i.Phase, "completed", ""); err == nil {
		t.Fatal("empty evidence accepted")
	}
	if _, err := db.SettleExecutionIntent(ctx, i.ID, i.Revision, i.Phase, "completed", "syntactically-valid-evidence"); err == nil {
		t.Fatal("completed settlement accepted without an atomic verified result")
	}
	if _, err := db.DeleteRun(ctx, db, "intent-run"); err == nil {
		t.Fatal("unresolved intent lost via deletion")
	}
	i, err = db.SettleExecutionIntent(ctx, i.ID, i.Revision, i.Phase, "reconciled", "evidence-1")
	if err != nil || i.Phase != "settled" || i.CheckpointCommit != strings.Repeat("a", 40) {
		t.Fatalf("settle: %+v %v", i, err)
	}
	pending, err = other.PendingExecutionIntents(ctx)
	if err != nil || len(pending) != 0 {
		t.Fatalf("settled pending: %+v %v", pending, err)
	}
	got, err := other.GetExecutionIntent(ctx, i.ID)
	if err != nil || got != i {
		t.Fatalf("persisted: %+v %v", got, err)
	}
	if _, err := other.GetExecutionIntent(ctx, "missing"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	events, err := db.ListEvents(ctx, db, "intent-run", 100)
	if err != nil || len(events) != 4 {
		t.Fatalf("audit: %+v %v", events, err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "i2", "intent-run", root); !errors.Is(err, storage.ErrExecutionQuarantined) {
		t.Fatalf("unbound reconciliation admitted a new writer: %v", err)
	}
}

func TestExecutionIntentAuditRollback(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openMigrated(t)
	if err := db.CreateRun(ctx, db, "r", "created", "hash", "prd.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `CREATE TRIGGER reject_intent_audit BEFORE INSERT ON events BEGIN SELECT RAISE(ABORT,'injected failure'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "i", "r", t.TempDir()); err == nil {
		t.Fatal("audit failure ignored")
	}
	if _, err := db.GetExecutionIntent(ctx, "i"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("rollback: %v", err)
	}
}
