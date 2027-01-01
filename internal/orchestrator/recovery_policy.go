package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// RecoveryClass is the controller-owned failure class used to choose a
// bounded recovery action. Each class maps to at most one allowed strategy;
// ambiguous or uncertain failures never trigger automatic replanning.
type RecoveryClass string

const (
	RecoveryPlannerSchema         RecoveryClass = "planner_schema"
	RecoveryLongOutput            RecoveryClass = "long_output"
	RecoveryCompile               RecoveryClass = "compile"
	RecoveryFunctionalTests       RecoveryClass = "functional_tests"
	RecoveryAmbiguousReview       RecoveryClass = "ambiguous_review"
	RecoveryOversizedTask         RecoveryClass = "oversized_task"
	RecoveryScope                 RecoveryClass = "scope"
	RecoveryInfrastructure        RecoveryClass = "infrastructure"
	RecoveryUncertainProviderCall RecoveryClass = "uncertain_provider_call"
	RecoveryAmbiguousRequirements RecoveryClass = "ambiguous_requirements"
	RecoveryUnknown               RecoveryClass = "unknown"
)

// RecoveryAction is the bounded next step for a classified failure.
type RecoveryAction string

const (
	RecoveryRetryTargeted  RecoveryAction = "retry_targeted"
	RecoveryRepairTargeted RecoveryAction = "repair_targeted"
	RecoveryReplanSplit    RecoveryAction = "replan_split"
	RecoveryEscalateOwner  RecoveryAction = "escalate_owner"
	RecoveryStopQuarantine RecoveryAction = "stop_quarantine"
)

// Typed recovery causes. Callers wrap infrastructure/runtime errors with
// these sentinels so classification never depends on free-text parsing.
var (
	ErrPlannerSchema         = errors.New("orchestrator: planner schema rejected")
	ErrLongOutput            = errors.New("orchestrator: model output exceeded cap")
	ErrCompileCheck          = errors.New("orchestrator: compile check failed")
	ErrFunctionalTests       = errors.New("orchestrator: functional tests failed")
	ErrAmbiguousReview       = errors.New("orchestrator: ambiguous review verdict")
	ErrOversizedTask         = errors.New("orchestrator: task exceeds bounded turn")
	ErrScopeViolation        = errors.New("orchestrator: change outside task scope")
	ErrInfrastructure        = errors.New("orchestrator: infrastructure failure")
	ErrUncertainProviderCall = errors.New("orchestrator: uncertain provider call outcome")
	ErrAmbiguousRequirements = errors.New("orchestrator: requirements are ambiguous")
)

// ClassifyRecovery maps typed errors to one recovery class. Unknown errors
// fail closed as escalation, never as retryable infrastructure.
func ClassifyRecovery(err error) RecoveryClass {
	switch {
	case err == nil:
		return RecoveryUnknown
	case errors.Is(err, ErrUncertainProviderCall):
		return RecoveryUncertainProviderCall
	case errors.Is(err, ErrAmbiguousReview):
		return RecoveryAmbiguousReview
	case errors.Is(err, ErrAmbiguousRequirements):
		return RecoveryAmbiguousRequirements
	case errors.Is(err, ErrPlannerSchema):
		return RecoveryPlannerSchema
	case errors.Is(err, ErrLongOutput):
		return RecoveryLongOutput
	case errors.Is(err, ErrCompileCheck):
		return RecoveryCompile
	case errors.Is(err, ErrFunctionalTests):
		return RecoveryFunctionalTests
	case errors.Is(err, ErrOversizedTask):
		return RecoveryOversizedTask
	case errors.Is(err, ErrScopeViolation):
		return RecoveryScope
	case errors.Is(err, ErrInfrastructure):
		return RecoveryInfrastructure
	default:
		return RecoveryUnknown
	}
}

// RecoveryRequest is the bounded context available to the controller.
type RecoveryRequest struct {
	Class           RecoveryClass `json:"class"`
	TaskID          string        `json:"task_id,omitempty"`
	AttemptsUsed    int           `json:"attempts_used"`
	MaxAttempts     int           `json:"max_attempts"`
	ReplansUsed     int           `json:"replans_used"`
	MaxReplans      int           `json:"max_replans"`
	SplitConstraint string        `json:"split_constraint,omitempty"`
	EvidenceRef     string        `json:"evidence_ref,omitempty"`
}

// RecoveryDecision is the deterministic, traced recovery choice.
type RecoveryDecision struct {
	Class       RecoveryClass  `json:"class"`
	Action      RecoveryAction `json:"action"`
	Reason      string         `json:"reason"`
	Replan      bool           `json:"replan"`
	Stop        bool           `json:"stop"`
	Escalate    bool           `json:"escalate,omitempty"`
	Constraints []string       `json:"constraints,omitempty"`
	Trace       string         `json:"trace"`
}

// DecideRecovery enforces differentiated recovery. Every decision carries a
// deterministic trace; only an oversized task may request a controlled replan
// and only while the persisted replan budget allows it.
func DecideRecovery(req RecoveryRequest) (RecoveryDecision, error) {
	if req.MaxAttempts < 1 || req.AttemptsUsed < 0 || req.MaxReplans < 0 || req.ReplansUsed < 0 {
		return RecoveryDecision{}, errors.New("orchestrator: invalid recovery budget")
	}
	if req.ReplansUsed > req.MaxReplans {
		return RecoveryDecision{}, errors.New("orchestrator: replan budget exceeded")
	}
	dec := RecoveryDecision{Class: req.Class}
	finish := func(action RecoveryAction, reason string, stop, escalate, replan bool, constraints ...string) (RecoveryDecision, error) {
		dec.Action, dec.Reason, dec.Stop, dec.Escalate, dec.Replan = action, reason, stop, escalate, replan
		dec.Constraints = append(dec.Constraints, constraints...)
		dec.Trace = fmt.Sprintf("class=%s task=%s action=%s attempts=%d/%d replans=%d/%d stop=%t escalate=%t replan=%t reason=%s evidence=%s",
			req.Class, req.TaskID, action, req.AttemptsUsed, req.MaxAttempts, req.ReplansUsed, req.MaxReplans, stop, escalate, replan, reason, req.EvidenceRef)
		return dec, nil
	}
	attemptsLeft := req.AttemptsUsed < req.MaxAttempts
	switch req.Class {
	case RecoveryUncertainProviderCall:
		return finish(RecoveryStopQuarantine, "uncertain_provider_call_never_retried", true, false, false, "preserve_unknown_exposure")
	case RecoveryAmbiguousReview, RecoveryAmbiguousRequirements, RecoveryUnknown:
		return finish(RecoveryEscalateOwner, "ambiguous_outcome_requires_owner", true, true, false, "no_automatic_replan")
	case RecoveryInfrastructure:
		if attemptsLeft {
			return finish(RecoveryRetryTargeted, "bounded_infrastructure_retry", false, false, false, "same_attempt_scope")
		}
		return finish(RecoveryEscalateOwner, "infrastructure_attempts_exhausted", true, true, false)
	case RecoveryPlannerSchema:
		if attemptsLeft {
			return finish(RecoveryRetryTargeted, "correct_planner_schema_response", false, false, false, "schema_only_correction")
		}
		return finish(RecoveryEscalateOwner, "planner_schema_attempts_exhausted", true, true, false)
	case RecoveryLongOutput:
		if attemptsLeft {
			return finish(RecoveryRetryTargeted, "compact_bounded_stage_output", false, false, false, "preserve_requirements_and_scope")
		}
		return finish(RecoveryEscalateOwner, "long_output_attempts_exhausted", true, true, false)
	case RecoveryCompile:
		if attemptsLeft {
			return finish(RecoveryRepairTargeted, "targeted_compile_repair", false, false, false, "expected_files_only")
		}
		return finish(RecoveryEscalateOwner, "compile_attempts_exhausted", true, true, false)
	case RecoveryFunctionalTests:
		if attemptsLeft {
			return finish(RecoveryRepairTargeted, "targeted_functional_test_repair", false, false, false, "expected_files_only", "require_observed_proof")
		}
		return finish(RecoveryEscalateOwner, "functional_test_attempts_exhausted", true, true, false)
	case RecoveryScope:
		if attemptsLeft {
			return finish(RecoveryRepairTargeted, "scope_rework_inside_expected_files", false, false, false, "expected_files_only")
		}
		return finish(RecoveryEscalateOwner, "scope_attempts_exhausted", true, true, false)
	case RecoveryOversizedTask:
		constraint := strings.TrimSpace(req.SplitConstraint)
		if req.ReplansUsed >= req.MaxReplans {
			return finish(RecoveryEscalateOwner, "replan_budget_exhausted", true, true, false, "preserve_requirements_and_completed_work")
		}
		constraints := []string{"split_oversized_task", "preserve_requirements_and_completed_work"}
		if constraint != "" {
			constraints = append(constraints, constraint)
		}
		return finish(RecoveryReplanSplit, "oversized_task_requires_bounded_split_replan", false, false, true, constraints...)
	default:
		return finish(RecoveryEscalateOwner, "unclassified_recovery_class", true, true, false)
	}
}

// RecoveryDecisionFor classifies a typed error and returns its bounded
// decision without persistence. Free text is never inspected.
func RecoveryDecisionFor(err error, req RecoveryRequest) (RecoveryDecision, error) {
	req.Class = ClassifyRecovery(err)
	return DecideRecovery(req)
}

// RecordRecoveryDecision persists one reconstructible recovery decision audit
// event. It never executes an action or bypasses budget/quarantine authority.
func RecordRecoveryDecision(ctx context.Context, db *storage.DB, runID, taskID, corrID string, cause error, req RecoveryRequest) (RecoveryDecision, error) {
	dec, err := RecoveryDecisionFor(cause, req)
	if err != nil {
		return RecoveryDecision{}, err
	}
	payload, err := json.Marshal(dec)
	if err != nil {
		return RecoveryDecision{}, err
	}
	if err := db.AppendEvent(ctx, db, runID, taskID, "execution.recovery_decision", ActorOrchestrator, string(payload), corrID); err != nil {
		return RecoveryDecision{}, err
	}
	return dec, nil
}
