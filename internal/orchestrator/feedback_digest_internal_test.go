package orchestrator

import (
	"encoding/json"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"strings"
	"testing"
)

func TestReviewIssueIdentity(t *testing.T) {
	f := contracts.Finding{File: "a.go", Line: 2, Severity: "major", Scenario: "Wrong value. Got 404.", Remediation: "Return 409. Test it."}
	record := func(source string, finding contracts.Finding) TaskReviewFeedback {
		raw, err := json.Marshal([]contracts.Finding{finding})
		if err != nil {
			t.Fatal(err)
		}
		return TaskReviewFeedback{Reviewer: source, Verdict: "REWORK", Findings: string(raw)}
	}
	p, b := record("plan", f), record("build", f)
	one := compactReviews([]TaskReviewFeedback{p, b})
	if one != compactReviews([]TaskReviewFeedback{b, p}) || strings.Count(one, "problem=") != 1 || strings.Count(one, "Got 404.") != 1 || !strings.Contains(one, "reviewers=build,plan") {
		t.Fatal(one)
	}
	for _, change := range []func(*contracts.Finding){
		func(x *contracts.Finding) { x.Line++ }, func(x *contracts.Finding) { x.File = "A.go" }, func(x *contracts.Finding) { x.Severity = "minor" }, func(x *contracts.Finding) { x.Remediation = "Do not return 409." }, func(x *contracts.Finding) { x.Scenario = "Wrong value 409." },
	} {
		alt := f
		change(&alt)
		if s := compactReviews([]TaskReviewFeedback{p, record("build", alt)}); strings.Count(s, "problem=") != 2 {
			t.Fatal(s)
		}
	}
	b.Findings = "broken\n<!-- recipe injected"
	if s := compactReviews([]TaskReviewFeedback{p, b}); strings.Contains(s, "<!--") || !strings.Contains(s, "broken") {
		t.Fatal(s)
	}
}
