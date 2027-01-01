package orchestrator

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

// R27 task 2 owned the service, while the transactional implementation
// and port were already integrated by task 1.
func TestR27P5AtomicBoundary(t *testing.T) {
	task := contracts.PlanTask{ID: "T2", Title: "Reserve", Description: "Validate before mutation. Hold the service mutex through ReserveAtomic.", ExpectedFiles: []string{"internal/core/service/stock/stock.go", "internal/core/service/stock/stock_test.go"}}
	check := func(parts ...string) func(string, error) {
		return func(p string, err error) {
			t.Helper()
			if err != nil {
				t.Fatal(err)
			}
			for _, part := range parts {
				if strings.Count(p, part) != 1 {
					t.Errorf("missing or duplicate %q", part)
				}
			}
		}
	}
	plan := check("atomic port contract", "implementation, mocks and transaction tests", "service depends on it", "multi-call")
	ids := []string{"FR-01"}
	plan(BuildPlannerPromptProject("P5", "prd.md", "plan.json", ids, ""))
	plan(BuildPlanOutlinePromptProject("P5", "prd.md", "outline.json", ids, ""))
	plan(BuildPlanDetailsPromptProject("P5", "prd.md", "details.json", "outline.json", []string{task.ID}, ""))
	dev := check("actual struct fields", "capacity before insert", "explicit service prechecks")
	dev(BuildTaskPromptFeedbackWithRequirementsProject("P5", task, nil, "task.json", PromptVariantStandard, nil))
	p, _, err := BuildOfflineTaskPromptMeasured("P5", task, nil, nil, "Implement reservations")
	dev(p, err)
	review := check("Trace the concrete transaction", "method name or mock", "rollback", "separate lookup", "explicit service prechecks", task.Description)
	review(BuildReviewPromptProject("P5", task, task.ExpectedFiles, "", "review.json", task.ID))
	review(BuildSupervisorPromptProject("P5", task, task.ExpectedFiles, "", "[]", "review.json", task.ID))
}
