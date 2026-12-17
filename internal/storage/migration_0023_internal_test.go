package storage

import (
	"context"
	"path/filepath"
	"testing"
)

func TestMigration0023CampaignLedger(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	check := func() {
		for _, table := range []string{"campaigns", "campaign_runs", "campaign_calls"} {
			var count int
			if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, table).Scan(&count); err != nil || count != 1 {
				t.Fatalf("table %s missing: count=%d err=%v", table, count, err)
			}
		}
	}
	check()
	for _, stmt := range []string{
		`DROP TABLE campaign_calls`,
		`DROP TABLE campaign_runs`,
		`DROP TABLE campaigns`,
		`DELETE FROM schema_migrations WHERE version>=23`,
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
