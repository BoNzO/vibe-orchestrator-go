package orchestrator_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recipe"
)

type t20PromptFixtureProject struct {
	ConfigMessage string                  `json:"config_message"`
	Task          contracts.PlanTask      `json:"task"`
	Requirements  []contracts.Requirement `json:"requirements"`
}

type t20PromptFixture struct {
	Projects map[string]t20PromptFixtureProject `json:"projects"`
}

func loadT20R3PromptFixtures(t *testing.T) t20PromptFixture {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "t20_r3_prompt_fixtures.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f t20PromptFixture
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

func promptBudgetFor(t *testing.T, project string) int {
	t.Helper()
	lib, err := recipe.Default()
	if err != nil {
		t.Fatal(err)
	}
	rs, err := lib.RecipeForProject(project)
	if err != nil {
		rs, err = lib.RecipeForProject("go-general")
		if err != nil {
			t.Fatal(err)
		}
	}
	return rs[len(rs)-1].ContextBudgetChars
}

func TestT20R3PromptMatrixFitsBudgets(t *testing.T) {
	fx := loadT20R3PromptFixtures(t)
	projectList := []string{"P1", "P2", "P3", "P4", "P5", "generic"}
	// Check P1 actual R2 plan/task explicitly.
	p1 := fx.Projects["P1"]
	prompt, metrics, err := orchestrator.BuildOfflineTaskPromptMeasured("P1", p1.Task, p1.Requirements, nil, p1.ConfigMessage)
	if err != nil {
		t.Fatalf("actual P1 prompt over budget: %v metrics=%+v", err, metrics)
	}
	if len(prompt) == 0 {
		t.Fatal("empty P1 prompt")
	}
	for _, proj := range projectList {
		p := fx.Projects[proj]
		budget := promptBudgetFor(t, proj)
		rework := []orchestrator.TaskReviewFeedback{{Reviewer: "plan", Verdict: "REWORK", Rationale: "Fix observable diagnostic and add router test.", Findings: `[{"scenario":"duplicate-input"}]`}}
		gate := []orchestrator.TaskReviewFeedback{{Reviewer: "gate", Verdict: "FAIL", Rationale: "go test failed", Findings: "DUPLICATE_INPUT assertion missing"}}
		repairTask := p.Task
		repairTask.ID = "run-repair-fixture-1"
		repairTask.Description = "Repair run-scope public check failure: " + p.Task.Description
		scenarios := []struct {
			name   string
			prompt func() (string, error)
		}{
			{"offline-initial", func() (string, error) {
				s, _, e := orchestrator.BuildOfflineTaskPromptMeasured(proj, p.Task, p.Requirements, nil, p.ConfigMessage)
				return s, e
			}},
			{"offline-rework", func() (string, error) {
				s, _, e := orchestrator.BuildOfflineTaskPromptMeasured(proj, p.Task, p.Requirements, rework, p.ConfigMessage)
				return s, e
			}},
			{"offline-gate-failure", func() (string, error) {
				s, _, e := orchestrator.BuildOfflineTaskPromptMeasured(proj, p.Task, p.Requirements, gate, p.ConfigMessage)
				return s, e
			}},
			{"offline-repair", func() (string, error) {
				s, _, e := orchestrator.BuildOfflineTaskPromptMeasured(proj, repairTask, p.Requirements, nil, p.ConfigMessage)
				return s, e
			}},
			{"standard-initial", func() (string, error) {
				s, _, e := orchestrator.BuildTaskPromptProjectMeasured(proj, p.Task, p.Requirements, "schema.json", orchestrator.PromptVariantStandard, nil)
				return s, e
			}},
			{"standard-rework", func() (string, error) {
				s, _, e := orchestrator.BuildTaskPromptProjectMeasured(proj, p.Task, p.Requirements, "schema.json", orchestrator.PromptVariantStandard, rework)
				return s, e
			}},
			{"planner", func() (string, error) {
				return orchestrator.BuildPlannerPromptProject(proj, "prd.md", "schema.json", []string{"FR-01", "FR-02"}, "")
			}},
			{"planner-staged-outline", func() (string, error) {
				return orchestrator.BuildPlanOutlinePromptProject(proj, "prd.md", "schema.outline.json", []string{"FR-01", "FR-02"}, "")
			}},
			{"planner-staged-details", func() (string, error) {
				return orchestrator.BuildPlanDetailsPromptProject(proj, "prd.md", "schema.details.json", "outline.json", []string{p.Task.ID}, "")
			}},
			{"reviewer", func() (string, error) {
				return orchestrator.BuildReviewPromptProject(proj, p.Task, p.Task.ExpectedFiles, "go test: pass", "schema.json", p.Task.ID)
			}},
			{"supervisor", func() (string, error) {
				return orchestrator.BuildSupervisorPromptProject(proj, p.Task, p.Task.ExpectedFiles, "go test: pass", "[]", "schema.json", p.Task.ID)
			}},
		}
		for _, sc := range scenarios {
			out, err := sc.prompt()
			if err != nil {
				t.Fatalf("%s %s over budget/error: %v", proj, sc.name, err)
			}
			if len(out) > budget {
				t.Fatalf("%s %s bytes=%d > budget=%d", proj, sc.name, len(out), budget)
			}
			if float64(len(out)) > float64(budget)*1.05 {
				// keep at least ~5% margin for the matrix
				t.Logf("LOW_MARGIN %s %s bytes=%d budget=%d", proj, sc.name, len(out), budget)
			}
			t.Logf("MATRIX %s %s bytes=%d chars=%d budget=%d", proj, sc.name, len(out), len([]rune(out)), budget)
		}
	}
	// Intrinsically oversized valid input must fail with structured budget error.
	huge := p1
	huge.ConfigMessage = strings.Repeat("U", 20000)
	_, metrics, err = orchestrator.BuildOfflineTaskPromptMeasured("P1", huge.Task, huge.Requirements, nil, huge.ConfigMessage)
	if err == nil {
		t.Fatal("oversized prompt did not fail")
	}
	if !errors.Is(err, recipe.ErrContextBudget) {
		t.Fatalf("structured budget error does not unwrap recipe.ErrContextBudget: %v", err)
	}
	var be *orchestrator.PromptBudgetError
	if !asPromptBudgetError(err, &be) || be.BudgetBytes <= 0 || be.ActualBytes <= be.BudgetBytes || be.Section == "" || len(be.Sections) == 0 {
		t.Fatalf("oversized error not structured: %T %v metrics=%+v", err, err, metrics)
	}
	if !strings.Contains(err.Error(), "responsible_section=") || !strings.Contains(err.Error(), "budget_bytes=") {
		t.Fatalf("structured error message lacks details: %v", err)
	}
}

func asPromptBudgetError(err error, target **orchestrator.PromptBudgetError) bool {
	for err != nil {
		if e, ok := err.(*orchestrator.PromptBudgetError); ok {
			*target = e
			return true
		}
		type unwrapper interface{ Unwrap() error }
		u, ok := err.(unwrapper)
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}
