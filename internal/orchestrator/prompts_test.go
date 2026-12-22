package orchestrator_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
)

// absPathRe finds absolute path tokens in rendered prompts.
var absPathRe = regexp.MustCompile(`/[^\s"'(),;\[\]{}<>]+`)

// parenGroupRe matches parenthesized prose like "(critical/major/minor)":
// enumerations, not paths. Real paths our builders emit are always bare,
// so scrubbing these groups before the scan removes prose false positives
// without hiding real references (known paths are asserted separately).
var parenGroupRe = regexp.MustCompile(`\([^()\n]*\)`)

// codeSpanRe matches backtick-quoted literals: the verification policy
// names allowlisted commands (e.g. `./scripts/check`) in code spans,
// which are instructions, not file references.
var codeSpanRe = regexp.MustCompile("`[^`\n]*`")

// TestPromptAbsolutePathsResolve pins I11: every absolute path handed to
// the agent (PRD snapshot, agent schemas, rendered prompt files) must
// exist and be readable, and must appear verbatim so the agent can open
// the same file. A prompt that points outside the worktree at a path the
// agent cannot read fails the whole run at the worst possible time.
func TestDeveloperPromptDelegatesVerification(t *testing.T) {
	t.Parallel()
	task := devTask()
	prompt := orchestrator.BuildTaskPrompt(task, "/tmp/schema.developer.json")
	// The developer sandbox denies bash: asking it to run verification
	// wastes a turn and contradicts the agent definition. The engine
	// runs verification and the gate after the attempt instead.
	if strings.Contains(prompt, "Run the verification") || strings.Contains(prompt, "report exact commands") {
		t.Fatal("developer prompt must not ask the agent to run verification")
	}
	if !strings.Contains(prompt, "engine runs") && !strings.Contains(prompt, "do not run commands") {
		t.Fatal("developer prompt must say the engine runs verification")
	}
	for _, v := range task.Verification {
		if !strings.Contains(prompt, v) {
			t.Fatalf("developer prompt must still list the acceptance checks: missing %q", v)
		}
	}
}

func TestReviewPromptScopeIsTheTask(t *testing.T) {
	t.Parallel()
	task := devTask()
	scope := []string{"y.txt"}
	for name, prompt := range map[string]string{
		"review":     orchestrator.BuildReviewPrompt(task, scope, "gate: pass\n", "/tmp/review.schema.json", task.ID),
		"supervisor": orchestrator.BuildSupervisorPrompt(task, scope, "gate: pass\n", "", "/tmp/review.schema.json", task.ID),
	} {
		if !strings.Contains(prompt, "Task files") || !strings.Contains(prompt, "- y.txt") {
			t.Fatalf("%s prompt must list the task files: %s", name, prompt)
		}
		if !strings.Contains(prompt, "Do not report issues about files outside the task files list") {
			t.Fatalf("%s prompt must forbid out-of-scope findings: %s", name, prompt)
		}
		if !strings.Contains(prompt, "one increment in a multi-task plan") || !strings.Contains(prompt, "do not require unchanged callers or other files outside the task files list to be updated in this task") || !strings.Contains(prompt, "do not choose REWORK") {
			t.Fatalf("%s prompt must confine review to the task increment and forbid rework for future-task wiring: %s", name, prompt)
		}
		if !strings.Contains(prompt, "minor notes never block APPROVE") || !strings.Contains(prompt, "REWORK only for critical or major") {
			t.Fatalf("%s prompt must not block on minor notes: %s", name, prompt)
		}
		if !strings.Contains(prompt, "Run-only protected public test files are intentionally absent") || !strings.Contains(prompt, "do not choose BLOCKED or REWORK solely because such a file named in a finding is unavailable") {
			t.Fatalf("%s prompt must not block on intentionally absent run-only protected tests: %s", name, prompt)
		}
		if !strings.Contains(prompt, "Before requesting REWORK, verify the suggested fix is compatible with existing tests outside the task files list") && !strings.Contains(prompt, "Before requesting REWORK, verify that the suggested fix stays compatible with existing tests outside the task files list") {
			t.Fatalf("%s prompt must require compatibility with existing tests outside task files: %s", name, prompt)
		}
		if !strings.Contains(prompt, "Use REPLAN only when the plan cannot be satisfied within the listed task files at all") || !strings.Contains(prompt, "distinguishing an absent JSON field from an empty value") {
			t.Fatalf("%s prompt must reserve REPLAN for unsatisfiable plans: %s", name, prompt)
		}
		// Unrelated dirty paths are never part of the review scope.
		for _, noise := range []string{"adgr", ".opencode/agents"} {
			if strings.Contains(prompt, noise) {
				t.Fatalf("%s prompt must not list out-of-scope %q: %s", name, noise, prompt)
			}
		}
	}
}

func TestReviewPromptsCarryRequirementEvidenceMapping(t *testing.T) {
	t.Parallel()
	task := devTask()
	task.Description = "write the mapped file"
	task.RequirementIDs = []string{"FR-01", "FR-02"}
	task.AcceptanceCriteria = []string{"file exists", "content matches"}
	scope := []string{"y.txt"}
	for name, prompt := range map[string]string{
		"review":     orchestrator.BuildReviewPrompt(task, scope, "gate: pass\n", "/tmp/review.schema.json", task.ID),
		"supervisor": orchestrator.BuildSupervisorPrompt(task, scope, "gate: pass\n", "", "/tmp/review.schema.json", task.ID),
	} {
		for _, want := range []string{
			"Description: " + task.Description,
			"Acceptance criteria:",
			"- file exists",
			"- content matches",
			"Requirement IDs: FR-01, FR-02.",
			"In requirement_evidence, use each mapped requirement ID listed above as a key with non-empty evidence.",
		} {
			if !strings.Contains(prompt, want) {
				t.Fatalf("%s prompt missing %q: %s", name, want, prompt)
			}
		}
	}
}

func TestPromptAbsolutePathsResolve(t *testing.T) {
	t.Parallel()
	runDir := t.TempDir()

	schemasDir, schemas, err := contracts.MaterializeSchemas()
	if err != nil {
		t.Fatal(err)
	}
	_ = schemasDir
	if len(schemas) != 3 {
		t.Fatalf("expected plan/developer/review schemas, got %v", schemas)
	}

	prdPath := filepath.Join(runDir, "prd.md")
	if err := os.WriteFile(prdPath, []byte("| FR-01 | x | y |\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	promptPath := filepath.Join(runDir, "prompts", "task-t1-1.md")
	if err := os.MkdirAll(filepath.Dir(promptPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(promptPath, []byte("do it"), 0o600); err != nil {
		t.Fatal(err)
	}

	task := devTask()
	prompts := []string{
		orchestrator.BuildTaskPrompt(task, schemas["developer"]),
		orchestrator.BuildPlannerPrompt(prdPath, schemas["plan"], []string{"FR-01"}, "note"),
		orchestrator.BuildReviewPrompt(task, []string{"y.txt"}, "go version: pass (exit 0)\n", schemas["review"], task.ID),
		orchestrator.BuildSupervisorPrompt(task, []string{"y.txt"}, "go version: pass (exit 0)\n", "", schemas["review"], task.ID),
		orchestrator.PromptMessage(promptPath, schemas["plan"]),
	}

	// Every absolute path we handed in must be referenced verbatim.
	known := []string{prdPath, promptPath, schemas["plan"], schemas["developer"], schemas["review"]}
	all := strings.Join(prompts, "\n")
	for _, p := range known {
		if !strings.Contains(all, p) {
			t.Fatalf("rendered prompts must reference %q", p)
		}
	}

	// Every other absolute path mentioned anywhere must exist and be
	// readable: no dangling pointers into files the agent cannot open.
	// Parenthesized enumerations ("(critical/major/minor)") are prose,
	// not paths; real paths our builders emit are always bare.
	scrubbed := parenGroupRe.ReplaceAllString(all, " ")
	scrubbed = codeSpanRe.ReplaceAllString(scrubbed, " ")
	seen := map[string]bool{}
	for _, m := range absPathRe.FindAllString(scrubbed, -1) {
		p := strings.TrimRight(m, ".,:;)]}")
		if seen[p] {
			continue
		}
		seen[p] = true
		fi, err := os.Stat(p)
		if err != nil {
			t.Fatalf("prompt references unreadable path %q: %v", p, err)
		}
		if fi.IsDir() {
			t.Fatalf("prompt references directory %q, want files only", p)
		}
		f, err := os.Open(p)
		if err != nil {
			t.Fatalf("prompt references unopenable file %q: %v", p, err)
		}
		_ = f.Close()
	}
}
