package recipe_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recipe"
)

const recipesRoot = "../../verification-recipes"

func load(t *testing.T) *recipe.Library {
	t.Helper()
	lib, err := recipe.Load(recipesRoot)
	if err != nil {
		t.Fatal(err)
	}
	return lib
}

func copyRecipes(t *testing.T) string {
	t.Helper()
	dst := t.TempDir()
	err := filepath.WalkDir(recipesRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(recipesRoot, path)
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, raw, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

func rehash(t *testing.T, root, id string) {
	t.Helper()
	recipePath := filepath.Join(root, id, "recipe.json")
	raw, err := os.ReadFile(recipePath)
	if err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(root, "manifest.json")
	mraw, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	var m recipe.Manifest
	if err := json.Unmarshal(mraw, &m); err != nil {
		t.Fatal(err)
	}
	sum := sha256Hex(raw)
	for i := range m.Recipes {
		if m.Recipes[i].ID == id {
			m.Recipes[i].SHA256 = sum
		}
	}
	out, _ := json.MarshalIndent(m, "", "  ")
	if err := os.WriteFile(manifestPath, append(out, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func sha256Hex(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func TestLoadVersionedRecipesAndChecks(t *testing.T) {
	lib := load(t)
	ids := lib.IDs()
	if len(ids) != 6 {
		t.Fatalf("recipe ids = %v", ids)
	}
	for _, want := range []string{"go-general", "p1", "p2", "p3", "p4", "p5"} {
		r, ok := lib.Recipe(want)
		if !ok || r.Version == "" || len(r.Digest) != 64 || len(r.Checks) == 0 {
			t.Fatalf("recipe %s missing/incomplete: %+v", want, r)
		}
	}
	// Projects resolve to general + own recipe only.
	rs, err := lib.RecipeForProject("P1")
	if err != nil || len(rs) != 2 || rs[0].ID != "go-general" || rs[1].ID != "p1" {
		t.Fatalf("P1 recipes = %+v err=%v", rs, err)
	}
	if _, err := lib.RecipeForProject("unknown"); !errors.Is(err, recipe.ErrMissingData) {
		t.Fatalf("unknown project accepted: %v", err)
	}
}

func TestComposeStableOrderRoleAndProjectIsolation(t *testing.T) {
	lib := load(t)
	base := recipe.Request{
		Role:           "developer",
		Project:        "P1",
		GlobalContract: "GLOBAL_CONTRACT: keep build green, respect scope.",
		Requirements:   []string{"REQ-P1-1: distinguish logical name from resolved path", "REQ-P1-2: observable diagnostics"},
		Scope:          []string{"internal/cli/foo.go", "internal/cli/foo_test.go"},
		Feedback:       []string{"gate failure: TestFoo expected literal X"},
	}
	comp, err := lib.Compose(base)
	if err != nil {
		t.Fatal(err)
	}
	if comp.ContextChars != len(comp.Prompt) || comp.PromptDigest == "" || comp.ConfigDigest == "" || len(comp.RecipeIDs) != 2 || comp.RecipeVersions[1] != "1.2.0" || len(comp.RecipeDigests[1]) != 64 {
		t.Fatalf("composition trace incomplete: %+v", comp)
	}
	if comp.FeedbackIncluded != 1 || comp.FeedbackTruncated != 0 || comp.ContextChars > comp.ContextBudgetChars {
		t.Fatalf("feedback/context accounting: %+v", comp)
	}
	order := []string{"GLOBAL_CONTRACT", "## Role instructions", "REQ-P1-1", "REQ-P1-2", "## Pertinent recipe constraints", "## Scope", "## Verified feedback"}
	last := -1
	for _, token := range order {
		idx := strings.Index(comp.Prompt, token)
		if idx < 0 || idx <= last {
			t.Fatalf("prompt order broken at %q: idx=%d last=%d\n%s", token, idx, last, comp.Prompt)
		}
		last = idx
	}
	if !strings.Contains(comp.Prompt, "[p1]") || strings.Contains(comp.Prompt, "[p2]") || strings.Contains(comp.Prompt, "[p3]") {
		t.Fatalf("project recipe isolation broken:\n%s", comp.Prompt)
	}
	// Role isolation: planner does not receive developer-only instructions.
	planner, err := lib.Compose(recipe.Request{Role: "planner", Project: "P1", GlobalContract: base.GlobalContract, Requirements: base.Requirements})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(planner.Prompt, "Implement only the task scope") || !strings.Contains(planner.Prompt, "Plan the minimum tasks") {
		t.Fatalf("planner role isolation broken:\n%s", planner.Prompt)
	}
	reviewer, err := lib.Compose(recipe.Request{Role: "reviewer", Project: "P1", GlobalContract: base.GlobalContract, Requirements: base.Requirements, Scope: base.Scope})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(reviewer.Prompt, "Implement only the task scope") || !strings.Contains(reviewer.Prompt, "Evaluate only the task scope") {
		t.Fatalf("reviewer role isolation broken:\n%s", reviewer.Prompt)
	}
	// Snapshot vs run-only checks stay distinguishable.
	kinds := map[string]string{}
	for _, c := range comp.Checks {
		kinds[c.ID] = c.Kind
	}
	if kinds["go-build"] != "snapshot" || kinds["public-prd-check"] != "run_only" {
		t.Fatalf("check kinds = %+v", comp.Checks)
	}
	// Deterministic composition.
	again, err := lib.Compose(base)
	if err != nil || again.PromptDigest != comp.PromptDigest || string(again.Trace()) != string(comp.Trace()) {
		t.Fatal("composition is not deterministic")
	}
	var trace map[string]any
	if err := json.Unmarshal(comp.Trace(), &trace); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"role", "project", "recipe_ids", "recipe_versions", "recipe_digests", "config_digest", "prompt_digest", "requirements_provided", "context_chars", "truncations", "feedback_included", "available_material", "delivered_material"} {
		if _, ok := trace[key]; !ok {
			t.Fatalf("trace missing %s: %s", key, comp.Trace())
		}
	}
}

func TestComposeTruncatesFeedbackAndBlocksMissingOrOversizedMandatory(t *testing.T) {
	lib := load(t)
	req := recipe.Request{Role: "developer", Project: "P2", GlobalContract: "GLOBAL", Requirements: []string{"REQ-1"}, Scope: []string{"a.go"}}
	for i := 0; i < 300; i++ {
		req.Feedback = append(req.Feedback, strings.Repeat("feedback ", 10))
	}
	comp, err := lib.Compose(req)
	if err != nil {
		t.Fatal(err)
	}
	if comp.FeedbackTruncated == 0 || comp.FeedbackIncluded >= len(req.Feedback) || len(comp.Truncations) == 0 {
		t.Fatalf("feedback not bounded: included=%d truncated=%d truncations=%v", comp.FeedbackIncluded, comp.FeedbackTruncated, comp.Truncations)
	}
	if !strings.Contains(comp.Prompt, "REQ-1") || !strings.Contains(comp.Prompt, "[p2]") || comp.ContextChars > comp.ContextBudgetChars {
		t.Fatalf("mandatory content lost/over budget: %+v", comp)
	}
	if _, err := lib.Compose(recipe.Request{}); !errors.Is(err, recipe.ErrMissingData) {
		t.Fatal("empty request accepted")
	}
	if _, err := lib.Compose(recipe.Request{Role: "developer", Project: "P1", GlobalContract: "G", Requirements: []string{"R"}}); !errors.Is(err, recipe.ErrMissingData) {
		t.Fatal("missing developer scope accepted")
	}
	if _, err := lib.Compose(recipe.Request{Role: "other", Project: "P1", GlobalContract: "G", Requirements: []string{"R"}}); !errors.Is(err, recipe.ErrMissingData) {
		t.Fatal("unknown role accepted")
	}
	if _, err := lib.Compose(recipe.Request{Role: "developer", Project: "P1", GlobalContract: strings.Repeat("x", 20000), Requirements: []string{"R"}, Scope: []string{"a"}}); !errors.Is(err, recipe.ErrContextBudget) {
		t.Fatal("oversized mandatory prompt not refused")
	}
	if _, err := lib.Compose(recipe.Request{Role: "developer", Project: "P1", GlobalContract: "G", Requirements: []string{strings.Repeat("r", 13000)}, Scope: []string{"a"}}); !errors.Is(err, recipe.ErrContextBudget) {
		t.Fatal("oversized requirements truncated instead of refused")
	}
}

func TestInvalidRecipeInputsRefused(t *testing.T) {
	// Digests mismatch.
	root := copyRecipes(t)
	recipePath := filepath.Join(root, "p1", "recipe.json")
	raw, _ := os.ReadFile(recipePath)
	if err := os.WriteFile(recipePath, append(raw, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := recipe.Load(root); !errors.Is(err, recipe.ErrDigest) {
		t.Fatalf("digest mismatch accepted: %v", err)
	}

	// Semantic mutations with rehashed manifest.
	mutate := func(name string, fn func(root string)) {
		t.Run(name, func(t *testing.T) {
			root := copyRecipes(t)
			fn(root)
			if _, err := recipe.Load(root); err == nil {
				t.Fatalf("invalid recipe accepted: %s", name)
			}
		})
	}
	mutate("external_path", func(root string) {
		p := filepath.Join(root, "manifest.json")
		raw, _ := os.ReadFile(p)
		var m recipe.Manifest
		_ = json.Unmarshal(raw, &m)
		m.Recipes[1].Path = "../outside.json"
		out, _ := json.MarshalIndent(m, "", "  ")
		_ = os.WriteFile(p, out, 0o644)
	})
	mutate("unknown_check", func(root string) {
		p := filepath.Join(root, "p1", "recipe.json")
		raw, _ := os.ReadFile(p)
		modified := strings.Replace(string(raw), `"go-build"`, `"rm -rf"`, 1)
		_ = os.WriteFile(p, []byte(modified), 0o644)
		rehash(t, root, "p1")
	})
	mutate("incompatible_baseline", func(root string) {
		p := filepath.Join(root, "p1", "recipe.json")
		raw, _ := os.ReadFile(p)
		modified := strings.Replace(string(raw), `"repo-public-v1"`, `"other-baseline"`, 1)
		_ = os.WriteFile(p, []byte(modified), 0o644)
		rehash(t, root, "p1")
	})
	mutate("unknown_field", func(root string) {
		p := filepath.Join(root, "p1", "recipe.json")
		raw, _ := os.ReadFile(p)
		var v map[string]any
		_ = json.Unmarshal(raw, &v)
		v["shell_command"] = "rm -rf /"
		out, _ := json.MarshalIndent(v, "", "  ")
		_ = os.WriteFile(p, out, 0o644)
		rehash(t, root, "p1")
	})
	mutate("unknown_role", func(root string) {
		p := filepath.Join(root, "p1", "recipe.json")
		raw, _ := os.ReadFile(p)
		var v map[string]any
		_ = json.Unmarshal(raw, &v)
		v["roles"].(map[string]any)["admin"] = []string{"grant admin"}
		out, _ := json.MarshalIndent(v, "", "  ")
		_ = os.WriteFile(p, out, 0o644)
		rehash(t, root, "p1")
	})
	mutate("invalid_schema", func(root string) {
		_ = os.WriteFile(filepath.Join(root, "schema.json"), []byte(`{"schema_version":2}`), 0o644)
	})
	mutate("schema_shell_command", func(root string) {
		p := filepath.Join(root, "schema.json")
		raw, _ := os.ReadFile(p)
		_ = os.WriteFile(p, []byte(strings.Replace(string(raw), "go build ./...", "go build ./...; rm -rf /", 1)), 0o644)
	})
}

func TestAddingRecipeLeavesExistingPromptUnchanged(t *testing.T) {
	lib := load(t)
	req := recipe.Request{Role: "developer", Project: "P1", GlobalContract: "GLOBAL", Requirements: []string{"REQ-1"}, Scope: []string{"a.go"}}
	before, err := lib.Compose(req)
	if err != nil {
		t.Fatal(err)
	}
	root := copyRecipes(t)
	newRecipe := map[string]any{
		"id": "p6", "version": "1.0.0", "project": "P6", "baseline": "repo-public-v1",
		"public_requirements":  []string{"A new project recipe without changing global prompts."},
		"roles":                map[string]any{"planner": []string{"Plan P6."}, "developer": []string{"Implement P6."}, "reviewer": []string{"Review P6."}},
		"checks":               []string{"go-build"},
		"scope":                map[string]any{"task": []string{"P6 task files"}, "run": []string{"mandatory host gate"}},
		"context_budget_chars": 6000, "context_budget_unit": "utf8_bytes",
	}
	raw, _ := json.MarshalIndent(newRecipe, "", "  ")
	raw = append(raw, '\n')
	if err := os.MkdirAll(filepath.Join(root, "p6"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "p6", "recipe.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(root, "manifest.json")
	mraw, _ := os.ReadFile(p)
	var m recipe.Manifest
	_ = json.Unmarshal(mraw, &m)
	m.Recipes = append(m.Recipes, recipe.ManifestEntry{ID: "p6", Version: "1.0.0", Project: "P6", Path: "p6/recipe.json", SHA256: sha256Hex(raw)})
	out, _ := json.MarshalIndent(m, "", "  ")
	_ = os.WriteFile(p, append(out, '\n'), 0o644)
	lib2, err := recipe.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	after, err := lib2.Compose(req)
	if err != nil {
		t.Fatal(err)
	}
	if before.PromptDigest != after.PromptDigest || before.Prompt != after.Prompt || before.ConfigDigest != after.ConfigDigest {
		t.Fatal("adding a new recipe changed an existing project's prompt")
	}
	p6, err := lib2.Compose(recipe.Request{Role: "developer", Project: "P6", GlobalContract: "GLOBAL", Requirements: []string{"REQ-P6"}, Scope: []string{"p6.go"}})
	if err != nil || !strings.Contains(p6.Prompt, "[p6]") || strings.Contains(p6.Prompt, "[p1]") {
		t.Fatalf("new recipe composition: %+v err=%v", p6, err)
	}
}
