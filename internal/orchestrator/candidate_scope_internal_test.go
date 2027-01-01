package orchestrator

import (
	"strings"
	"testing"
)

func TestCandidateScopeWorkflow(t *testing.T) {
	for _, variant := range []string{"offline", offlineLengthRetry, offlineLengthRetryFinal} {
		scope, w := offlineWorkflow(variant, []string{"core.go", "core_test.go"})
		if !strings.Contains(scope, "core_test.go") || !strings.Contains(w, "Only listed edits reach gates") || !strings.Contains(w, "future wiring") {
			t.Errorf("%s: candidate boundary missing", variant)
		}
	}
}

func TestCandidateScopeGateAdvice(t *testing.T) {
	for _, msg := range []string{"--- FAIL: TestAction\nunknown flag: --example, want success", "undefined: LaterAPI", "unknown command \"example\""} {
		f := TaskReviewFeedback{Reviewer: "gate", Verdict: "FAIL", Findings: msg}
		got := reworkAdvice([]TaskReviewFeedback{f})
		if !strings.Contains(got, "candidate_scope") || strings.Contains(got, "example") || !strings.Contains(got, "never change expectations just to pass") {
			t.Errorf("unsafe or missing advice: %s", got)
		}
		f.Reviewer = "build"
		if strings.Contains(reworkAdvice([]TaskReviewFeedback{f}), "candidate_scope") {
			t.Error("review treated as gate")
		}
	}
}
