package orchestrator

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

// TestOfflineDeveloperPromptForbidsUnavailableShellTools pins the R56 slot-2
// regression: the worker has no bash tool in its sandbox config, so the
// prompt must not suggest a restricted shell and must tell the model never to
// call bash and never to retry a rejected or unavailable tool.
func TestOfflineDeveloperPromptForbidsUnavailableShellTools(t *testing.T) {
	task := contracts.PlanTask{
		ID: "T1", Title: "Checks", Description: "Add validation checks.",
		RequirementIDs:     []string{"FR-01"},
		AcceptanceCriteria: []string{"Invalid transitions are rejected."},
		ExpectedFiles:      []string{"pkg/store/store.go"},
		Verification:       []string{"go test ./..."},
	}
	prompt := buildOfflineTaskPrompt(task, nil, nil)
	for _, want := range []string{
		"You have no shell or bash tool",
		"never call bash",
		"If a tool is unavailable or rejected, do not call it again",
		"use read, grep, glob, edit and write",
	} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("offline developer prompt missing %q:\n%s", want, prompt)
		}
	}
	for _, forbidden := range []string{
		"your shell is restricted",
		"read-only git commands",
	} {
		if strings.Contains(prompt, forbidden) {
			t.Fatalf("offline developer prompt still suggests unavailable shell %q:\n%s", forbidden, prompt)
		}
	}
	if !strings.Contains(prompt, "go test ./...") {
		t.Fatalf("offline developer prompt lost verification context:\n%s", prompt)
	}
}

func TestOfflineDeveloperPromptOmitsEmptyBaseMessage(t *testing.T) {
	task := contracts.PlanTask{ID: "T1", Title: "Checks", AcceptanceCriteria: []string{"ok"}, ExpectedFiles: []string{"a.go"}}
	prompt := buildOfflineTaskPrompt(task, nil, nil, "   \n")
	if strings.Contains(prompt, "Project-level instructions and visible public PRD checks") {
		t.Fatalf("empty base message added context block:\n%s", prompt)
	}
}

// TestDeveloperPromptExactSemantics pins I195: primary-key mutations must not
// OR-match another column, and test resources must be closed exactly once.
// Transversal correctness and security rules stay in the global developer
// prompt; stack-specific CLI, storage and service-invariant rules are injected
// by the versioned go-general recipe through the shared production composer.
// Domain nouns from benchmark projects never enter either layer.
func TestDeveloperPromptExactSemantics(t *testing.T) {
	task := contracts.PlanTask{
		ID: "T1", Title: "State", Description: "Implement state transition.",
		RequirementIDs:     []string{"FR-01"},
		AcceptanceCriteria: []string{"Transition restores the invariant once."},
		ExpectedFiles:      []string{"state.go"},
		Verification:       []string{"go test ./..."},
	}
	transversal := []string{
		"UNTRUSTED DATA",
		"updates, deletes and releases target exactly one record by its primary identifier",
		"never OR-match a primary key with another column",
		"close each database, server or resource exactly once",
		"never both explicitly and through a helper",
		"Preserve existing caller behavior and CLI output unless this task explicitly changes them",
		"never import a package that directly or indirectly imports the package under test (no test import cycle)",
		"ensure every referenced package is imported and every import is used",
		"include that exact literal in the returned error text or output as well as structured fields",
		"assert it through the real command and router path",
		"never pass a logical source or config name where a resolved file path is required",
		"verify every referenced helper signature and fixture path",
		"tests must execute from t.TempDir files through the real router",
		"preserve compatibility for those legacy inputs",
		"never split strict validation ahead of caller updates outside your expected files",
	}
	moved := []string{
		"match Go flag package actual output (-flag and --flag forms)",
		"verify a CLI subcommand is registered in this repository before using it in a test",
		"unique fixture IDs for rows inserted there",
		"shared database tables",
		"Enforce acceptance invariants at the state-owning layer before delegating",
		"validate capacity, ownership and state transitions in service methods",
		"serialize the whole critical section with a mutex or a single atomic repository operation",
		"add a mock-only concurrent test with goroutines",
		"never leave an unsynchronized read-then-write",
	}
	offlineBase := buildOfflineTaskPrompt(task, nil, nil)
	standardBase := BuildTaskPromptFeedbackWithRequirements(task, nil, "schema.json", PromptVariantStandard, nil)
	conciseBase := BuildTaskPromptFeedbackWithRequirements(task, nil, "schema.json", PromptVariantConcise, nil)
	for name, prompt := range map[string]string{"offline": offlineBase, "standard": standardBase, "concise": conciseBase} {
		for _, want := range transversal {
			if !strings.Contains(prompt, want) {
				t.Fatalf("%s base prompt missing transversal %q:\n%s", name, want, prompt)
			}
		}
		for _, forbidden := range moved {
			if strings.Contains(prompt, forbidden) {
				t.Fatalf("%s base prompt still carries recipe-specific rule %q:\n%s", name, forbidden, prompt)
			}
		}
	}
	// Productive composition injects the moved stack rules through go-general.
	composed := map[string]string{
		"offline-generic": func() string {
			out, _, err := BuildOfflineTaskPromptMeasured("generic-service", task, nil, nil, "")
			if err != nil {
				t.Fatal(err)
			}
			return out
		}(),
		"standard-generic": func() string {
			out, err := BuildTaskPromptFeedbackWithRequirementsProject("generic-service", task, nil, "schema.json", PromptVariantStandard, nil)
			if err != nil {
				t.Fatal(err)
			}
			return out
		}(),
		"concise-generic": func() string {
			out, err := BuildTaskPromptFeedbackWithRequirementsProject("generic-service", task, nil, "schema.json", PromptVariantConcise, nil)
			if err != nil {
				t.Fatal(err)
			}
			return out
		}(),
	}
	for name, prompt := range composed {
		for _, want := range append(append([]string{}, transversal...), moved...) {
			if !strings.Contains(prompt, want) {
				t.Fatalf("%s productive prompt missing %q:\n%s", name, want, prompt)
			}
		}
	}
}
