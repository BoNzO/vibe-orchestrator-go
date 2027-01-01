package orchestrator

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

func TestR30P5ReleaseContract(t *testing.T) {
	task := contracts.PlanTask{ID: "HTTP", Title: "Expose reservations", ExpectedFiles: []string{"internal/in/http/api/handlers/stock/stock.go"}}
	check := func(p string, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range []string{"DELETE /api/v1/stocks/{id}/reservations/{reservation_id}", "wrong stock", "repeat", "4xx", "2xx", "router"} {
			if !strings.Contains(p, part) {
				t.Errorf("missing %q", part)
			}
		}
	}
	ids := []string{"FR-01", "FR-02"}
	check(BuildPlannerPromptProject("P5", "prd.md", "plan.json", ids, ""))
	check(BuildPlanOutlinePromptProject("P5", "prd.md", "outline.json", ids, ""))
	check(BuildPlanDetailsPromptProject("P5", "prd.md", "details.json", "outline.json", []string{task.ID}, ""))
	p, _, err := BuildOfflineTaskPromptMeasured("P5", task, nil, nil, "Implement reservations")
	check(p, err)
	check(BuildReviewPromptProject("P5", task, task.ExpectedFiles, "", "review.json", task.ID))
	check(BuildSupervisorPromptProject("P5", task, task.ExpectedFiles, "", "[]", "review.json", task.ID))
}
