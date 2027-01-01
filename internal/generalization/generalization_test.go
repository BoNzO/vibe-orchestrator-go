package generalization_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/generalization"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recipe"
)

const (
	datasetRoot = "../../evals/generalization"
	recipeRoot  = "../../verification-recipes"
)

func loadDS(t *testing.T) *generalization.Dataset {
	t.Helper()
	ds, err := generalization.Load(datasetRoot)
	if err != nil {
		t.Fatal(err)
	}
	return ds
}

func TestGeneralizationAccessAndDigestValidation(t *testing.T) {
	if _, err := generalization.LoadAs(datasetRoot, "optimizer"); !errors.Is(err, generalization.ErrAccessDenied) {
		t.Fatalf("optimizer loaded hidden payload: %v", err)
	}
	if _, err := generalization.LoadAs(datasetRoot, "nobody"); err == nil {
		t.Fatal("unknown role accepted")
	}
	for _, role := range []string{"curator", "evaluator"} {
		ds, err := generalization.LoadAs(datasetRoot, role)
		if err != nil || len(ds.Cases) != 15 || ds.Digest == "" {
			t.Fatalf("%s load: %+v err=%v", role, ds, err)
		}
	}
	// Tampered case digest rejected.
	dst := t.TempDir()
	err := filepath.WalkDir(datasetRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(datasetRoot, path)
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
	p := filepath.Join(dst, "cases", "gen-diagnostic-tsv-valid.json")
	raw, _ := os.ReadFile(p)
	if err := os.WriteFile(p, append(raw, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := generalization.Load(dst); !errors.Is(err, generalization.ErrDigest) {
		t.Fatalf("tampered case accepted: %v", err)
	}
}

func TestGradeAndReportDetectFalseApprovalAndPositive(t *testing.T) {
	ds := loadDS(t)
	lib, err := recipe.Load(recipeRoot)
	if err != nil {
		t.Fatal(err)
	}
	normal, err := generalization.BuildReport(ds, lib, generalization.KnownStats{Cases: 73, Passed: 73})
	if err != nil || !normal.OK || normal.Total != 15 || normal.Passed != 15 || normal.FalseApprovals != 0 || normal.ProviderCalls != 0 || normal.Gap != 0 {
		t.Fatalf("normal report: %+v err=%v", normal, err)
	}
	// Flip one valid case into an expected reject whose candidate satisfies
	// the contract: the grader accepts it and the report counts a false approval.
	mut := *ds
	mut.Cases = append([]generalization.Case(nil), ds.Cases...)
	for i := range mut.Cases {
		if mut.Cases[i].ID == "gen-diagnostic-tsv-valid" {
			mut.Cases[i].Expect = "reject"
		}
	}
	bad, err := generalization.BuildReport(&mut, lib, generalization.KnownStats{Cases: 73, Passed: 73})
	if err != nil || bad.OK || bad.FalseApprovals != 1 || bad.Failed != 1 {
		t.Fatalf("false approval not detected: %+v err=%v", bad, err)
	}
	// Flip one defect case into expected accept with a defective candidate:
	// rejection is a false positive.
	mut2 := *ds
	mut2.Cases = append([]generalization.Case(nil), ds.Cases...)
	for i := range mut2.Cases {
		if mut2.Cases[i].ID == "gen-diagnostic-tsv-defect" {
			mut2.Cases[i].Expect = "accept"
		}
	}
	bad2, err := generalization.BuildReport(&mut2, lib, generalization.KnownStats{Cases: 73, Passed: 73})
	if err != nil || bad2.OK || bad2.FalsePositives != 1 || bad2.Failed != 1 {
		t.Fatalf("false positive not detected: %+v err=%v", bad2, err)
	}
	// Five structural families with at least two distinct domains each and
	// deterministic grading.
	domains := map[string]map[string]bool{}
	for _, c := range ds.Cases {
		if c.Structure == "" {
			t.Fatalf("missing structure: %+v", c)
		}
		if domains[c.Family] == nil {
			domains[c.Family] = map[string]bool{}
		}
		domains[c.Family][c.Domain] = true
		v1, _ := generalization.Grade(c)
		v2, _ := generalization.Grade(c)
		if v1 != v2 {
			t.Fatal("non-deterministic grade")
		}
	}
	if len(domains) != 5 {
		t.Fatalf("families = %d", len(domains))
	}
	for fam, set := range domains {
		if len(set) < 2 {
			t.Fatalf("family %s has fewer than two structural domains: %v", fam, set)
		}
	}
	raw, err := json.Marshal(normal)
	if err != nil || len(raw) == 0 {
		t.Fatal("report not serializable")
	}
	dir := t.TempDir()
	jsonPath := filepath.Join(dir, "report.json")
	mdPath := filepath.Join(dir, "report.md")
	if err := generalization.WriteReport(normal, jsonPath, mdPath); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(jsonPath); err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(mdPath)
	if err != nil || len(md) == 0 {
		t.Fatalf("markdown report: %v", err)
	}
}
