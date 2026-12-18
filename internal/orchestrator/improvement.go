package orchestrator

import (
	"errors"
	"fmt"
	"strings"
)

const (
	ImprovementProposed    = "proposed"
	ImprovementAgreed      = "agreed"
	ImprovementImplemented = "implemented"
	ImprovementVerified    = "verified"
	ImprovementRejected    = "rejected"
)

var (
	ErrImprovementTransition = errors.New("orchestrator: invalid improvement proposal transition")
	ErrImprovementAuthority  = errors.New("orchestrator: only the owner may authorize harness/policy changes")
	ErrImprovementEvidence   = errors.New("orchestrator: failing-before and passing-after evidence required")
)

// ImprovementProposal is a traceable owner-reviewed fix proposal derived from
// recorded failures. It is separate from run completion and never changes
// trusted policy by itself.
type ImprovementProposal struct {
	ID                string   `json:"id"`
	FailureRefs       []string `json:"failure_refs"`
	SuspectedCause    string   `json:"suspected_cause"`
	Hypothesis        bool     `json:"hypothesis"`
	AffectedInvariant string   `json:"affected_invariant"`
	ProposedControl   string   `json:"proposed_control"`
	RegressionCase    string   `json:"regression_case"`
	Status            string   `json:"status"`
	OwnerDecision     string   `json:"owner_decision,omitempty"`
	OwnerActor        string   `json:"owner_actor,omitempty"`
	CreatedBy         string   `json:"created_by"`
	FailingBeforeRef  string   `json:"failing_before_ref,omitempty"`
	PassingAfterRef   string   `json:"passing_after_ref,omitempty"`
	FullRegressionRef string   `json:"full_regression_ref,omitempty"`
	PolicyHashBefore  string   `json:"policy_hash_before,omitempty"`
	PolicyHashAfter   string   `json:"policy_hash_after,omitempty"`
}

// ProposeImprovement creates a proposed record from recurring failure refs.
// The creator's actor is recorded but never grants approval.
func ProposeImprovement(id, actor string, failureRefs []string, suspectedCause string, hypothesis bool, invariant, control, regressionCase string) (ImprovementProposal, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(actor) == "" || len(failureRefs) == 0 {
		return ImprovementProposal{}, fmt.Errorf("%w: id, actor and failure refs required", ErrImprovementTransition)
	}
	if strings.TrimSpace(invariant) == "" || strings.TrimSpace(control) == "" || strings.TrimSpace(regressionCase) == "" {
		return ImprovementProposal{}, fmt.Errorf("%w: invariant, control and regression case required", ErrImprovementTransition)
	}
	return ImprovementProposal{
		ID: id, FailureRefs: append([]string(nil), failureRefs...), SuspectedCause: suspectedCause, Hypothesis: hypothesis,
		AffectedInvariant: invariant, ProposedControl: control, RegressionCase: regressionCase,
		Status: ImprovementProposed, CreatedBy: actor,
	}, nil
}

// DecideImprovement records an owner review. Agents, including the proposer,
// cannot approve or alter the trusted policy.
func (p *ImprovementProposal) DecideImprovement(actor, decision, policyHashBefore string) error {
	if actor != "owner" {
		return fmt.Errorf("%w: actor %q", ErrImprovementAuthority, actor)
	}
	if p.Status != ImprovementProposed {
		return fmt.Errorf("%w: status %s", ErrImprovementTransition, p.Status)
	}
	switch decision {
	case "approved":
		p.Status = ImprovementAgreed
		p.OwnerDecision = decision
		p.PolicyHashBefore = policyHashBefore
	case "rejected":
		p.Status = ImprovementRejected
		p.OwnerDecision = decision
	default:
		return fmt.Errorf("%w: decision %q", ErrImprovementTransition, decision)
	}
	p.OwnerActor = actor
	return nil
}

// ImplementImprovement requires prior owner approval and recorded
// failing-before/passing-after references. A new policy digest is recorded.
func (p *ImprovementProposal) ImplementImprovement(actor, failingBeforeRef, passingAfterRef, policyHashAfter string) error {
	if actor != "owner" {
		return fmt.Errorf("%w: actor %q", ErrImprovementAuthority, actor)
	}
	if p.Status != ImprovementAgreed || p.OwnerDecision != "approved" {
		return fmt.Errorf("%w: status %s decision %q", ErrImprovementTransition, p.Status, p.OwnerDecision)
	}
	if strings.TrimSpace(failingBeforeRef) == "" || strings.TrimSpace(passingAfterRef) == "" {
		return ErrImprovementEvidence
	}
	if strings.TrimSpace(policyHashAfter) == "" || policyHashAfter == p.PolicyHashBefore {
		return fmt.Errorf("%w: policy change digest missing or unchanged", ErrImprovementEvidence)
	}
	p.FailingBeforeRef = failingBeforeRef
	p.PassingAfterRef = passingAfterRef
	p.PolicyHashAfter = policyHashAfter
	p.Status = ImprovementImplemented
	return nil
}

// VerifyImprovement records the full regression result separately from
// implementation status.
func (p *ImprovementProposal) VerifyImprovement(fullRegressionRef string) error {
	if p.Status != ImprovementImplemented {
		return fmt.Errorf("%w: status %s", ErrImprovementTransition, p.Status)
	}
	if strings.TrimSpace(fullRegressionRef) == "" {
		return fmt.Errorf("%w: full regression ref required", ErrImprovementEvidence)
	}
	p.FullRegressionRef = fullRegressionRef
	p.Status = ImprovementVerified
	return nil
}
