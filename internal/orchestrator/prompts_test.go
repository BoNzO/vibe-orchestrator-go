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
		orchestrator.BuildReviewPrompt(task, []string{"y.txt"}, "go version: pass (exit 0)\n", schemas["review"]),
		orchestrator.BuildSupervisorPrompt(task, []string{"y.txt"}, "go version: pass (exit 0)\n", "", schemas["review"]),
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
