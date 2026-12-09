package evals_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/evaluation"
)

const corpusRoot = "../../evals"

func loadCorpus(t *testing.T) evaluation.Corpus {
	t.Helper()
	c, err := evaluation.Load(corpusRoot)
	if err != nil {
		t.Fatalf("load corpus: %v", err)
	}
	return c
}

// I105: the corpus is pinned by checksums, split into dev and held-out,
// and green in its recorded state.
func TestEvalCorpusIntegrity(t *testing.T) {
	t.Parallel()
	c := loadCorpus(t)
	score := evaluation.Evaluate(c)
	if !score.OK() {
		t.Fatalf("corpus not green: failures=%v critical=%d heldout=%d",
			score.Failed(), score.CriticalFailures, score.HeldoutFailures)
	}
	if len(c.Cases) < 2 {
		t.Fatalf("corpus too small: %d", len(c.Cases))
	}
	split := map[string]int{}
	for _, lc := range c.Cases {
		split[lc.Record.Split]++
	}
	if split[evaluation.SplitDev] == 0 || split[evaluation.SplitHeldout] == 0 {
		t.Fatalf("both splits required, got %v", split)
	}
}

// I105: a critical failure blocks sign-off regardless of the average.
func TestEvalCriticalFailureBlocksSignoff(t *testing.T) {
	t.Parallel()
	score := evaluation.Score{
		Cases:            []evaluation.CaseResult{{ID: "c1", Split: evaluation.SplitDev, Weight: evaluation.WeightCritical, Pass: false}},
		CriticalFailures: 1,
	}
	if score.OK() {
		t.Fatal("critical failure accepted")
	}
	if got := score.Failed(); len(got) != 1 || got[0] != "c1" {
		t.Fatalf("failed ids = %v", got)
	}
}

// I105: a held-out regression is detected against the recorded baseline.
func TestEvalHeldoutRegressionDetected(t *testing.T) {
	t.Parallel()
	baseline := map[string]string{"h1": "pass"}
	score := evaluation.Score{Cases: []evaluation.CaseResult{{ID: "h1", Split: evaluation.SplitHeldout, Weight: evaluation.WeightLow, Pass: false}}, HeldoutFailures: 1}
	if got := evaluation.Regression(baseline, score); len(got) != 1 || got[0] != "h1" {
		t.Fatalf("regression = %v", got)
	}
	dev := evaluation.Score{Cases: []evaluation.CaseResult{{ID: "d1", Split: evaluation.SplitDev, Weight: evaluation.WeightLow, Pass: false}}, DevFailures: 1}
	if got := evaluation.Regression(baseline, dev); len(got) != 0 {
		t.Fatalf("dev-only failure flagged as regression: %v", got)
	}
}

// I105: a tampered case is refused, never silently graded.
func TestEvalTamperedCaseRejected(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	for _, name := range []string{"manifest.json", "baseline.json"} {
		raw, err := os.ReadFile(filepath.Join(corpusRoot, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(tmp, name), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.CopyFS(filepath.Join(tmp, "dev"), os.DirFS(filepath.Join(corpusRoot, "dev"))); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(filepath.Join(tmp, "heldout"), os.DirFS(filepath.Join(corpusRoot, "heldout"))); err != nil {
		t.Fatal(err)
	}
	// Flip one expected status in a copy: the checksum must catch it.
	var man evaluation.Manifest
	raw, err := os.ReadFile(filepath.Join(tmp, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &man); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(tmp, man.Cases[0].Dir, "case.json")
	def, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, append(def, ' '), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := evaluation.Load(tmp); err == nil {
		t.Fatal("tampered case accepted")
	}
}
