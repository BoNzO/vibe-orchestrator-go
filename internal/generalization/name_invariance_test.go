package generalization_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/generalization"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recipe"
)

func jsonMarshal(v any) ([]byte, error)     { return json.Marshal(v) }
func jsonUnmarshal(raw []byte, v any) error { return json.Unmarshal(raw, v) }

func cloneCase(c generalization.Case) generalization.Case {
	out := c
	// Re-marshal through JSON to deep copy candidate map.
	raw, _ := jsonMarshal(c.Candidate)
	var cand map[string]any
	_ = jsonUnmarshal(raw, &cand)
	out.Candidate = cand
	return out
}

func TestGeneralizationNamePathLiteralAndOrderInvariance(t *testing.T) {
	ds := loadDS(t)
	for _, base := range ds.Cases {
		res := func(c generalization.Case) (string, []string) { return generalization.Grade(c) }
		want, _ := res(base)
		mut := cloneCase(base)
		mut.ID = "renamed-case-id"
		mut.Domain = "totally-different-domain-name"
		mut.Structure = "renamed structure with different layout"
		// Rename observable diagnostic literal and required literal together.
		if lit, ok := mut.Candidate["required_literal"].(string); ok && lit != "" {
			newLit := "ERR-X9-RENAMED"
			mut.Candidate["output"] = strings.ReplaceAll(mut.Candidate["output"].(string), lit, newLit)
			mut.Candidate["required_literal"] = newLit
		}
		// Rename paths/files/entities consistently.
		if files, ok := mut.Candidate["expected_files"].([]any); ok {
			for i := range files {
				files[i] = strings.ReplaceAll(files[i].(string), "internal/", "packages/newlayout/")
				files[i] = strings.ReplaceAll(files[i].(string), "cmd/", "tools/cli/")
				files[i] = strings.ReplaceAll(files[i].(string), "gote", "altcli")
			}
		}
		if req, ok := mut.Candidate["required_files"].([]any); ok {
			for i := range req {
				req[i] = strings.ReplaceAll(req[i].(string), "internal/", "packages/newlayout/")
				req[i] = strings.ReplaceAll(req[i].(string), "cmd/", "tools/cli/")
				req[i] = strings.ReplaceAll(req[i].(string), "gote", "altcli")
			}
		}
		if _, ok := mut.Candidate["filename"].(string); ok {
			mut.Candidate["filename"] = "renamed-ledger.tsv"
		}
		if raw, ok := mut.Candidate["outline"].(string); ok && raw != "" {
			mut.Candidate["outline"] = strings.ReplaceAll(strings.ReplaceAll(raw, "a.go", "packages/newlayout/renamed.go"), "FR-01", "FR-99")
			mut.Candidate["details"] = strings.ReplaceAll(mut.Candidate["details"].(string), "FR-01", "FR-99")
		}
		if ids, ok := mut.Candidate["ids"].([]any); ok {
			for i := range ids {
				ids[i] = "renamed-fixture-id-" + string(rune('a'+i))
			}
		}
		if taskFiles, ok := mut.Candidate["task_files"].([]any); ok {
			for i := range taskFiles {
				taskFiles[i] = strings.ReplaceAll(taskFiles[i].(string), "internal/", "services/renamed/")
			}
			review, _ := mut.Candidate["review_json"].(map[string]any)
			if findings, ok := review["findings"].([]any); ok {
				for _, f := range findings {
					fm := f.(map[string]any)
					fm["file"] = strings.ReplaceAll(fm["file"].(string), "internal/", "services/renamed/")
				}
			}
		}
		// Reorder contract lines: grader must not depend on order.
		mut.Contract = append([]string(nil), mut.Contract...)
		for i, j := 0, len(mut.Contract)-1; i < j; i, j = i+1, j-1 {
			mut.Contract[i], mut.Contract[j] = mut.Contract[j], mut.Contract[i]
		}
		got, _ := res(mut)
		if got != want {
			t.Fatalf("renamed/restructured %s changed verdict %s -> %s", base.ID, want, got)
		}
	}
}

func TestGenericProjectRecipeNotTiedToBenchmarkNames(t *testing.T) {
	lib, err := recipe.Load(recipeRoot)
	if err != nil {
		t.Fatal(err)
	}
	base := "GLOBAL CONTRACT\nMapped requirements: invoicing-ledger reconciliation\nExpected files: pkg/ledger/reconcile.go, pkg/ledger/reconcile_test.go\nDiagnostic literal: LEDGER_DUP_42\nCLI: ledgerctl reconcile"
	out, meta, err := lib.ExtendPrompt(base, "developer", "ledger-service")
	if err != nil {
		t.Fatal(err)
	}
	if len(meta.RecipeIDs) != 1 || meta.RecipeIDs[0] != "go-general" {
		t.Fatalf("generic project got benchmark recipes: %+v", meta.RecipeIDs)
	}
	for _, p := range []string{"[p1]", "[p2]", "[p3]", "[p4]", "[p5]"} {
		if strings.Contains(out, p) {
			t.Fatalf("generic project contaminated by %s", p)
		}
	}
	for _, must := range []string{"pkg/ledger/reconcile.go", "LEDGER_DUP_42", "ledgerctl reconcile"} {
		if !strings.Contains(out, must) {
			t.Fatalf("generic project lost project data %q", must)
		}
	}
}

func TestGoGeneralRecipeAndGenericPromptsContainNoBenchmarkDomainTerms(t *testing.T) {
	lib, err := recipe.Load(recipeRoot)
	if err != nil {
		t.Fatal(err)
	}
	forbidden := []string{
		"gostock", "parent-stock", "parent stock", "stylist", "barber", "room_id",
		"duplicate_input", "fail-on-duplicates", "go-migration", "config:upgrade",
		"reconify", "salary", "saldo", "reservation_id", "used_capacity",
	}
	raw := ""
	for _, role := range []string{"planner", "developer", "reviewer"} {
		out, meta, err := lib.ExtendPrompt("GLOBAL CONTRACT\nRole: "+role, role, "generic-ledger")
		if err != nil {
			t.Fatal(err)
		}
		if len(meta.RecipeIDs) != 1 || meta.RecipeIDs[0] != "go-general" {
			t.Fatalf("generic project got extra recipes: %+v", meta.RecipeIDs)
		}
		raw += "\n" + out
	}
	lower := strings.ToLower(raw)
	for _, term := range forbidden {
		if strings.Contains(lower, term) {
			t.Fatalf("general prompt layer carries benchmark domain term %q", term)
		}
	}
	// Transferable capability language must remain present after cleanup.
	for _, want := range []string{
		"serialized critical-section", "mock-only concurrent test",
		"state transitions", "real command router", "fixture ids",
	} {
		if !strings.Contains(lower, want) && !strings.Contains(lower, strings.ToLower(want)) {
			t.Fatalf("general prompt lost transferable capability %q", want)
		}
	}
}
