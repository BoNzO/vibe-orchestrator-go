package orchestrator_test

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
)

func planWithExpectedFile(paths ...string) contracts.Plan {
	return contracts.Plan{
		SchemaVersion: contracts.SchemaVersion,
		Requirements:  []contracts.Requirement{{ID: "FR-01", Text: "app", AcceptanceCriteria: "app"}},
		Tasks: []contracts.PlanTask{{
			ID: "t1", Title: "One", DependsOn: []string{}, RequirementIDs: []string{"FR-01"},
			AcceptanceCriteria: []string{"app"}, ExpectedFiles: paths, Verification: []string{"go version"},
		}},
		Risks: []string{}, OpenQuestions: []string{},
	}
}

func TestValidatePlanForRunRejectsUnsafeExpectedFiles(t *testing.T) {
	bad := []string{
		"engine/parser/ (duplicate counting helper, if needed)",
		".git/config",
		"bad\\path.txt",
		"con.txt",
		"trailing./file.txt",
		"café.txt",
	}
	for _, p := range bad {
		if _, err := orchestrator.ValidatePlanForRun(planWithExpectedFile(p)); err == nil {
			t.Fatalf("unsafe expected file %q accepted", p)
		}
	}
	for _, p := range []string{"app.txt", "docs/app/(home)/page.tsx", "docs/app/docs/[[...slug]]/page.tsx"} {
		if _, err := orchestrator.ValidatePlanForRun(planWithExpectedFile(p)); err != nil {
			t.Fatalf("valid expected file %q rejected: %v", p, err)
		}
	}
	_, err := orchestrator.ValidatePlanForRun(planWithExpectedFile("engine/parser/ (duplicate counting helper, if needed)"))
	if err == nil || !strings.Contains(err.Error(), "expected_files") && !strings.Contains(err.Error(), "unsafe candidate path") {
		t.Fatalf("diagnostic does not identify unsafe path: %v", err)
	}
}
