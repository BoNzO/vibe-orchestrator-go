package orchestrator_test

import (
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/traceability"
)

func TestApprovalRequiresIndependentFunctionalCoverage(t *testing.T) {
	base := orchestrator.ApprovalInput{
		GatePassed: true, GateEvidence: "green", XVerdict: contracts.VerdictApprove,
		RequirementIDs: []string{"FR-01"}, Evidence: map[string]string{"FR-01": "observed"},
	}
	if err := orchestrator.CanApproveTask(base); err != nil {
		t.Fatalf("baseline approval refused: %v", err)
	}
	missing := traceability.Matrix{Complete: false, Findings: []traceability.Finding{{RequirementID: "FR-01", Kind: traceability.MissingProof, Detail: "no observation"}}}
	base.Functional = &missing
	if err := orchestrator.CanApproveTask(base); err == nil {
		t.Fatal("approval accepted incomplete functional coverage")
	}
	complete := traceability.Matrix{Complete: true}
	base.Functional = &complete
	if err := orchestrator.CanApproveTask(base); err != nil {
		t.Fatalf("complete functional coverage refused: %v", err)
	}
}
