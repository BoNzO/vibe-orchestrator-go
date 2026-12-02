package storage

import (
	"context"
	"path/filepath"
	"testing"
)

func TestHardenedClassificationImmutable(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "legacy", "created", "h", "p"); err != nil {
		t.Fatal(err)
	}
	legacy, err := db.GetRun(ctx, db, "legacy")
	if err != nil || legacy.Hardened {
		t.Fatalf("legacy classification: %+v %v", legacy, err)
	}
	if err := db.CreateHardenedRun(ctx, db, "hard", "created", "h", "p"); err != nil {
		t.Fatal(err)
	}
	hard, err := db.GetRun(ctx, db, "hard")
	if err != nil || !hard.Hardened {
		t.Fatalf("hardened classification: %+v %v", hard, err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE runs SET hardened=0 WHERE id='hard'`); err == nil {
		t.Fatal("downgrade must be rejected")
	}
	if _, err := db.ExecContext(ctx, `UPDATE runs SET hardened=1 WHERE id='legacy'`); err == nil {
		t.Fatal("in-place hardening must be rejected")
	}
}

func TestMigration13To14PreservesLegacyRuns(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	for v := 1; v <= 13; v++ {
		stmts, err := loadMigration(v)
		if err != nil {
			t.Fatal(err)
		}
		for _, stmt := range stmts {
			if _, err := db.ExecContext(ctx, stmt); err != nil {
				t.Fatalf("migration %d: %v", v, err)
			}
		}
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO schema_migrations(version, applied_at) VALUES(13, 'x')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO runs(id, status, prd_hash, prd_snapshot_path, created_at, updated_at) VALUES('old','created','h','p','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	run, err := db.GetRun(ctx, db, "old")
	if err != nil {
		t.Fatal(err)
	}
	if run.Hardened {
		t.Fatal("historic run must remain legacy")
	}
	if _, err := db.ExecContext(ctx, `UPDATE runs SET hardened=1 WHERE id='old'`); err == nil {
		t.Fatal("historic run cannot be converted in place")
	}
}
