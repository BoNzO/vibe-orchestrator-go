package orchestrator_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
)

func TestRecoveryClassifiesTypedFailuresWithoutTextInspection(t *testing.T) {
	cases := []struct {
		err  error
		want orchestrator.RecoveryClass
	}{
		{fmt.Errorf("wrapped: %w", orchestrator.ErrPlannerSchema), orchestrator.RecoveryPlannerSchema},
		{orchestrator.ErrLongOutput, orchestrator.RecoveryLongOutput},
		{orchestrator.ErrCompileCheck, orchestrator.RecoveryCompile},
		{orchestrator.ErrFunctionalTests, orchestrator.RecoveryFunctionalTests},
		{orchestrator.ErrAmbiguousReview, orchestrator.RecoveryAmbiguousReview},
		{orchestrator.ErrOversizedTask, orchestrator.RecoveryOversizedTask},
		{orchestrator.ErrScopeViolation, orchestrator.RecoveryScope},
		{orchestrator.ErrInfrastructure, orchestrator.RecoveryInfrastructure},
		{orchestrator.ErrUncertainProviderCall, orchestrator.RecoveryUncertainProviderCall},
		{orchestrator.ErrAmbiguousRequirements, orchestrator.RecoveryAmbiguousRequirements},
		{errors.New("planner schema rejected by text only"), orchestrator.RecoveryUnknown},
		{nil, orchestrator.RecoveryUnknown},
	}
	for _, tc := range cases {
		if got := orchestrator.ClassifyRecovery(tc.err); got != tc.want {
			t.Fatalf("ClassifyRecovery(%v) = %s, want %s", tc.err, got, tc.want)
		}
	}
}

func TestRecoveryDifferentiatesClassesWithControlledTracedReplanning(t *testing.T) {
	base := orchestrator.RecoveryRequest{TaskID: "T-01", AttemptsUsed: 0, MaxAttempts: 3, ReplansUsed: 0, MaxReplans: 1, EvidenceRef: "ev-1"}
	cases := []struct {
		class      orchestrator.RecoveryClass
		action     orchestrator.RecoveryAction
		replan     bool
		stop       bool
		escalate   bool
		constraint string
	}{
		{orchestrator.RecoveryPlannerSchema, orchestrator.RecoveryRetryTargeted, false, false, false, "schema_only_correction"},
		{orchestrator.RecoveryLongOutput, orchestrator.RecoveryRetryTargeted, false, false, false, "preserve_requirements_and_scope"},
		{orchestrator.RecoveryCompile, orchestrator.RecoveryRepairTargeted, false, false, false, "expected_files_only"},
		{orchestrator.RecoveryFunctionalTests, orchestrator.RecoveryRepairTargeted, false, false, false, "require_observed_proof"},
		{orchestrator.RecoveryAmbiguousReview, orchestrator.RecoveryEscalateOwner, false, true, true, "no_automatic_replan"},
		{orchestrator.RecoveryOversizedTask, orchestrator.RecoveryReplanSplit, true, false, false, "split_oversized_task"},
		{orchestrator.RecoveryScope, orchestrator.RecoveryRepairTargeted, false, false, false, "expected_files_only"},
		{orchestrator.RecoveryInfrastructure, orchestrator.RecoveryRetryTargeted, false, false, false, "same_attempt_scope"},
		{orchestrator.RecoveryUncertainProviderCall, orchestrator.RecoveryStopQuarantine, false, true, false, "preserve_unknown_exposure"},
		{orchestrator.RecoveryAmbiguousRequirements, orchestrator.RecoveryEscalateOwner, false, true, true, "no_automatic_replan"},
	}
	for _, tc := range cases {
		req := base
		req.Class = tc.class
		dec, err := orchestrator.DecideRecovery(req)
		if err != nil {
			t.Fatalf("%s: %v", tc.class, err)
		}
		if dec.Action != tc.action || dec.Replan != tc.replan || dec.Stop != tc.stop || dec.Escalate != tc.escalate {
			t.Fatalf("%s decision = %+v", tc.class, dec)
		}
		if !strings.Contains(dec.Trace, "class="+string(tc.class)) || !strings.Contains(dec.Trace, "evidence=ev-1") {
			t.Fatalf("%s missing trace: %s", tc.class, dec.Trace)
		}
		found := false
		for _, c := range dec.Constraints {
			if c == tc.constraint {
				found = true
			}
		}
		if !found {
			t.Fatalf("%s missing constraint %q: %v", tc.class, tc.constraint, dec.Constraints)
		}
	}
}

func TestRecoveryUncertaintyAndBudgetsStopOrEscalate(t *testing.T) {
	// Uncertain provider calls never retry or replan, even with full budgets.
	uncertain := orchestrator.RecoveryRequest{Class: orchestrator.RecoveryUncertainProviderCall, TaskID: "T-01", MaxAttempts: 5, MaxReplans: 5}
	dec, err := orchestrator.DecideRecovery(uncertain)
	if err != nil {
		t.Fatal(err)
	}
	if dec.Action != orchestrator.RecoveryStopQuarantine || !dec.Stop || dec.Replan {
		t.Fatalf("uncertain call was recoverable: %+v", dec)
	}
	// Oversized task replan is refused at the persisted budget cap.
	atCap := orchestrator.RecoveryRequest{Class: orchestrator.RecoveryOversizedTask, TaskID: "T-01", MaxAttempts: 3, MaxReplans: 1, ReplansUsed: 1}
	dec, err = orchestrator.DecideRecovery(atCap)
	if err != nil {
		t.Fatal(err)
	}
	if dec.Action != orchestrator.RecoveryEscalateOwner || !dec.Stop || dec.Replan {
		t.Fatalf("oversized task bypassed replan cap: %+v", dec)
	}
	// Exhausted implementation attempts escalate instead of retrying forever.
	exhausted := orchestrator.RecoveryRequest{Class: orchestrator.RecoveryCompile, TaskID: "T-01", AttemptsUsed: 3, MaxAttempts: 3, MaxReplans: 2}
	dec, err = orchestrator.DecideRecovery(exhausted)
	if err != nil {
		t.Fatal(err)
	}
	if dec.Action != orchestrator.RecoveryEscalateOwner || !dec.Stop || dec.Replan || !dec.Escalate {
		t.Fatalf("exhausted attempts did not escalate: %+v", dec)
	}
	if _, err := orchestrator.DecideRecovery(orchestrator.RecoveryRequest{Class: orchestrator.RecoveryCompile, MaxAttempts: 0}); err == nil {
		t.Fatal("invalid budget accepted")
	}
	if _, err := orchestrator.DecideRecovery(orchestrator.RecoveryRequest{Class: orchestrator.RecoveryOversizedTask, MaxAttempts: 1, MaxReplans: 1, ReplansUsed: 2}); err == nil {
		t.Fatal("replan budget overflow accepted")
	}
}
