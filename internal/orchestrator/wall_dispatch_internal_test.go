package orchestrator

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func TestDispatchChecksCumulativeWall(t *testing.T) {
	ctx := context.Background()
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run", "ready", "h", "p"); err != nil {
		t.Fatal(err)
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateBudget(ctx, conn, storage.Budget{RunID: "run", MaxAttempts: 1, MaxWallSeconds: 1, WallSemantics: storage.WallSemanticsActiveV2})
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		_, err := db.AccountWall(ctx, conn, "run", db.Now().Add(2*time.Second))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := checkPersistedBudget(ctx, db, db, "run", budgetAttempt); err == nil {
		t.Fatal("exhausted active wall admitted dispatch")
	}
}
