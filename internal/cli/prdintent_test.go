package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/cli"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

const intentSheet = `{
  "version": 1,
  "goal": "Show <candidate> to the operator",
  "in_scope": ["Read a completed run"],
  "out_of_scope": ["Publish the candidate"],
  "assumptions": [],
  "open_questions": [],
  "proofs": {
    "NFR-01": "Measure startup time",
    "FR-01": "Check greeting.txt exists"
  }
}`

func TestPRDIntentPreview(t *testing.T) {
	dir := t.TempDir()
	prd := writePRD(t, dir, prdValid)
	intent := filepath.Join(dir, "intent.json")
	if err := os.WriteFile(intent, []byte(intentSheet), 0o600); err != nil {
		t.Fatal(err)
	}
	before := snapshotFiles(t, dir)
	args := []string{"prd", "intent", "--prd", prd, "--intent", intent}
	var first, second, diag bytes.Buffer
	for _, out := range []*bytes.Buffer{&first, &second} {
		if code := cli.Run(args, out, &diag); code != cli.ExitOK {
			t.Fatalf("intent exit %d: %s", code, diag.String())
		}
	}
	got := first.String()
	if got != second.String() || !strings.HasPrefix(got, prdValid) {
		t.Fatal("preview was nondeterministic or modified the original PRD")
	}
	if !strings.Contains(got, "intent --> FR_01[FR-01]") || !strings.Contains(got, "intent --> NFR_01[NFR-01]") {
		t.Fatalf("missing requirement graph: %s", got)
	}
	_, graph, ok := strings.Cut(got, "```mermaid\n")
	if !ok || strings.Contains(graph, "Show") || strings.Contains(got, "<candidate>") {
		t.Fatal("intent free text entered the graph or rendered unescaped")
	}
	if !contracts.CheckReadiness(got, true).OK() {
		t.Fatal("preview is not a strict PRD")
	}
	preview := filepath.Join(t.TempDir(), "confirmed.md")
	if err := os.WriteFile(preview, first.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	diag.Reset()
	if code := cli.Run([]string{"prd", "check", "--strict", "--prd", preview}, &bytes.Buffer{}, &diag); code != cli.ExitOK {
		t.Fatalf("strict PRD check exit %d: %s", code, diag.String())
	}
	assertSameFiles(t, before, dir)
}

func TestPRDIntentRejectsIncompletePreview(t *testing.T) {
	for _, tc := range []struct {
		name, prd, sheet, message string
	}{
		{"unresolved", prdValid, strings.Replace(intentSheet, `"open_questions": []`, `"open_questions": ["Which view?"]`, 1), "open questions"},
		{"omitted questions", prdValid, strings.Replace(intentSheet, `"open_questions": [],`, "", 1), "open_questions"},
		{"unknown field", prdValid, strings.Replace(intentSheet, `"version": 1`, `"version": 1, "approved": true`, 1), "unknown field"},
		{"duplicate field", prdValid, strings.Replace(intentSheet, `"version": 1`, `"version": 1, "version": 1`, 1), "JSON"},
		{"wrong version", prdValid, strings.Replace(intentSheet, `"version": 1`, `"version": 2`, 1), "version"},
		{"missing requirement proof", prdValid, strings.Replace(intentSheet, `"NFR-01": "Measure startup time",`, "", 1), "proof"},
		{"foreign requirement proof", prdValid, strings.Replace(intentSheet, "NFR-01", "FR-99", 1), "proof"},
		{"requirement in free text", prdValid, strings.Replace(intentSheet, "Read a completed run", "Read a completed run for FR-99", 1), "requirement IDs"},
		{"missing acceptance", strings.Replace(prdValid, "greeting.txt exists", "", 1), intentSheet, "acceptance"},
		{"prose only requirement", "# PRD\nFR-01\nNFR-01\n", intentSheet, "requirements table"},
		{"already enriched", prdValid + "\n## Pre-plan intent\n", intentSheet, "already contains"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			prd := writePRD(t, dir, tc.prd)
			intent := filepath.Join(dir, "intent.json")
			if err := os.WriteFile(intent, []byte(tc.sheet), 0o600); err != nil {
				t.Fatal(err)
			}
			before := snapshotFiles(t, dir)
			var out, diag bytes.Buffer
			if code := cli.Run([]string{"prd", "intent", "--prd", prd, "--intent", intent}, &out, &diag); code != cli.ExitError || out.Len() != 0 || !strings.Contains(diag.String(), tc.message) {
				t.Fatalf("exit %d, stdout=%q, stderr=%q (expected %q)", code, out.String(), diag.String(), tc.message)
			}
			assertSameFiles(t, before, dir)
		})
	}
}
