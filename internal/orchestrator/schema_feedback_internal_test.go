package orchestrator

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

func TestSchemaGateAdvice(t *testing.T) {
	for _, diagnostic := range []string{"SQL logic error: no such table: PRIVATE_PAYLOAD (1)", "no such column: PRIVATE_PAYLOAD", "SQLSTATE 42P01: PRIVATE_PAYLOAD", "SQLSTATE 42703: PRIVATE_PAYLOAD"} {
		f := TaskReviewFeedback{Reviewer: "gate", Verdict: "FAIL", Findings: "--- FAIL: TestCreate\n" + diagnostic}
		advice := reworkAdvice([]TaskReviewFeedback{f})
		for _, want := range []string{"schema_contract", "fixture", "never turn storage errors into success", "never change expectations just to pass"} {
			if !strings.Contains(advice, want) || strings.Contains(advice, "PRIVATE_PAYLOAD") {
				t.Errorf("missing %q or leaked data: %s", want, advice)
			}
		}
		f.Reviewer = "build"
		if strings.Contains(reworkAdvice([]TaskReviewFeedback{f}), "schema_contract") {
			t.Fatal("review selected gate advice")
		}
	}
}

func TestMigrationContractAcrossProjects(t *testing.T) {
	for _, project := range []string{"generic", "P1", "P2", "P3", "P4", "P5"} {
		task := contracts.PlanTask{ID: "T", ExpectedFiles: []string{"db/migrations/014_catalog.up.sql", "repo.go", "repo_test.go"}}
		for _, variant := range []string{"offline", offlineLengthRetry, offlineLengthRetryFinal} {
			prompt, m, err := composeDeveloperWithBudget(project, task, nil, nil, nil, "", variant, true)
			if err != nil || strings.Count(prompt, "Exercise production migrations") != 1 || !strings.Contains(prompt, "typed errors") || !strings.Contains(prompt, "constraint violations") {
				t.Fatalf("%s/%s missing migration guidance: %v", project, variant, err)
			}
			if m.TotalBytes > m.BudgetBytes-m.FeedbackReserveBytes {
				t.Fatal("used feedback budget")
			}
		}
	}
}

func TestMigrationAdviceBudget(t *testing.T) {
	task := contracts.PlanTask{ID: "T", ExpectedFiles: []string{"db/migrations/014_catalog.sql"}}
	feedback := []TaskReviewFeedback{{Reviewer: "gate", Verdict: "FAIL", Findings: "no such table: example"}}
	render := func(n int) (string, PromptMetrics, error) {
		return BuildOfflineTaskPromptMeasured("P2", task, nil, feedback, strings.Repeat("x", n))
	}
	_, m, err := render(1)
	if err != nil {
		t.Fatal(err)
	}
	spare := m.BudgetBytes - m.FeedbackReserveBytes - m.TotalBytes + m.FeedbackBytes
	prompt, _, err := render(spare + 2)
	if err != nil || strings.Contains(prompt, "Exercise production migrations") || !strings.Contains(prompt, "schema_contract") {
		t.Fatalf("optional advice displaced mandatory feedback: %v", err)
	}
	if _, _, err := render(m.BudgetBytes); err == nil {
		t.Fatal("mandatory overflow accepted")
	}
	if hasMigration([]string{"query.sql", "migrations/readme.md", "other.go"}) {
		t.Fatal("unrelated task selected")
	}
}
