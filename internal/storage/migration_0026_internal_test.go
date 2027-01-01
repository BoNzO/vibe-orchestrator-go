package storage

import (
	"context"
	"path/filepath"
	"testing"
)

func TestMigration0026CampaignMinFreeSpace(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO campaigns(id,protocol_sha256,global_cap_usd,per_run_cap_usd,deadline_at,status,created_at) VALUES('legacy','`+repeatHex(64)+`',1,1,'2030-01-01T00:00:00Z','open','x')`); err != nil {
		t.Fatal(err)
	}
	var limits int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_disk_limits WHERE campaign_id='legacy'`).Scan(&limits); err != nil || limits != 0 {
		t.Fatalf("legacy campaign disk limit rows=%d err=%v", limits, err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO campaign_disk_limits(campaign_id,min_free_bytes) VALUES('legacy',4096)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM campaigns WHERE id='legacy'`); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_disk_limits WHERE campaign_id='legacy'`).Scan(&limits); err != nil || limits != 0 {
		t.Fatalf("campaign delete did not cascade disk limit: %d %v", limits, err)
	}
}

func repeatHex(n int) string {
	out := make([]byte, n)
	for i := range out {
		out[i] = 'a'
	}
	return string(out)
}
