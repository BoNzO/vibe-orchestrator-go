package orchestrator

import (
	"fmt"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/traceability"
)

// ApprovalInput is everything the orchestrator needs to decide whether a
// task may become approved. Every field is produced by independent
// verification (gate runner, diff validation, reviewers), never by the
// developer agent under review.
type ApprovalInput struct {
	GatePassed       bool
	GateEvidence     string
	XVerdict         contracts.Verdict
	CriticalFindings int
	RequirementIDs   []string
	Evidence         map[string]string
	// Functional is optional independent traceability evidence. When present,
	// incomplete requirement-to-proof coverage blocks approval.
	Functional *traceability.Matrix
}

// CanApproveTask enforces the release invariant: no task becomes approved
// without a green gate, an X APPROVE verdict, requirement evidence for
// every mapped requirement, and zero critical findings.
func CanApproveTask(in ApprovalInput) error {
	if !in.GatePassed {
		return fmt.Errorf("orchestrator: gate did not pass (%s)", in.GateEvidence)
	}
	if in.XVerdict != contracts.VerdictApprove {
		return fmt.Errorf("orchestrator: X verdict is %s, need APPROVE", in.XVerdict)
	}
	if in.CriticalFindings > 0 {
		return fmt.Errorf("orchestrator: %d critical findings block approval", in.CriticalFindings)
	}
	for _, id := range in.RequirementIDs {
		ev, ok := in.Evidence[id]
		if !ok || ev == "" {
			return fmt.Errorf("orchestrator: missing evidence for requirement %s", id)
		}
	}
	if in.Functional != nil && !in.Functional.Complete {
		return fmt.Errorf("orchestrator: functional coverage incomplete: %w", in.Functional.RequireComplete())
	}
	return nil
}

// Usage is the consumed budget so far, derived from persisted rows.
type Usage struct {
	Attempts int
	Replans  int
	WallSecs int64
}

// Limits bounds one run. Persisted MaxReplans follows config
// semantics, where zero forbids replanning.
type Limits struct {
	MaxAttempts        int
	MaxReplans         int
	MaxWallSeconds     int64
	MaxInputTokens     int64
	MaxOutputTokens    int64
	MaxCostUSD         float64
	RecoveryReserveUSD float64
	WallSemantics      string
}
