package orchestrator_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
)

const convertedPRD = `# Greeter

| ID | Priority | Requirement | Acceptance |
|---|---|---|---|
| FR-01 | P0 | Add greeting.txt with one line hello | greeting.txt exists with one line hello |
`

func TestBuildPRDConvertPrompt(t *testing.T) {
	t.Parallel()
	prompt := orchestrator.BuildPRDConvertPrompt("# Raw\n\nWe need a greeter.\n")
	for _, want := range []string{
		"COMPLETE document",
		"| ID | Priority | Requirement | Acceptance |",
		"FR-##",
		"NFR-##",
		"two or more digits",
		"Open questions",
		"no code fences",
		"# Raw",
	} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("conversion prompt must contain %q:\n%s", want, prompt)
		}
	}
}

func TestConvertPRDAcceptsValidDocument(t *testing.T) {
	t.Parallel()
	stub := &stubRunner{outcome: okOutcome(convertedPRD)}
	res, err := orchestrator.ConvertPRD(context.Background(), stub, orchestrator.ConvertPRDRequest{
		Markdown:   "# Raw\n\nWe need a greeter.\n",
		Executable: "fake-opencode",
		Agent:      "prd-converter",
		Model:      "test/model",
		Timeout:    time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Requirements) != 1 || res.Requirements[0] != "FR-01" {
		t.Fatalf("requirements: %v", res.Requirements)
	}
	if !strings.Contains(res.Markdown, "# Greeter") {
		t.Fatalf("converted document: %q", res.Markdown)
	}
	if stub.calls != 1 {
		t.Fatalf("expected one model call, got %d", stub.calls)
	}
	if stub.last.WorkDir == "" || !strings.Contains(stub.last.WorkDir, "vibe-prd-convert-") {
		t.Fatalf("converter must run in a temp dir, got %q", stub.last.WorkDir)
	}
	if strings.Contains(stub.last.Message, "# Raw") {
		t.Fatal("the PRD must travel in the prompt file, not argv")
	}
}

func TestConvertPRDStripsWholeDocumentFence(t *testing.T) {
	t.Parallel()
	fenced := "```markdown\n" + convertedPRD + "```"
	res, err := orchestrator.ConvertPRD(context.Background(), &stubRunner{outcome: okOutcome(fenced)},
		orchestrator.ConvertPRDRequest{Markdown: "# Raw", Executable: "fake", Agent: "prd-converter"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(res.Markdown, "```") || strings.Contains(res.Markdown, "```markdown") {
		t.Fatalf("the wrapping fence must be stripped: %q", res.Markdown)
	}
}

func TestConvertPRDRefusesInvalidOutput(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"prose without IDs": "# Greeter\n\nWe need a greeter.\n",
		"stray scheme":      "| REQ-01 | P0 | Greeter | exists |\n| FR-01 | P0 | Greeter | exists |\n",
		"empty answer":      "",
	}
	for name, doc := range cases {
		_, err := orchestrator.ConvertPRD(context.Background(), &stubRunner{outcome: okOutcome(doc)},
			orchestrator.ConvertPRDRequest{Markdown: "# Raw", Executable: "fake", Agent: "prd-converter"})
		if err == nil {
			t.Errorf("%s: expected rejection", name)
		}
	}
}

func TestConvertPRDRequiresTerminalStop(t *testing.T) {
	t.Parallel()
	bad := opencode.Outcome{Result: opencode.Result{Texts: []string{convertedPRD}, TerminalReason: "tool-calls"}}
	_, err := orchestrator.ConvertPRD(context.Background(), &stubRunner{outcome: bad},
		orchestrator.ConvertPRDRequest{Markdown: "# Raw", Executable: "fake", Agent: "prd-converter"})
	if err == nil || !strings.Contains(err.Error(), "terminal") {
		t.Fatalf("expected a terminal-step error, got %v", err)
	}
}

func TestConvertPRDRequiresInput(t *testing.T) {
	t.Parallel()
	_, err := orchestrator.ConvertPRD(context.Background(), &stubRunner{outcome: okOutcome(convertedPRD)},
		orchestrator.ConvertPRDRequest{Markdown: "   ", Executable: "fake", Agent: "prd-converter"})
	if err == nil {
		t.Fatal("empty PRD must be refused")
	}
}
