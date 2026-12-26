package m5sim_test

import (
	"context"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/m5sim"
)

func TestHermeticFifteenSlotSimulationAndFaultMatrix(t *testing.T) {
	res, err := m5sim.Run(context.Background(), m5sim.Options{
		Dir: t.TempDir(), RecipesRoot: "../../verification-recipes",
		GlobalCapUSD: 5.0, PerRunCapUSD: 1.0, CallCostUSD: 0.05,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Log(res.Summary())
	if res.Verdict != "SIMULATION_GO" {
		t.Fatalf("nominal simulation verdict = %s: %s", res.Verdict, res.Summary())
	}
	if res.Completed != 15 || res.Executions != 15 || res.Unknown != 0 || res.Expected != 0 || res.Quarantine != 0 || res.Incidents != 0 || !res.Coherent {
		t.Fatalf("nominal simulation incoherent: %+v", res)
	}
	if res.ProviderCallsReal != 0 || res.TotalCostUSD <= 0 || res.TotalCostUSD > 5.0 {
		t.Fatalf("cost/provider accounting: %+v", res)
	}
	staged := 0
	for _, s := range res.Slots {
		if s.Status != "completed" || !s.PlanApproved || s.ReviewVerdict != "APPROVE" || !s.Delivered || s.Calls != 1 || s.ExecutionID == "" {
			t.Fatalf("slot not complete: %+v", s)
		}
		if s.StagedPlan {
			staged++
		}
	}
	if staged != 3 {
		t.Fatalf("staged fallback slots = %d, want 3", staged)
	}
	wantFaults := []string{
		"planner_oversized_staged",
		"incomplete_scope_and_rework_exhausted",
		"positive_review_repair_binding_delivery",
		"stream_reset_timeout_attach_restart",
		"cross_domain_relay_history_vm",
		"cap_concurrency_disk_rollback",
		"eligible_and_unauthorized_replicas",
		"manifest_verdict_coherent",
	}
	if len(res.Faults) != len(wantFaults) {
		t.Fatalf("fault scenarios = %d, want %d", len(res.Faults), len(wantFaults))
	}
	for _, name := range wantFaults {
		fr, ok := res.Faults[name]
		if !ok {
			t.Fatalf("missing fault scenario %s", name)
		}
		if !fr.Pass {
			t.Fatalf("fault scenario %s failed: expected=%s detail=%s", name, fr.Expected, fr.Detail)
		}
	}
}
