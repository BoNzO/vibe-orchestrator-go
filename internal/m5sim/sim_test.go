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
	staged, reworks, repairs, recipes := 0, 0, 0, 0
	for _, s := range res.Slots {
		if s.Status != "completed" || !s.PlanApproved || s.ReviewVerdict != "APPROVE" || !s.Delivered || s.Calls != 1 || s.ExecutionID == "" || s.CostUSD != 0.05 || s.CandidateDigest == "" || s.OutputDigest == "" || s.CandidateDigest == s.OutputDigest || s.DeliveryDigest == "" {
			t.Fatalf("slot not complete/bound: %+v", s)
		}
		if s.StagedPlan {
			staged++
		}
		reworks += s.Reworks
		repairs += s.RunScopeRepairs
		if s.Slot == 4 {
			if !s.RunScopeRepaired || s.RunScopeEvents < 4 || s.RunScopeRepairs != 1 {
				t.Fatalf("slot 4 repair evidence missing: %+v", s)
			}
		} else if s.RunScopeRepairs != 0 || !s.RunScopeRepaired || s.RunScopeEvents == 0 {
			t.Fatalf("non-repair slot unexpected repair state: %+v", s)
		}
		if s.RecipeApplied {
			recipes++
		}
	}
	if staged != 3 || reworks < 1 || repairs != 1 || recipes != 15 {
		t.Fatalf("coverage staged=%d reworks=%d repairs=%d recipes=%d", staged, reworks, repairs, recipes)
	}
	if res.Fidelity == "" || len(res.Limits) == 0 || res.NegativeControls != 16 {
		t.Fatalf("fidelity/negative controls: %+v", res)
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
		"quota_headroom_admission_and_replica",
		"negative_missing_candidate",
		"negative_altered_candidate",
		"negative_altered_output",
		"negative_missing_output",
		"negative_binding_mismatch",
		"negative_review_rework",
		"negative_approval_without_evidence",
		"negative_plan_decision_rejected",
		"negative_repair_failed",
		"negative_repair_missing",
		"negative_failed_verification",
		"negative_unknown_cost_completion",
		"negative_failed_delivery_not_completed",
		"negative_unresolved_incident",
		"negative_wrong_recipe",
		"negative_real_failure_no_go",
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
