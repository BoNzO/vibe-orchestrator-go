package storage

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// 0019 adds the immutable run configuration binding and the owner budget caps.
// It must be present after a fresh migration and after re-upgrading an
// 18-version journal.
func TestMigration0019RunConfigAndBudgetCaps(t *testing.T) {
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
	if _, err := db.ExecContext(ctx, `INSERT INTO run_configs(run_id,fingerprint,created_at) VALUES('run',?, 'now')`, strings.Repeat("a", 64)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO run_budget_caps(run_id) VALUES('run')`); err != nil {
		t.Fatal(err)
	}
	var maxIn, maxOut int64
	var maxCost, reserve float64
	var unknown int64
	if err := db.QueryRowContext(ctx, `SELECT max_input_tokens,max_output_tokens,max_cost_usd,recovery_reserve_usd,unknown_requests FROM run_budget_caps WHERE run_id='run'`).Scan(&maxIn, &maxOut, &maxCost, &reserve, &unknown); err != nil {
		t.Fatal(err)
	}
	if maxIn != 0 || maxOut != 0 || maxCost != 0 || reserve != 0 || unknown != 0 {
		t.Fatalf("unexpected defaults: %d %d %v %v %d", maxIn, maxOut, maxCost, reserve, unknown)
	}
	if _, err := db.ExecContext(ctx, `UPDATE run_configs SET fingerprint='short' WHERE run_id='run'`); err == nil {
		t.Fatal("short configuration fingerprint accepted")
	}
}
