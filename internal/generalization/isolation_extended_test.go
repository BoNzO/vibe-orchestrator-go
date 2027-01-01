package generalization_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/generalization"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recipe"
)

func TestGeneralizationInvarianceToEndpointsFieldsLayoutAndFileCount(t *testing.T) {
	ds := loadDS(t)
	for _, base := range ds.Cases {
		want, _ := generalization.Grade(base)
		variants := []func(*generalization.Case){
			func(c *generalization.Case) {
				c.Domain = "renamed-enterprise-domain"
				c.Candidate["endpoint"] = "/api/v9/renamed/action"
				c.Candidate["json_field"] = "renamedField"
				if nested, ok := c.Candidate["review_json"].(map[string]any); ok {
					nested["endpoint"] = "/renamed"
					nested["response_field"] = "renamed"
				}
			},
			func(c *generalization.Case) {
				if files, ok := c.Candidate["expected_files"].([]any); ok {
					renamed := make([]any, 0, len(files)+3)
					for _, f := range files {
						renamed = append(renamed, strings.ReplaceAll(f.(string), "/", "/renamed/"))
					}
					renamed = append(renamed, "extra/a.go", "extra/b.go", "extra/c_test.go")
					c.Candidate["expected_files"] = renamed
				}
			},
			func(c *generalization.Case) {
				// Reorder independent requirements and replace fixture IDs.
				c.Contract = append([]string(nil), c.Contract...)
				for i, j := 0, len(c.Contract)-1; i < j; i, j = i+1, j-1 {
					c.Contract[i], c.Contract[j] = c.Contract[j], c.Contract[i]
				}
				if ids, ok := c.Candidate["ids"].([]any); ok {
					for i := range ids {
						ids[i] = "fixture-" + string(rune('x'+i))
					}
				}
			},
		}
		for i, mutate := range variants {
			mut := cloneCase(base)
			mutate(&mut)
			got, _ := generalization.Grade(mut)
			if got != want {
				t.Fatalf("variant %d of %s changed verdict %s -> %s", i, base.ID, want, got)
			}
		}
	}
}

func TestGenericProjectRemainsNeutralWhenRecipeIsAbsentAndRolesAreIsolated(t *testing.T) {
	lib, err := recipe.Load(recipeRoot)
	if err != nil {
		t.Fatal(err)
	}
	base := "GLOBAL CONTRACT\nMapped requirements: renamed-ledger-reconciliation\nExpected files: packages/renamed/ledger.go, packages/renamed/ledger_test.go\nDiagnostic literal: RENAMED_CODE_7\nEndpoint: POST /api/v9/reconcile"
	projects := []string{"generic-ledger", "renamed-unknown-domain", "P1"}
	for _, project := range projects {
		for _, role := range []string{"planner", "developer", "reviewer"} {
			out, meta, err := lib.ExtendPrompt(base, role, project)
			if err != nil {
				t.Fatal(err)
			}
			if project == "P1" {
				if len(meta.RecipeIDs) != 2 || meta.RecipeIDs[1] != "p1" {
					t.Fatalf("P1 got wrong recipes: %v", meta.RecipeIDs)
				}
				for _, other := range []string{"[p2]", "[p3]", "[p4]", "[p5]"} {
					if strings.Contains(out, other) {
						t.Fatalf("P1 contaminated by %s", other)
					}
				}
				continue
			}
			if len(meta.RecipeIDs) != 1 || meta.RecipeIDs[0] != "go-general" {
				t.Fatalf("%s/%s got benchmark recipe: %v", project, role, meta.RecipeIDs)
			}
			for _, p := range []string{"[p1]", "[p2]", "[p3]", "[p4]", "[p5]"} {
				if strings.Contains(out, p) {
					t.Fatalf("%s/%s contaminated by %s", project, role, p)
				}
			}
			for _, must := range []string{"renamed-ledger-reconciliation", "RENAMED_CODE_7", "/api/v9/reconcile"} {
				if !strings.Contains(out, must) {
					t.Fatalf("%s/%s dropped project data %q", project, role, must)
				}
			}
		}
	}
}

func TestProductionPackagesContainNoBenchmarkDomainBranches(t *testing.T) {
	forbidden := []string{
		"gostock", "reconify", "booking-system", "go-migration", "fail-on-duplicates",
		"parent-stock", "stylist", "room_id", "used_capacity", "duplicate_input",
		"config:upgrade",
	}
	for _, dir := range []string{"../../internal/recipe", "../../internal/generalization", "../../internal/benchmark", "../../internal/orchestrator"} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
				continue
			}
			raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			lower := strings.ToLower(string(raw))
			for _, term := range forbidden {
				if strings.Contains(lower, term) {
					t.Fatalf("production file %s/%s carries benchmark domain term %q", dir, e.Name(), term)
				}
			}
		}
	}
}
