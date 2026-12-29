package orchestrator

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

// Both R28 defects survived model-generated SQLite tables and happy-path replay.
// Keep both adversarial cases visible before the first review and during rework.
func TestR28P5PersistenceContract(t *testing.T) {
	task := contracts.PlanTask{ID: "T-01", Title: "Persist reservations", ExpectedFiles: []string{"schema.go", "reservation.go", "reservation_test.go"}}
	check := func(p string, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range []string{"real SQL migrations", "ORM-generated tables alone", "derive payload identity", "ignore caller PayloadHash", "same key and hash", "changed quantity", "conflict without mutation"} {
			if strings.Count(p, part) != 1 {
				t.Errorf("missing or duplicate %q", part)
			}
		}
	}
	ids := []string{"FR-01"}
	check(BuildPlannerPromptProject("P5", "prd.md", "plan.json", ids, ""))
	check(BuildPlanOutlinePromptProject("P5", "prd.md", "outline.json", ids, ""))
	check(BuildPlanDetailsPromptProject("P5", "prd.md", "details.json", "outline.json", []string{task.ID}, ""))
	check(BuildTaskPromptFeedbackWithRequirementsProject("P5", task, nil, "task.json", PromptVariantStandard, nil))
	for _, feedback := range [][]TaskReviewFeedback{nil, {{Reviewer: "build", Verdict: "REWORK", Rationale: "Align the table name with the migration."}}} {
		p, _, err := BuildOfflineTaskPromptMeasured("P5", task, nil, feedback, "Implement reservations")
		check(p, err)
	}
	check(BuildReviewPromptProject("P5", task, task.ExpectedFiles, "", "review.json", task.ID))
	check(BuildSupervisorPromptProject("P5", task, task.ExpectedFiles, "", "[]", "review.json", task.ID))
}
