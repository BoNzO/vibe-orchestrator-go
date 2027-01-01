package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/cli"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// openRun opens the workspace database for direct service-level setup.
func openRun(t *testing.T, fn func(db *storage.DB, ctx context.Context)) {
	t.Helper()
	db, err := storage.Open(filepath.Join(".vibe", "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	fn(db, context.Background())
}

func runCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := cli.RunLegacyForTest(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestCLIRejectsUnisolatedAgentEntrypoints(t *testing.T) {
	prd := filepath.Join(t.TempDir(), "prd.md")
	if err := os.WriteFile(prd, []byte("# PRD without IDs\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"plan", "--run", "r"},
		{"plan", "--prd", "help", "--run", "r"},
		{"run", "--run", "r"},
		{"resume", "--run", "r"},
		{"recover", "--run", "r"},
		{"prd", "convert", "--prd", "input.md"},
		{"prd", "check", "--suggest", "--prd", prd},
	} {
		t.Run(strings.Join(args, "-"), func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := cli.Run(args, &stdout, &stderr); code != cli.ExitError || !strings.Contains(stderr.String(), "isolation unavailable") {
				t.Fatalf("unisolated route accepted: %d %q %q", code, stdout.String(), stderr.String())
			}
		})
	}
	var stdout, stderr bytes.Buffer
	if code := cli.Run([]string{"prd", "check", "--help"}, &stdout, &stderr); code != cli.ExitError || strings.Contains(stderr.String(), "isolation unavailable") || !strings.Contains(stderr.String(), "Usage of prd check") {
		t.Fatalf("model-free PRD help unavailable: %d %q %q", code, stdout.String(), stderr.String())
	}
	valid := filepath.Join(t.TempDir(), "valid.md")
	if err := os.WriteFile(valid, []byte("| FR-01 | P0 | Add file | file exists |\n"), 0600); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := cli.Run([]string{"prd", "check", "--prd", valid, "--suggest"}, &stdout, &stderr); code != cli.ExitOK || !strings.Contains(stdout.String(), "ok prd") {
		t.Fatalf("model-free PRD check unavailable: %d %q %q", code, stdout.String(), stderr.String())
	}
}

// requireShGate skips end-to-end run tests on Windows: the mandatory
// quality gate is a sh script (./scripts/check), and config validation
// rightly refuses anything else.
func requireShGate(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("sh quality-gate stub not available on Windows")
	}
}

func buildFakeCLI(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "fakecli")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", bin, "./internal/opencode/testdata/fakecli")
	// Build from the module root regardless of the test working dir.
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build fakecli: %v\n%s", err, out)
	}
	return bin
}

const e2ePlan = `{"schema_version":1,"requirements":[{"id":"FR-01","text":"e2e file","acceptance_criteria":"e2e.txt exists"}],"tasks":[{"id":"t1","title":"E2E","description":"d","depends_on":[],"requirement_ids":["FR-01"],"acceptance_criteria":["e2e.txt exists"],"expected_files":["e2e.txt"],"verification":["go version"]}],"risks":[],"open_questions":[]}`

const e2ePRD = "# PRD E2E\n\n| FR-01 | must | implement e2e file | e2e.txt exists |\n"

func writeConfig(t *testing.T, dir, fake string) {
	t.Helper()
	cfg := `version: 1
opencode:
  executable: ` + fake + `
  timeout: 2m
  max_output_bytes: 1048576
  env_allowlist: ["PATH", "HOME", "TMPDIR", "LANG", "FAKECLI_*"]
agents:
  architect: {name: architect, model: m/x, read_only: true}
  developer: {name: developer, model: m/y, read_only: false}
  reviewer: {enabled: true, name: code-reviewer, model: m/r, read_only: true}
execution:
  max_parallel_tasks: 1
  max_attempts_per_task: 3
  max_replans: 3
  max_wall_time: 1h
  require_plan_approval: true
  auto_commit: false
  auto_push: false
  auto_deploy: false
  require_quality_gate: true
  quality_gate_command: ["./scripts/check"]
web:
  bind: 127.0.0.1
  port: 8787
  require_auth_for_mutations: true
storage:
  path: .vibe/state.db
`
	if err := os.WriteFile(filepath.Join(dir, "vibe.yaml"), []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
}

// mkws creates a hermetic workspace: git repo with a committed baseline
// and a stub quality gate. Tests then run the real `init` (which owns
// vibe.yaml, .vibe/ and the ignore rules) and overwrite the config with
// the fake-driven one.
func mkws(t *testing.T) string {
	t.Helper()
	// State defaults outside the worktree: pin the OS state dir into a
	// temp dir so end-to-end runs never touch the real one.
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	dir := t.TempDir()
	scripts := filepath.Join(dir, "scripts")
	if err := os.MkdirAll(scripts, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(scripts, "check"), []byte("#!/bin/sh\n# vibe-covers FR-01 e2e.txt\nif [ -e e2e.txt ]; then test -s e2e.txt || exit 1; fi\nexec go version\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "prd.md"), []byte(e2ePRD), 0o644); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q")
	git("-c", "user.email=t@t", "-c", "user.name=t", "add", "-A")
	git("-c", "user.email=t@t", "-c", "user.name=t", "commit", "-qm", "baseline")
	return dir
}

// initWs runs the real init in a fresh workspace and points the config
// at the fake CLI.
func initWs(t *testing.T, fake string) string {
	t.Helper()
	dir := mkws(t)
	chdir(t, dir)
	if code, _, errOut := runCLI(t, "init"); code != cli.ExitOK {
		t.Fatalf("init: exit %d\n%s", code, errOut)
	}
	writeConfig(t, dir, fake)
	return dir
}

func chdir(t *testing.T, dir string) {
	t.Helper()
	prev, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(prev) })
}

func setE2E(t *testing.T, verdict string) {
	t.Helper()
	t.Setenv("FAKECLI_E2E", "1")
	t.Setenv("FAKECLI_PLAN", e2ePlan)
	t.Setenv("FAKECLI_REVIEW_VERDICT", verdict)
	t.Setenv("FAKECLI_REVIEW_EVIDENCE", `{"FR-01":"{\"version\":1,\"interface\":\"E2E\",\"implementation\":\"e2e.txt\",\"implementation_ref\":\"ref:e2e.txt\",\"proof\":\"gate:command:[\\\"./scripts/check\\\"]\",\"test_file\":\"scripts/check\"}"}`)
	t.Setenv("FAKECLI_WRITE", "e2e.txt")
}

func TestInitNonDestructive(t *testing.T) {
	buildFakeCLI(t)
	mkws(t)
	ws := t.TempDir()
	chdir(t, ws)
	if code, _, _ := runCLI(t, "init"); code != cli.ExitOK {
		t.Fatalf("init: exit %d", code)
	}
	for _, f := range []string{"vibe.yaml", ".vibe/.gitignore"} {
		if _, err := os.Stat(filepath.Join(ws, f)); err != nil {
			t.Fatalf("missing %s: %v", f, err)
		}
	}
	// Agent schemas live outside the worktree: init must not leave
	// service-owned files under .vibe that a later rewrite would hash
	// into a worktree diff.
	entries, err := os.ReadDir(filepath.Join(ws, ".vibe"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != "runs" && e.Name() != ".gitignore" {
			t.Fatalf("unexpected .vibe entry %s: schemas stay out of the worktree", e.Name())
		}
	}
	if code, _, _ := runCLI(t, "init"); code == cli.ExitOK {
		t.Fatal("second init must fail: init never overwrites")
	}
}

func TestInitCreatesAgents(t *testing.T) {
	ws := t.TempDir()
	chdir(t, ws)
	if code, _, errOut := runCLI(t, "init"); code != cli.ExitOK {
		t.Fatalf("init: exit %d\n%s", code, errOut)
	}
	for _, f := range []string{"architect.md", "developer.md", "code-reviewer.md"} {
		raw, err := os.ReadFile(filepath.Join(ws, ".opencode", "agents", f))
		if err != nil {
			t.Fatalf("missing agent %s: %v", f, err)
		}
		for _, want := range []string{"mode: primary", "read: allow"} {
			if !strings.Contains(string(raw), want) {
				t.Fatalf("agent %s must declare %q for non-interactive runs", f, want)
			}
		}
		// The engine parses the answer as JSON: any standing invitation
		// to add prose breaks the plan (see ExtractJSONDocument).
		if !strings.Contains(string(raw), "ONLY the JSON") {
			t.Fatalf("agent %s must demand a JSON-only answer", f)
		}
		if strings.Contains(string(raw), "rationale") || strings.Contains(string(raw), "prose is evidence") {
			t.Fatalf("agent %s must not invite a prose rationale", f)
		}
		// An agent whose shell is read-only must never be told to run checks.
		if strings.Contains(string(raw), "report which checks") || strings.Contains(string(raw), "Run the verification") {
			t.Fatalf("agent %s must not invite verification runs it cannot perform", f)
		}
	}
	// Only the developer edits; architect and reviewer are read-only.
	for _, f := range []string{"architect.md", "code-reviewer.md"} {
		raw, err := os.ReadFile(filepath.Join(ws, ".opencode", "agents", f))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), "edit: deny") {
			t.Fatalf("agent %s must deny edit", f)
		}
	}
	// The converter ships with a fresh scaffold and answers in Markdown,
	// not JSON: it must be primary and read-only like the other agents.
	conv, err := os.ReadFile(filepath.Join(ws, ".opencode", "agents", "prd-converter.md"))
	if err != nil {
		t.Fatalf("missing prd-converter.md: %v", err)
	}
	for _, want := range []string{"mode: primary", "read: allow", "edit: deny"} {
		if !strings.Contains(string(conv), want) {
			t.Fatalf("prd-converter.md must declare %q", want)
		}
	}
	if strings.Contains(string(conv), "ONLY the JSON") {
		t.Fatal("the converter outputs Markdown, not JSON")
	}
	// The developer is the only role that edits.
	dev, err := os.ReadFile(filepath.Join(ws, ".opencode", "agents", "developer.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(dev), "edit: allow") {
		t.Fatal("developer agent must allow edit")
	}
}

func TestInitAgentsRepair(t *testing.T) {
	ws := t.TempDir()
	chdir(t, ws)
	if code, _, errOut := runCLI(t, "init"); code != cli.ExitOK {
		t.Fatalf("init: exit %d\n%s", code, errOut)
	}
	arch := filepath.Join(ws, ".opencode", "agents", "architect.md")
	dev := filepath.Join(ws, ".opencode", "agents", "developer.md")
	rev := filepath.Join(ws, ".opencode", "agents", "code-reviewer.md")
	if err := os.Remove(arch); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dev, []byte("custom"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := runCLI(t, "init", "--agents"); code != cli.ExitOK {
		t.Fatalf("init --agents: exit %d\n%s", code, errOut)
	}
	if _, err := os.Stat(arch); err != nil {
		t.Fatalf("init --agents must recreate the missing architect.md: %v", err)
	}
	raw, err := os.ReadFile(dev)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "custom" {
		t.Fatal("init --agents must never overwrite an existing agent file")
	}
	if _, err := os.Stat(rev); err != nil {
		t.Fatalf("untouched agent must survive repair: %v", err)
	}
	// Repair works on a workspace that was never initialized either.
	bare := t.TempDir()
	chdir(t, bare)
	if code, _, errOut := runCLI(t, "init", "--agents"); code != cli.ExitOK {
		t.Fatalf("init --agents on a bare dir: exit %d\n%s", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(bare, ".opencode", "agents", "architect.md")); err != nil {
		t.Fatalf("repair must work without vibe.yaml: %v", err)
	}
	// The converter definition ships even without a configured converter
	// model: the fallback uses the architect model with these instructions.
	if _, err := os.Stat(filepath.Join(bare, ".opencode", "agents", "prd-converter.md")); err != nil {
		t.Fatalf("init --agents must always write prd-converter.md: %v", err)
	}
}

func TestDoctorRejectsNonPrimaryAgents(t *testing.T) {
	fake := buildFakeCLI(t)
	dir := initWs(t, fake)
	arch := filepath.Join(dir, ".opencode", "agents", "architect.md")
	raw, err := os.ReadFile(arch)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(arch, bytes.Replace(raw, []byte("mode: primary"), []byte("mode: subagent"), 1), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out, _ := runCLI(t, "doctor"); code == cli.ExitOK {
		t.Fatal("doctor must fail when an agent is not primary")
	} else if !strings.Contains(out, "not primary") || !strings.Contains(out, "--force") {
		t.Fatalf("doctor must name the problem and the refresh path:\n%s", out)
	}
}

func TestInitAgentsHonoursConfiguredNames(t *testing.T) {
	ws := t.TempDir()
	chdir(t, ws)
	cfg := "version: 1\nagents:\n  architect: {name: planner, model: m, read_only: true}\n  developer: {name: builder, model: m, read_only: false}\n  reviewer: {enabled: false}\n  converter: {name: prd-shaper, model: m, read_only: true}\n"
	if err := os.WriteFile(filepath.Join(ws, "vibe.yaml"), []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := runCLI(t, "init", "--agents"); code != cli.ExitOK {
		t.Fatalf("init --agents: exit %d\n%s", code, errOut)
	}
	for _, f := range []string{"planner.md", "builder.md", "code-reviewer.md", "prd-shaper.md"} {
		raw, err := os.ReadFile(filepath.Join(ws, ".opencode", "agents", f))
		if err != nil {
			t.Fatalf("missing agent %s: %v", f, err)
		}
		if !strings.Contains(string(raw), "mode: primary") {
			t.Fatalf("agent %s must declare mode: primary", f)
		}
	}
	if _, err := os.Stat(filepath.Join(ws, ".opencode", "agents", "architect.md")); !os.IsNotExist(err) {
		t.Fatal("init --agents must write configured names, not canonical ones")
	}
}

func TestInitAgentsForceOverwrites(t *testing.T) {
	ws := t.TempDir()
	chdir(t, ws)
	if code, _, errOut := runCLI(t, "init"); code != cli.ExitOK {
		t.Fatalf("init: exit %d\n%s", code, errOut)
	}
	arch := filepath.Join(ws, ".opencode", "agents", "architect.md")
	if err := os.WriteFile(arch, []byte("custom"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := runCLI(t, "init", "--agents", "--force"); code != cli.ExitOK {
		t.Fatalf("init --agents --force: exit %d\n%s", code, errOut)
	}
	raw, err := os.ReadFile(arch)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) == "custom" {
		t.Fatal("--force must overwrite an outdated scaffold")
	}
}

func TestDoctorReportsMissingAgents(t *testing.T) {
	fake := buildFakeCLI(t)
	dir := initWs(t, fake)
	arch := filepath.Join(dir, ".opencode", "agents", "architect.md")
	if err := os.Remove(arch); err != nil {
		t.Fatal(err)
	}
	if code, out, _ := runCLI(t, "doctor"); code == cli.ExitOK {
		t.Fatal("doctor must fail when an agent definition is missing")
	} else if !strings.Contains(out, "architect.md") || !strings.Contains(out, "init --agents") {
		t.Fatalf("doctor must name the missing file and the fix:\n%s", out)
	}
}

func TestDoctor(t *testing.T) {
	fake := buildFakeCLI(t)
	initWs(t, fake)
	if code, out, _ := runCLI(t, "doctor"); code != cli.ExitOK {
		t.Fatalf("doctor: exit %d\n%s", code, out)
	}
	code, out, _ := runCLI(t, "doctor", "--json")
	if code != cli.ExitOK {
		t.Fatalf("doctor --json: exit %d", code)
	}
	var checks []map[string]any
	if err := json.Unmarshal([]byte(out), &checks); err != nil || len(checks) == 0 {
		t.Fatalf("doctor json: %v\n%s", err, out)
	}
	ws := t.TempDir()
	chdir(t, ws)
	if code, _, _ := runCLI(t, "doctor"); code == cli.ExitOK {
		t.Fatal("doctor without config must fail")
	}
}

// planApproveRun drives one full hermetic run: plan, approve, run,
// then status/tasks/logs/report evidence.
func planApproveRun(t *testing.T, dir string) {
	t.Helper()
	chdir(t, dir)
	code, out, errOut := runCLI(t, "plan", "--prd", "prd.md", "--run", "r1", "--json")
	if code != cli.ExitNeedsHuman {
		t.Fatalf("plan: exit %d\n%s\n%s", code, out, errOut)
	}
	var planned map[string]any
	if err := json.Unmarshal([]byte(out), &planned); err != nil {
		t.Fatalf("plan json: %v\n%s", err, out)
	}
	appr, _ := planned["approval"].(string)
	if appr == "" {
		t.Fatalf("plan must return an approval id: %s", out)
	}
	if code, _, errOut := runCLI(t, "approve", "--approval", appr); code != cli.ExitOK {
		t.Fatalf("approve: exit %d\n%s", code, errOut)
	}
	code, out, errOut = runCLI(t, "run", "--run", "r1")
	if code != cli.ExitOK {
		t.Fatalf("run: exit %d\n%s\n%s", code, out, errOut)
	}
	if !strings.Contains(out, "completed") {
		t.Fatalf("run must complete:\n%s", out)
	}
}

func planApproved(t *testing.T) string {
	t.Helper()
	code, out, errOut := runCLI(t, "plan", "--prd", "prd.md", "--run", "r1", "--json")
	if code != cli.ExitNeedsHuman {
		t.Fatalf("plan: exit %d\n%s\n%s", code, out, errOut)
	}
	var planned map[string]any
	if err := json.Unmarshal([]byte(out), &planned); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := runCLI(t, "approve", "--approval", planned["approval"].(string)); code != cli.ExitOK {
		t.Fatalf("approve: exit %d\n%s", code, errOut)
	}
	code, out, errOut = runCLI(t, "tasks", "--run", "r1", "--json")
	if code != cli.ExitOK {
		t.Fatalf("tasks: exit %d\n%s", code, errOut)
	}
	var tasks []map[string]any
	if err := json.Unmarshal([]byte(out), &tasks); err != nil || len(tasks) != 1 {
		t.Fatalf("tasks: %v\n%s", err, out)
	}
	return tasks[0]["id"].(string)
}

func TestE2EFullRun(t *testing.T) {
	requireShGate(t)
	fake := buildFakeCLI(t)
	dir := initWs(t, fake)
	setE2E(t, "APPROVE")
	planApproveRun(t, dir)

	code, out, _ := runCLI(t, "status", "--run", "r1", "--json")
	if code != cli.ExitOK {
		t.Fatalf("status: exit %d", code)
	}
	var rep map[string]any
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("status json: %v", err)
	}
	if rep["status"] != "completed" {
		t.Fatalf("status: %v", rep["status"])
	}
	tasks, _ := rep["tasks"].([]any)
	if len(tasks) != 1 {
		t.Fatalf("tasks: %v", rep["tasks"])
	}
	task := tasks[0].(map[string]any)
	if task["status"] != "approved" {
		t.Fatalf("task: %v", task)
	}
	if ev, _ := task["requirement_evidence"].([]any); len(ev) == 0 {
		t.Fatalf("task must carry requirement evidence: %v", task)
	}
	if code, out, _ := runCLI(t, "tasks", "--run", "r1"); code != cli.ExitOK || !strings.Contains(out, "approved") {
		t.Fatalf("tasks: exit %d\n%s", code, out)
	}
	if code, out, _ := runCLI(t, "logs", "--run", "r1"); code != cli.ExitOK || !strings.Contains(out, "run.completed") {
		t.Fatalf("logs: exit %d\n%s", code, out)
	}
	code, out, _ = runCLI(t, "report", "--run", "r1", "--format", "json")
	if code != cli.ExitOK {
		t.Fatalf("report: exit %d", code)
	}
	var report map[string]any
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("report json: %v", err)
	}
	reqs, _ := report["requirements"].([]any)
	if len(reqs) != 1 {
		t.Fatalf("requirements: %v", report["requirements"])
	}
	if len(reqs[0].(map[string]any)["covered_by"].([]any)) == 0 {
		t.Fatalf("FR-01 must be covered: %v", reqs[0])
	}
	if code, _, _ := runCLI(t, "report", "--run", "r1", "--out", "rep.md"); code != cli.ExitOK {
		t.Fatalf("report file: exit %d", code)
	}
	raw, err := os.ReadFile("rep.md")
	if err != nil || !strings.Contains(string(raw), "FR-01") {
		t.Fatalf("report file: %v", err)
	}
}

func TestRejectCancelsRun(t *testing.T) {
	fake := buildFakeCLI(t)
	dir := initWs(t, fake)
	setE2E(t, "APPROVE")
	_ = dir
	code, out, _ := runCLI(t, "plan", "--prd", "prd.md", "--run", "r1", "--json")
	if code != cli.ExitNeedsHuman {
		t.Fatalf("plan: exit %d\n%s", code, out)
	}
	var planned map[string]any
	_ = json.Unmarshal([]byte(out), &planned)
	appr, _ := planned["approval"].(string)
	if code, _, _ := runCLI(t, "reject", "--approval", appr, "--reason", "nope"); code != cli.ExitOK {
		t.Fatal("reject must succeed")
	}
	if code, _, _ := runCLI(t, "run", "--run", "r1"); code == cli.ExitOK {
		t.Fatal("run on a cancelled run must fail")
	}
}

func TestSkipFlow(t *testing.T) {
	requireShGate(t)
	fake := buildFakeCLI(t)
	dir := initWs(t, fake)
	setE2E(t, "APPROVE")
	_ = dir
	code, out, _ := runCLI(t, "plan", "--prd", "prd.md", "--run", "r1", "--json")
	if code != cli.ExitNeedsHuman {
		t.Fatalf("plan: exit %d", code)
	}
	var planned map[string]any
	_ = json.Unmarshal([]byte(out), &planned)
	if code, _, _ := runCLI(t, "approve", "--approval", planned["approval"].(string)); code != cli.ExitOK {
		t.Fatal("approve plan must succeed")
	}
	code, out, _ = runCLI(t, "tasks", "--run", "r1", "--json")
	if code != cli.ExitOK {
		t.Fatalf("tasks: exit %d", code)
	}
	var tasks []map[string]any
	if err := json.Unmarshal([]byte(out), &tasks); err != nil || len(tasks) != 1 {
		t.Fatalf("tasks: %v %v", err, out)
	}
	code, out, _ = runCLI(t, "skip", "--run", "r1", "--task", tasks[0]["id"].(string), "--reason", "deferred", "--json")
	if code != cli.ExitNeedsHuman {
		t.Fatalf("skip: exit %d\n%s", code, out)
	}
	var skipped map[string]any
	_ = json.Unmarshal([]byte(out), &skipped)
	if code, _, _ := runCLI(t, "approve", "--approval", skipped["approval"].(string)); code != cli.ExitOK {
		t.Fatal("approve skip must succeed")
	}
	if code, out, _ := runCLI(t, "tasks", "--run", "r1", "--json"); code != cli.ExitOK || !strings.Contains(out, `"status": "skipped"`) {
		t.Fatalf("approved skip did not change the task: exit %d\n%s", code, out)
	}
	if code, out, _ := runCLI(t, "run", "--run", "r1"); code != cli.ExitOK {
		t.Fatalf("run with skipped task must complete: exit %d\n%s", code, out)
	}
	if _, err := os.Stat("e2e.txt"); !os.IsNotExist(err) {
		t.Fatalf("skipped task was executed: %v", err)
	}
}

func TestPlanRejectsEscapingRunID(t *testing.T) {
	fake := buildFakeCLI(t)
	initWs(t, fake)
	setE2E(t, "APPROVE")
	if code, _, _ := runCLI(t, "plan", "--prd", "prd.md", "--run", "../../escape"); code == cli.ExitOK || code == cli.ExitNeedsHuman {
		t.Fatal("escaping run id must be rejected")
	}
	if _, err := os.Stat(filepath.Join("escape", "prd.md")); !os.IsNotExist(err) {
		t.Fatalf("run artifact escaped its directory: %v", err)
	}
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(".vibe", "runs", "redirect")); err == nil {
		if code, _, _ := runCLI(t, "plan", "--prd", "prd.md", "--run", "redirect"); code == cli.ExitOK || code == cli.ExitNeedsHuman {
			t.Fatal("symlinked run directory must be rejected")
		}
		if _, err := os.Stat(filepath.Join(outside, "prd.md")); !os.IsNotExist(err) {
			t.Fatalf("run artifact followed symlink: %v", err)
		}
	}
}

func TestRunWithZeroReplans(t *testing.T) {
	requireShGate(t)
	fake := buildFakeCLI(t)
	dir := initWs(t, fake)
	setE2E(t, "APPROVE")
	raw, err := os.ReadFile("vibe.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("vibe.yaml", []byte(strings.Replace(string(raw), "max_replans: 3", "max_replans: 0", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	planApproveRun(t, dir)
}

func TestRunResumesReadyTask(t *testing.T) {
	requireShGate(t)
	fake := buildFakeCLI(t)
	initWs(t, fake)
	setE2E(t, "APPROVE")
	taskID := planApproved(t)
	openRun(t, func(db *storage.DB, ctx context.Context) {
		if err := orchestrator.StartRun(ctx, db, "r1", orchestrator.Limits{MaxReplans: 3, MaxWallSeconds: 3600}, "engine", "owner", "corr"); err != nil {
			t.Fatal(err)
		}
		if err := orchestrator.ApplyTaskTransition(ctx, db, taskID, orchestrator.TaskReady, 0, "engine", orchestrator.EventTaskReady, `{}`, "corr"); err != nil {
			t.Fatal(err)
		}
	})
	if code, out, errOut := runCLI(t, "run", "--run", "r1"); code != cli.ExitOK {
		t.Fatalf("ready task was stranded: exit %d\n%s\n%s", code, out, errOut)
	}
}

func TestRecoverRetryAndResume(t *testing.T) {
	requireShGate(t)
	fake := buildFakeCLI(t)
	initWs(t, fake)
	setE2E(t, "APPROVE")
	taskID := planApproved(t)
	openRun(t, func(db *storage.DB, ctx context.Context) {
		if err := orchestrator.StartRun(ctx, db, "r1", orchestrator.Limits{MaxReplans: 3, MaxWallSeconds: 3600}, "engine", "owner", "corr"); err != nil {
			t.Fatal(err)
		}
		if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			if err := db.CreateAttempt(ctx, conn, storage.Attempt{ID: "att-crash", RunID: "r1", TaskID: taskID, N: 1, Status: "running", LeaseToken: 1}); err != nil {
				return err
			}
			if err := db.UpdateTaskStatus(ctx, conn, taskID, "running", 1); err != nil {
				return err
			}
			return db.AcquireLease(ctx, conn, taskID, "att-crash", "engine", 1, time.Hour)
		}); err != nil {
			t.Fatal(err)
		}
	})
	if code, out, errOut := runCLI(t, "recover", "--run", "r1"); code != cli.ExitOK {
		t.Fatalf("recover: exit %d\n%s\n%s", code, out, errOut)
	}
	openRun(t, func(db *storage.DB, ctx context.Context) {
		att, err := db.GetAttemptByID(ctx, db, "att-crash")
		if err != nil || att.Status != "unknown" {
			t.Fatalf("crashed attempt was not reconciled: %+v %v", att, err)
		}
	})
	if code, out, errOut := runCLI(t, "retry", "--run", "r1", "--task", taskID); code != cli.ExitOK {
		t.Fatalf("retry: exit %d\n%s\n%s", code, out, errOut)
	}
	// Retry is the explicit recovery decision: the run is already
	// running again, so it proceeds straight to completion.
	if code, out, errOut := runCLI(t, "run", "--run", "r1"); code != cli.ExitOK {
		t.Fatalf("recovered run did not complete: exit %d\n%s\n%s", code, out, errOut)
	}
}

func TestPauseResume(t *testing.T) {
	requireShGate(t)
	fake := buildFakeCLI(t)
	initWs(t, fake)
	setE2E(t, "APPROVE")
	code, out, _ := runCLI(t, "plan", "--prd", "prd.md", "--run", "r1", "--json")
	if code != cli.ExitNeedsHuman {
		t.Fatalf("plan: exit %d", code)
	}
	var planned map[string]any
	_ = json.Unmarshal([]byte(out), &planned)
	if code, _, _ := runCLI(t, "approve", "--approval", planned["approval"].(string)); code != cli.ExitOK {
		t.Fatal("approve must succeed")
	}
	// Pausing a ready run is refused: nothing is executing.
	if code, _, _ := runCLI(t, "pause", "--run", "r1"); code == cli.ExitOK {
		t.Fatal("pause on a ready run must fail")
	}
	// Simulate an in-flight run, then drive pause/resume via CLI.
	openRun(t, func(db *storage.DB, ctx context.Context) {
		if err := orchestrator.StartRun(ctx, db, "r1",
			orchestrator.Limits{MaxAttempts: 10, MaxReplans: 3, MaxWallSeconds: 3600},
			"eng", "owner", "corr"); err != nil {
			t.Fatal(err)
		}
	})
	if code, _, _ := runCLI(t, "pause", "--run", "r1"); code != cli.ExitOK {
		t.Fatal("pause must succeed")
	}
	if code, _, _ := runCLI(t, "run", "--run", "r1"); code != cli.ExitNeedsHuman {
		t.Fatalf("run on a paused run must signal human: exit %d", code)
	}
	if code, _, _ := runCLI(t, "resume", "--run", "r1"); code != cli.ExitOK {
		t.Fatal("resume must succeed")
	}
	if code, out, _ := runCLI(t, "run", "--run", "r1"); code != cli.ExitOK {
		t.Fatalf("run after resume must complete: exit %d\n%s", code, out)
	}
}

func TestReplanFlow(t *testing.T) {
	requireShGate(t)
	fake := buildFakeCLI(t)
	dir := initWs(t, fake)
	setE2E(t, "REPLAN")
	raw, err := os.ReadFile(filepath.Join(dir, "vibe.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "vibe.yaml"), []byte(strings.Replace(string(raw), "max_replans: 3", "max_replans: 1", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, _ := runCLI(t, "plan", "--prd", "prd.md", "--run", "r1", "--json")
	if code != cli.ExitNeedsHuman {
		t.Fatalf("plan: exit %d", code)
	}
	var planned map[string]any
	_ = json.Unmarshal([]byte(out), &planned)
	if code, _, _ := runCLI(t, "approve", "--approval", planned["approval"].(string)); code != cli.ExitOK {
		t.Fatal("approve must succeed")
	}
	code, out, _ = runCLI(t, "run", "--run", "r1")
	if code != cli.ExitNeedsHuman {
		t.Fatalf("run ending in replan approval must signal human: exit %d\n%s", code, out)
	}
	code, out, _ = runCLI(t, "report", "--run", "r1", "--format", "json")
	if code != cli.ExitOK {
		t.Fatalf("report: exit %d", code)
	}
	var rep map[string]any
	_ = json.Unmarshal([]byte(out), &rep)
	pending, _ := rep["pending_approvals"].([]any)
	if len(pending) != 1 {
		t.Fatalf("replan must leave one pending approval: %s", out)
	}
	setE2E(t, "APPROVE")
	if code, _, _ := runCLI(t, "approve", "--approval", pending[0].(map[string]any)["id"].(string)); code != cli.ExitOK {
		t.Fatal("approve replan must succeed")
	}
	if code, out, _ := runCLI(t, "run", "--run", "r1"); code != cli.ExitOK {
		t.Fatalf("run after replan approval must complete: exit %d\n%s", code, out)
	}
}

func TestHelpAndUnknown(t *testing.T) {
	if code, out, _ := runCLI(t, "help"); code != cli.ExitOK || !strings.Contains(out, "Usage") {
		t.Fatalf("help: exit %d\n%s", code, out)
	}
	if code, _, _ := runCLI(t, "nope"); code == cli.ExitOK {
		t.Fatal("unknown command must fail")
	}
	if code, _, _ := runCLI(t, "report", "--run", "missing"); code == cli.ExitOK {
		t.Fatal("report on missing run must fail")
	}
}

func TestExampleConfigMatchesCanonical(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	canonical, err := os.ReadFile(filepath.Join(root, "config", "orchestrator.example.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if string(canonical) != string(cli.ExampleConfig()) {
		t.Fatal("internal/cli/example.yaml drifted from config/orchestrator.example.yaml")
	}
}

func TestVersion(t *testing.T) {
	if code, out, _ := runCLI(t, "version"); code != cli.ExitOK || out == "" {
		t.Fatalf("version: exit %d %q", code, out)
	}
	code, out, _ := runCLI(t, "version", "--json")
	if code != cli.ExitOK {
		t.Fatalf("version --json: exit %d", code)
	}
	var v map[string]string
	if err := json.Unmarshal([]byte(out), &v); err != nil || v["version"] == "" {
		t.Fatalf("version json: %v %q", err, out)
	}
}

func TestHoldResume(t *testing.T) {
	requireShGate(t)
	fake := buildFakeCLI(t)
	initWs(t, fake)
	setE2E(t, "APPROVE")
	code, out, _ := runCLI(t, "plan", "--prd", "prd.md", "--run", "r1", "--json")
	if code != cli.ExitNeedsHuman {
		t.Fatalf("plan: exit %d", code)
	}
	var planned map[string]any
	_ = json.Unmarshal([]byte(out), &planned)
	if code, _, _ := runCLI(t, "approve", "--approval", planned["approval"].(string)); code != cli.ExitOK {
		t.Fatal("approve must succeed")
	}
	// Holding a ready run is refused: nothing is executing.
	if code, _, _ := runCLI(t, "hold", "--run", "r1"); code == cli.ExitOK {
		t.Fatal("hold on a ready run must fail")
	}
	openRun(t, func(db *storage.DB, ctx context.Context) {
		if err := orchestrator.StartRun(ctx, db, "r1",
			orchestrator.Limits{MaxAttempts: 10, MaxReplans: 3, MaxWallSeconds: 3600},
			"eng", "owner", "corr"); err != nil {
			t.Fatal(err)
		}
	})
	if code, out, _ := runCLI(t, "hold", "--run", "r1", "--reason", "need judgment"); code != cli.ExitNeedsHuman {
		t.Fatalf("hold: exit %d\n%s", code, out)
	}
	code, out, _ = runCLI(t, "status", "--run", "r1")
	if code != cli.ExitOK || !strings.Contains(out, "awaiting_human") {
		t.Fatalf("status should show awaiting_human: exit %d\n%s", code, out)
	}
	if code, _, _ := runCLI(t, "resume", "--run", "r1"); code != cli.ExitOK {
		t.Fatal("resume must succeed")
	}
	if code, out, _ := runCLI(t, "run", "--run", "r1"); code != cli.ExitOK {
		t.Fatalf("run after resume must complete: exit %d\n%s", code, out)
	}
}

func TestResumeBlockedCleanRun(t *testing.T) {
	fake := buildFakeCLI(t)
	initWs(t, fake)
	setE2E(t, "APPROVE")
	code, out, _ := runCLI(t, "plan", "--prd", "prd.md", "--run", "r1", "--json")
	if code != cli.ExitNeedsHuman {
		t.Fatalf("plan: exit %d", code)
	}
	var planned map[string]any
	_ = json.Unmarshal([]byte(out), &planned)
	if code, _, _ := runCLI(t, "approve", "--approval", planned["approval"].(string)); code != cli.ExitOK {
		t.Fatal("approve must succeed")
	}
	openRun(t, func(db *storage.DB, ctx context.Context) {
		if err := orchestrator.StartRun(ctx, db, "r1",
			orchestrator.Limits{MaxAttempts: 10, MaxReplans: 3, MaxWallSeconds: 3600},
			"eng", "owner", "corr"); err != nil {
			t.Fatal(err)
		}
		// Blocked is an incident state, not a pause: only recovery
		// may leave it.
		run, err := db.GetRun(ctx, db, "r1")
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			return db.UpdateRun(ctx, conn, "r1", "blocked", run.PlanVersionID, "")
		}); err != nil {
			t.Fatal(err)
		}
	})
	if code, out, _ := runCLI(t, "resume", "--run", "r1"); code != cli.ExitOK {
		t.Fatalf("resume on a clean blocked run must succeed: %d %s", code, out)
	}
}

func TestResumeBlockedStrandedNeedsRecover(t *testing.T) {
	fake := buildFakeCLI(t)
	initWs(t, fake)
	setE2E(t, "APPROVE")
	code, out, _ := runCLI(t, "plan", "--prd", "prd.md", "--run", "r1", "--json")
	if code != cli.ExitNeedsHuman {
		t.Fatalf("plan: exit %d", code)
	}
	var planned map[string]any
	_ = json.Unmarshal([]byte(out), &planned)
	if code, _, _ := runCLI(t, "approve", "--approval", planned["approval"].(string)); code != cli.ExitOK {
		t.Fatal("approve must succeed")
	}
	// Simulate a crash mid-attempt: stranded lease means resume must
	// refuse and point at recover.
	var taskID string
	openRun(t, func(db *storage.DB, ctx context.Context) {
		if err := orchestrator.StartRun(ctx, db, "r1",
			orchestrator.Limits{MaxAttempts: 10, MaxReplans: 3, MaxWallSeconds: 3600},
			"eng", "owner", "corr"); err != nil {
			t.Fatal(err)
		}
		tasks, err := db.ListTasks(ctx, db, "r1")
		if err != nil || len(tasks) == 0 {
			t.Fatalf("tasks: %+v %v", tasks, err)
		}
		taskID = tasks[0].ID
		if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			if err := db.CreateAttempt(ctx, conn, storage.Attempt{
				ID: "att-1", RunID: "r1", TaskID: taskID, N: 1,
				Status: "running", LeaseToken: 1,
			}); err != nil {
				return err
			}
			if err := db.UpdateTaskStatus(ctx, conn, taskID, "running", 1); err != nil {
				return err
			}
			return db.AcquireLease(ctx, conn, taskID, "att-1", "engine", 1, time.Hour)
		}); err != nil {
			t.Fatal(err)
		}
		if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			run, err := db.GetRun(ctx, conn, "r1")
			if err != nil {
				return err
			}
			return db.UpdateRun(ctx, conn, "r1", "blocked", run.PlanVersionID, "")
		}); err != nil {
			t.Fatal(err)
		}
	})
	if code, _, errOut := runCLI(t, "resume", "--run", "r1"); code == cli.ExitOK {
		t.Fatal("resume with stranded work must fail")
	} else if !strings.Contains(errOut, "recover") {
		t.Fatalf("expected a recover hint, got: %s", errOut)
	}
}

// serve must refuse non-loopback binds and invalid ports before ever
// listening: these are the only hermetic branches of the command (the
// serving loop is exercised by the web package tests).
func TestServeRejectsUnsafeOverrides(t *testing.T) {
	fake := buildFakeCLI(t)
	initWs(t, fake)
	cases := [][]string{
		{"serve", "--bind", "0.0.0.0"},
		{"serve", "--bind", "::"},
		{"serve", "--bind", "10.0.0.1"},
		{"serve", "--port", "70000"},
	}
	for _, args := range cases {
		code, _, errOut := runCLI(t, args...)
		if code != cli.ExitError {
			t.Errorf("%v: expected exit %d, got %d", args, cli.ExitError, code)
		}
		if !strings.Contains(errOut, "refusing non-loopback bind") &&
			!strings.Contains(errOut, "bad port") {
			t.Errorf("%v: unexpected error output %q", args, errOut)
		}
	}
}

// A taken port must fail the command, never silently serve elsewhere:
// the printed address is the operator's only handle on the dashboard.
func TestServeFailsWhenPortTaken(t *testing.T) {
	fake := buildFakeCLI(t)
	initWs(t, fake)
	t.Setenv("VIBE_AUTH_TOKEN", "test-token")
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	code, _, errOut := runCLI(t, "serve", "--port", port)
	if code != cli.ExitError {
		t.Fatalf("taken port: expected exit %d, got %d", cli.ExitError, code)
	}
	if !strings.Contains(errOut, "listen:") {
		t.Fatalf("taken port must report the listen failure, got %q", errOut)
	}
}

func TestDoctorReportsMissingConverter(t *testing.T) {
	fake := buildFakeCLI(t)
	dir := initWs(t, fake)
	cfgPath := filepath.Join(dir, "vibe.yaml")
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	withConv := strings.Replace(string(raw),
		"  reviewer: {enabled: true, name: code-reviewer, model: m/r, read_only: true}\n",
		"  reviewer: {enabled: true, name: code-reviewer, model: m/r, read_only: true}\n  converter: {name: prd-converter, model: m/c, read_only: true}\n", 1)
	if withConv == string(raw) {
		t.Fatal("reviewer fixture not found")
	}
	if err := os.WriteFile(cfgPath, []byte(withConv), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := runCLI(t, "init", "--agents"); code != cli.ExitOK {
		t.Fatalf("init --agents: exit %d\n%s", code, errOut)
	}
	if err := os.Remove(filepath.Join(dir, ".opencode", "agents", "prd-converter.md")); err != nil {
		t.Fatal(err)
	}
	if code, out, _ := runCLI(t, "doctor"); code == cli.ExitOK {
		t.Fatal("doctor must fail when the configured converter is missing")
	} else if !strings.Contains(out, "prd-converter.md") {
		t.Fatalf("doctor must name the missing converter file:\n%s", out)
	}
}

const convertedDoc = "# Greeter\n\n| ID | Priority | Requirement | Acceptance |\n|---|---|---|---|\n| FR-01 | P0 | Add greeting.txt with one line hello | greeting.txt exists with one line hello |\n"

func TestPRDConvertWritesValid(t *testing.T) {
	fake := buildFakeCLI(t)
	dir := initWs(t, fake)
	t.Setenv("FAKECLI_TEXT", convertedDoc)
	raw := filepath.Join(dir, "raw.md")
	original := "# Raw\n\nWe need a greeter.\n"
	if err := os.WriteFile(raw, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runCLI(t, "prd", "convert", "--prd", "raw.md")
	if code != cli.ExitOK {
		t.Fatalf("convert: exit %d\n%s%s", code, out, errOut)
	}
	got, err := os.ReadFile(filepath.Join(dir, "raw.vibe.md"))
	if err != nil {
		t.Fatalf("missing converted file: %v", err)
	}
	if !strings.Contains(string(got), "| FR-01 |") {
		t.Fatalf("converted PRD must carry the requirement row:\n%s", got)
	}
	// The input is never touched.
	again, err := os.ReadFile(raw)
	if err != nil || string(again) != original {
		t.Fatalf("input must stay untouched: %v", err)
	}
	if !strings.Contains(out, "fallback: architect") {
		t.Fatalf("without a converter model the fallback must be declared:\n%s", out)
	}
}

func TestPRDConvertRefusesInvalid(t *testing.T) {
	fake := buildFakeCLI(t)
	dir := initWs(t, fake)
	t.Setenv("FAKECLI_TEXT", "# Raw\n\nWe need a greeter, no table.\n")
	if err := os.WriteFile(filepath.Join(dir, "raw.md"), []byte("# Raw\n\nWe need a greeter.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := runCLI(t, "prd", "convert", "--prd", "raw.md")
	if code == cli.ExitOK {
		t.Fatalf("an invalid conversion must fail:\n%s", errOut)
	}
	if _, err := os.Stat(filepath.Join(dir, "raw.vibe.md")); !os.IsNotExist(err) {
		t.Fatal("an invalid conversion must never be written as the PRD")
	}
	if _, err := os.Stat(filepath.Join(dir, "raw.vibe.md.rejected.md")); err != nil {
		t.Fatalf("the rejected raw output must be saved for inspection: %v", err)
	}
}

func TestPRDConvertNeverOverwritesInput(t *testing.T) {
	fake := buildFakeCLI(t)
	dir := initWs(t, fake)
	original := "# Raw\n\nWe need a greeter.\n"
	if err := os.WriteFile(filepath.Join(dir, "raw.md"), []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := runCLI(t, "prd", "convert", "--prd", "raw.md", "--out", "raw.md")
	if code == cli.ExitOK {
		t.Fatal("--out must not alias the input")
	}
	if !strings.Contains(errOut, "must differ") {
		t.Fatalf("must explain the refusal:\n%s", errOut)
	}
	again, err := os.ReadFile(filepath.Join(dir, "raw.md"))
	if err != nil || string(again) != original {
		t.Fatalf("input must stay untouched: %v", err)
	}
}

func TestPRDConvertJSON(t *testing.T) {
	fake := buildFakeCLI(t)
	dir := initWs(t, fake)
	t.Setenv("FAKECLI_TEXT", convertedDoc)
	if err := os.WriteFile(filepath.Join(dir, "raw.md"), []byte("# Raw\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runCLI(t, "prd", "convert", "--prd", "raw.md", "--json")
	if code != cli.ExitOK {
		t.Fatalf("convert --json: exit %d\n%s", code, errOut)
	}
	var res struct {
		OK           bool     `json:"ok"`
		Output       string   `json:"output"`
		Model        string   `json:"model"`
		Fallback     bool     `json:"fallback"`
		Requirements []string `json:"requirements"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	if !res.OK || len(res.Requirements) != 1 || res.Requirements[0] != "FR-01" || !res.Fallback || res.Output != "raw.vibe.md" {
		t.Fatalf("unexpected result: %+v", res)
	}
}

func TestPRDConvertUsesConverterModel(t *testing.T) {
	fake := buildFakeCLI(t)
	dir := initWs(t, fake)
	cfgPath := filepath.Join(dir, "vibe.yaml")
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	withConv := strings.Replace(string(raw),
		"  reviewer: {enabled: true, name: code-reviewer, model: m/r, read_only: true}\n",
		"  reviewer: {enabled: true, name: code-reviewer, model: m/r, read_only: true}\n  converter: {name: prd-converter, model: m/c, read_only: true}\n", 1)
	if withConv == string(raw) {
		t.Fatal("reviewer fixture not found")
	}
	if err := os.WriteFile(cfgPath, []byte(withConv), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKECLI_TEXT", convertedDoc)
	if err := os.WriteFile(filepath.Join(dir, "raw.md"), []byte("# Raw\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runCLI(t, "prd", "convert", "--prd", "raw.md")
	if code != cli.ExitOK {
		t.Fatalf("convert: exit %d\n%s%s", code, out, errOut)
	}
	if !strings.Contains(out, "model m/c") || strings.Contains(out, "fallback") {
		t.Fatalf("a configured converter must be used without fallback:\n%s", out)
	}
}

func TestPRDConvertVerboseStreamsTools(t *testing.T) {
	fake := buildFakeCLI(t)
	dir := initWs(t, fake)
	t.Setenv("FAKECLI_MODE", "tool")
	t.Setenv("FAKECLI_TEXT", convertedDoc)
	if err := os.WriteFile(filepath.Join(dir, "raw.md"), []byte("# Raw\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := runCLI(t, "prd", "convert", "--prd", "raw.md", "--verbose")
	if code != cli.ExitOK {
		t.Fatalf("convert --verbose: exit %d\n%s", code, errOut)
	}
	if !strings.Contains(errOut, "converter: tool bash") {
		t.Fatalf("verbose must stream tool calls to stderr:\n%s", errOut)
	}
	code, _, errOut = runCLI(t, "prd", "convert", "--prd", "raw.md")
	if code != cli.ExitOK {
		t.Fatalf("convert: exit %d\n%s", code, errOut)
	}
	if strings.Contains(errOut, "converter: tool") {
		t.Fatalf("silent by default:\n%s", errOut)
	}
}
