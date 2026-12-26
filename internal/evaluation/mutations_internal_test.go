package evaluation

import (
	"os"
	"strings"
	"testing"
)

func TestMutationReportAllApplicableDetected(t *testing.T) {
	rep, err := BuildMutationReport("../../evals")
	if err != nil {
		t.Fatal(err)
	}
	if rep.Total != 15 || rep.Detected != 13 || rep.Survived != 0 || rep.Equivalent != 0 || rep.NotApplicable != 2 || rep.NotCovered != 0 {
		t.Fatalf("mutation report = %+v", rep)
	}
	for _, m := range rep.Mutations {
		if m.Status == "detected" && (!m.PositiveControl || !m.NegativeControl || m.RejectionReason == "") {
			t.Fatalf("detected mutation missing controls/reason: %+v", m)
		}
	}
	if md := rep.Markdown(); !strings.Contains(md, "# M5 grader mutation report") {
		t.Fatal("missing markdown report")
	}
	dir := t.TempDir()
	jsonPath, mdPath := dir+"/m.json", dir+"/m.md"
	if err := WriteMutationReport(rep, jsonPath, mdPath); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(jsonPath); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(mdPath); err != nil {
		t.Fatal(err)
	}
}
