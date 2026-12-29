package orchestrator

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

// R22 task 3 passed verification despite a service capacity check shadowing
// repository replay. Require the full-stock cases across the production paths.
func TestR22P5ReplayBeforeCapacity(t *testing.T) {
	task := contracts.PlanTask{ID: "task-03", Title: "Reserve", ExpectedFiles: []string{"internal/core/service/stock/stock.go", "internal/core/service/stock/stock_test.go"}}
	check := func(prompt string, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range []string{"before remaining-capacity rejection", "full stock", "same key + same payload replays", "changed payload conflicts", "new key fails capacity", "no further mutation"} {
			if strings.Count(prompt, part) != 1 {
				t.Errorf("missing or duplicate P5 case %q", part)
			}
		}
	}
	ids := []string{"FR-01", "FR-02"}
	check(BuildPlannerPromptProject("P5", "prd.md", "plan.json", ids, ""))
	check(BuildPlanOutlinePromptProject("P5", "prd.md", "outline.json", ids, ""))
	check(BuildPlanDetailsPromptProject("P5", "prd.md", "details.json", "outline.json", []string{task.ID}, ""))
	check(BuildTaskPromptFeedbackWithRequirementsProject("P5", task, nil, "task.json", PromptVariantStandard, nil))
	offline, _, err := BuildOfflineTaskPromptMeasured("P5", task, nil, nil, "Implement reservations")
	check(offline, err)
	if !strings.Contains(offline, "variadic mock arguments") {
		t.Error("missing Release mock regression guidance")
	}
	check(BuildReviewPromptProject("P5", task, task.ExpectedFiles, "", "review.json", task.ID))
	check(BuildSupervisorPromptProject("P5", task, task.ExpectedFiles, "", "[]", "review.json", task.ID))
	for _, project := range []string{"P1", "P2", "P3", "P4", ""} {
		for _, role := range []string{"planner", "developer", "reviewer"} {
			p, err := appendRecipePrompt("base", role, project)
			if err != nil || strings.Contains(p, "new key fails capacity") {
				t.Fatalf("project %q role %s: %v", project, role, err)
			}
		}
	}
}
