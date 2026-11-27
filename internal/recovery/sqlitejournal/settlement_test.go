package sqlitejournal_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func TestReadSettlement(t *testing.T) {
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
	if err := db.CreateRun(ctx, db, "run", "created", "hash", "prd.md"); err != nil {
		t.Fatal(err)
	}
	j := sqlitejournal.Journal{DB: db}
	if _, err := j.ReadSettlement(ctx, "absent"); err == nil {
		t.Fatal("missing receipt accepted")
	}
	i, err := j.Prepare(ctx, "intent", "run", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := j.ReadSettlement(ctx, i.ID); err == nil {
		t.Fatal("pending receipt accepted")
	}
	i, err = j.RecordCheckpoint(ctx, i.ID, i.Revision, "refs/vibe/checkpoints/run/intent", strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	i, err = j.Authorize(ctx, i.ID, i.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if err := j.Settle(ctx, i, "evidence"); err != nil {
		t.Fatal(err)
	}
	receipt, err := j.ReadSettlement(ctx, i.ID)
	i.Phase = "settled"
	i.Revision++
	if err != nil || receipt.Intent != i || receipt.Evidence != "evidence" || receipt.Outcome != "reconciled" {
		t.Fatalf("receipt: %+v %v", receipt, err)
	}
}
