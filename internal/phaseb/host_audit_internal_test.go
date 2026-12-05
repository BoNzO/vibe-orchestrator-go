package phaseb

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/offline"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func TestHostAuditMapsHistoryWithoutChangingJournal(t *testing.T) {
	cfg, _ := fixture(t)
	ctx := context.Background()
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err = db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err = db.CreateRun(ctx, db, "run", "created", "h", "prd"); err != nil {
		t.Fatal(err)
	}
	intent, err := db.PrepareExecutionIntent(ctx, "intent", "run", "/fence/source")
	if err != nil {
		t.Fatal(err)
	}
	v, err := offline.NewProductVerifier(db, cfg.Proofs, cfg.Root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = v.WithGuestMapping("/fence", cfg.Root); err != nil {
		t.Fatal(err)
	}
	intent, err = db.RecordIntentCheckpoint(ctx, intent.ID, intent.Revision, "refs/vibe/checkpoints/run/intent", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.AuthorizeExecutionIntent(ctx, intent.ID, intent.Revision); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExpectExecutionEffect(ctx, intent.ID, "staging", "/fence/stages/fixture", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"); err != nil {
		t.Fatal(err)
	}

	j := hostAuditJournal{Journal: sqlitejournal.Journal{DB: db}, mapPath: v.MapResource}
	history, err := j.History(ctx)
	if err != nil || len(history) != 1 || history[0].Workspace != cfg.Source {
		t.Fatalf("mapped history: %+v %v", history, err)
	}
	pending, err := j.Pending(ctx)
	if err != nil || len(pending) != 1 || pending[0].Workspace != cfg.Source {
		t.Fatalf("mapped pending: %+v %v", pending, err)
	}
	rows, err := j.Effects(ctx, intent.ID)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, row := range rows {
		if row.Kind == "staging" {
			found = row.Resource == filepath.Join(cfg.Stages, "fixture")
		}
	}
	if !found {
		t.Fatal("stage resource not mapped")
	}

	actual, err := db.GetExecutionIntent(ctx, intent.ID)
	if err != nil || actual.Workspace != "/fence/source" {
		t.Fatal("durable identity changed")
	}
	if err := j.ObserveEffect(ctx, intent.ID, "staging", "/fence/stages/x", "id"); err == nil {
		t.Fatal("audit mutated journal")
	}
}
