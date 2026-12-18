package orchestrator

import (
	"errors"
	"testing"
)

func TestImprovementProposalLifecycleAndAuthority(t *testing.T) {
	p, err := ProposeImprovement("imp-1", "agent-developer", []string{"event-1", "event-2"}, "repeated missing check", true, "I6", "add deterministic check", "TestRegression")
	if err != nil {
		t.Fatal(err)
	}
	if p.Status != ImprovementProposed || !p.Hypothesis || len(p.FailureRefs) != 2 {
		t.Fatalf("proposal = %+v", p)
	}
	if err := p.DecideImprovement("agent-developer", "approved", "pol-old"); !errors.Is(err, ErrImprovementAuthority) {
		t.Fatalf("agent self-approval accepted: %v", err)
	}
	if p.Status != ImprovementProposed {
		t.Fatal("failed approval changed status")
	}
	if err := p.ImplementImprovement("owner", "before", "after", "pol-new"); !errors.Is(err, ErrImprovementTransition) {
		t.Fatalf("unapproved proposal implemented: %v", err)
	}
	if err := p.DecideImprovement("owner", "approved", "pol-old"); err != nil {
		t.Fatal(err)
	}
	if p.Status != ImprovementAgreed || p.OwnerDecision != "approved" || p.OwnerActor != "owner" {
		t.Fatalf("agreed state wrong: %+v", p)
	}
	if err := p.ImplementImprovement("owner", "", "after", "pol-new"); !errors.Is(err, ErrImprovementEvidence) {
		t.Fatalf("missing failing-before accepted: %v", err)
	}
	if err := p.ImplementImprovement("owner", "before", "after", "pol-new"); err != nil {
		t.Fatal(err)
	}
	if p.Status != ImprovementImplemented || p.PolicyHashBefore == p.PolicyHashAfter {
		t.Fatalf("implemented state wrong: %+v", p)
	}
	if err := p.VerifyImprovement(""); !errors.Is(err, ErrImprovementEvidence) {
		t.Fatalf("missing full regression accepted: %v", err)
	}
	if err := p.VerifyImprovement("full-check-log"); err != nil {
		t.Fatal(err)
	}
	if p.Status != ImprovementVerified || p.FullRegressionRef != "full-check-log" {
		t.Fatalf("verified state wrong: %+v", p)
	}
	if err := p.VerifyImprovement("again"); !errors.Is(err, ErrImprovementTransition) {
		t.Fatalf("repeat verify not refused: %v", err)
	}
}

func TestImprovementProposalRejectAndValidation(t *testing.T) {
	if _, err := ProposeImprovement("", "a", nil, "", false, "", "", ""); err == nil {
		t.Fatal("invalid proposal accepted")
	}
	p, _ := ProposeImprovement("imp-2", "agent", []string{"e"}, "cause", false, "I1", "control", "TestX")
	if err := p.DecideImprovement("owner", "rejected", ""); err != nil {
		t.Fatal(err)
	}
	if p.Status != ImprovementRejected {
		t.Fatalf("status = %s", p.Status)
	}
	if err := p.DecideImprovement("owner", "approved", "h"); !errors.Is(err, ErrImprovementTransition) {
		t.Fatalf("rejected proposal reopened: %v", err)
	}
}
