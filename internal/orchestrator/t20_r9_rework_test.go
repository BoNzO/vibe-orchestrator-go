package orchestrator_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
)

type r9Fixture struct {
	Task    contracts.PlanTask
	Rows    [][2]string
	Excerpt string
	Reviews []orchestrator.TaskReviewFeedback
}

func loadR9(t *testing.T) r9Fixture {
	t.Helper()
	var f r9Fixture
	b, err := os.ReadFile("testdata/t20_r9_rework.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	return f
}
func TestR9DuplicateFixtureExpectationMismatch(t *testing.T) {
	f := loadR9(t)
	counts := map[string]int{}
	for _, row := range f.Rows {
		counts[row[0]]++
	}
	got, want, ok := strings.Cut(f.Excerpt, ", want ")
	if !ok || counts["B-2"] != 2 || !strings.Contains(got, "Key:B-2 Rows:2") || strings.Contains(want, "Key:B-2") {
		t.Fatal("lost original assertion mismatch")
	}
}
func TestR9ReworkFeedbackFitsReservedBudget(t *testing.T) {
	f := loadR9(t)
	for project, p := range loadT20R3PromptFixtures(t).Projects {
		if project == "P1" {
			p.Task = f.Task
		}
		for _, feedback := range [][]orchestrator.TaskReviewFeedback{
			{{Reviewer: "gate", Verdict: "FAIL", Rationale: "recorded gate failed: go test ./... (exit 1)", Findings: f.Excerpt}}, f.Reviews,
		} {
			out, m, err := orchestrator.BuildOfflineTaskPromptMeasured(project, p.Task, p.Requirements, feedback, p.ConfigMessage)
			if err != nil || m.FeedbackBytes > m.FeedbackReserveBytes || !strings.Contains(out, "smallest justified change") || !strings.Contains(out, "never change expectations just to pass") {
				t.Errorf("%s rework contract %d: %v", project, m.FeedbackBytes, err)
			}
			if feedback[0].Reviewer == "gate" {
				for _, fact := range []string{"advisory=assertion_mismatch", "Key:B-2 Rows:2", "TestScanDuplicateInputsGroupsByEffectiveKey"} {
					if !strings.Contains(out, fact) {
						t.Errorf("%s missing %s", project, fact)
					}
				}
			} else if !strings.Contains(out, "WithInputStats") || !strings.Contains(out, "INPUT_LIMIT_EXCEEDED") || !strings.Contains(out, "mock-only") {
				t.Fatalf("%s lost review evidence", project)
			}
		}
	}
}
