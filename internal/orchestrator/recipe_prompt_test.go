package orchestrator_test

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recipe"
)

func TestRecipePromptBeforeAfterSizesAndPreservation(t *testing.T) {
	lib, err := recipe.Load("../../verification-recipes")
	if err != nil {
		t.Fatal(err)
	}
	task := contracts.PlanTask{
		ID: "T1", Title: "observable diagnostics",
		Description:        "Keep CLI diagnostics observable.",
		RequirementIDs:     []string{"FR-01"},
		AcceptanceCriteria: []string{"duplicate input returns DUPLICATE_INPUT with the literal in the error"},
		ExpectedFiles:      []string{"internal/cli/foo.go", "internal/cli/foo_test.go"},
		Verification:       []string{"go test ./internal/cli"},
	}
	reqs := []contracts.Requirement{{ID: "FR-01", Text: "Observable diagnostics and path resolution.", AcceptanceCriteria: "Error text includes literal."}}
	globalPlanner := orchestrator.BuildPlannerPrompt("prd.md", "schema.json", []string{"FR-01"}, "")
	globalDeveloper := orchestrator.BuildTaskPromptFeedbackWithRequirements(task, reqs, "schema.json", orchestrator.PromptVariantStandard, nil)
	globalReviewer := orchestrator.BuildReviewPrompt(task, task.ExpectedFiles, "go test: pass (exit 0)\n", "schema.json", task.ID)
	cases := []struct {
		role, project, global string
		scope                 []string
	}{
		{"planner", "P1", globalPlanner, nil},
		{"developer", "P1", globalDeveloper, task.ExpectedFiles},
		{"reviewer", "P1", globalReviewer, task.ExpectedFiles},
	}
	for _, tc := range cases {
		comp, err := lib.Compose(recipe.Request{
			Role: tc.role, Project: tc.project, GlobalContract: tc.global,
			Requirements:      []string{reqs[0].ID + ": " + reqs[0].Text + " Acceptance: " + reqs[0].AcceptanceCriteria},
			Scope:             tc.scope,
			AvailableMaterial: []string{"verification-recipes/p1/recipe.json", "prd.md"},
			DeliveredMaterial: []string{"verification-recipes/p1/recipe.json", "prd.md"},
		})
		if err != nil {
			t.Fatalf("%s compose: %v", tc.role, err)
		}
		if !strings.HasPrefix(comp.Prompt, tc.global) {
			t.Fatalf("%s prompt dropped global contract", tc.role)
		}
		if !strings.Contains(comp.Prompt, "[p1]") || comp.ContextChars > comp.ContextBudgetChars {
			t.Fatalf("%s recipe context missing/over budget: %+v", tc.role, comp)
		}
		if comp.ContextChars <= len(tc.global) {
			t.Fatalf("%s recipe added no context", tc.role)
		}
		t.Logf("role=%s project=P1 before=%d after=%d added=%d budget=%d recipes=%v", tc.role, len(tc.global), comp.ContextChars, comp.ContextChars-len(tc.global), comp.ContextBudgetChars, comp.RecipeIDs)
	}
	if len(globalDeveloper) == 0 || len(globalPlanner) == 0 || len(globalReviewer) == 0 {
		t.Fatal("empty baseline prompt")
	}
}
