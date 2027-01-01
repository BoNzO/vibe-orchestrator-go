package orchestrator

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func TestEnsureBudgetPersistsOwnerCaps(t *testing.T) {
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
	lim := Limits{MaxAttempts: 1, MaxInputTokens: 11, MaxOutputTokens: 22, MaxCostUSD: 3, RecoveryReserveUSD: 1}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return ensureBudget(ctx, db, conn, "run", lim)
	}); err != nil {
		t.Fatal(err)
	}
	got, err := db.GetBudget(ctx, db, "run")
	if err != nil {
		t.Fatal(err)
	}
	if got.MaxInputTokens != 11 || got.MaxOutputTokens != 22 || got.MaxCostUSD != 3 || got.RecoveryReserveUSD != 1 {
		t.Fatalf("caps not persisted: %+v", got)
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return ensureBudget(ctx, db, conn, "run", Limits{MaxAttempts: 1, MaxInputTokens: 99})
	}); err != nil {
		t.Fatal(err)
	}
	if got, _ = db.GetBudget(ctx, db, "run"); got.MaxInputTokens != 11 {
		t.Fatalf("restart renewed caps: %+v", got)
	}
}

func TestConfigFingerprintIncludesOwnerCaps(t *testing.T) {
	base := LoopConfig{}
	if ConfigFingerprint(base) == ConfigFingerprint(LoopConfig{MaxInputTokens: 1}) {
		t.Fatal("input cap not fingerprinted")
	}
	if ConfigFingerprint(base) == ConfigFingerprint(LoopConfig{MaxOutputTokens: 1}) {
		t.Fatal("output cap not fingerprinted")
	}
	if ConfigFingerprint(base) == ConfigFingerprint(LoopConfig{MaxCostUSD: 1}) {
		t.Fatal("cost cap not fingerprinted")
	}
	if ConfigFingerprint(base) == ConfigFingerprint(LoopConfig{RecoveryReserveUSD: 1}) {
		t.Fatal("reserve not fingerprinted")
	}
}
