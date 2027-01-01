package orchestrator

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recipe"
)

func TestPromptBudgetDiagnosticsDistinguishLargestDeterminingAndDuplicates(t *testing.T) {
	a := &promptAssembler{}
	desc := "Description: " + strings.Repeat("é", 120) + "\n" // 2 bytes/rune
	a.add("task_description", "task.plan", true, desc)
	a.add("project_instructions", "run.config.message", true, strings.Repeat("p", 100))
	a.add("repair_context", "engine.repair-task", true, strings.Repeat("é", 60)+"\n")
	// 245 + 100 + 121 = 466 bytes; budget 300 -> determining is project_instructions (cumulative 345).
	err := a.budgetError(300, recipe.ErrContextBudget)
	if !errors.Is(err, recipe.ErrContextBudget) {
		t.Fatal("budget error must unwrap ErrContextBudget")
	}
	if err.TotalMandatoryBytes != err.ActualBytes || err.ActualBytes <= 300 || err.OverflowBytes != err.ActualBytes-300 {
		t.Fatalf("byte fields wrong: %+v", err)
	}
	if err.LargestSection != "task_description" || err.DeterminingSection != "project_instructions" || err.Section != err.DeterminingSection {
		t.Fatalf("largest/determining not distinguished: %+v", err)
	}
	if err.ActualChars >= err.ActualBytes || err.ActualChars != utf8.RuneCountInString(a.prompt()) || err.EstimatedTokens != (err.ActualChars+3)/4 {
		t.Fatalf("rune/token accounting wrong: %+v", err)
	}
	if err.RecoverableBytes != len(strings.Repeat("é", 60)+"\n") || len(err.DuplicateSections) != 1 || err.DuplicateSections[0] != "repair_context" || len(err.Duplicates) != 1 || err.Duplicates[0].DuplicateOf != "task_description" {
		t.Fatalf("duplicate diagnostics wrong: %+v", err)
	}
	text := err.Error()
	for _, want := range []string{"largest_section=task_description", "determining_section=project_instructions", "responsible_section=project_instructions", "recoverable_bytes=", "duplicate_sections=repair_context", "actual_chars=", "total_mandatory_bytes="} {
		if !strings.Contains(text, want) {
			t.Fatalf("error text missing %q: %s", want, text)
		}
	}
}
