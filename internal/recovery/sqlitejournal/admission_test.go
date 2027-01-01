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

func TestReworkJournalRefusesForeignOrUnsettledPredecessors(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []string{"AnotherRun", "AnotherTask", "StalePlan", "Unsettled", "OpenIncident", "InvalidOutput", "Valid"} {
		t.Run(tc, func(t *testing.T) {
			db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = db.Close() }()
			must := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			must(db.Migrate(ctx))
			must(db.CreateHardenedRun(ctx, db, "r", "running", "h", "prd"))
			tasks := []contracts.PlanTask{{ID: "a", ExpectedFiles: []string{"x"}}, {ID: "b", ExpectedFiles: []string{"x"}}}
			must(db.CreatePlanVersion(ctx, db, "p", "r", 1, contracts.Plan{Tasks: tasks}))
			must(db.CreatePlanVersion(ctx, db, "p2", "r", 2, contracts.Plan{Tasks: tasks}))
			plan := "p"
			if tc == "StalePlan" {
				plan = "p2"
			}
			must(db.UpdateRun(ctx, db, "r", "running", plan, "test"))
			must(db.CreateTasks(ctx, db, "r", "p", "running", tasks))
			prevTask := "a"
			if tc == "AnotherTask" {
				prevTask = "b"
			}
			must(db.CreateAttempt(ctx, db, storage.Attempt{ID: "first", RunID: "r", TaskID: prevTask, N: 1, Status: "running", LeaseToken: 1}))
			hash := strings.Repeat("b", 64)
			zero := 0
			must(db.FinishAttempt(ctx, db, "first", "succeeded", &zero, hash, storage.AttemptAudit{}))
			must(db.CreateAttempt(ctx, db, storage.Attempt{ID: "next", RunID: "r", TaskID: "a", N: 2, Status: "running", LeaseToken: 2}))
			must(db.UpdateTaskStatus(ctx, db, "a", "running", 2))
			exec := func(q string, args ...any) { t.Helper(); _, err := db.ExecContext(ctx, q, args...); must(err) }
			exec("INSERT INTO execution_intents(id,run_id,workspace,phase,revision,checkpoint_ref,checkpoint_commit,created_at,updated_at) VALUES('active','r','w','authorized',3,'ref','base','now','now')")
			exec("INSERT INTO execution_attempt_claims(attempt_id,intent_id,run_id,created_at) VALUES('next','active','r','now')")
			base := strings.Repeat("a", 40)
			exec("INSERT INTO offline_run_scopes(run_id,workspace,baseline) VALUES ('r','source',?)", base)
			outcome := "completed"
			if tc == "Unsettled" {
				outcome = "reconciled"
			}
			exec("INSERT INTO execution_intents(id,run_id,workspace,phase,revision,outcome,evidence,checkpoint_commit,created_at,updated_at) VALUES('i','r','w','settled',4,?,'proof',?,'now','now')", outcome, base)
			exec("INSERT INTO execution_attempt_claims(attempt_id,intent_id,run_id,created_at) VALUES('first','i','r','now')")
			exec("INSERT INTO execution_results(intent_id,attempt_id,candidate_ref,candidate_commit,output_hash,evidence,created_at) VALUES('i','first','ref','commit',?,'proof','now')", hash)
			if tc == "InvalidOutput" {
				hash = "wrong"
			}
			exec("INSERT INTO execution_effects(intent_id,kind,resource,expected_identity,state,revision,identity,created_at,updated_at) VALUES('i','candidate','ref',?,'observed',2,'commit','now','now'),('i','output','out',?,'observed',2,?,'now','now')", base, hash, hash)
			if tc == "OpenIncident" {
				_, err := db.QuarantineDomain(ctx, "test", "test")
				must(err)
			}
			run := "r"
			if tc == "AnotherRun" {
				run = "other"
			}
			r, err := (sqlitejournal.Journal{DB: db}).ReworkResult(ctx, run, "active")
			if tc == "Valid" {
				if err != nil || r.IntentID != "i" {
					t.Fatalf("valid seed %+v %v", r, err)
				}
			} else if err == nil || r.IntentID != "" {
				t.Fatalf("accepted %s", tc)
			}
		})
	}
}
