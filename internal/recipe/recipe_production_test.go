package recipe_test

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recipe"
)

func TestExtendPromptProductionIsolationIdempotenceAndGenericProject(t *testing.T) {
	lib := load(t)
	base := "GLOBAL CONTRACT\nRole: developer\nMapped requirements: FR-01\nScope: a.go\nFeedback: gate failed"
	prev := ""
	for _, project := range []string{"P1", "P2", "P3", "P4", "P5"} {
		out, meta, err := lib.ExtendPrompt(base, "developer", project)
		if err != nil {
			t.Fatalf("%s: %v", project, err)
		}
		lower := strings.ToLower(project)
		if !strings.Contains(out, "["+lower+"]") || !strings.Contains(out, "["+"go-general"+"]") {
			t.Fatalf("%s recipe missing:\n%s", project, out)
		}
		if !strings.Contains(out, base) {
			t.Fatalf("%s lost base prompt", project)
		}
		if len(meta.RecipeIDs) != 2 || len(meta.Digests) != 2 || meta.ConfigDigest == "" || meta.PromptDigest == "" || len(meta.Checks) == 0 || !json.Valid(meta.JSON()) {
			t.Fatalf("%s meta incomplete: %+v", project, meta)
		}
		for _, other := range []string{"p1", "p2", "p3", "p4", "p5"} {
			if other != lower && strings.Contains(out, "["+other+"]") {
				t.Fatalf("%s prompt contaminated by %s:\n%s", project, other, out)
			}
		}
		if prev != "" && out == prev {
			t.Fatal("different projects produced identical prompt")
		}
		prev = out
		// Applying the same recipe again must not duplicate context.
		again, meta2, err := lib.ExtendPrompt(out, "developer", project)
		if err != nil || again != out || meta2.PromptDigest != meta.PromptDigest || strings.Count(again, "<!-- recipe ") != 1 {
			t.Fatalf("%s repeated composition duplicated/changed prompt: err=%v count=%d", project, err, strings.Count(again, "<!-- recipe "))
		}
		// Role separation.
		planner, _, err := lib.ExtendPrompt("GLOBAL", "planner", project)
		if err != nil || strings.Contains(planner, "Implement only the task scope") {
			t.Fatalf("%s planner role leaked developer instructions", project)
		}
	}
	// Generic project outside M5 gets go-general only.
	generic, meta, err := lib.ExtendPrompt(base, "developer", "generic-billing-service")
	if err != nil || len(meta.RecipeIDs) != 1 || meta.RecipeIDs[0] != "go-general" {
		t.Fatalf("generic project: %+v err=%v", meta, err)
	}
	if !strings.Contains(generic, "[go-general]") || strings.Contains(generic, "[p1]") {
		t.Fatal("generic project contaminated with M5 project recipe")
	}
	// Idempotent role/project validation errors.
	if _, _, err := lib.ExtendPrompt("", "developer", "P1"); !errors.Is(err, recipe.ErrMissingData) {
		t.Fatal("empty base accepted")
	}
	if _, _, err := lib.ExtendPrompt("base", "admin", "P1"); !errors.Is(err, recipe.ErrMissingData) {
		t.Fatal("unknown role accepted")
	}
	if _, _, err := lib.ExtendPrompt("base", "developer", "P1"); err != nil {
		t.Fatal(err)
	}
	// Oversized base fails closed.
	if _, _, err := lib.ExtendPrompt(strings.Repeat("x", 13000), "developer", "P1"); !errors.Is(err, recipe.ErrContextBudget) {
		t.Fatal("oversized base accepted")
	}
}

func TestExtendPromptMissingOrAlteredRecipeFailsClosed(t *testing.T) {
	root := copyRecipes(t)
	// Remove p1 entry from manifest to simulate missing M5 recipe.
	p := root + "/manifest.json"
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var m recipe.Manifest
	if err := jsonUnmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	kept := m.Recipes[:0]
	for _, r := range m.Recipes {
		if r.ID != "p1" {
			kept = append(kept, r)
		}
	}
	m.Recipes = kept
	out, _ := jsonMarshalIndent(m)
	if err := os.WriteFile(p, out, 0o644); err != nil {
		t.Fatal(err)
	}
	lib, err := recipe.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := lib.ExtendPrompt("base", "developer", "P1"); !errors.Is(err, recipe.ErrMissingData) {
		t.Fatalf("missing P1 recipe did not fail closed: %v", err)
	}
	// Altered recipe digest is rejected at load.
	root2 := copyRecipes(t)
	recipePath := root2 + "/p2/recipe.json"
	raw2, _ := os.ReadFile(recipePath)
	if err := os.WriteFile(recipePath, append(raw2, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := recipe.Load(root2); !errors.Is(err, recipe.ErrDigest) {
		t.Fatalf("altered recipe accepted: %v", err)
	}
}

func jsonUnmarshal(raw []byte, v any) error { return json.Unmarshal(raw, v) }
func jsonMarshalIndent(v any) ([]byte, error) {
	raw, err := json.MarshalIndent(v, "", "  ")
	return append(raw, '\n'), err
}
