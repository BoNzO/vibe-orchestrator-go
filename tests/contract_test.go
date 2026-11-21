// Contract tests: the template stays a valid, secret-free repo.
package contract_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

var requiredFiles = []string{
	"AGENTS.md", "AGENTS.it.md", "README.md", "README.it.md",
	"Makefile", "CORE_VERSION",
	"go.mod", ".golangci.yml",
	".gitignore", ".env.example",
	".githooks/pre-commit",
	".opencode/opencode.json",
	".opencode/agents/architect.md",
	".opencode/agents/developer.md",
	".opencode/agents/code-reviewer.md",
	".opencode/agents/explore.md",
	"opencode/AGENTS.md",
	"scripts/check", "scripts/doctor", "scripts/logs",
	"scripts/bench", "scripts/support-bundle",
	"docs/en/RULES.md", "docs/it/RULES.md",
}

var docPairs = []string{
	"RULES.md", "GUARDRAILS.md", "DEBUGGING.md",
	"SECURITY.md", "DOD.md", "CORE.md", "PRD.md", "RELEASE.md",
	// Quality-process contract: these are enforced, not advisory.
	"INVARIANTS.md", "ACCEPTED-RISKS.md", "SMOKE.md",
}

var skipDirs = map[string]bool{
	".git": true, "bin": true, ".vscode": true,
	// Local-only or generated content: never part of the committed repo.
	"node_modules": true, ".vibe": true, "dist": true, ".bench": true,
}

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "AGENTS.md")); err != nil {
		t.Fatalf("cannot locate repo root: %v", err)
	}
	return root
}

func TestRequiredFilesExist(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	for _, f := range requiredFiles {
		if _, err := os.Stat(filepath.Join(root, f)); err != nil {
			t.Errorf("missing template file: %s", f)
		}
	}
}

func TestNoAbsoluteHomePaths(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	var hits []string
	_ = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			if skipDirs[info.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		if rel == filepath.Join("tests", "contract_test.go") {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		text := string(data)
		for _, marker := range []string{"/Users/", "/home/", os.Getenv("HOME")} {
			if marker != "" && strings.Contains(text, marker) {
				hits = append(hits, rel+": "+marker)
			}
		}
		return nil
	})
	if len(hits) > 0 {
		t.Fatalf("absolute paths leaked:\n%s", strings.Join(hits, "\n"))
	}
}

func TestNoCommittedSecrets(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	var hits []string
	_ = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			if skipDirs[info.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(p, ".pem") || strings.HasSuffix(p, ".key") {
			rel, _ := filepath.Rel(root, p)
			hits = append(hits, rel)
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		if rel == filepath.Join("tests", "contract_test.go") {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		for _, token := range []string{"ghp_", "gho_", "xoxb-", "xoxp-"} {
			if strings.Contains(string(data), token) {
				hits = append(hits, rel+": "+token)
			}
		}
		return nil
	})
	if len(hits) > 0 {
		t.Fatalf("possible secrets:\n%s", strings.Join(hits, "\n"))
	}
}

func TestDocsBilingualAndPaired(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	for _, name := range docPairs {
		for _, lang := range []string{"en", "it"} {
			p := filepath.Join(root, "docs", lang, name)
			if _, err := os.Stat(p); err != nil {
				t.Errorf("missing docs/%s/%s", lang, name)
			}
		}
	}
}

func TestHooksExecutable(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	for _, rel := range []string{
		"scripts/check", "scripts/doctor", "scripts/logs",
		"scripts/bench", "scripts/support-bundle",
		".githooks/pre-commit",
	} {
		fi, err := os.Stat(filepath.Join(root, rel))
		if err != nil {
			t.Errorf("missing %s", rel)
			continue
		}
		if fi.Mode().Perm()&0o111 == 0 {
			t.Errorf("%s is not executable", rel)
		}
	}
}

func TestOpencodeConfigParses(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	data, err := os.ReadFile(filepath.Join(root, ".opencode", "opencode.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Instructions []string `json:"instructions"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatalf("opencode.json is not valid JSON: %v", err)
	}
	if len(cfg.Instructions) == 0 {
		t.Fatal("opencode.json has no instructions")
	}
	for _, rel := range cfg.Instructions {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
			t.Errorf("opencode.json references missing file: %s", rel)
		}
	}
}

// TestPRDSpecificationPresent ensures the design is delivered bilingually.
func TestPRDSpecificationPresent(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	for _, lang := range []string{"en", "it"} {
		data, err := os.ReadFile(filepath.Join(root, "docs", lang, "PRD.md"))
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		for _, id := range []string{"FR-01", "FR-15", "NFR-01", "E11"} {
			if !strings.Contains(text, id) {
				t.Errorf("docs/%s/PRD.md missing %s", lang, id)
			}
		}
	}
	if _, err := os.Stat(filepath.Join(root, "config", "orchestrator.example.yaml")); err != nil {
		t.Fatal(err)
	}
}

func agentPermission(t *testing.T, root, name string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, ".opencode", "agents", name))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.HasPrefix(text, "---\n") {
		t.Fatalf("%s: missing frontmatter", name)
	}
	end := strings.Index(text[len("---\n"):], "\n---")
	if end < 0 {
		t.Fatalf("%s: unterminated frontmatter", name)
	}
	fm := text[len("---\n") : len("---\n")+end]
	var doc struct {
		Permission map[string]any `yaml:"permission"`
	}
	if err := yaml.Unmarshal([]byte(fm), &doc); err != nil {
		t.Fatalf("%s: invalid frontmatter: %v", name, err)
	}
	return doc.Permission
}

// TestAgentReadOnlyPermissions pins the least-privilege contract: X and R
// agents must deny edits, and the developer must deny arbitrary shell.
func TestAgentReadOnlyPermissions(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	for _, name := range []string{"architect.md", "code-reviewer.md", "explore.md"} {
		perm := agentPermission(t, root, name)
		if perm["edit"] != "deny" {
			t.Errorf("%s: edit must be deny, got %v", name, perm["edit"])
		}
	}
	dev := agentPermission(t, root, "developer.md")
	bash, ok := dev["bash"].(map[string]any)
	if !ok {
		t.Fatal("developer.md: bash allowlist missing")
	}
	if bash["*"] != "deny" {
		t.Errorf("developer.md: bash \"*\" must be deny, got %v", bash["*"])
	}
}
