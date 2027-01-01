package orchestrator

import (
	"strings"
	"testing"
	"time"
)

func failedRecord(class FailureClass, diag string) FailureRecord {
	return FailureRecord{Class: class, Category: "verification", Check: "scripts/check", Diagnostic: diag,
		EnvIdentity: "env-v1", ContractIdentity: "contract-v1", SourceHash: "src-a"}
}

func TestFailureRecurrenceFingerprintRules(t *testing.T) {
	a := failedRecord(FailureImplementation, "  FAIL TestA: expected 1\n got 2 token=secret-value ")
	b := failedRecord(FailureImplementation, "fail testa: expected 1 got 2 token=other")
	if NormalizeSymptom(a.Diagnostic) != NormalizeSymptom(b.Diagnostic) {
		t.Fatalf("normalized symptoms differ: %q vs %q", NormalizeSymptom(a.Diagnostic), NormalizeSymptom(b.Diagnostic))
	}
	c := failedRecord(FailureImplementation, a.Diagnostic)
	c.ExitCode = intPtr(2)
	c.SourceHash = "src-b"
	rec := ClassifyRecurrence(a, c)
	if !rec.Recurring || !rec.SameEnv {
		t.Fatalf("changed hash/exit code should not make same symptom novel: %+v", rec)
	}
	// Same exit code alone is not recurrence.
	d := failedRecord(FailureImplementation, "completely different failure signature")
	code := 1
	a.ExitCode, d.ExitCode = &code, &code
	if ClassifyRecurrence(a, d).Recurring {
		t.Fatal("same exit code alone established recurrence")
	}
	// Changed environment/contract is not equivalent conditions.
	e := failedRecord(FailureImplementation, a.Diagnostic)
	e.ContractIdentity = "contract-v2"
	if rec := ClassifyRecurrence(a, e); rec.Recurring && rec.SameEnv {
		t.Fatalf("changed contract treated as equivalent: %+v", rec)
	}
	// Ambiguous classification escalates.
	u := failedRecord(FailureUnknown, "")
	if rec := ClassifyRecurrence(a, u); !rec.Ambiguous {
		t.Fatalf("unknown/empty failure not ambiguous: %+v", rec)
	}
	if !strings.Contains(NormalizeSymptom("Bearer abcdef"), "[redacted]") {
		t.Fatal("diagnostic secret not redacted")
	}
}

func TestAuthorizeRetryFailureAwareAndNoProgress(t *testing.T) {
	prev := AttemptOutcome{Failure: failedRecord(FailureImplementation, "same failure"), StrategyID: "s1", Observed: true,
		FailedChecks: []string{"TestA", "TestB"}, PassingChecks: []string{"TestC"}}
	if d, err := AuthorizeRetry([]AttemptOutcome{prev}, RetryAttempt{StrategyID: "s2", Rationale: "retry"}, RetryPolicy{}); err != nil || d.Action != RepairActionRetry {
		t.Fatalf("first failure should retry: %+v %v", d, err)
	}
	// No observable progress with recurring symptom stops automatic repair with
	// REPAIR_NO_PROGRESS unless a different recorded strategy is supplied.
	next := prev
	if d, err := AuthorizeRetry([]AttemptOutcome{prev, next}, RetryAttempt{StrategyID: "s1", PreviousStrategyID: "s1", Rationale: "same"}, RetryPolicy{}); err != nil || d.Action != RepairActionStop || d.Reason != RepairNoProgress {
		t.Fatalf("no-progress retry not stopped: %+v %v", d, err)
	}
	if d, err := AuthorizeRetry([]AttemptOutcome{prev, next}, RetryAttempt{StrategyID: "s2", Rationale: "add deterministic check for root cause"}, RetryPolicy{}); err != nil || d.Action != RepairActionRetry || d.Reason != "changed_strategy_recorded" {
		t.Fatalf("changed strategy not allowed: %+v %v", d, err)
	}
	// Partial measurable improvement can justify bounded retry even with same symptom.
	improved := prev
	improved.FailedChecks = []string{"TestA"}
	if progress, observed := ObserveProgress(prev, improved); !progress || !observed {
		t.Fatalf("failed check reduction not progress: %v %v", progress, observed)
	}
	if d, _ := AuthorizeRetry([]AttemptOutcome{prev, improved}, RetryAttempt{StrategyID: "s1", Rationale: "bounded"}, RetryPolicy{}); d.Action != RepairActionRetry {
		t.Fatalf("partial improvement stopped: %+v", d)
	}
	// Changed hash alone and identical exit code alone do not prove progress.
	hashOnly := prev
	hashOnly.SourceHash = "src-new"
	hashOnly.ExitCode = 7
	if progress, observed := ObserveProgress(prev, hashOnly); progress || !observed {
		t.Fatalf("hash/exit alone counted as progress: %v %v", progress, observed)
	}
	if progress, observed := ObserveProgress(prev, AttemptOutcome{Failure: prev.Failure, Observed: false}); progress || observed {
		t.Fatalf("uncertain progress reported observed: %v %v", progress, observed)
	}
}

func TestAuthorizeRetryBoundsIntegrityAndBudget(t *testing.T) {
	integrity := AttemptOutcome{Failure: failedRecord(FailureIntegrity, "stale evidence"), Observed: true}
	if d, _ := AuthorizeRetry([]AttemptOutcome{integrity}, RetryAttempt{Rationale: "x"}, RetryPolicy{}); d.Action != RepairActionStop || d.Stopped {
		if d.Action != RepairActionStop || !d.Stopped {
			t.Fatalf("integrity failure did not stop: %+v", d)
		}
	}
	transient := AttemptOutcome{Failure: failedRecord(FailureTransient, "503"), Observed: true}
	policy := RetryPolicy{MaxInfraRetries: 2, BaseBackoff: time.Second, MaxBackoff: 3 * time.Second}
	if d, _ := AuthorizeRetry([]AttemptOutcome{transient}, RetryAttempt{InfraAttempts: 1}, policy); d.Action != RepairActionRetry || d.Backoff != 2*time.Second {
		t.Fatalf("transient backoff wrong: %+v", d)
	}
	if d, _ := AuthorizeRetry([]AttemptOutcome{transient}, RetryAttempt{InfraAttempts: 2}, policy); d.Action != RepairActionStop {
		t.Fatalf("transient retry not bounded: %+v", d)
	}
	impl := AttemptOutcome{Failure: failedRecord(FailureImplementation, "x"), Observed: true}
	if _, err := AuthorizeRetry([]AttemptOutcome{impl, impl}, RetryAttempt{BudgetBefore: 10, BudgetAfter: 5}, policy); err == nil {
		t.Fatal("silent budget reduction accepted")
	}
	if d, err := AuthorizeRetry([]AttemptOutcome{impl, impl}, RetryAttempt{BudgetBefore: 10, BudgetAfter: 20}, policy); err != nil || d.Action != RepairActionStop {
		t.Fatalf("unauthorized budget increase accepted: %+v %v", d, err)
	}
	before := time.Now()
	if _, err := AuthorizeRetry([]AttemptOutcome{impl, impl}, RetryAttempt{BudgetBefore: 10, BudgetAfter: 10, DeadlineBefore: before, DeadlineAfter: before.Add(time.Hour)}, policy); err == nil {
		t.Fatal("deadline reset accepted")
	}
	ambiguous := AttemptOutcome{Failure: failedRecord(FailureUnknown, ""), Observed: true}
	if d, _ := AuthorizeRetry([]AttemptOutcome{impl, ambiguous}, RetryAttempt{StrategyID: "s2", Rationale: "r"}, policy); d.Action != RepairActionStop || !d.Escalate {
		t.Fatalf("ambiguous failure not escalated: %+v", d)
	}
}

func TestDeltaFeedbackBoundedSanitizedAndConstraintsPreserved(t *testing.T) {
	out, err := DeltaFeedback("I6", "scripts/check", "line1\nline2 token=secret-value "+strings.Repeat("x", 500),
		[]string{"never bypass gate"}, "fix failing check", 220)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) > 220 {
		t.Fatalf("bounded feedback length = %d", len(out))
	}
	if strings.Contains(out, "secret-value") || strings.Contains(out, "\nline2") {
		t.Fatalf("unsafe raw text leaked: %q", out)
	}
	if !strings.Contains(out, "violated_rule=I6") || !strings.Contains(out, "constraint=never bypass gate") || !strings.Contains(out, "requested_correction=fix failing check") {
		t.Fatalf("mandatory fields missing: %q", out)
	}
	if strings.Contains(out, "\nline2") {
		t.Fatal("newline not flattened")
	}
	if _, err := DeltaFeedback("I6", "c", "excerpt", []string{strings.Repeat("mandatory", 40)}, "fix", 20); err == nil {
		t.Fatal("oversized mandatory constraints accepted")
	}
}

func intPtr(v int) *int { return &v }
