package contracts_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

const validPlan = `{
  "schema_version": 1,
  "requirements": [
    {"id": "FR-01", "text": "Guided setup", "acceptance_criteria": "init and doctor pass"},
    {"id": "FR-02", "text": "Snapshots", "acceptance_criteria": "sha recorded"}
  ],
  "tasks": [
    {"id": "t1", "title": "Setup", "description": "Set up",
     "depends_on": [], "requirement_ids": ["FR-01"],
     "acceptance_criteria": ["doctor green"], "expected_files": ["vibe.yaml"],
     "verification": ["vibe doctor"]},
    {"id": "t2", "title": "Snapshot", "description": "Snapshot PRD",
     "depends_on": ["t1"], "requirement_ids": ["FR-02"],
     "acceptance_criteria": ["hash stored"], "expected_files": ["docs/plan.md"],
     "verification": ["vibe status"]}
  ],
  "risks": ["drift"],
  "open_questions": []
}`

func TestDecodePlanValid(t *testing.T) {
	t.Parallel()
	p, err := contracts.DecodePlan([]byte(validPlan))
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Tasks) != 2 || len(p.Requirements) != 2 {
		t.Fatalf("unexpected plan shape: %+v", p)
	}
}

func TestMaterializeSchemasOutsideWorktree(t *testing.T) {
	t.Parallel()
	workspace := t.TempDir()
	dir, files, err := contracts.MaterializeSchemas()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"plan", "developer", "review"} {
		path, ok := files[name]
		if !ok || !filepath.IsAbs(path) {
			t.Fatalf("schema %s must map to an absolute path: %+v", name, files)
		}
		if filepath.Clean(dir) == filepath.Clean(workspace) ||
			strings.HasPrefix(filepath.Clean(path), filepath.Clean(workspace)+string(os.PathSeparator)) {
			t.Fatalf("schema %s lives inside the worktree: %s", name, path)
		}
		want, err := contracts.SchemaText(name)
		if err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(path)
		if err != nil || string(got) != string(want) {
			t.Fatalf("schema %s mismatch: %v", name, err)
		}
	}
}

func TestMaterializeSchemasIsolatedPerCall(t *testing.T) {
	t.Parallel()
	dir1, _, err := contracts.MaterializeSchemas()
	if err != nil {
		t.Fatal(err)
	}
	dir2, _, err := contracts.MaterializeSchemas()
	if err != nil {
		t.Fatal(err)
	}
	if dir1 == dir2 {
		t.Fatalf("calls must not share a directory: %s", dir1)
	}
}

func TestDecodePlanRejects(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"unknown field":               strings.Replace(validPlan, `"risks"`, `"bogus"`, 1),
		"wrong version":               strings.Replace(validPlan, `"schema_version": 1`, `"schema_version": 2`, 1),
		"missing requirement":         strings.Replace(validPlan, `"FR-02"`, `"FR-99"`, 1),
		"unknown dependency":          strings.Replace(validPlan, `"depends_on": ["t1"]`, `"depends_on": ["nope"]`, 1),
		"self dependency":             strings.Replace(validPlan, `"depends_on": ["t1"]`, `"depends_on": ["t2"]`, 1),
		"duplicate dependency":        strings.Replace(validPlan, `"depends_on": ["t1"]`, `"depends_on": ["t1", "t1"]`, 1),
		"duplicate task":              strings.Replace(validPlan, `"id": "t2"`, `"id": "t1"`, 1),
		"not json":                    `{oops`,
		"two documents":               validPlan + `{}`,
		"missing requirement mapping": strings.Replace(validPlan, `"requirement_ids": ["FR-02"]`, `"requirement_ids": []`, 1),
	}
	for name, doc := range cases {
		if _, err := contracts.DecodePlan([]byte(doc)); err == nil {
			t.Errorf("%s: expected rejection", name)
		}
	}
}

func TestDecodePlanRejectsUnmappedRequirement(t *testing.T) {
	t.Parallel()
	// FR-02 is declared but no task maps it: coverage must fail.
	doc := strings.Replace(validPlan, `"requirement_ids": ["FR-02"]`, `"requirement_ids": ["FR-01"]`, 1)
	if _, err := contracts.DecodePlan([]byte(doc)); err == nil {
		t.Fatal("expected rejection of unmapped requirement")
	}
}

func TestDecodePlanRejectsUnsafePaths(t *testing.T) {
	t.Parallel()
	for name, path := range map[string]string{
		"absolute":      "/etc/passwd",
		"traversal":     "../escape.txt",
		"git metadata":  ".git/config",
		"runtime state": ".vibe/state.db",
		"empty":         "",
	} {
		doc := strings.Replace(validPlan, `"expected_files": ["vibe.yaml"]`, `"expected_files": ["`+path+`"]`, 1)
		if _, err := contracts.DecodePlan([]byte(doc)); err == nil {
			t.Errorf("%s: expected rejection of %q", name, path)
		}
	}
}

func TestValidateWorkspacePath(t *testing.T) {
	t.Parallel()
	for _, ok := range []string{"a.go", "cmd/vibe/main.go", "docs/plan.md", "./x.txt"} {
		if err := contracts.ValidateWorkspacePath(ok); err != nil {
			t.Errorf("%q should be valid: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "/abs", "../up", "a/../../b", ".git/x", ".vibe/db", "a//b", "a/"} {
		if err := contracts.ValidateWorkspacePath(bad); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}

func TestDecodeDeveloperResult(t *testing.T) {
	t.Parallel()
	valid := `{"schema_version": 1, "task_id": "t1", "summary": "done",
		"changed_files": ["a.go"], "tests_claimed": ["TestA"],
		"open_issues": [], "session_id": "ses_1"}`
	if _, err := contracts.DecodeDeveloperResult([]byte(valid)); err != nil {
		t.Fatal(err)
	}
	extra := strings.Replace(valid, `"summary"`, `"summary", "extra": 1`, 1)
	if _, err := contracts.DecodeDeveloperResult([]byte(extra)); err == nil {
		t.Fatal("expected rejection of unknown field")
	}
	missing := strings.Replace(valid, `"session_id": "ses_1"`, `"session_id": ""`, 1)
	if _, err := contracts.DecodeDeveloperResult([]byte(missing)); err == nil {
		t.Fatal("expected rejection of empty session_id")
	}
}

func TestDecodeReview(t *testing.T) {
	t.Parallel()
	valid := `{"schema_version": 1, "task_id": "t1", "verdict": "APPROVE",
		"findings": [{"severity": "minor", "file": "a.go", "line": 3,
		"scenario": "nit", "remediation": "rename"}],
		"requirement_evidence": {"FR-01": "test TestA"},
		"rationale": "clean diff"}`
	r, err := contracts.DecodeReview([]byte(valid))
	if err != nil {
		t.Fatal(err)
	}
	if r.Verdict != contracts.VerdictApprove {
		t.Fatalf("unexpected verdict %q", r.Verdict)
	}
	for _, verdict := range []string{"MAYBE", "approve"} {
		bad := strings.Replace(valid, `"APPROVE"`, `"`+verdict+`"`, 1)
		if _, err := contracts.DecodeReview([]byte(bad)); err == nil {
			t.Fatalf("expected rejection of verdict %q", verdict)
		}
	}
	badSev := strings.Replace(valid, `"minor"`, `"trivial"`, 1)
	if _, err := contracts.DecodeReview([]byte(badSev)); err == nil {
		t.Fatal("expected rejection of unknown severity")
	}
}

func TestCheckCoverage(t *testing.T) {
	t.Parallel()
	plan := []contracts.Requirement{{ID: "FR-01"}, {ID: "FR-02"}}
	if err := contracts.CheckCoverage([]string{"FR-02", "FR-01"}, plan); err != nil {
		t.Fatalf("exact coverage rejected: %v", err)
	}
	if err := contracts.CheckCoverage([]string{"FR-01", "FR-02", "FR-03"}, plan); err == nil {
		t.Fatal("expected missing requirement error")
	}
	if err := contracts.CheckCoverage([]string{"FR-01"}, plan); err == nil {
		t.Fatal("expected invented requirement error")
	}
}

func TestExtractRequirementIDs(t *testing.T) {
	t.Parallel()
	md := "| FR-01 | x |\n| FR-02 | y |\n| FR-01 | dup |\nNFR-03 mentioned\nnope-1 ignored\n"
	got := contracts.ExtractRequirementIDs(md)
	want := []string{"FR-01", "FR-02", "NFR-03"}
	if len(got) != len(want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("expected %v, got %v", want, got)
		}
	}
	if contracts.SnapshotHash("a") == contracts.SnapshotHash("b") {
		t.Fatal("hash collision on different inputs")
	}
}

// Technical tokens that look like IDs must never become requirements.
func TestExtractIgnoresTechnicalTokens(t *testing.T) {
	t.Parallel()
	md := "SHA-256 hash, ISO-8601 dates, RFC-2119 wording, UTF-8 text, FR-1 short, F-01 short\n| FR-01 | real |\n"
	got := contracts.ExtractRequirementIDs(md)
	if len(got) != 1 || got[0] != "FR-01" {
		t.Fatalf("expected only [FR-01], got %v", got)
	}
}

// The shipped PRDs must extract exactly the FR/NFR set, no more.
func TestExtractRealPRDs(t *testing.T) {
	t.Parallel()
	for _, lang := range []string{"en", "it"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "docs", lang, "PRD.md"))
		if err != nil {
			t.Fatal(err)
		}
		got := contracts.ExtractRequirementIDs(string(data))
		for _, tech := range []string{"SHA-256"} {
			for _, id := range got {
				if id == tech {
					t.Fatalf("docs/%s/PRD.md: technical token %s extracted", lang, tech)
				}
			}
		}
		var fr, nfr int
		for _, id := range got {
			switch {
			case strings.HasPrefix(id, "FR-"):
				fr++
			case strings.HasPrefix(id, "NFR-"):
				nfr++
			default:
				t.Fatalf("docs/%s/PRD.md: unexpected prefix in %s", lang, id)
			}
		}
		if fr != 15 || nfr != 8 {
			t.Fatalf("docs/%s/PRD.md: expected 15 FR + 8 NFR, got %d + %d (%v)", lang, fr, nfr, got)
		}
	}
}

func TestExtractRequirementsTables(t *testing.T) {
	t.Parallel()
	md := "| ID | Priority | Requirement | Acceptance |\n|---|---|---|---|\n" +
		"| FR-01 | P0 | Guided setup | init green |\n" +
		"| FR-02 |  | Snapshots with empty priority | hash stored |\n" +
		"prose FR-03 without table text\n"
	got := contracts.ExtractRequirements(md)
	if len(got) != 2 {
		t.Fatalf("expected 2 table requirements, got %+v", got)
	}
	if got[0].ID != "FR-01" || got[0].Text != "Guided setup" || got[0].AcceptanceCriteria != "init green" {
		t.Fatalf("canonical text: %+v", got[0])
	}
	// An empty middle cell must not shift the acceptance text.
	if got[1].ID != "FR-02" || got[1].Text != "Snapshots with empty priority" || got[1].AcceptanceCriteria != "hash stored" {
		t.Fatalf("positional parse broken: %+v", got[1])
	}
}

func TestLoadConfigExample(t *testing.T) {
	t.Parallel()
	path := filepath.Join("..", "..", "config", "orchestrator.example.yaml")
	if _, err := os.Stat(path); err != nil {
		t.Skipf("example config not found: %v", err)
	}
	cfg, err := contracts.LoadConfig(path)
	if err != nil {
		t.Fatalf("example config invalid: %v", err)
	}
	if cfg.Execution.MaxParallelTasks != 1 {
		t.Fatal("example must stay serial")
	}
	if cfg.Agents.Converter.Name == "" || cfg.Agents.Converter.Model == "" {
		t.Fatal("example must ship a configured converter")
	}
	// The converter is optional: a config without it stays valid.
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	without := strings.Replace(string(raw), "  converter:\n    name: prd-converter\n    model: provider/model-c # replace with an installed model ID\n    read_only: true\n", "", 1)
	if without == string(raw) {
		t.Fatal("converter block not found in the example")
	}
	noConvPath := filepath.Join(t.TempDir(), "vibe.yaml")
	if err := os.WriteFile(noConvPath, []byte(without), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := contracts.LoadConfig(noConvPath); err != nil {
		t.Fatalf("a config without a converter must stay valid: %v", err)
	}
}

func TestLoadConfigRejects(t *testing.T) {
	t.Parallel()
	base := filepath.Join("..", "..", "config", "orchestrator.example.yaml")
	raw, err := os.ReadFile(base)
	if err != nil {
		t.Skipf("example config not found: %v", err)
	}
	mutate := func(old, new string) string {
		out := strings.Replace(string(raw), old, new, 1)
		if out == string(raw) {
			t.Fatalf("fixture %q not found for mutation", old)
		}
		return out
	}
	cases := map[string]string{
		"parallel tasks":     mutate("max_parallel_tasks: 1", "max_parallel_tasks: 4"),
		"auto push":          mutate("auto_push: false", "auto_push: true"),
		"public bind":        mutate("bind: 127.0.0.1", "bind: 0.0.0.0"),
		"unknown field":      string(raw) + "\nbogus_field: true\n",
		"multi document":     string(raw) + "\n---\nversion: 1\n",
		"zero attempts":      mutate("max_attempts_per_task: 3", "max_attempts_per_task: 0"),
		"missing gate cmd":   mutate("quality_gate_command: [\"./scripts/check\"]", "quality_gate_command: []"),
		"gate without check": mutate("quality_gate_command: [\"./scripts/check\"]", "quality_gate_command: [\"true\"]"),
		"gate via extra arg": mutate("quality_gate_command: [\"./scripts/check\"]", "quality_gate_command: [\"true\", \"./scripts/check\"]"),
		"gate fast mode":     mutate("quality_gate_command: [\"./scripts/check\"]", "quality_gate_command: [\"./scripts/check\", \"--fast\"]"),
		"gate disabled":      mutate("require_quality_gate: true", "require_quality_gate: false"),
		"auth disabled":      mutate("require_auth_for_mutations: true", "require_auth_for_mutations: false"),
		"empty env allow":    mutate("env_allowlist: [\"PATH\", \"HOME\", \"TMPDIR\", \"LANG\", \"OPENCODE_*\"]", "env_allowlist: []"),
		"wildcard env":       mutate("\"OPENCODE_*\"", "\"*\""),
		"absolute db path":   mutate("storage: {}", "storage:\n  path: /tmp/state.db"),
		"escaping db path":   mutate("storage: {}", "storage:\n  path: ../state.db"),
		"windows drive path": mutate("storage: {}", `storage:
  path: C:\state.db`),
		"windows unc path": mutate("storage: {}", `storage:
  path: \\server\share\state.db`),
		"backslash escape": mutate("storage: {}", `storage:
  path: ..\state.db`),
		"same reviewer and X":     mutate("name: code-reviewer", "name: architect"),
		"converter without model": mutate("    name: prd-converter\n    model: provider/model-c # replace with an installed model ID", "    name: prd-converter"),
		"converter writable":      mutate("  converter:\n    name: prd-converter\n    model: provider/model-c # replace with an installed model ID\n    read_only: true", "  converter:\n    name: prd-converter\n    model: provider/model-c\n    read_only: false"),
		"converter same as X":     mutate("name: prd-converter", "name: architect"),
		"unknown prompt variant":  mutate("require_plan_approval: true", "require_plan_approval: true\n  prompt_variant: verbose"),
	}
	// Writable-architect mutation needs its own replacement.
	cases["writable X"] = strings.Replace(string(raw), "    read_only: true", "    read_only: false", 1)
	for name, doc := range cases {
		path := filepath.Join(t.TempDir(), "vibe.yaml")
		if err := os.WriteFile(path, []byte(doc), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := contracts.LoadConfig(path); err == nil {
			t.Errorf("%s: expected rejection", name)
		}
	}
}

func TestValidateWorkspacePathWindows(t *testing.T) {
	t.Parallel()
	for _, bad := range []string{`C:\Windows\x`, `C:foo`, `\\server\share`, `a\b`} {
		if err := contracts.ValidateWorkspacePath(bad); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}
func TestDefaultStatePathOutsideWorktree(t *testing.T) {
	t.Parallel()
	ws := t.TempDir()
	p, err := contracts.DefaultStatePath(ws)
	if err != nil {
		t.Fatal(err)
	}
	rel, err := filepath.Rel(ws, p)
	if err != nil || rel == "." || !strings.HasPrefix(rel, "..") {
		t.Fatalf("state path must live outside the worktree: %s", p)
	}
	if filepath.Base(p) != "state.db" {
		t.Fatalf("state path must end in state.db: %s", p)
	}
}

func TestDefaultStatePathHonorsXDGStateHome(t *testing.T) {
	// No t.Parallel: Setenv forbids it, and the hermetic home keeps
	// this test from touching the real state dir.
	home := t.TempDir()
	t.Setenv("XDG_STATE_HOME", home)
	p, err := contracts.DefaultStatePath(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(p, filepath.Join(home, "vibe")+string(os.PathSeparator)) {
		t.Fatalf("XDG_STATE_HOME not honored: %s", p)
	}
}

func TestDefaultStatePathDistinctPerWorkspace(t *testing.T) {
	t.Parallel()
	wsa := t.TempDir()
	wsb := t.TempDir()
	a, err := contracts.DefaultStatePath(wsa)
	if err != nil {
		t.Fatal(err)
	}
	b, err := contracts.DefaultStatePath(wsb)
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatalf("distinct workspaces share a state path: %s", a)
	}
	if again, err := contracts.DefaultStatePath(wsa); err != nil || again != a {
		t.Fatalf("same workspace must map stably: %s vs %s (%v)", again, a, err)
	}
}

func TestFindStrayRequirementIDs(t *testing.T) {
	t.Parallel()
	mixed := "| ID | Priority | Requirement | Acceptance |\n|---|---|---|---|\n" +
		"| FR-01 | P0 | Guided setup | init green |\n" +
		"| REQ-02 | P1 | Snapshots | hash stored |\n"
	if got := contracts.FindStrayRequirementIDs(mixed); len(got) != 1 || got[0] != "REQ-02" {
		t.Fatalf("expected [REQ-02], got %v", got)
	}
	variants := "| FR-01 | x |\n| fr-02 | y |\n| FR-1 | z |\n"
	if got := contracts.FindStrayRequirementIDs(variants); len(got) != 2 || got[0] != "FR-1" || got[1] != "fr-02" {
		t.Fatalf("expected [FR-1 fr-02], got %v", got)
	}
	// A pure steps table with no canonical ID is not a requirements
	// table: its rows must not be flagged.
	steps := "| Step | Action |\n|---|---|\n| step-1 | do x |\n| step-2 | do y |\n"
	if got := contracts.FindStrayRequirementIDs(steps); len(got) != 0 {
		t.Fatalf("steps table must not be flagged: %v", got)
	}
	clean := "| FR-01 | x |\n| NFR-02 | y |\n"
	if got := contracts.FindStrayRequirementIDs(clean); len(got) != 0 {
		t.Fatalf("clean table must not be flagged: %v", got)
	}
	// Technical tokens in prose are not table rows and must not trigger.
	prose := "Uses SHA-256 and ISO-8601.\n| FR-01 | x |\n"
	if got := contracts.FindStrayRequirementIDs(prose); len(got) != 0 {
		t.Fatalf("prose tokens must not be flagged: %v", got)
	}
}

// CheckRequirementIDs is the single rule every PRD consumer shares:
// at least one canonical ID, no stray schemes.
func TestCheckRequirementIDs(t *testing.T) {
	t.Parallel()
	ids, err := contracts.CheckRequirementIDs("| FR-01 | x |\n| NFR-02 | y |\n")
	if err != nil {
		t.Fatalf("valid PRD rejected: %v", err)
	}
	if len(ids) != 2 || ids[0] != "FR-01" || ids[1] != "NFR-02" {
		t.Fatalf("expected [FR-01 NFR-02], got %v", ids)
	}
	if _, err := contracts.CheckRequirementIDs("no IDs here\n"); err == nil {
		t.Fatal("expected an error for a PRD without IDs")
	} else if !strings.Contains(err.Error(), "no requirement IDs") {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := contracts.CheckRequirementIDs("| FR-01 | x |\n| fr-02 | y |\n"); err == nil {
		t.Fatal("expected an error for mixed ID schemes")
	} else if !strings.Contains(err.Error(), "mixes ID schemes") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDecodePlanStagesValidAndReject(t *testing.T) {
	t.Parallel()
	outline := `{"schema_version":1,"requirements":[{"id":"FR-01","text":"x","acceptance_criteria":"a"}],"tasks":[{"id":"t1","title":"T","depends_on":[],"requirement_ids":["FR-01"],"expected_files":["a.txt"],"verification":["go version"]}],"risks":[],"open_questions":[]}`
	if _, err := contracts.DecodePlanOutline([]byte(outline)); err != nil {
		t.Fatal(err)
	}
	for name, doc := range map[string]string{
		"unknown field":   strings.Replace(outline, `"risks"`, `"bogus"`, 1),
		"unsafe path":     strings.Replace(outline, `"a.txt"`, `"../a.txt"`, 1),
		"unmapped req":    strings.Replace(outline, `"requirement_ids":["FR-01"]`, `"requirement_ids":["FR-01"]`, 1),
		"unknown dep":     strings.Replace(outline, `"depends_on":[]`, `"depends_on":["nope"]`, 1),
		"missing texture": strings.Replace(outline, `"title":"T"`, `"title":""`, 1),
	} {
		if name == "unmapped req" {
			doc = strings.Replace(outline, `"requirements":[{"id":"FR-01","text":"x","acceptance_criteria":"a"}]`, `"requirements":[{"id":"FR-01","text":"x","acceptance_criteria":"a"},{"id":"FR-02","text":"y","acceptance_criteria":"b"}]`, 1)
		}
		if _, err := contracts.DecodePlanOutline([]byte(doc)); err == nil {
			t.Errorf("outline %s: expected rejection", name)
		}
	}
	details := `{"schema_version":1,"tasks":[{"id":"t1","description":"do it","acceptance_criteria":["works"]}]}`
	if _, err := contracts.DecodePlanTaskDetails([]byte(details)); err != nil {
		t.Fatal(err)
	}
	for name, doc := range map[string]string{
		"unknown field":        strings.Replace(details, `"schema_version"`, `"extra":1,"schema_version"`, 1),
		"empty desc":           strings.Replace(details, `"description":"do it"`, `"description":""`, 1),
		"empty criteria":       strings.Replace(details, `"acceptance_criteria":["works"]`, `"acceptance_criteria":[""]`, 1),
		"duplicate tasks":      strings.Replace(details, `"acceptance_criteria":["works"]}]`, `"acceptance_criteria":["works"]},{"id":"t1","description":"d","acceptance_criteria":["w"]}]`, 1),
		"description too long": `{"schema_version":1,"tasks":[{"id":"t1","description":"` + strings.Repeat("x", 401) + `","acceptance_criteria":["works"]}]}`,
		"too many criteria":    `{"schema_version":1,"tasks":[{"id":"t1","description":"do it","acceptance_criteria":["a","b","c","d","e","f","g"]}]}`,
		"criterion too long":   `{"schema_version":1,"tasks":[{"id":"t1","description":"do it","acceptance_criteria":["` + strings.Repeat("x", 161) + `"]}]}`,
		"total too long":       `{"schema_version":1,"tasks":[{"id":"t1","description":"` + strings.Repeat("d", 400) + `","acceptance_criteria":["` + strings.Repeat("c", 150) + `","` + strings.Repeat("e", 150) + `","` + strings.Repeat("f", 150) + `","` + strings.Repeat("g", 100) + `"]}]}`,
	} {
		if _, err := contracts.DecodePlanTaskDetails([]byte(doc)); err == nil {
			t.Errorf("details %s: expected rejection", name)
		}
	}
}
