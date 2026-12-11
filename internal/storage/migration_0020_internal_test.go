package storage

import (
	"context"
	"path/filepath"
	"testing"
)

func TestMigration0020PreventiveReservation(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		"gateway_authorizations": {"max_request_cost_usd", "max_request_input_tokens", "require_cost_bound", "config_fingerprint"},
		"gateway_requests":       {"reserved_cost_usd", "reserved_output_tokens", "reserved_input_tokens"},
	}
	check := func() {
		for table, cols := range want {
			have := map[string]bool{}
			rows, err := db.QueryContext(ctx, `PRAGMA table_info(`+table+`)`)
			if err != nil {
				t.Fatal(err)
			}
			for rows.Next() {
				var cid int
				var name, typ string
				var notnull, pk int
				var dflt any
				if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
					t.Fatal(err)
				}
				have[name] = true
			}
			if err := rows.Close(); err != nil {
				t.Fatal(err)
			}
			for _, col := range cols {
				if !have[col] {
					t.Fatalf("%s missing %s", table, col)
				}
			}
		}
	}
	check()
	// Simulate the 19 schema, then re-run the 20 upgrade.
	for _, stmt := range []string{
		`ALTER TABLE gateway_authorizations DROP COLUMN max_request_cost_usd`,
		`ALTER TABLE gateway_authorizations DROP COLUMN max_request_input_tokens`,
		`ALTER TABLE gateway_authorizations DROP COLUMN require_cost_bound`,
		`ALTER TABLE gateway_authorizations DROP COLUMN config_fingerprint`,
		`ALTER TABLE budgets DROP COLUMN wall_semantics`,
		`ALTER TABLE budgets DROP COLUMN wall_consumed_seconds`,
		`ALTER TABLE budgets DROP COLUMN wall_accounted_at`,
		`ALTER TABLE budgets DROP COLUMN wall_paused`,
		`ALTER TABLE gateway_requests DROP COLUMN reserved_cost_usd`,
		`ALTER TABLE gateway_requests DROP COLUMN reserved_output_tokens`,
		`ALTER TABLE gateway_requests DROP COLUMN reserved_input_tokens`,
		`DELETE FROM schema_migrations WHERE version>=20`,
	} {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	check()
}

func TestBoolValue(t *testing.T) {
	if boolValue(true) != 1 || boolValue(false) != 0 {
		t.Fatal("boolValue")
	}
}
