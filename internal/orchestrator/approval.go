package orchestrator

import (
	"fmt"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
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
	return nil
}

// Limits bounds one run. CheckUsage treats zero as unset; persisted
// MaxReplans follows config semantics, where zero forbids replanning.
type Limits struct {
	MaxAttempts    int
	MaxReplans     int
	MaxWallSeconds int64
}

// Usage is the consumed budget so far.
type Usage struct {
	Attempts  int
	Replans   int
	WallSecs  int64
	HasTokens bool
	HasCost   bool
}

// CheckUsage rejects work that already exhausted a configured limit.
func CheckUsage(l Limits, u Usage) error {
	if l.MaxAttempts > 0 && u.Attempts >= l.MaxAttempts {
		return fmt.Errorf("orchestrator: attempt budget exhausted (%d/%d)", u.Attempts, l.MaxAttempts)
	}
	if l.MaxReplans > 0 && u.Replans >= l.MaxReplans {
		return fmt.Errorf("orchestrator: replan budget exhausted (%d/%d)", u.Replans, l.MaxReplans)
	}
	if l.MaxWallSeconds > 0 && u.WallSecs >= l.MaxWallSeconds {
		return fmt.Errorf("orchestrator: wall-time budget exhausted (%ds/%ds)", u.WallSecs, l.MaxWallSeconds)
	}
	return nil
}
