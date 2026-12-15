package storage

import (
	"context"
	"path/filepath"
	"testing"
)

func TestMigration0022WallSemantics(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	haveWallColumns := func() {
		rows, err := db.QueryContext(ctx, `PRAGMA table_info(budgets)`)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = rows.Close() }()
		have := map[string]bool{}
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
		for _, col := range []string{"wall_semantics", "wall_consumed_seconds", "wall_accounted_at", "wall_paused"} {
			if !have[col] {
				t.Fatalf("budgets missing %s", col)
			}
		}
	}
	haveWallColumns()
	for _, stmt := range []string{
		`ALTER TABLE budgets DROP COLUMN wall_semantics`,
		`ALTER TABLE budgets DROP COLUMN wall_consumed_seconds`,
		`ALTER TABLE budgets DROP COLUMN wall_accounted_at`,
		`ALTER TABLE budgets DROP COLUMN wall_paused`,
		`DELETE FROM schema_migrations WHERE version>=22`,
	} {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	haveWallColumns()
}
