package orchestrator_test

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
)

// The suggestion prompt is advice, not a plan: it must demand the
// table, the insertion point and the ambiguities without rewriting the
// document or inventing requirements.
func TestBuildPRDSuggestPrompt(t *testing.T) {
	t.Parallel()
	prd := "# PRD\n\nBuild a greeter.\n"
	prompt := orchestrator.BuildPRDSuggestPrompt(prd)
	for _, want := range []string{
		"Suggested table",
		"Where to insert",
		"Ambiguities",
		"never invent requirements",
		prd,
	} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("prompt missing %q", want)
		}
	}
}
