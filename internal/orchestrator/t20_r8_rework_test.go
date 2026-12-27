package orchestrator_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
)

func TestT20R8Rework(t *testing.T) {
	raw, err := os.ReadFile("testdata/t20_r8_rework.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx t20R5RepairFixture
	if err = json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	for project, p := range loadT20R3PromptFixtures(t).Projects {
		if project == "P1" {
			p.Task = fx.Task
		}
		out, m, err := orchestrator.BuildOfflineTaskPromptMeasured(project, p.Task, p.Requirements, fx.Feedback, p.ConfigMessage)
		if err != nil {
			t.Errorf("%s: %v", project, err)
			continue
		}
		t.Logf("%s %d/%d", project, m.TotalBytes, m.BudgetBytes)
		for _, fact := range []string{"reviewer=plan verdict=REWORK", "reviewer=build verdict=REWORK", "Error() returns only e.Msg", "errors.go:72", "problem=", "evidence=", "remediation=", "DUPLICATE_INPUT"} {
			if !strings.Contains(out, fact) {
				t.Errorf("%s missing %s", project, fact)
			}
		}
		if strings.Count(out, "Prefix the message in strictDuplicateInputErr") != 1 || strings.Count(out, "A strict run on duplicated input") != 1 {
			t.Errorf("%s duplicate finding", project)
		}
	}
}

func TestFeedbackPartition(t *testing.T) {
	p := loadT20R3PromptFixtures(t).Projects["P1"]
	render := func(msg string, f []orchestrator.TaskReviewFeedback) (string, orchestrator.PromptMetrics, error) {
		return orchestrator.BuildOfflineTaskPromptMeasured("P1", p.Task, p.Requirements, f, msg)
	}
	_, base, err := render(p.ConfigMessage, nil)
	if err != nil || base.FeedbackReserveBytes != 8192 || base.BudgetBytes-base.FeedbackReserveBytes != 10000 {
		t.Fatalf("base budget: %v %d", err, base.BudgetBytes)
	}
	msg := strings.TrimSuffix(p.ConfigMessage, "\n") + strings.Repeat("x", 10000-base.TotalBytes)
	r := []orchestrator.TaskReviewFeedback{{Reviewer: "plan", Verdict: "REWORK", Findings: "[]", Rationale: "é"}}
	_, m, err := render(msg, r)
	if err != nil || m.TotalBytes != 10000+m.FeedbackBytes {
		t.Fatalf("at base limit: %d %v", m.TotalBytes, err)
	}
	if out, _, err := render(msg+"x", r); err == nil || out != "" {
		t.Fatal("base borrowed reserve")
	}
	r[0].Rationale += strings.Repeat("a", 8192-m.FeedbackBytes)
	if out, metrics, err := render(msg, r); err != nil || len(out) != metrics.BudgetBytes {
		t.Fatalf("at full limit: %d %v", len(out), err)
	}
	r[0].Rationale += "b"
	if out, _, err := render("", r); err == nil || out != "" || !strings.Contains(err.Error(), "overflow_bytes=1") {
		t.Fatalf("feedback borrowed base: %v", err)
	}
}

// Nearest ranks over the 48 persisted attempts with at least one REWORK.
// The sorted series contain byte counts only, without journal identities.
func TestFeedbackHistoricalEnvelope(t *testing.T) {
	raw, err := os.ReadFile("testdata/t20_r8_review_sizes.json")
	if err != nil {
		t.Fatal(err)
	}
	var sizes struct{ Raw, Rendered []int }
	if err = json.Unmarshal(raw, &sizes); err != nil {
		t.Fatal(err)
	}
	_, metrics, err := orchestrator.BuildOfflineTaskPromptMeasured("P1", loadT20R3PromptFixtures(t).Projects["P1"].Task, nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(sizes.Raw) != 48 || len(sizes.Rendered) != 48 || sizes.Raw[45] != 6225 || sizes.Raw[47] != 7075 || sizes.Rendered[45] != 6518 || sizes.Rendered[47] != 7378 {
		t.Fatal("historical distribution drift")
	}
	maxBytes := sizes.Rendered[47]
	if metrics.FeedbackReserveBytes != (maxBytes+1023)/1024*1024 {
		t.Fatal("reserve must cover the measured maximum rounded up to KiB")
	}
}
