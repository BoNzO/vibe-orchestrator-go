package sqlitejournal_test

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func TestJournal(t *testing.T) {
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
	if err := db.CreateRun(ctx, db, "recovery-run", "created", "hash", "prd.md"); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	i, err := db.PrepareExecutionIntent(ctx, "intent", "recovery-run", root)
	if err != nil {
		t.Fatal(err)
	}
	j := sqlitejournal.Journal{DB: db}
	stage := filepath.Join(t.TempDir(), "stage")
	if err := j.ExpectEffect(ctx, i.ID, "staging", stage, "baseline"); err != nil {
		t.Fatal(err)
	}
	effects, err := j.Effects(ctx, i.ID)
	if err != nil || len(effects) != 1 || effects[0].State != "expected" {
		t.Fatalf("expected effect projection: %+v %v", effects, err)
	}
	if err := j.ObserveEffect(ctx, i.ID, "staging", stage, "observed"); err != nil {
		t.Fatal(err)
	}
	effects, err = j.Effects(ctx, i.ID)
	if err != nil || len(effects) != 1 || effects[0].Identity != "observed" {
		t.Fatalf("observed effect projection: %+v %v", effects, err)
	}
	pending, err := j.Pending(ctx)
	if err != nil || len(pending) != 1 {
		t.Fatalf("pending: %+v %v", pending, err)
	}
	p := pending[0]
	if p.ID != i.ID || p.RunID != i.RunID || p.Workspace != i.Workspace || p.Phase != i.Phase || p.Revision != i.Revision {
		t.Fatalf("projection: %+v", p)
	}
	stale := p
	stale.Revision++
	if err := j.Settle(ctx, stale, "evidence-1"); !errors.Is(err, storage.ErrIntentConflict) {
		t.Fatalf("stale: %v", err)
	}
	if err := j.Settle(ctx, p, "evidence-1"); err != nil {
		t.Fatal(err)
	}
	pending, err = j.Pending(ctx)
	if err != nil || len(pending) != 0 {
		t.Fatalf("pending after settlement: %+v %v", pending, err)
	}
	got, err := db.GetExecutionIntent(ctx, i.ID)
	if err != nil || got.Phase != "settled" || got.Outcome != "reconciled" || got.Evidence != "evidence-1" {
		t.Fatalf("settlement: %+v %v", got, err)
	}
	history, err := j.History(ctx)
	if err != nil || len(history) != 1 || history[0].ID != i.ID || history[0].Phase != "settled" {
		t.Fatalf("history projection: %+v %v", history, err)
	}
}

func TestJournalResultProjection(t *testing.T) {
	ctx := context.Background()
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	i, err := db.PrepareExecutionIntent(ctx, "i", "run", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	j := sqlitejournal.Journal{DB: db}
	if _, found, err := j.Result(ctx, i.ID); err != nil || found {
		t.Fatalf("missing claim: %t %v", found, err)
	}
	i, err = db.RecordIntentCheckpoint(ctx, i.ID, i.Revision, "refs/vibe/checkpoints/run/i", strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	i, err = db.AuthorizeExecutionIntent(ctx, i.ID, i.Revision)
	if err != nil {
		t.Fatal(err)
	}
	evidence := strings.Repeat("b", 64)
	if _, err := db.SettleExecutionIntent(ctx, i.ID, i.Revision, i.Phase, "reconciled", evidence); err != nil {
		t.Fatal(err)
	}
	r := storage.ExecutionResult{IntentID: i.ID, CandidateRef: "refs/vibe/checkpoints/run/candidate-i", CandidateCommit: strings.Repeat("c", 40), OutputHash: strings.Repeat("d", 64), Evidence: evidence}
	if err := db.BindExecutionResult(ctx, r); err != nil {
		t.Fatal(err)
	}
	got, found, err := j.Result(ctx, i.ID)
	if err != nil || !found || got.CandidateRef != r.CandidateRef || got.CandidateCommit != r.CandidateCommit || got.OutputHash != r.OutputHash || got.Evidence != r.Evidence {
		t.Fatalf("result claim projection: %+v %t %v", got, found, err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE execution_results SET evidence=? WHERE intent_id=?`, strings.Repeat("e", 64), i.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := j.Result(ctx, i.ID); !errors.Is(err, storage.ErrIntentConflict) {
		t.Fatalf("incoherent result evidence accepted: %v", err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE execution_results SET evidence=? WHERE intent_id=?`, evidence, i.ID); err != nil {
		t.Fatal(err)
	}
	if err := db.CompleteVerifiedExecutionResult(ctx, r, i.Revision+1); err != nil {
		t.Fatal(err)
	}
	if _, found, err := j.Result(ctx, i.ID); err != nil || !found {
		t.Fatalf("completed historical claim missing: %t %v", found, err)
	}
}
