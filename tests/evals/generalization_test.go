package evals_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/evaluation"
	"github.com/BoNzO/vibe-boilerplate-go/internal/generalization"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recipe"
)

func TestGeneralizationReportMatchesCheckedArtifacts(t *testing.T) {
	t.Parallel()
	ds, err := generalization.LoadAs(filepath.Join(corpusRoot, "generalization"), "evaluator")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := generalization.LoadAs(filepath.Join(corpusRoot, "generalization"), "optimizer"); err == nil {
		t.Fatal("optimizer loaded hidden generalization payload")
	}
	lib, err := recipe.Load(filepath.Join(corpusRoot, "..", "verification-recipes"))
	if err != nil {
		t.Fatal(err)
	}
	// Known reference comes from the real hermetic eval corpus/baseline.
	knownReport := evaluation.BuildReport(loadCorpus(t), loadBaseline(t))
	rep, err := generalization.BuildReport(ds, lib, generalization.KnownStats{Cases: knownReport.Total, Passed: knownReport.Passed})
	if err != nil {
		t.Fatal(err)
	}
	if !rep.OK || rep.Total != 15 || rep.Passed != 15 || rep.FalseApprovals != 0 || rep.FalsePositives != 0 || rep.ProviderCalls != 0 || rep.CostUSD != 0 {
		t.Fatalf("generalization report not green: %+v", rep)
	}
	rawChecked, err := os.ReadFile(filepath.Join(corpusRoot, "generalization", "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var checked generalization.Report
	if err := json.Unmarshal(rawChecked, &checked); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(rep, checked) {
		t.Fatal("evals/generalization/report.json drifted; regenerate with m5-generalization")
	}
	md, err := os.ReadFile(filepath.Join(corpusRoot, "generalization", "report.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(md) != rep.Markdown() {
		t.Fatal("evals/generalization/report.md drifted")
	}
	// Hermetic recipe composition never includes hidden dataset payload.
	for _, c := range rep.RoleComparisons {
		if !c.RequirementsPreserved || !c.ProtocolDecisionEqual || c.RecipeChars <= c.GeneralChars {
			t.Fatalf("recipe comparison invalid: %+v", c)
		}
	}
}
