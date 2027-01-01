// Contract tests: the template stays a valid, secret-free repo.
package contract_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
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
	"SECURITY.md", "DOD.md", "CORE.md", "PRD.md", "INTENT-PRE-PLAN.md", "TICKET-INTAKE.md", "INDEPENDENT-REVIEW.md", "CLEANUP-GO-SDK.md", "RELEASE.md",
	// Quality-process contract: these are enforced, not advisory.
	"INVARIANTS.md", "ACCEPTED-RISKS.md", "SMOKE.md",
	"PROJECT-CONTRACT.md",
}

// trackedFiles lists repository-relative paths git knows about. The
// hygiene contract covers committed content: untracked local artifacts
// (a sibling project, build outputs) are not part of the repository and
// must never fail the gate.
func trackedFiles(t *testing.T, root string) []string {
	t.Helper()
	out, err := exec.Command("git", "-C", root, "ls-files", "-z").Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	var files []string
	for _, raw := range strings.Split(string(out), "\x00") {
		if raw != "" {
			files = append(files, filepath.ToSlash(raw))
		}
	}
	return files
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
	for _, rel := range trackedFiles(t, root) {
		if rel == "tests/contract_test.go" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			continue
		}
		text := string(data)
		for _, marker := range []string{"/Users/", "/home/", os.Getenv("HOME")} {
			if marker != "" && strings.Contains(text, marker) {
				hits = append(hits, rel+": "+marker)
			}
		}
	}
	if len(hits) > 0 {
		t.Fatalf("absolute paths leaked:\n%s", strings.Join(hits, "\n"))
	}
}

func TestNoCommittedSecrets(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	var hits []string
	for _, rel := range trackedFiles(t, root) {
		if strings.HasSuffix(rel, ".pem") || strings.HasSuffix(rel, ".key") {
			hits = append(hits, rel)
			continue
		}
		if rel == "tests/contract_test.go" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			continue
		}
		for _, token := range []string{"ghp_", "gho_", "xoxb-", "xoxp-"} {
			if strings.Contains(string(data), token) {
				hits = append(hits, rel+": "+token)
			}
		}
	}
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
		"scripts/coverage-ratchet", "scripts/setup", "scripts/new-project",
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

// invariantCategories is the mandatory set: a project without at least
// one invariant per category has an unguarded surface.
var invariantCategories = []string{
	"gate", "authz", "isolation", "recovery",
	"budget", "secrets", "coverage", "state",
}

var (
	invariantID  = regexp.MustCompile(`^I[0-9]+$`)
	backticked   = regexp.MustCompile("`([^`]+)`")
	testFuncDecl = regexp.MustCompile(`(?m)^func (Test[A-Za-z0-9_]+)\(`)
)

type invariantRowData struct {
	ID       string
	Category string
	Enforced []string
	Tests    []string
}

type repoIndex struct {
	funcs map[string]bool
	paths map[string]bool
}

// indexRepo collects every Test function and file path once, so an
// invariant cannot name a test or a source file that does not exist.
func indexRepo(t *testing.T, root string) repoIndex {
	t.Helper()
	idx := repoIndex{funcs: map[string]bool{}, paths: map[string]bool{}}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, rerr := filepath.Rel(root, p)
		if rerr != nil {
			return rerr
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", ".vibe", "dist", ".bench":
				return fs.SkipDir
			}
			return nil
		}
		idx.paths[rel] = true
		if !strings.HasSuffix(p, "_test.go") {
			return nil
		}
		data, rerr := os.ReadFile(p)
		if rerr != nil {
			return rerr
		}
		for _, m := range testFuncDecl.FindAllStringSubmatch(string(data), -1) {
			idx.funcs[m[1]] = true
		}
		return nil
	})
	if err != nil {
		t.Fatalf("index repository: %v", err)
	}
	return idx
}

// testExists accepts exact names and prefix wildcards (TestRunDir*).
func (i repoIndex) testExists(name string) bool {
	if strings.HasSuffix(name, "*") {
		prefix := strings.TrimSuffix(name, "*")
		for f := range i.funcs {
			if strings.HasPrefix(f, prefix) {
				return true
			}
		}
		return false
	}
	return i.funcs[name]
}

// pathExists resolves a repository-relative path, or the package-relative
// form the tables use (`orchestrator/planner.go` for
// `internal/orchestrator/planner.go`). It never falls back to a basename:
// a basename match would accept the right filename in the wrong package,
// which is exactly the reference rot the contract is meant to catch.
func (i repoIndex) pathExists(tok string) bool {
	tok = filepath.ToSlash(tok)
	return i.paths[tok] || i.paths["internal/"+tok]
}

// parseInvariants reads the table and reports rows that look like an
// invariant but are malformed: silently skipping them would let an
// invariant disappear from the contract without a failing test.
func parseInvariants(t *testing.T, path string) ([]invariantRowData, []string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var rows []invariantRowData
	var malformed []string
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if !strings.HasPrefix(line, "|") {
			continue
		}
		cells := strings.Split(line, "|")
		if len(cells) < 2 {
			continue
		}
		id := strings.TrimSpace(cells[1])
		if !invariantID.MatchString(id) {
			continue // header, separator, or unrelated table
		}
		if len(cells) != 7 {
			malformed = append(malformed, line)
			continue
		}
		row := invariantRowData{
			ID:       id,
			Category: strings.TrimSpace(cells[2]),
		}
		for _, tok := range backticked.FindAllStringSubmatch(cells[4], -1) {
			row.Enforced = append(row.Enforced, tok[1])
		}
		for _, tok := range backticked.FindAllStringSubmatch(cells[5], -1) {
			if strings.HasPrefix(tok[1], "Test") {
				row.Tests = append(row.Tests, tok[1])
			}
		}
		rows = append(rows, row)
	}
	return rows, malformed
}

// isPathRef distinguishes file paths from Go symbols and prose: a
// token is a path if it is a known top-level file, a slash path, or a
// bare filename with an extension. Dotted Go references like
// pkg.Func or orchestrator check in the prose above match goIdentRef
// and are never required to exist on disk.
var goIdentRef = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Z][A-Za-z0-9_]*)?$`)

func isPathRef(tok string) bool {
	switch tok {
	case "Makefile", "go.mod", "go.sum", ".golangci.yml":
		return true
	}
	if strings.Contains(tok, "/") {
		return true
	}
	if !strings.Contains(tok, ".") {
		return false
	}
	return !goIdentRef.MatchString(tok)
}

func validateInvariants(t *testing.T, label string, rows []invariantRowData, malformed []string, idx repoIndex) {
	t.Helper()
	for _, line := range malformed {
		t.Errorf("%s: malformed invariant row (want 5 columns: id | category | statement | enforced | pinned): %s", label, line)
	}
	if len(rows) == 0 {
		t.Errorf("%s: no invariant rows", label)
		return
	}
	required := map[string]bool{}
	for _, c := range invariantCategories {
		required[c] = true
	}
	seen := map[string]bool{}
	for _, r := range rows {
		if !required[r.Category] {
			t.Errorf("%s: %s has unknown category %q (want one of %v)", label, r.ID, r.Category, invariantCategories)
			continue
		}
		seen[r.Category] = true
		if len(r.Tests) == 0 {
			t.Errorf("%s: %s names no pinning test", label, r.ID)
		}
		for _, name := range r.Tests {
			if !idx.testExists(name) {
				t.Errorf("%s: %s pins %q, which does not exist", label, r.ID, name)
			}
		}
		if len(r.Enforced) == 0 {
			t.Errorf("%s: %s names no enforcing code", label, r.ID)
		}
		for _, tok := range r.Enforced {
			if !isPathRef(tok) {
				continue // symbol names and prose are not paths
			}
			if strings.HasPrefix(tok, "Test") || strings.Contains(tok, " ") {
				continue
			}
			if !idx.pathExists(tok) {
				t.Errorf("%s: %s references missing enforcing path %q", label, r.ID, tok)
			}
		}
	}
	for _, c := range invariantCategories {
		if !seen[c] {
			t.Errorf("%s: no invariant covers the mandatory category %q", label, c)
		}
	}
}

// TestQualityContract makes the guardrails mechanical in both languages:
// invariants exist per category and are pinned by real tests in each
// file, the code they name exists, accepted risks are written, the
// project contract has no placeholders, and the coverage floor is a
// number. Deleting or renaming a pinning test breaks the gate.
func TestQualityContract(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	idx := indexRepo(t, root)

	en, enBad := parseInvariants(t, filepath.Join(root, "docs", "en", "INVARIANTS.md"))
	it, itBad := parseInvariants(t, filepath.Join(root, "docs", "it", "INVARIANTS.md"))
	validateInvariants(t, "INVARIANTS.md (en)", en, enBad, idx)
	validateInvariants(t, "INVARIANTS.md (it)", it, itBad, idx)

	idsOf := func(rows []invariantRowData) []string {
		ids := make([]string, 0, len(rows))
		for _, r := range rows {
			ids = append(ids, r.ID)
		}
		sort.Strings(ids)
		return ids
	}
	if got, want := strings.Join(idsOf(it), ","), strings.Join(idsOf(en), ","); got != want {
		t.Errorf("INVARIANTS.md must share the same IDs: en=%s it=%s", want, got)
	}

	// Accepted risks must be written, and the contract docs must not
	// still contain placeholders.
	for _, rel := range []string{"docs/en/ACCEPTED-RISKS.md", "docs/it/ACCEPTED-RISKS.md"} {
		data, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		rows := 0
		for _, line := range strings.Split(string(data), "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "|") && !strings.HasPrefix(trimmed, "|---") &&
				!strings.Contains(trimmed, "Risk |") && !strings.Contains(trimmed, "Rischio |") {
				rows++
			}
		}
		if rows == 0 {
			t.Errorf("%s must list at least one accepted risk", rel)
		}
	}
	for _, rel := range []string{
		"docs/en/PROJECT-CONTRACT.md", "docs/it/PROJECT-CONTRACT.md",
		"docs/en/ACCEPTED-RISKS.md", "docs/it/ACCEPTED-RISKS.md",
	} {
		if p := findPlaceholder(t, filepath.Join(root, rel)); p != "" {
			t.Errorf("%s still contains a placeholder (%q): fill the contract before starting", rel, p)
		}
	}

	floorRaw, err := os.ReadFile(filepath.Join(root, ".quality", "coverage-floor"))
	if err != nil {
		t.Fatalf("read .quality/coverage-floor: %v", err)
	}
	floor, err := strconv.Atoi(strings.TrimSpace(string(floorRaw)))
	if err != nil || floor < 1 || floor > 100 {
		t.Errorf(".quality/coverage-floor must be an integer 1..100, got %q", strings.TrimSpace(string(floorRaw)))
	}
}

// findPlaceholder reports the first unfilled marker outside fenced code
// blocks, so examples in documentation stay legal.
func findPlaceholder(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	inFence := false
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		lower := strings.ToLower(line)
		for _, marker := range []string{"tbd", "todo", "fixme", "<fill", "???"} {
			if strings.Contains(lower, marker) {
				return strings.TrimSpace(line)
			}
		}
	}
	return ""
}

// The live tier is a release gate, so it must run the exact CLI the
// release was tested against. A floating install turns the gate into a
// moving target, and a skip-on-missing-binary turns it into a no-op.
func TestLiveWorkflowPinsCLI(t *testing.T) {
	root := repoRoot(t)
	path := filepath.Join(root, ".github", "workflows", "live.yml")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	pinned := regexp.MustCompile(`(?m)^\s*run:\s+npm install -g opencode-ai@(\d+\.\d+\.\d+)\s*$`)
	m := pinned.FindSubmatch(b)
	if m == nil {
		t.Fatalf("live workflow must install a pinned opencode-ai version (opencode-ai@X.Y.Z)")
	}
	// The live tier proves the contract for a CLI the binary accepts:
	// bumping MinSupportedVersion without the workflow (or vice versa)
	// leaves the release gate testing a CLI production would reject.
	if err := opencode.CheckSupported(string(m[1])); err != nil {
		t.Fatalf("live workflow pins opencode-ai@%s, which the binary rejects: %v", m[1], err)
	}
}

// contractValue returns the "Value in this project" cell of a decision row.
func contractValue(t *testing.T, path, id string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, "| "+id+" |") {
			continue
		}
		cells := strings.Split(line, "|")
		if len(cells) < 4 {
			t.Fatalf("%s: malformed %s row: %s", path, id, line)
		}
		return strings.TrimSpace(cells[3])
	}
	t.Fatalf("%s: no %s row", path, id)
	return ""
}

// countTableRows counts body rows of the first markdown table (header and
// separator excluded).
func countTableRows(t *testing.T, path string) int {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	n := 0
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") {
			continue
		}
		if strings.HasPrefix(line, "|---") || strings.HasPrefix(line, "| ---") {
			continue
		}
		// Skip the header: the first cell after the leading pipe is a
		// label, not data. Rows are counted only once a separator was seen.
		n++
	}
	// The table starts with one header row.
	if n > 0 {
		n--
	}
	return n
}

// The numbers in PROJECT-CONTRACT.md are part of the contract. A table
// that says ten invariants and a floor of 78 while the repo has eleven
// and 79 is folklore, not enforcement.
func TestProjectContractNumbers(t *testing.T) {
	root := repoRoot(t)
	floorRaw, err := os.ReadFile(filepath.Join(root, ".quality", "coverage-floor"))
	if err != nil {
		t.Fatal(err)
	}
	floor := strings.TrimSpace(string(floorRaw))
	makefile, err := os.ReadFile(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	ci, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	goVersion := regexp.MustCompile(`Go (\d+\.\d+\.\d+)`)
	golangci := regexp.MustCompile(`golangci-lint (v\d+\.\d+\.\d+)`)
	staticcheck := regexp.MustCompile(`staticcheck (\d+\.\d+\.\d+)`)
	invCount := regexp.MustCompile(`(\d+) (?:invariants|invarianti)`)
	floorPct := regexp.MustCompile(`(?:floor|soglia) (\d+)%`)
	riskCount := regexp.MustCompile(`(\d+) (?:documented tradeoffs|tradeoff documentati)`)

	for _, lang := range []string{"en", "it"} {
		doc := filepath.Join(root, "docs", lang, "PROJECT-CONTRACT.md")
		s2, s3 := contractValue(t, doc, "S2"), contractValue(t, doc, "S3")
		s4, s5 := contractValue(t, doc, "S4"), contractValue(t, doc, "S5")

		if m := goVersion.FindStringSubmatch(s2); m == nil {
			t.Errorf("%s S2: no Go version in %q", lang, s2)
		} else if !strings.Contains(string(ci), `go-version: "`+m[1]+`"`) {
			t.Errorf("%s S2: CI does not build with Go %s", lang, m[1])
		}
		if m := golangci.FindStringSubmatch(s2); m == nil {
			t.Errorf("%s S2: no golangci-lint version in %q", lang, s2)
		} else if !strings.Contains(string(makefile), "GOLANGCI_VERSION := "+m[1]) {
			t.Errorf("%s S2: Makefile does not pin golangci-lint %s", lang, m[1])
		}
		if m := staticcheck.FindStringSubmatch(s2); m == nil {
			t.Errorf("%s S2: no staticcheck version in %q", lang, s2)
		} else if !strings.Contains(string(makefile), "STATICCHECK_VERSION := "+m[1]) {
			t.Errorf("%s S2: Makefile does not pin staticcheck %s", lang, m[1])
		}

		rows, _ := parseInvariants(t, filepath.Join(root, "docs", lang, "INVARIANTS.md"))
		if m := invCount.FindStringSubmatch(s3); m == nil {
			t.Errorf("%s S3: no invariant count in %q", lang, s3)
		} else if m[1] != strconv.Itoa(len(rows)) {
			t.Errorf("%s S3: says %s invariants, the table has %d", lang, m[1], len(rows))
		}

		if m := floorPct.FindStringSubmatch(s4); m == nil {
			t.Errorf("%s S4: no floor in %q", lang, s4)
		} else if m[1] != floor {
			t.Errorf("%s S4: says floor %s%%, .quality/coverage-floor is %s", lang, m[1], floor)
		}

		risks := countTableRows(t, filepath.Join(root, "docs", lang, "ACCEPTED-RISKS.md"))
		if m := riskCount.FindStringSubmatch(s5); m == nil {
			t.Errorf("%s S5: no risk count in %q", lang, s5)
		} else if m[1] != strconv.Itoa(risks) {
			t.Errorf("%s S5: says %s tradeoffs, the register has %d", lang, m[1], risks)
		}
	}
}

func TestLocalGoToolchainContract(t *testing.T) {
	read := func(name string) string {
		data, err := os.ReadFile(filepath.Join("..", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if !strings.Contains(read("go.mod"), "\ngo 1.25.0\n") {
		t.Error("wrong Go minimum")
	}
	for _, workflow := range []string{"ci", "live"} {
		raw := read(".github/workflows/" + workflow + ".yml")
		if !strings.Contains(raw, "actions/setup-go@") || !strings.Contains(raw, "GOTOOLCHAIN: local") || strings.Count(raw, `go-version: "1.27.5"`) != strings.Count(raw, "actions/setup-go@") {
			t.Errorf("%s must provision exact local SDK", workflow)
		}
	}
	local := regexp.MustCompile(`GOTOOLCHAIN[" :_=]+local`)
	pinned := regexp.MustCompile(`GOTOOLCHAIN[" :_=]+go1\.`)
	for _, name := range []string{
		"cmd/m5-quota-probe/main_test.go",
		"internal/orchestrator/functional_chain_integration_test.go",
		"tests/m5_t20_package_test.go",
		"tests/m5_t20_quota_chain_tests.py",
		"tests/m5_t20_operational_tests.py",
		"scripts/m5/t20_prepare_package.py",
		"scripts/m5/t20_launcher.py",
		"scripts/m5/run_t20_diagnostic.py",
	} {
		source := read(name)
		if !local.MatchString(source) || pinned.MatchString(source) {
			t.Errorf("%s selects downloadable toolchain", name)
		}
	}
}
