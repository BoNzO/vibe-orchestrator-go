package campaign

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestFreeSpaceHelpersAndRefusals(t *testing.T) {
	dir := t.TempDir()
	if _, err := FreeSpaceBytes(""); !errors.Is(err, ErrInvalid) {
		t.Fatalf("empty path: %v", err)
	}
	if free, err := FreeSpaceBytes(dir); err != nil || free == 0 {
		t.Fatalf("free bytes: %d %v", free, err)
	}
	if _, err := FreeSpaceBytes(filepath.Join(dir, "missing")); err == nil {
		t.Fatal("missing path reported free space")
	}
	if _, err := CheckFreeSpace(dir, 0); err != nil {
		t.Fatalf("zero threshold: %v", err)
	}
	if _, err := CheckFreeSpace(dir, ^uint64(0)); !errors.Is(err, ErrInsufficientDiskSpace) {
		t.Fatalf("huge threshold accepted: %v", err)
	}
	if _, err := CheckFreeSpace(filepath.Join(dir, "missing"), 1); err == nil || errors.Is(err, ErrInsufficientDiskSpace) {
		t.Fatalf("missing path error: %v", err)
	}
}

func TestCampaignDiskPreflightAndAdmissionGuard(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, db := openLedgerWithClock(t, clock)
	cfg := testConfig(clock)
	cfg.Slots = cfg.Slots[:1]
	cfg.MinFreeBytes = ^uint64(0)
	if err := l.Start(ctx, cfg); !errors.Is(err, ErrInsufficientDiskSpace) {
		t.Fatalf("preflight accepted exhausted disk: %v", err)
	}
	if _, err := l.Snapshot(ctx, "m5"); !errors.Is(err, ErrCampaignNotFound) {
		t.Fatalf("failed preflight left campaign: %v", err)
	}
	cfg.MinFreeBytes = 1
	mustStart(t, l, cfg)
	var stored uint64
	if err := db.QueryRowContext(ctx, `SELECT min_free_bytes FROM campaign_disk_limits WHERE campaign_id='m5'`).Scan(&stored); err != nil || stored != 1 {
		t.Fatalf("persisted threshold=%d err=%v", stored, err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE campaign_disk_limits SET min_free_bytes=? WHERE campaign_id='m5'`, uint64(1)<<62); err != nil {
		t.Fatal(err)
	}
	if err := l.AdmitRun(ctx, "m5", 1, "run-a"); !errors.Is(err, ErrInsufficientDiskSpace) {
		t.Fatalf("admission ignored low free space: %v", err)
	}
	snap, err := l.Snapshot(ctx, "m5")
	if err != nil || snap.Runs[0].Status != RunPending {
		t.Fatalf("blocked slot not left pending: %+v %v", snap.Runs, err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE campaign_disk_limits SET min_free_bytes=1 WHERE campaign_id='m5'`); err != nil {
		t.Fatal(err)
	}
	mustAdmit(t, l, "m5", 1, "run-a")
}
