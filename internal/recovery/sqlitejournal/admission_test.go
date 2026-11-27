package sqlitejournal_test

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func TestAdmissionJournal(t *testing.T) {
	ctx := context.Background()
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "admission-run", "created", "hash", "prd.md"); err != nil {
		t.Fatal(err)
	}
	j := sqlitejournal.Journal{DB: db}
	root := t.TempDir()
	i, err := j.Prepare(ctx, "intent", "admission-run", root)
	if err != nil || i.Phase != "prepared" || i.Revision != 1 || i.Workspace != root {
		t.Fatalf("prepare: %+v %v", i, err)
	}
	ref, sha := "refs/vibe/checkpoints/admission-run/intent", strings.Repeat("a", 40)
	i, err = j.RecordCheckpoint(ctx, i.ID, i.Revision, ref, sha)
	if err != nil || i.Phase != "checkpointed" || i.Revision != 2 || i.CheckpointRef != ref || i.CheckpointCommit != sha {
		t.Fatalf("record: %+v %v", i, err)
	}
	i, err = j.Authorize(ctx, i.ID, i.Revision)
	if err != nil || i.Phase != "authorized" || i.Revision != 3 {
		t.Fatalf("authorize: %+v %v", i, err)
	}
	if _, err := j.Authorize(ctx, i.ID, 2); !errors.Is(err, storage.ErrIntentConflict) {
		t.Fatalf("replay: %v", err)
	}
	rows, err := j.Pending(ctx)
	if err != nil || len(rows) != 1 || rows[0] != i {
		t.Fatalf("pending: %+v %v", rows, err)
	}
}

func TestAdmissionJournalClaimsProductAttempt(t *testing.T) {
	ctx := context.Background()
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	err = db.Transact(ctx, func(ctx context.Context, c storage.Conn) error {
		if err := db.CreateRun(ctx, c, "run", "running", "hash", "prd.md"); err != nil {
			return err
		}
		task := contracts.PlanTask{ID: "task", Title: "Test", RequirementIDs: []string{"FR-01"}}
		plan := contracts.Plan{SchemaVersion: contracts.SchemaVersion, Requirements: []contracts.Requirement{{ID: "FR-01", Text: "Test", AcceptanceCriteria: "green"}}, Tasks: []contracts.PlanTask{task}}
		if err := db.CreatePlanVersion(ctx, c, "plan", "run", 1, plan); err != nil {
			return err
		}
		if err := db.CreateTasks(ctx, c, "run", "plan", "running", []contracts.PlanTask{task}); err != nil {
			return err
		}
		return db.CreateAttempt(ctx, c, storage.Attempt{ID: "attempt", RunID: "run", TaskID: "task", N: 1, Status: "running", LeaseToken: 1})
	})
	if err != nil {
		t.Fatal(err)
	}
	j := sqlitejournal.Journal{DB: db}
	i, err := j.PrepareForAttempt(ctx, "intent", "run", t.TempDir(), "attempt")
	if err != nil || i.Phase != "prepared" || i.ID != "intent" {
		t.Fatalf("attempt claim: %+v %v", i, err)
	}
	var claimed string
	if err := db.QueryRowContext(ctx, `SELECT attempt_id FROM execution_attempt_claims WHERE intent_id='intent'`).Scan(&claimed); err != nil || claimed != "attempt" {
		t.Fatalf("claim not durable: %q %v", claimed, err)
	}
}
