package orchestrator_test

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
)

func TestProductiveRecipePromptsForAllProjectsRolesAndRework(t *testing.T) {
	task := contracts.PlanTask{
		ID: "T1", Title: "contract task", Description: "Implement contract",
		RequirementIDs:     []string{"FR-01"},
		AcceptanceCriteria: []string{"public check passes"},
		ExpectedFiles:      []string{"internal/cli/foo.go", "internal/cli/foo_test.go"},
		Verification:       []string{"go test ./..."},
	}
	reqs := []contracts.Requirement{{ID: "FR-01", Text: "Public obligation text.", AcceptanceCriteria: "Observable output."}}
	feedback := []orchestrator.TaskReviewFeedback{{Reviewer: "supervisor", Verdict: "REWORK", Rationale: "gate failed on diagnostic literal", Findings: "include DUPLICATE_INPUT in error"}}
	seen := map[string]bool{}
	for _, project := range []string{"P1", "P2", "P3", "P4", "P5"} {
		pPlanner, err := orchestrator.BuildPlannerPromptProject(project, "prd.md", "plan.json", []string{"FR-01"}, "")
		if err != nil {
			t.Fatalf("%s planner: %v", project, err)
		}
		pDeveloper, err := orchestrator.BuildTaskPromptFeedbackWithRequirementsProject(project, task, reqs, "dev.json", orchestrator.PromptVariantStandard, feedback)
		if err != nil {
			t.Fatalf("%s developer: %v", project, err)
		}
		pReviewer, err := orchestrator.BuildReviewPromptProject(project, task, task.ExpectedFiles, "gate: pass\n", "review.json", task.ID)
		if err != nil {
			t.Fatalf("%s reviewer: %v", project, err)
		}
		pSupervisor, err := orchestrator.BuildSupervisorPromptProject(project, task, task.ExpectedFiles, "gate: pass\n", "findings", "review.json", task.ID)
		if err != nil {
			t.Fatalf("%s supervisor: %v", project, err)
		}
		lower := strings.ToLower(project)
		basePlanner := orchestrator.BuildPlannerPrompt("prd.md", "plan.json", []string{"FR-01"}, "")
		baseDeveloper := orchestrator.BuildTaskPromptFeedbackWithRequirements(task, reqs, "dev.json", orchestrator.PromptVariantStandard, feedback)
		baseReviewer := orchestrator.BuildReviewPrompt(task, task.ExpectedFiles, "gate: pass\n", "review.json", task.ID)
		baseSupervisor := orchestrator.BuildSupervisorPrompt(task, task.ExpectedFiles, "gate: pass\n", "findings", "review.json", task.ID)
		t.Logf("project=%s planner=%d->%d developer=%d->%d reviewer=%d->%d supervisor=%d->%d", project, len(basePlanner), len(pPlanner), len(baseDeveloper), len(pDeveloper), len(baseReviewer), len(pReviewer), len(baseSupervisor), len(pSupervisor))
		for role, prompt := range map[string]string{"planner": pPlanner, "developer": pDeveloper, "reviewer": pReviewer, "supervisor": pSupervisor} {
			if !strings.Contains(prompt, "<!-- recipe go-general+"+lower+" role=") {
				t.Fatalf("%s %s missing recipe marker:\n%s", project, role, prompt)
			}
			if !strings.Contains(prompt, "["+lower+"]") {
				t.Fatalf("%s %s missing project recipe content", project, role)
			}
			for _, other := range []string{"p1", "p2", "p3", "p4", "p5"} {
				if other != lower && strings.Contains(prompt, "["+other+"]") {
					t.Fatalf("%s %s contaminated by %s", project, role, other)
				}
			}
			if strings.Count(prompt, "<!-- recipe ") != 1 {
				t.Fatalf("%s %s applied recipe more than once", project, role)
			}
			seen[role+":"+project] = true
		}
		if !strings.Contains(pDeveloper, "Public obligation text.") || !strings.Contains(pDeveloper, "gate failed on diagnostic literal") || !strings.Contains(pDeveloper, "include DUPLICATE_INPUT in error") {
			t.Fatalf("%s developer lost requirements or rework feedback", project)
		}
	}
	if len(seen) != 20 {
		t.Fatalf("prompt coverage = %d, want 20", len(seen))
	}
	// Generic project receives go-general only.
	generic, err := orchestrator.BuildPlannerPromptProject("generic-erp", "prd.md", "plan.json", []string{"FR-01"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(generic, "recipe go-general role=planner") || strings.Contains(generic, "[p1]") {
		t.Fatalf("generic project recipe selection wrong:\n%s", generic)
	}
}

func TestReworkContractRecipes(t *testing.T) {
	for project, p := range loadT20R3PromptFixtures(t).Projects {
		out, _, err := orchestrator.BuildOfflineTaskPromptMeasured(project, p.Task, p.Requirements, nil, p.ConfigMessage)
		if err != nil {
			t.Fatal(err)
		}
		for _, term := range []string{"context values", "typed errors", "mock-only", "cancellation"} {
			if !strings.Contains(out, term) {
				t.Errorf("%s missing %s", project, term)
			}
		}
		if project == "P1" && !strings.Contains(out, "parser limits") {
			t.Fatal("missing input protections")
		}
		if strings.Contains(out, "WithInputStats(") {
			t.Fatal("recipe embeds a benchmark solution")
		}
	}
}
