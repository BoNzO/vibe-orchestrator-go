package orchestrator

import (
	"context"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

// I104: the fingerprint is stable for one configuration and distinct for
// any material change.
func TestConfigFingerprintIsStableAndDistinct(t *testing.T) {
	base := LoopConfig{
		ArchitectAgent: "architect", ArchitectModel: "m/plan",
		DeveloperAgent: "developer", DeveloperModel: "m/build",
		ReviewerAgent: "reviewer", ReviewerModel: "m/review", ReviewerEnabled: true,
		MaxAttempts: 2, MaxReplans: 1, GateCommand: []string{"./scripts/check"},
	}
	fp := ConfigFingerprint(base)
	if fp == "" || len(fp) != 64 {
		t.Fatalf("fingerprint = %q", fp)
	}
	if again := ConfigFingerprint(base); again != fp {
		t.Fatalf("fingerprint not stable: %q vs %q", again, fp)
	}
	changed := base
	changed.DeveloperModel = "m/other"
	if changedFP := ConfigFingerprint(changed); changedFP == fp {
		t.Fatal("a different model must change the fingerprint")
	}
	budget := base
	budget.MaxAttempts = 3
	if budgetFP := ConfigFingerprint(budget); budgetFP == fp {
		t.Fatal("a different attempt budget must change the fingerprint")
	}
}

// I104: the manifest cites the configuration and the frozen criteria
// digest; a run without recorded metadata declares the gap.
func TestDeliveryManifestCarriesFingerprintAndCriteriaDigest(t *testing.T) {
	ctx := context.Background()
	db, journal := deliveryFixture(t)
	m, err := BuildDeliveryManifest(ctx, db, journal, "run-m")
	if err != nil {
		t.Fatal(err)
	}
	if m.ConfigFingerprint != "" || !hasReason(m.Incomplete, "config_fingerprint_missing") {
		t.Fatalf("missing fingerprint not declared: %+v", m.Incomplete)
	}
	plan := contracts.Plan{SchemaVersion: contracts.SchemaVersion,
		Requirements: []contracts.Requirement{{ID: "FR-01", Text: "x", AcceptanceCriteria: "done"}},
		Tasks: []contracts.PlanTask{{ID: "t1", Title: "t", Description: "d",
			AcceptanceCriteria: []string{"gate green"}, Verification: []string{"go version"}}}}
	if err := db.CreatePlanVersion(ctx, db, "pv-1", "run-m", 1, plan); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateTasks(ctx, db, "run-m", "pv-1", "pending", plan.Tasks); err != nil {
		t.Fatal(err)
	}
	if err := RecordRunConfig(ctx, db, "run-m", strings.Repeat("a", 64), ActorOrchestrator, "c"); err != nil {
		t.Fatal(err)
	}
	m, err = BuildDeliveryManifest(ctx, db, journal, "run-m")
	if err != nil {
		t.Fatal(err)
	}
	if m.ConfigFingerprint != strings.Repeat("a", 64) {
		t.Fatalf("fingerprint not cited: %q", m.ConfigFingerprint)
	}
	if m.CriteriaDigest == "" {
		t.Fatal("criteria digest missing")
	}
	if hasReason(m.Incomplete, "config_fingerprint_missing") {
		t.Fatalf("recorded fingerprint still declared missing: %v", m.Incomplete)
	}
}

func hasReason(reasons []string, want string) bool {
	for _, r := range reasons {
		if r == want {
			return true
		}
	}
	return false
}
