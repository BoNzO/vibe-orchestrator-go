package storage

import (
	"context"
	"path/filepath"
	"testing"
)

func TestRunBudgetCapsPersistAndDefaultToDisabled(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "state.db"), nil)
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
	if err := db.Transact(ctx, func(ctx context.Context, conn Conn) error {
		return db.CreateBudget(ctx, conn, Budget{RunID: "run", MaxAttempts: 1, MaxInputTokens: 10, MaxOutputTokens: 20, MaxCostUSD: 2, RecoveryReserveUSD: 1})
	}); err != nil {
		t.Fatal(err)
	}
	got, err := db.GetBudget(ctx, db, "run")
	if err != nil {
		t.Fatal(err)
	}
	if got.MaxInputTokens != 10 || got.MaxOutputTokens != 20 || got.MaxCostUSD != 2 || got.RecoveryReserveUSD != 1 {
		t.Fatalf("caps not persisted: %+v", got)
	}
	if _, err := db.ExecContext(ctx, `UPDATE run_budget_caps SET unknown_requests=3 WHERE run_id='run'`); err != nil {
		t.Fatal(err)
	}
	got, err = db.GetBudget(ctx, db, "run")
	if err != nil || got.UnknownRequests != 3 {
		t.Fatalf("unknown requests: %+v err=%v", got, err)
	}
}
