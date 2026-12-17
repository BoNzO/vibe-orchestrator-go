package campaign

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func rootTestConfig(clock *mutableClock) Config {
	return Config{
		ID: "roots", ProtocolSHA256: strings.Repeat("b", 64),
		GlobalCapUSD: 10.70, PerRunCapUSD: 3.21,
		Deadline: clock.t.Add(time.Hour),
		Slots: []Slot{
			{Slot: 1, Block: "P1-R1", Project: "P1", Repetition: 1, Position: 1, Arm: "C"},
			{Slot: 2, Block: "P1-R1", Project: "P1", Repetition: 1, Position: 2, Arm: "C"},
			{Slot: 3, Block: "P1-R1", Project: "P1", Repetition: 1, Position: 3, Arm: "A"},
		},
	}
}

func privateRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(root, 0o700); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestAdmitRunWithRootRegistersAtomicallyAndStaysImmutable(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, db := openLedgerWithClock(t, clock)
	cfg := rootTestConfig(clock)
	if err := l.Start(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	rootA := privateRoot(t)
	rootB := privateRoot(t)
	if err := l.AdmitRunWithRoot(ctx, cfg.ID, 1, "run-a", rootA, "fixture-a"); err != nil {
		t.Fatal(err)
	}
	rows, err := db.CampaignAuthorizedRoots(ctx, cfg.ID)
	if err != nil || len(rows) != 1 || rows[0].RunID != "run-a" || rows[0].Slot != 1 || rows[0].Root != rootA || rows[0].FixtureIdentity != "fixture-a" {
		t.Fatalf("registered roots: %+v %v", rows, err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE campaign_authorized_roots SET root=? WHERE campaign_id=?`, rootB, cfg.ID); err == nil {
		t.Fatal("campaign root update accepted")
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM campaign_authorized_roots WHERE campaign_id=?`, cfg.ID); err == nil {
		t.Fatal("campaign root delete accepted")
	}
	if err := l.CompleteRun(ctx, cfg.ID, "run-a", RunCompleted); err != nil {
		t.Fatal(err)
	}
	// A late registration after the slot stopped is refused by the trigger.
	if _, err := db.ExecContext(ctx, `INSERT INTO campaign_authorized_roots(campaign_id,run_id,slot,root,fixture_identity,created_at) VALUES(?,?,?,?,?,?)`,
		cfg.ID, "late", 2, rootB, "fixture-b", formatTime(clock.t)); err == nil {
		t.Fatal("late campaign root registration accepted")
	}
	// Registration remains scoped to C slots.
	if err := l.AdmitRunWithRoot(ctx, cfg.ID, 2, "run-b", rootB, "fixture-b"); err != nil {
		t.Fatal(err)
	}
	if err := l.CompleteRun(ctx, cfg.ID, "run-b", RunCompleted); err != nil {
		t.Fatal(err)
	}
	if err := l.AdmitRunWithRoot(ctx, cfg.ID, 3, "run-c", rootA, "fixture-a"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("non-C slot root registration: %v", err)
	}
	if err := l.AdmitRun(ctx, cfg.ID, 3, "run-c"); err != nil {
		t.Fatal(err)
	}
}

func TestAdmitRunWithRootRejectsUnsafeRootOrIdentity(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, _ := openLedgerWithClock(t, clock)
	cfg := rootTestConfig(clock)
	if err := l.Start(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	root := privateRoot(t)
	public := privateRoot(t)
	if err := os.Chmod(public, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(privateRoot(t), "alias")
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	cases := []struct{ name, root, identity string }{
		{"relative", "relative/root", "fixture-a"},
		{"unclean", root + "/.", "fixture-a"},
		{"filesystem-root", "/", "fixture-a"},
		{"public", public, "fixture-a"},
		{"symlink-root", link, "fixture-a"},
		{"missing-root", filepath.Join(root, "missing"), "fixture-a"},
		{"empty-identity", root, ""},
		{"bad-identity", root, "bad identity"},
	}
	for _, tc := range cases {
		if err := l.AdmitRunWithRoot(ctx, cfg.ID, 1, "run-a", tc.root, tc.identity); !errors.Is(err, ErrInvalid) {
			t.Fatalf("%s: root=%q identity=%q err=%v", tc.name, tc.root, tc.identity, err)
		}
	}
	// Nothing was admitted or registered by a refused attempt.
	snap, err := l.Snapshot(ctx, cfg.ID)
	if err != nil {
		t.Fatal(err)
	}
	if snap.Runs[0].Status != RunPending || snap.Runs[0].RunID != "" {
		t.Fatalf("refused admission mutated slot: %+v", snap.Runs[0])
	}
}
