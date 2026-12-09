package phaseb

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// I115: the seeded plan decision is explicit: a deterministic (owner-supplied)
// plan is approved, an agentic plan only inside a pre-authorized fixture, and
// an agentic product plan waits for the owner.
func TestSeededPlanApprovalMatrix(t *testing.T) {
	cases := []struct {
		deterministic, fixture bool
		approve                bool
		reason                 string
	}{
		{true, false, true, "owner-supplied deterministic plan"},
		{true, true, true, "owner-supplied deterministic plan"}, // rejected by Validate, never reached
		{false, true, true, "fixture-preauthorized agentic plan"},
		{false, false, false, ""},
	}
	for _, c := range cases {
		approve, reason := seededPlanApproval(c.deterministic, c.fixture)
		if approve != c.approve || reason != c.reason {
			t.Fatalf("deterministic=%v fixture=%v => %v %q, want %v %q",
				c.deterministic, c.fixture, approve, reason, c.approve, c.reason)
		}
	}
}

// I115: Seed records the owner decision for a deterministic plan with the
// explicit reason; the run leaves the awaiting-approval state.
func TestSeedDeterministicPlanIsApproved(t *testing.T) {
	cfg, _ := fixture(t)
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	comp := &Composition{DB: db, Config: cfg, Verify: fixtureVerifyRuntime{image: "fixture"}}
	if err := comp.Seed(context.Background()); err != nil {
		t.Fatal(err)
	}
	run, err := db.GetRun(context.Background(), db, cfg.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if run.Status == string(orchestrator.RunAwaitingPlanApproval) {
		t.Fatalf("deterministic plan left awaiting approval")
	}
	var id, status, by, reason string
	if err := db.QueryRowContext(context.Background(), `SELECT id,status,decided_by,reason FROM approvals WHERE run_id=?`, cfg.RunID).Scan(&id, &status, &by, &reason); err != nil {
		t.Fatal(err)
	}
	if status != "approved" || by != "owner" || reason != "owner-supplied deterministic plan" {
		t.Fatalf("decision: status=%s by=%s reason=%q", status, by, reason)
	}
}

// I115: an agentic plan that cannot be produced records no owner decision at
// all; the fixture flag is the only path to an automatic approval.
func TestSeedAgenticWithoutFixtureRecordsNoApproval(t *testing.T) {
	cfg, _ := fixture(t)
	cfg.Plan = nil
	cfg.PlannerAgent, cfg.PlannerModel, cfg.PlanSchema = "plan", "vibe-fixture/plan", filepath.Join(cfg.Root, "plan.schema.json")
	cfg.FixturePreAuthorized = false
	if err := cfg.Validate(); err != nil {
		t.Fatalf("agentic config without fixture flag must be valid: %v", err)
	}
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	comp := &Composition{DB: db, Config: cfg}
	if err := comp.Seed(context.Background()); err == nil {
		t.Fatal("agentic seed without a planner unexpectedly succeeded")
	}
	var decided int
	if err := db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM approvals WHERE run_id=? AND status IN ('approved','rejected')`, cfg.RunID).Scan(&decided); err != nil {
		t.Fatal(err)
	}
	if decided != 0 {
		t.Fatalf("implicit owner decision recorded: %d", decided)
	}
}

// I115: pre-authorization is a fixture perimeter for agentic plans only.
func TestValidateRejectsFixturePreAuthorizationOnDeterministicPlan(t *testing.T) {
	cfg, _ := fixture(t)
	cfg.FixturePreAuthorized = true
	if err := cfg.Validate(); err == nil {
		t.Fatal("fixture pre-authorization accepted for a deterministic plan")
	}
}
