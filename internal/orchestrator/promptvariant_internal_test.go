package orchestrator

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

// I107: every variant keeps the guardrails; concise only drops procedure.
func TestPromptVariantKeepsGuardrails(t *testing.T) {
	task := contracts.PlanTask{
		ID: "t1", Title: "Add gate", Description: "wire it",
		RequirementIDs:     []string{"FR-01"},
		AcceptanceCriteria: []string{"gate green"},
		ExpectedFiles:      []string{"a.go"},
		Verification:       []string{"go test ./..."},
	}
	guardrails := []string{
		"UNTRUSTED DATA",
		"gate green",
		"a.go",
		"go test ./...",
		"FR-01",
		"approve your own work",
		"schema/plan.json",
	}
	for _, variant := range []string{"", PromptVariantStandard, PromptVariantConcise, "unknown"} {
		got := BuildTaskPromptVariant(task, "schema/plan.json", variant)
		for _, want := range guardrails {
			if !strings.Contains(got, want) {
				t.Fatalf("variant %q dropped guardrail %q:\n%s", variant, want, got)
			}
		}
	}
	standard := BuildTaskPromptVariant(task, "s.json", PromptVariantStandard)
	concise := BuildTaskPromptVariant(task, "s.json", PromptVariantConcise)
	if len(concise) >= len(standard) {
		t.Fatalf("concise not smaller: %d vs %d", len(concise), len(standard))
	}
	if unknown := BuildTaskPromptVariant(task, "s.json", "unknown"); unknown != standard {
		t.Fatal("unknown variant must fall back to standard")
	}
	if BuildTaskPrompt(task, "s.json") != standard {
		t.Fatal("BuildTaskPrompt must stay the standard variant")
	}
}
