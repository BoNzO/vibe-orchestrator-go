package orchestrator

import (
	"context"
	"errors"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"

	"strings"
	"testing"
)

func TestRepairTaskIDsAreNamespacedPerRun(t *testing.T) {
	first := runRepairTaskID("run-a", 1)
	second := runRepairTaskID("run-b", 1)
	if first == second {
		t.Fatalf("repair task IDs collide across runs sharing a campaign database: %q", first)
	}
	for _, id := range []string{first, second} {
		if !strings.HasPrefix(id, runRepairTaskPrefix) {
			t.Fatalf("repair task ID %q lost scheduler prefix %q", id, runRepairTaskPrefix)
		}
	}
	if !strings.Contains(first, "run-a") || !strings.Contains(second, "run-b") {
		t.Fatalf("repair task IDs are not run-namespaced: %q %q", first, second)
	}
}

func TestRepairBudgetBindingAndAtomicity(t *testing.T) {
	ctx := context.Background()
	db := activityTestDB(t)
	j := NewLocalLoopJournal(db)
	cfg := LoopConfig{RunID: "repair", MaxAttempts: 2}
	if err := db.CreateHardenedRun(ctx, db, cfg.RunID, "running", "prd", "snapshot"); err != nil {
		t.Fatal(err)
	}
	if err := EnsureRunConfig(ctx, db, cfg.RunID, ConfigFingerprint(cfg), "engine", ""); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateBudget(ctx, db, storage.Budget{RunID: cfg.RunID, MaxAttempts: 4, MaxWallSeconds: 77}); err != nil {
		t.Fatal(err)
	}
	rollback := errors.New("rollback")
	err := db.Transact(ctx, func(ctx context.Context, c storage.Conn) error {
		if err := db.AppendEvent(ctx, c, cfg.RunID, "", "run.repair_requested", "engine", `{"manifest_id":"spent"}`, ""); err != nil {
			return err
		}
		if _, err := j.reserveRepairAttempts(ctx, c, cfg, "spent"); err == nil {
			return errors.New("manifest replay accepted")
		}
		forged := cfg
		forged.MaxAttempts = 9
		if _, err := j.reserveRepairAttempts(ctx, c, forged, "new"); err == nil {
			return errors.New("unbound configuration accepted")
		}
		if got, err := j.reserveRepairAttempts(ctx, c, cfg, "new"); err != nil || got != 4 {
			return errors.New("existing headroom should be retained")
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	b, err := db.GetBudget(ctx, db, cfg.RunID)
	if err != nil || b.MaxAttempts != 4 || b.MaxWallSeconds != 77 {
		t.Fatalf("budget changed: %+v %v", b, err)
	}
}
