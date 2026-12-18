package orchestrator

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/BoNzO/vibe-boilerplate-go/internal/logging"
)

const (
	RepairActionRetry  = "retry"
	RepairActionStop   = "stop"
	RepairActionReplan = "replan"
	RepairActionOwner  = "owner"
	RepairNoProgress   = "REPAIR_NO_PROGRESS"
)

// FailureRecord is the normalized, redacted description of one failure.
// Diagnostic is sanitized before fingerprinting; raw evidence stays separate.
type FailureRecord struct {
	Class            FailureClass `json:"class"`
	Category         string       `json:"category"`
	Check            string       `json:"check"`
	Diagnostic       string       `json:"diagnostic"`
	ExitCode         *int         `json:"exit_code,omitempty"`
	SourceHash       string       `json:"source_hash"`
	EnvIdentity      string       `json:"env_identity"`
	ContractIdentity string       `json:"contract_identity"`
}

// AttemptOutcome carries the deterministic progress observation for one
// attempt. Source hashes and exit codes are material conditions, not proof of
// progress or novelty.
type AttemptOutcome struct {
	Failure       FailureRecord
	StrategyID    string
	FailedChecks  []string
	PassingChecks []string
	SourceHash    string
	ExitCode      int
	Observed      bool
}

// RetryAttempt is the proposed next automatic retry action.
type RetryAttempt struct {
	StrategyID            string
	PreviousStrategyID    string
	Rationale             string
	InfraAttempts         int
	BudgetBefore          int
	BudgetAfter           int
	DeadlineBefore        time.Time
	DeadlineAfter         time.Time
	OwnerAuthorizedBudget bool
}

// RetryPolicy bounds transient retries without importing any fixed repair
// count from another product.
type RetryPolicy struct {
	MaxInfraRetries int
	BaseBackoff     time.Duration
	MaxBackoff      time.Duration
}

// RepairDecision is the deterministic result of the retry/no-progress gate.
type RepairDecision struct {
	Action   string        `json:"action"`
	Reason   string        `json:"reason"`
	Backoff  time.Duration `json:"backoff,omitempty"`
	Stopped  bool          `json:"stopped"`
	Escalate bool          `json:"escalate,omitempty"`
}

func normalizeDiagnostic(s string) string {
	s = logging.Redact(s)
	var b strings.Builder
	space := false
	for _, r := range strings.ToLower(s) {
		if unicode.IsSpace(r) {
			space = true
			continue
		}
		if space && b.Len() > 0 {
			b.WriteByte(' ')
		}
		space = false
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}

// NormalizeSymptom returns the redacted, whitespace-normalized diagnostic
// signature. It never includes a source hash.
func NormalizeSymptom(s string) string { return normalizeDiagnostic(s) }

// SymptomFingerprint normalizes category, failed check and diagnostic. Exit
// code is excluded so a different exit code alone cannot hide a repeated
// symptom; material identities are kept separate.
func SymptomFingerprint(r FailureRecord) string {
	parts := []string{strings.ToLower(strings.TrimSpace(r.Category)), strings.TrimSpace(r.Check), normalizeDiagnostic(r.Diagnostic)}
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(sum[:])
}

// Recurrence is the result of comparing two failures. Ambiguous means the
// failure classification or diagnostic is missing and must be escalated.
type Recurrence struct {
	Recurring bool `json:"recurring"`
	Ambiguous bool `json:"ambiguous"`
	SameEnv   bool `json:"same_env"`
}

// ClassifyRecurrence compares normalized symptoms across attempts. Same
// exit code alone is not recurrence, and a changed source hash does not make
// an otherwise identical symptom novel. A changed environment or contract is
// not equivalent conditions.
func ClassifyRecurrence(prev, next FailureRecord) Recurrence {
	if prev.Class == "" || next.Class == "" || next.Class == FailureUnknown ||
		strings.TrimSpace(prev.Category) == "" || strings.TrimSpace(next.Category) == "" ||
		normalizeDiagnostic(prev.Diagnostic) == "" || normalizeDiagnostic(next.Diagnostic) == "" {
		return Recurrence{Ambiguous: true}
	}
	sameEnv := strings.TrimSpace(prev.EnvIdentity) != "" && prev.EnvIdentity == next.EnvIdentity &&
		strings.TrimSpace(prev.ContractIdentity) != "" && prev.ContractIdentity == next.ContractIdentity
	return Recurrence{
		Recurring: SymptomFingerprint(prev) == SymptomFingerprint(next) && prev.Check == next.Check,
		SameEnv:   sameEnv,
	}
}

// ObserveProgress compares only deterministic check evidence. Changed source
// hash or exit code alone is never progress; an unobserved/uncertain attempt
// is never proof of progress.
func ObserveProgress(prev, next AttemptOutcome) (progress bool, observed bool) {
	if !prev.Observed || !next.Observed {
		return false, false
	}
	before, after := map[string]bool{}, map[string]bool{}
	for _, c := range prev.FailedChecks {
		before[c] = true
	}
	for _, c := range next.FailedChecks {
		after[c] = true
	}
	for c := range after {
		if before[c] {
			continue
		}
		// A new failure means progress is not established.
		return false, true
	}
	if len(after) < len(before) {
		return true, true
	}
	passBefore, passAfter := map[string]bool{}, map[string]bool{}
	for _, c := range prev.PassingChecks {
		passBefore[c] = true
	}
	for _, c := range next.PassingChecks {
		passAfter[c] = true
	}
	for c := range passAfter {
		if !passBefore[c] {
			return true, true
		}
	}
	return false, true
}

// AuthorizeRetry enforces failure-aware retry: integrity failures stop,
// transient failures retry only within bound with backoff, ambiguous or
// no-progress recurring implementation failures stop/escalate, and any budget
// increase must be owner-authorized while silent reductions are refused.
func AuthorizeRetry(history []AttemptOutcome, proposed RetryAttempt, policy RetryPolicy) (RepairDecision, error) {
	if policy.MaxInfraRetries < 0 || policy.BaseBackoff < 0 || policy.MaxBackoff < policy.BaseBackoff {
		return RepairDecision{}, errors.New("orchestrator: invalid retry policy")
	}
	if len(history) == 0 {
		return RepairDecision{Action: RepairActionRetry}, nil
	}
	last := history[len(history)-1]
	// Owner budget/deadline invariants: no silent reduction, no agent increase.
	if proposed.BudgetAfter < proposed.BudgetBefore && !proposed.OwnerAuthorizedBudget {
		return RepairDecision{}, errors.New("orchestrator: silent budget reduction refused")
	}
	if proposed.BudgetAfter > proposed.BudgetBefore && !proposed.OwnerAuthorizedBudget {
		return RepairDecision{Action: RepairActionStop, Reason: "unauthorized_budget_increase", Stopped: true}, nil
	}
	if !proposed.DeadlineBefore.IsZero() && !proposed.DeadlineAfter.Equal(proposed.DeadlineBefore) && !proposed.OwnerAuthorizedBudget {
		return RepairDecision{}, errors.New("orchestrator: deadline reset refused")
	}
	class := last.Failure.Class
	switch class {
	case FailureIntegrity, FailureAuthority:
		return RepairDecision{Action: RepairActionStop, Reason: string(class) + "_stop", Stopped: true}, nil
	case FailureUnknown:
		return RepairDecision{Action: RepairActionStop, Reason: "ambiguous_failure", Stopped: true, Escalate: true}, nil
	case FailureTransient:
		if proposed.InfraAttempts >= policy.MaxInfraRetries {
			return RepairDecision{Action: RepairActionStop, Reason: "transient_retry_bound", Stopped: true}, nil
		}
		backoff := policy.BaseBackoff << proposed.InfraAttempts
		if backoff > policy.MaxBackoff {
			backoff = policy.MaxBackoff
		}
		return RepairDecision{Action: RepairActionRetry, Reason: "transient_retry", Backoff: backoff}, nil
	case FailureImplementation:
	default:
		return RepairDecision{Action: RepairActionStop, Reason: "ambiguous_failure", Stopped: true, Escalate: true}, nil
	}
	if len(history) < 2 {
		return RepairDecision{Action: RepairActionRetry, Reason: "first_implementation_failure"}, nil
	}
	prev := history[len(history)-2]
	recurrence := ClassifyRecurrence(prev.Failure, last.Failure)
	if recurrence.Ambiguous {
		return RepairDecision{Action: RepairActionOwner, Reason: "ambiguous_contract_or_failure", Stopped: true, Escalate: true}, nil
	}
	progress, observed := ObserveProgress(prev, last)
	noProgress := recurrence.Recurring && recurrence.SameEnv && (!observed || !progress)
	if !noProgress {
		return RepairDecision{Action: RepairActionRetry, Reason: "new_or_improved_failure"}, nil
	}
	// Repeated implementation failure with no observable progress requires a
	// recorded different corrective strategy before automatic retry.
	if strings.TrimSpace(proposed.StrategyID) == "" || strings.TrimSpace(proposed.Rationale) == "" {
		return RepairDecision{Action: RepairActionStop, Reason: RepairNoProgress, Stopped: true}, nil
	}
	if proposed.StrategyID == proposed.PreviousStrategyID || proposed.StrategyID == last.StrategyID || proposed.StrategyID == prev.StrategyID {
		return RepairDecision{Action: RepairActionStop, Reason: RepairNoProgress, Stopped: true}, nil
	}
	return RepairDecision{Action: RepairActionRetry, Reason: "changed_strategy_recorded"}, nil
}

// DeltaFeedback builds bounded, sanitized corrective feedback containing the
// violated rule/check, diagnostic excerpt, mandatory constraints and requested
// correction. Mandatory constraints are never dropped; if they cannot fit the
// bounded feedback is not built.
func DeltaFeedback(rule, check, excerpt string, constraints []string, correction string, maxBytes int) (string, error) {
	if maxBytes <= 0 {
		return "", errors.New("orchestrator: feedback bound must be positive")
	}
	clean := func(s string) string {
		s = logging.Redact(s)
		s = strings.Map(func(r rune) rune {
			if r == '\n' || r == '\r' || r == '\t' {
				return ' '
			}
			return r
		}, s)
		return strings.TrimSpace(s)
	}
	var base strings.Builder
	fmt.Fprintf(&base, "violated_rule=%s\ncheck=%s\n", clean(rule), clean(check))
	for _, c := range constraints {
		fmt.Fprintf(&base, "constraint=%s\n", clean(c))
	}
	fmt.Fprintf(&base, "requested_correction=%s\n", clean(correction))
	if base.Len() > maxBytes {
		return "", errors.New("orchestrator: mandatory feedback constraints exceed bound")
	}
	ex := "excerpt=" + clean(excerpt)
	if base.Len()+len(ex) > maxBytes {
		remaining := maxBytes - base.Len()
		marker := "...[truncated]"
		if remaining <= len(marker) {
			return base.String(), nil
		}
		ex = ex[:remaining-len(marker)] + marker
	}
	base.WriteString(ex)
	return base.String(), nil
}
