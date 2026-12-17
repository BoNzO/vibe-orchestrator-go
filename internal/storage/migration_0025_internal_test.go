package storage

import (
	"context"
	"path/filepath"
	"testing"
)

func TestMigration0025CampaignAuthorizedRoots(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	var objects int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE (type='table' AND name='campaign_authorized_roots') OR (type='trigger' AND name IN ('campaign_authorized_roots_insert_running','campaign_authorized_roots_no_update','campaign_authorized_roots_no_delete'))`).Scan(&objects); err != nil || objects != 4 {
		t.Fatalf("campaign authorized-root schema objects=%d err=%v", objects, err)
	}
}
