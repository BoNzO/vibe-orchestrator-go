package storage

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestIntegratedHeadAdvanceAndConflict(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "r", "running", "h", "p"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.IntegratedHead(ctx, db, "r"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing head: %v", err)
	}
	if err := db.AdvanceIntegratedHead(ctx, db, "r", "base", "c1", "/ws/1", "t1", "a1", "m1"); err != nil {
		t.Fatal(err)
	}
	head, err := db.IntegratedHead(ctx, db, "r")
	if err != nil || head.Commit != "c1" || head.Workspace != "/ws/1" {
		t.Fatalf("head: %+v %v", head, err)
	}
	if err := db.AdvanceIntegratedHead(ctx, db, "r", "c1", "c2", "/ws/2", "t2", "a2", "m2"); err != nil {
		t.Fatal(err)
	}
	if err := db.AdvanceIntegratedHead(ctx, db, "r", "base", "c3", "/ws/3", "t3", "a3", "m3"); !errors.Is(err, ErrIntentConflict) {
		t.Fatalf("stale base must conflict: %v", err)
	}
	if err := db.AdvanceIntegratedHead(ctx, db, "r", "c2", "", "/ws", "t", "a", "m"); err == nil {
		t.Fatal("invalid advance accepted")
	}
}
