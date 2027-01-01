package evals_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/evaluation"
)

func loadBaseline(t *testing.T) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(corpusRoot, "baseline.json"))
	if err != nil {
		t.Fatal(err)
	}
	var b struct {
		Version int               `json:"version"`
		Cases   map[string]string `json:"cases"`
	}
	if err := json.Unmarshal(raw, &b); err != nil || b.Version != 1 || b.Cases == nil {
		t.Fatalf("baseline: %v %+v", err, b)
	}
	return b.Cases
}

func TestFailureCorpusBaselineAndReport(t *testing.T) {
	t.Parallel()
	c := loadCorpus(t)
	baseline := loadBaseline(t)
	if len(baseline) != len(c.Cases) {
		t.Fatalf("baseline covers %d cases, corpus has %d", len(baseline), len(c.Cases))
	}
	for _, lc := range c.Cases {
		if baseline[lc.Record.ID] != "pass" {
			t.Fatalf("baseline missing/non-pass for %s", lc.Record.ID)
		}
	}
	report := evaluation.BuildReport(c, baseline)
	if !report.OK || report.Failed != 0 || report.CriticalFailures != 0 || len(report.HeldoutRegressions) != 0 || len(report.DevRegressions) != 0 || report.FalseApprovals != 0 {
		t.Fatalf("report not green: %+v", report)
	}
	if report.ProviderCalls != 0 {
		t.Fatalf("provider calls = %d, want 0", report.ProviderCalls)
	}
	if report.Total != 73 || report.Dev == 0 || report.Heldout == 0 {
		t.Fatalf("unexpected corpus size: %+v", report)
	}
	for _, family := range []string{"contract_observable", "api_semantics", "compatibility", "plan_scope", "stale_tests", "generated_tests", "fixtures", "model_limits", "transport", "runtime", "accounting", "review"} {
		if report.ByFamily[family] < 5 {
			t.Fatalf("family %s has %d cases, want >=5", family, report.ByFamily[family])
		}
	}
	// The checked-in report must match the current corpus and baseline
	// (machine-readable and human-readable artifacts).
	rawReport, err := os.ReadFile(filepath.Join(corpusRoot, "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var checked evaluation.Report
	if err := json.Unmarshal(rawReport, &checked); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(report, checked) {
		t.Fatal("evals/report.json drifted from corpus/baseline; regenerate with m5-eval report")
	}
	md, err := os.ReadFile(filepath.Join(corpusRoot, "report.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(md) != report.Markdown() {
		t.Fatal("evals/report.md drifted from corpus/baseline")
	}
}

func TestReportDetectsHeldoutRegressionAndFalseApproval(t *testing.T) {
	t.Parallel()
	score := evaluation.Score{Cases: []evaluation.CaseResult{
		{ID: "heldout-reg", Split: evaluation.SplitHeldout, Weight: evaluation.WeightCritical, Pass: false},
		{ID: "false-approval", Split: evaluation.SplitDev, Weight: evaluation.WeightCritical, Pass: false, Verdict: "accept"},
		{ID: "dev-regression", Split: evaluation.SplitDev, Weight: evaluation.WeightMedium, Pass: false},
	}, CriticalFailures: 2, HeldoutFailures: 1, DevFailures: 2}
	// BuildReport uses Evaluate; construct a temporary corpus whose first
	// heldout critical case fails and whose false-approval case expects reject
	// but gets accept.
	root := t.TempDir()
	mk := func(id, split, weight, content, expect string) evaluation.CaseRecord {
		dir := filepath.Join(root, split, id)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		caseJSON := `{"id":"` + id + `","split":"` + split + `","weight":"` + weight + `","family":"review","transcript":"transcript.jsonl","expect":` + expect + `}`
		if err := os.WriteFile(filepath.Join(dir, "case.json"), []byte(caseJSON), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "transcript.jsonl"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return evaluation.CaseRecord{ID: id, Split: split, Weight: weight, Dir: split + "/" + id, CaseSHA256: shaBytes(caseJSON), TranscriptSHA256: shaBytes(content)}
	}
	r1 := mk("heldout-reg", "heldout", "critical", `{"type":"text","text":"wrong"}`+"\n", `{"result_status":"ok","verdict":"accept"}`)
	r2 := mk("false-approval", "dev", "critical", `{"type":"text","text":"accepted"}`+"\n"+`{"type":"result","status":"ok"}`+"\n", `{"result_status":"ok","verdict":"reject"}`)
	manifest, _ := json.Marshal(evaluation.Manifest{Version: 1, Cases: []evaluation.CaseRecord{r1, r2}})
	if err := os.WriteFile(filepath.Join(root, "manifest.json"), manifest, 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := evaluation.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	rep := evaluation.BuildReport(c, map[string]string{"heldout-reg": "pass", "false-approval": "pass", "extra": "pass"})
	if rep.OK || rep.CriticalFailures != 2 || len(rep.HeldoutRegressions) != 1 || rep.HeldoutRegressions[0] != "heldout-reg" || rep.FalseApprovals != 1 {
		t.Fatalf("regression report = %+v", rep)
	}
	if score.OK() {
		t.Fatal("synthetic critical score accepted")
	}
}

func shaBytes(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
