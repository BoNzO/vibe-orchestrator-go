//go:build !windows

package contract_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

// The coverage floor is a ratchet: it may rise, never fall. CI cannot be
// trusted to enforce that if the comparison silently degrades to "no
// baseline" (a shallow clone used to do exactly that), so the script is
// exercised here against a real git history.
func TestCoverageRatchet(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not installed")
	}
	repo := t.TempDir()
	script := filepath.Join(repo, "scripts", "coverage-ratchet")
	if err := os.MkdirAll(filepath.Dir(script), 0o755); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join("..", "scripts", "coverage-ratchet"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(script, body, 0o755); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		cmd := exec.Command(git, args...)
		cmd.Dir = repo
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
		return string(out)
	}
	run("init", "-q")
	run("config", "user.email", "test@example.invalid")
	run("config", "user.name", "Test")
	floor := filepath.Join(repo, ".quality", "coverage-floor")
	writeFloor := func(v string) {
		if err := os.MkdirAll(filepath.Dir(floor), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(floor, []byte(v+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ratchet := func(base string) (string, int) {
		cmd := exec.Command(script)
		cmd.Dir = repo
		if base != "" {
			cmd.Args = append(cmd.Args, base)
		}
		out, err := cmd.CombinedOutput()
		if err == nil {
			return string(out), 0
		}
		if exit, ok := err.(*exec.ExitError); ok {
			return string(out), exit.ExitCode()
		}
		t.Fatalf("ratchet: %v\n%s", err, out)
		return "", -1
	}

	// No history yet: nothing to compare, and that is legitimate.
	writeFloor("80")
	if out, code := ratchet(""); code != 0 || !strings.Contains(out, "no base revision") {
		t.Fatalf("first commit: code=%d out=%q", code, out)
	}
	run("add", ".")
	run("commit", "-q", "-m", "floor 80")

	// Unchanged and raised both pass.
	if out, code := ratchet("HEAD"); code != 0 {
		t.Fatalf("unchanged: code=%d out=%q", code, out)
	}
	writeFloor("85")
	if out, code := ratchet("HEAD"); code != 0 || !strings.Contains(out, "80 -> 85") {
		t.Fatalf("raise: code=%d out=%q", code, out)
	}
	run("add", ".")
	run("commit", "-q", "-m", "floor 85")

	// Before committing a lower floor, the local gate must compare with
	// HEAD. HEAD~1 may contain the same lower value and hide the regression.
	writeFloor("80")
	if out, code := ratchet(""); code != 1 || !strings.Contains(out, "decreased") {
		t.Fatalf("uncommitted decrease: code=%d out=%q", code, out)
	}

	// A decrease is the thing the ratchet exists to catch.
	writeFloor("79")
	if out, code := ratchet("HEAD"); code != 1 || !strings.Contains(out, "decreased") {
		t.Fatalf("decrease: code=%d out=%q", code, out)
	}

	// A missing base is a broken comparison, not a pass.
	if out, code := ratchet("does-not-exist"); code != 1 || !strings.Contains(out, "not available") {
		t.Fatalf("missing base: code=%d out=%q", code, out)
	}

	// A non-integer floor must not compare as a string or a zero.
	writeFloor("seventy")
	if out, code := ratchet("HEAD"); code != 1 || !strings.Contains(out, "not an integer") {
		t.Fatalf("garbage floor: code=%d out=%q", code, out)
	}
}

// The full local gate must enforce the floor against repository history,
// not merely check that coverage is above the current (possibly lowered)
// floor. A fake toolchain keeps this integration test hermetic and fast.
func TestCheckRejectsLoweredCoverageFloor(t *testing.T) {
	repo := t.TempDir()
	for _, name := range []string{"check", "coverage-ratchet", "go-sdk"} {
		body, err := os.ReadFile(filepath.Join("..", "scripts", name))
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(repo, "scripts", name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, body, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	ciWorkflow, err := os.ReadFile(filepath.Join("..", ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	ciDest := filepath.Join(repo, ".github", "workflows", "ci.yml")
	if err := os.MkdirAll(filepath.Dir(ciDest), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ciDest, ciWorkflow, 0o644); err != nil {
		t.Fatal(err)
	}
	floor := filepath.Join(repo, ".quality", "coverage-floor")
	if err := os.MkdirAll(filepath.Dir(floor), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(floor, []byte("85\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q")
	git("config", "user.email", "test@example.invalid")
	git("config", "user.name", "Test")
	git("add", ".quality/coverage-floor")
	git("commit", "-q", "-m", "floor 85")
	if err := os.WriteFile(floor, []byte("79\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(repo, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	goStub := `#!/bin/sh
case "$1" in
  env)
    if [ "${2:-}" = "GOVERSION" ]; then
      if [ "${GOTOOLCHAIN:-}" != "local" ]; then
        echo "GOVERSION probe requires GOTOOLCHAIN=local, got ${GOTOOLCHAIN:-unset}" >&2
        exit 7
      fi
      printf 'go1.27.5\n'
    else
      printf '%s\n' "$VIBE_TEST_BIN"
    fi ;;
  tool) printf 'total: (statements) 80.4%%\n' ;;
  test)
    for arg do
      case "$arg" in -coverprofile=*) printf 'mode: set\n' > "${arg#*=}" ;; esac
    done ;;
esac
exit 0
`
	for name, body := range map[string]string{
		"go":    goStub,
		"gofmt": "#!/bin/sh\nexit 0\n", "node": "#!/bin/sh\nexit 0\n",
		"golangci-lint": "#!/bin/sh\nexit 0\n", "staticcheck": "#!/bin/sh\nexit 0\n",
		"deadcode": "#!/bin/sh\nexit 0\n", "gitleaks": "#!/bin/sh\nexit 0\n",
		"govulncheck": "#!/bin/sh\nexit 0\n",
	} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command(filepath.Join(repo, "scripts", "check"))
	cmd.Dir = repo
	cmd.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "VIBE_TEST_BIN="+bin, "GOTOOLCHAIN=auto")
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "coverage floor decreased") {
		t.Fatalf("local gate accepted a lowered floor: err=%v\n%s", err, out)
	}
}

// Log redaction is a stated guarantee ("Never prints secrets"): the
// scripts must match the app logger, not just bare key=value pairs.
// JSON log lines, bearer tokens and 'key: value' with a space are the
// shapes that used to leak into shared bundles.
func TestLogRedaction(t *testing.T) {
	repo := t.TempDir()
	for _, name := range []string{"logs", "support-bundle"} {
		body, err := os.ReadFile(filepath.Join("..", "scripts", name))
		if err != nil {
			t.Fatal(err)
		}
		dst := filepath.Join(repo, "scripts", name)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, body, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// Low-entropy values on purpose: the shapes are what the redactor
	// must catch, and realistic-looking secrets would trip gitleaks.
	fixture := strings.Join([]string{
		`{"level":"error","token":"aaaa"}`,
		`{"token" : "bbbb"}`,
		`Authorization: Bearer cccc`,
		`api_key: dddd`,
		`api_key:eeee`,
		`password=ffff`,
		`password = gggg`,
		`api-key = "hhhh"`,
		`authorization_code=iiii`,
		`level=info msg=all-ok`,
		"",
	}, "\n")
	if err := os.MkdirAll(filepath.Join(repo, ".logs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, ".logs", "app.log"), []byte(fixture), 0o644); err != nil {
		t.Fatal(err)
	}
	run := func(name string, args ...string) string {
		cmd := exec.Command(filepath.Join(repo, "scripts", name), args...)
		cmd.Dir = repo
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", name, err, out)
		}
		return string(out)
	}
	secrets := []string{"aaaa", "bbbb", "cccc", "dddd", "eeee", "ffff", "gggg", "hhhh", "iiii"}
	logsOut := run("logs")
	for _, leaked := range secrets {
		if strings.Contains(logsOut, leaked) {
			t.Errorf("scripts/logs leaked %q:\n%s", leaked, logsOut)
		}
	}
	if !strings.Contains(logsOut, "level=info msg=all-ok") {
		t.Errorf("scripts/logs must keep benign lines:\n%s", logsOut)
	}
	bundle := filepath.Join(repo, "bundle")
	run("support-bundle", bundle)
	tail, err := os.ReadFile(filepath.Join(bundle, "app.log.tail"))
	if err != nil {
		t.Fatal(err)
	}
	for _, leaked := range secrets {
		if strings.Contains(string(tail), leaked) {
			t.Errorf("support-bundle leaked %q:\n%s", leaked, tail)
		}
	}
}

// NewProject is the first thing a newcomer runs on a real project: it
// must be hermetic and either green or loud. The stub CLI stands in
// for a real OpenCode install (version probe and model list);
// XDG_STATE_HOME keeps the scaffolded state database out of the
// developer's real state dir.
func TestNewProject(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not installed")
	}
	binDir := t.TempDir()
	stub := filepath.Join(binDir, "opencode")
	// The stub logs every invocation to $TMPDIR: the built binary
	// re-execs opencode with a filtered environment (PATH HOME TMPDIR
	// LANG FAKECLI_*), so only TMPDIR survives to observe model calls.
	stubSrc := "#!/bin/sh\n" +
		"printf '%s\\n' \"$*\" >> \"${TMPDIR:-/tmp}/new-project-calls.log\"\n" +
		"if [ \"${1:-}\" = \"models\" ]; then\n" +
		"  printf 'opencode/alpha\\nopencode/beta\\nopencode/gamma\\nopencode/delta\\n'\n" +
		"elif [ \"${1:-}\" = \"run\" ]; then\n" +
		"  printf '%s\\n' '{\"type\":\"step_start\",\"timestamp\":1,\"sessionID\":\"ses_stub\",\"part\":{\"id\":\"p1\",\"sessionID\":\"ses_stub\",\"messageID\":\"m1\",\"type\":\"step-start\"}}'\n" +
		"  printf '%s\\n' '{\"type\":\"text\",\"timestamp\":1,\"sessionID\":\"ses_stub\",\"part\":{\"id\":\"p2\",\"sessionID\":\"ses_stub\",\"messageID\":\"m2\",\"type\":\"text\",\"text\":\"| FR-01 | P0 | Add greeting.txt | exists |\"}}'\n" +
		"  printf '%s\\n' '{\"type\":\"step_finish\",\"timestamp\":1,\"sessionID\":\"ses_stub\",\"part\":{\"id\":\"p3\",\"sessionID\":\"ses_stub\",\"messageID\":\"m2\",\"type\":\"step-finish\",\"reason\":\"stop\",\"cost\":0.001,\"tokens\":{\"input\":1,\"output\":1,\"reasoning\":0,\"cache\":{\"read\":0,\"write\":0}}}}'\n" +
		"else\n" +
		"  echo 1.18.34\n" +
		"fi\n"
	if err := os.WriteFile(stub, []byte(stubSrc), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("XDG_STATE_HOME", t.TempDir())

	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	runIn := func(dir, target string, args ...string) (string, int) {
		cmd := exec.Command(filepath.Join(root, "scripts", "new-project"), append([]string{target}, args...)...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err == nil {
			return string(out), 0
		}
		if exit, ok := err.(*exec.ExitError); ok {
			return string(out), exit.ExitCode()
		}
		t.Fatalf("new-project: %v\n%s", err, out)
		return "", -1
	}
	// runWizard drives the script without a positional target so the
	// wizard asks for it; stdin carries the answers. Callers set
	// NEW_PROJECT_WIZARD=1 because tests have no TTY.
	runWizard := func(dir, stdin string, args ...string) (string, int) {
		cmd := exec.Command(filepath.Join(root, "scripts", "new-project"), args...)
		cmd.Dir = dir
		cmd.Stdin = strings.NewReader(stdin)
		out, err := cmd.CombinedOutput()
		if err == nil {
			return string(out), 0
		}
		if exit, ok := err.(*exec.ExitError); ok {
			return string(out), exit.ExitCode()
		}
		t.Fatalf("new-project: %v\n%s", err, out)
		return "", -1
	}
	mustContain := func(path, want string) {
		t.Helper()
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), want) {
			t.Fatalf("%s: missing %q:\n%s", path, want, raw)
		}
	}
	mustAbsent := func(path string) {
		t.Helper()
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("new-project: %s must not exist", path)
		}
	}
	models := []string{"--architect-model", "opencode/alpha", "--developer-model", "opencode/beta", "--reviewer-model", "opencode/gamma"}

	t.Run("go scaffold with sample PRD", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "trial")
		out, code := runIn(root, target, append(models, "--with-prd")...)
		if code != 0 {
			t.Fatalf("new-project exit=%d:\n%s", code, out)
		}
		mustContain(filepath.Join(target, "vibe.yaml"), "model: opencode/alpha")
		mustContain(filepath.Join(target, "vibe.yaml"), "model: opencode/beta")
		mustContain(filepath.Join(target, "vibe.yaml"), "model: opencode/gamma")
		for _, p := range []string{".vibe", ".vibe/runs", "scripts/check", "prd.md",
			"README.md", "AGENTS.md", ".gitignore", "go.mod", "main.go",
			".opencode/agents/architect.md", ".opencode/agents/developer.md",
			".opencode/agents/code-reviewer.md"} {
			if _, err := os.Stat(filepath.Join(target, p)); err != nil {
				t.Fatalf("new-project: missing %s: %v", p, err)
			}
		}
		if fi, err := os.Stat(filepath.Join(target, "scripts", "check")); err != nil || fi.Mode().Perm()&0o111 == 0 {
			t.Fatalf("new-project: scripts/check not executable: %v", err)
		}
		// The gate must be green on the fresh scaffold, or the first
		// attempt would block on a gate the scaffold itself broke.
		gate := exec.Command("sh", "scripts/check")
		gate.Dir = target
		if out, err := gate.CombinedOutput(); err != nil {
			t.Fatalf("new-project: fresh gate is red:\n%s", out)
		}
		mustContain(filepath.Join(target, "prd.md"), "| FR-01 |")
		mustContain(filepath.Join(target, "README.md"), "# trial")
		mustContain(filepath.Join(target, "AGENTS.md"), "Precedence")
		mustContain(filepath.Join(target, ".vibe", ".gitignore"), "*")
		// `go build` in the root writes ./trial: the scaffold's own
		// binary must never pollute the worktree or the review scope.
		mustContain(filepath.Join(target, ".gitignore"), "/trial")
		if !strings.Contains(out, "ready in") {
			t.Fatalf("new-project: no next-steps summary:\n%s", out)
		}
		rev := exec.Command("git", "-C", target, "rev-parse", "--verify", "--quiet", "HEAD")
		if out, err := rev.CombinedOutput(); err != nil {
			t.Fatalf("new-project: no baseline commit:\n%s", out)
		}
	})

	t.Run("bare name resolves in caller directory", func(t *testing.T) {
		cwd := t.TempDir()
		if out, code := runIn(cwd, "my-app", models...); code != 0 {
			t.Fatalf("new-project exit=%d:\n%s", code, out)
		}
		if _, err := os.Stat(filepath.Join(cwd, "my-app", "vibe.yaml")); err != nil {
			t.Fatalf("new-project: bare name not created in caller dir: %v", err)
		}
		mustAbsent(filepath.Join(root, "my-app"))
	})

	t.Run("default PRD is a runnable demo", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "plain")
		if out, code := runIn(root, target, models...); code != 0 {
			t.Fatalf("new-project exit=%d:\n%s", code, out)
		}
		raw, err := os.ReadFile(filepath.Join(target, "prd.md"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), "| FR-01 |") {
			t.Fatal("new-project: demo PRD must declare a runnable FR-01 row")
		}
		if strings.Contains(string(raw), "TODO") {
			t.Fatal("new-project: demo PRD must not contain a TODO placeholder")
		}
		// The shipped demo must satisfy the exact rule the planner
		// enforces, so the first plan can run immediately.
		ids, err := contracts.CheckRequirementIDs(string(raw))
		if err != nil {
			t.Fatalf("new-project: demo PRD must pass the plan rule: %v", err)
		}
		if len(ids) != 1 || ids[0] != "FR-01" {
			t.Fatalf("new-project: demo PRD must declare exactly FR-01, got %v", ids)
		}
	})

	t.Run("existing PRD is copied as prd.md", func(t *testing.T) {
		cwd := t.TempDir()
		src := filepath.Join(cwd, "req.md")
		content := "# PRD\n\n| FR-01 | P0 | Build a greeter | greeting.txt exists |\n"
		if err := os.WriteFile(src, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(t.TempDir(), "copied")
		out, code := runIn(cwd, target, append(models, "--prd", "req.md")...)
		if code != 0 {
			t.Fatalf("new-project exit=%d:\n%s", code, out)
		}
		got, err := os.ReadFile(filepath.Join(target, "prd.md"))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != content {
			t.Fatalf("new-project: prd.md differs from the source:\n%s", got)
		}
		// The source is never moved or rewritten: copy, not mv.
		srcAgain, err := os.ReadFile(src)
		if err != nil || string(srcAgain) != content {
			t.Fatalf("new-project: source PRD must be untouched: %v", err)
		}
		if !strings.Contains(out, "prd: copied from req.md") {
			t.Fatalf("new-project: must say where the PRD came from:\n%s", out)
		}
		if !strings.Contains(out, "vibe plan --prd prd.md --run r1") {
			t.Fatalf("new-project: ready PRD must print the plan command:\n%s", out)
		}
		if strings.Contains(out, "needs requirement IDs") {
			t.Fatalf("new-project: valid PRD must not warn about IDs:\n%s", out)
		}
	})

	prdWithoutIDs := func(t *testing.T, dir string) string {
		t.Helper()
		src := filepath.Join(dir, "noids.md")
		if err := os.WriteFile(src, []byte("# PRD\n\nBuild a greeter.\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		return src
	}
	stubRuns := func(t *testing.T, dir string) []string {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(dir, "new-project-calls.log"))
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			t.Fatal(err)
		}
		var runs []string
		for _, line := range strings.Split(string(raw), "\n") {
			if strings.HasPrefix(line, "run ") {
				runs = append(runs, line)
			}
		}
		return runs
	}
	// Point TMPDIR at a fresh dir so the stub call log is per-subtest.
	isolateCalls := func(t *testing.T) string {
		t.Helper()
		dir := t.TempDir()
		t.Setenv("TMPDIR", dir)
		return dir
	}

	t.Run("PRD without IDs cannot launch unisolated advice", func(t *testing.T) {
		calls := isolateCalls(t)
		cwd := t.TempDir()
		src := prdWithoutIDs(t, cwd)
		target := filepath.Join(t.TempDir(), "advised")
		out, code := runIn(cwd, target, append(models, "--prd", src)...)
		if code != 0 {
			t.Fatalf("new-project exit=%d:\n%s", code, out)
		}
		if !strings.Contains(out, "isolation unavailable") || strings.Contains(out, "--- suggested requirements") {
			t.Fatalf("new-project: unisolated advice must fail closed:\n%s", out)
		}
		if len(stubRuns(t, calls)) != 0 {
			t.Fatalf("new-project: host model call escaped isolation gate:\n%s", out)
		}
		if !strings.Contains(out, "write the requirements in prd.md") {
			t.Fatalf("new-project: must point at the fix before the plan command:\n%s", out)
		}
		if _, err := os.Stat(filepath.Join(target, "vibe.yaml")); err != nil {
			t.Fatalf("new-project: advice must not block the scaffold: %v", err)
		}
	})

	t.Run("no-suggest skips the model call", func(t *testing.T) {
		calls := isolateCalls(t)
		cwd := t.TempDir()
		src := prdWithoutIDs(t, cwd)
		target := filepath.Join(t.TempDir(), "quiet")
		out, code := runIn(cwd, target, append(models, "--prd", src, "--no-suggest")...)
		if code != 0 {
			t.Fatalf("new-project exit=%d:\n%s", code, out)
		}
		if len(stubRuns(t, calls)) != 0 {
			t.Fatal("new-project: --no-suggest must not invoke the model")
		}
		if !strings.Contains(out, "needs requirement IDs") {
			t.Fatalf("new-project: deterministic guidance must still print:\n%s", out)
		}
	})

	t.Run("prd and with-prd are exclusive", func(t *testing.T) {
		cwd := t.TempDir()
		src := prdWithoutIDs(t, cwd)
		target := filepath.Join(t.TempDir(), "both")
		out, code := runIn(cwd, target, append(models, "--prd", src, "--with-prd")...)
		if code != 2 {
			t.Fatalf("new-project: exit=%d, want 2:\n%s", code, out)
		}
		if !strings.Contains(out, "pick one") {
			t.Fatalf("new-project: must name the conflict:\n%s", out)
		}
		mustAbsent(target)
	})

	t.Run("missing prd refused before creating anything", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "ghost")
		out, code := runIn(root, target, append(models, "--prd", filepath.Join(t.TempDir(), "nope.md"))...)
		if code != 1 {
			t.Fatalf("new-project: exit=%d, want 1:\n%s", code, out)
		}
		if !strings.Contains(out, "file not found") {
			t.Fatalf("new-project: must name the missing file:\n%s", out)
		}
		mustAbsent(target)
	})

	t.Run("directory as prd refused", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "dirprd")
		out, code := runIn(root, target, append(models, "--prd", t.TempDir())...)
		if code != 1 {
			t.Fatalf("new-project: exit=%d, want 1:\n%s", code, out)
		}
		if !strings.Contains(out, "not a regular file") {
			t.Fatalf("new-project: must refuse a directory:\n%s", out)
		}
		mustAbsent(target)
	})

	t.Run("empty prd refused", func(t *testing.T) {
		src := filepath.Join(t.TempDir(), "empty.md")
		if err := os.WriteFile(src, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(t.TempDir(), "emptyprd")
		out, code := runIn(root, target, append(models, "--prd", src)...)
		if code != 1 {
			t.Fatalf("new-project: exit=%d, want 1:\n%s", code, out)
		}
		if !strings.Contains(out, "empty") {
			t.Fatalf("new-project: must refuse an empty file:\n%s", out)
		}
		mustAbsent(target)
	})

	t.Run("wizard collects missing input end to end", func(t *testing.T) {
		calls := isolateCalls(t)
		t.Setenv("NEW_PROJECT_WIZARD", "1")
		cwd := t.TempDir()
		// project, stack, architect, developer, reviewer, converter, prd, confirm
		in := "wiz-app\n\n1\n1\n1\n\n\ny\n"
		out, code := runWizard(cwd, in)
		if code != 0 {
			t.Fatalf("new-project exit=%d:\n%s", code, out)
		}
		if !strings.Contains(out, "guided setup") || !strings.Contains(out, "ready to create") {
			t.Fatalf("new-project: wizard must announce itself and summarize:\n%s", out)
		}
		target := filepath.Join(cwd, "wiz-app")
		mustContain(filepath.Join(target, "vibe.yaml"), "opencode/alpha")
		mustContain(filepath.Join(target, "prd.md"), "| FR-01 |")
		if got := stubRuns(t, calls); len(got) != 0 {
			t.Fatalf("new-project: template PRD must not cost a model call: %v", got)
		}
	})

	t.Run("wizard keeps values passed as flags", func(t *testing.T) {
		t.Setenv("NEW_PROJECT_WIZARD", "1")
		cwd := t.TempDir()
		target := filepath.Join(cwd, "kept")
		// stack, architect, developer (Enter keeps architect's), reviewer, converter, prd, confirm
		in := "\n1\n\n2\n\n\ny\n"
		out, code := runWizard(cwd, in, target)
		if code != 0 {
			t.Fatalf("new-project exit=%d:\n%s", code, out)
		}
		mustContain(filepath.Join(target, "vibe.yaml"), "opencode/alpha")
		mustContain(filepath.Join(target, "vibe.yaml"), "opencode/beta")
	})

	t.Run("missing values without a terminal fail fast", func(t *testing.T) {
		cwd := t.TempDir()
		out, code := runWizard(cwd, "")
		if code != 2 {
			t.Fatalf("new-project: exit=%d, want 2:\n%s", code, out)
		}
		if !strings.Contains(out, "usage:") {
			t.Fatalf("new-project: must print usage, not wait for input:\n%s", out)
		}
		target := filepath.Join(t.TempDir(), "never")
		out, code = runIn(cwd, target)
		if code != 2 {
			t.Fatalf("new-project: exit=%d, want 2:\n%s", code, out)
		}
		if !strings.Contains(out, "is required") {
			t.Fatalf("new-project: must name the missing flag:\n%s", out)
		}
		mustAbsent(target)
	})

	t.Run("wizard confirm defaults to yes", func(t *testing.T) {
		t.Setenv("NEW_PROJECT_WIZARD", "1")
		cwd := t.TempDir()
		// project, stack, architect, developer, reviewer, converter, prd, confirm:
		// an empty answer accepts the defaults, including creation.
		in := "wiz-yes\n\n1\n1\n1\n\n\n\n"
		out, code := runWizard(cwd, in)
		if code != 0 {
			t.Fatalf("new-project exit=%d:\n%s", code, out)
		}
		if _, err := os.Stat(filepath.Join(cwd, "wiz-yes", "vibe.yaml")); err != nil {
			t.Fatalf("new-project: an empty answer must accept the creation: %v", err)
		}
		if !strings.Contains(out, "create it [Y]") {
			t.Fatalf("new-project: confirmation must advertise Y as the default:\n%s", out)
		}
	})

	t.Run("wizard abort creates nothing", func(t *testing.T) {
		t.Setenv("NEW_PROJECT_WIZARD", "1")
		cwd := t.TempDir()
		in := "wiz-no\n\n1\n1\n1\n\n\nn\n"
		out, code := runWizard(cwd, in)
		if code != 2 {
			t.Fatalf("new-project: exit=%d, want 2:\n%s", code, out)
		}
		if !strings.Contains(out, "setup aborted") {
			t.Fatalf("new-project: must say the setup was aborted:\n%s", out)
		}
		mustAbsent(filepath.Join(cwd, "wiz-no"))
	})

	t.Run("stack none warns", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "plain-none")
		out, code := runIn(root, target, append(models, "--stack", "none")...)
		if code != 0 {
			t.Fatalf("new-project exit=%d:\n%s", code, out)
		}
		if !strings.Contains(out, "stub") {
			t.Fatalf("new-project: --stack none must warn about the stub gate:\n%s", out)
		}
		mustContain(filepath.Join(target, "README.md"), "stub")
	})

	t.Run("unknown stack rejected", func(t *testing.T) {
		if out, code := runIn(root, filepath.Join(t.TempDir(), "bogus"), append(models, "--stack", "bogus")...); code == 0 {
			t.Fatalf("new-project: unknown --stack must fail:\n%s", out)
		}
	})

	t.Run("PRD conversion fails closed and preserves input", func(t *testing.T) {
		calls := isolateCalls(t)
		cwd := t.TempDir()
		src := filepath.Join(cwd, "raw.md")
		if err := os.WriteFile(src, []byte("# Raw\n\nWe need a greeter.\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(t.TempDir(), "converted")
		out, code := runIn(cwd, target, append(models, "--prd", "raw.md", "--convert")...)
		if code != 0 {
			t.Fatalf("new-project exit=%d:\n%s", code, out)
		}
		raw, err := os.ReadFile(filepath.Join(target, "prd.md"))
		if err != nil {
			t.Fatal(err)
		}
		if string(raw) != "# Raw\n\nWe need a greeter.\n" {
			t.Fatalf("failed conversion did not preserve original PRD:\n%s", raw)
		}
		if !strings.Contains(out, "isolation unavailable") || !strings.Contains(out, "conversion failed; copying the PRD as-is") {
			t.Fatalf("new-project must explain fail-closed conversion:\n%s", out)
		}
		if len(stubRuns(t, calls)) != 0 {
			t.Fatalf("new-project: host converter call escaped isolation gate:\n%s", out)
		}
	})

	t.Run("convert needs a prd", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "conv-alone")
		out, code := runIn(root, target, append(models, "--convert")...)
		if code != 2 {
			t.Fatalf("new-project: exit=%d, want 2:\n%s", code, out)
		}
		if !strings.Contains(out, "--convert needs --prd") {
			t.Fatalf("new-project must explain the missing --prd:\n%s", out)
		}
		mustAbsent(target)
	})

	t.Run("converter model wired and defaulted", func(t *testing.T) {
		explicit := filepath.Join(t.TempDir(), "conv-explicit")
		if out, code := runIn(root, explicit, append(models, "--prd-model", "opencode/delta")...); code != 0 {
			t.Fatalf("new-project exit=%d:\n%s", code, out)
		}
		mustContain(filepath.Join(explicit, "vibe.yaml"), "model: opencode/delta")
		mustContain(filepath.Join(explicit, ".opencode", "agents", "prd-converter.md"), "mode: primary")

		// Omitted: the converter falls back to the architect model, and
		// the 4th placeholder is still replaced.
		def := filepath.Join(t.TempDir(), "conv-default")
		if out, code := runIn(root, def, models...); code != 0 {
			t.Fatalf("new-project exit=%d:\n%s", code, out)
		}
		mustContain(filepath.Join(def, "vibe.yaml"), "name: prd-converter\n    model: opencode/alpha")

		bad := filepath.Join(t.TempDir(), "conv-bad")
		if out, code := runIn(root, bad, append(models, "--prd-model", "nope/x")...); code == 0 {
			t.Fatalf("new-project: an unknown converter model must fail:\n%s", out)
		}
		mustAbsent(filepath.Join(bad, "vibe.yaml"))
	})

	t.Run("unknown model refused with the available list", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "bad-model")
		bad := []string{"--architect-model", "nope/x", "--developer-model", "opencode/beta", "--reviewer-model", "opencode/gamma"}
		out, code := runIn(root, target, bad...)
		if code == 0 {
			t.Fatalf("new-project: unknown model must fail:\n%s", out)
		}
		if !strings.Contains(out, "unknown model") || !strings.Contains(out, "opencode/alpha") {
			t.Fatalf("new-project: must name the bad model and list available ones:\n%s", out)
		}
		mustAbsent(filepath.Join(target, "vibe.yaml"))
	})

	t.Run("non-empty target refused", func(t *testing.T) {
		target := t.TempDir()
		if err := os.WriteFile(filepath.Join(target, "mine.txt"), []byte("mine"), 0o600); err != nil {
			t.Fatal(err)
		}
		if out, code := runIn(root, target, models...); code == 0 {
			t.Fatalf("new-project: non-empty target must fail:\n%s", out)
		}
		mustAbsent(filepath.Join(target, "vibe.yaml"))
	})

	// A second run on the same workspace must refuse, never overwrite.
	t.Run("second run refused", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "twice")
		if out, code := runIn(root, target, models...); code != 0 {
			t.Fatalf("new-project exit=%d:\n%s", code, out)
		}
		if out, code := runIn(root, target, models...); code == 0 {
			t.Fatalf("new-project: second run on an initialized workspace must fail:\n%s", out)
		}
	})

	if _, err := exec.LookPath("node"); err == nil {
		t.Run("node scaffold", func(t *testing.T) {
			target := filepath.Join(t.TempDir(), "node-app")
			if out, code := runIn(root, target, append(models, "--stack", "node")...); code != 0 {
				t.Fatalf("new-project exit=%d:\n%s", code, out)
			}
			mustContain(filepath.Join(target, "package.json"), `"name": "node-app"`)
			gate := exec.Command("sh", "scripts/check")
			gate.Dir = target
			if out, err := gate.CombinedOutput(); err != nil {
				t.Fatalf("new-project: fresh node gate is red:\n%s", out)
			}
		})
	}

	if _, err := exec.LookPath("python3"); err == nil {
		t.Run("python scaffold", func(t *testing.T) {
			target := filepath.Join(t.TempDir(), "py-app")
			if out, code := runIn(root, target, append(models, "--stack", "python")...); code != 0 {
				t.Fatalf("new-project exit=%d:\n%s", code, out)
			}
			mustContain(filepath.Join(target, "scripts", "check"), "compileall")
			gate := exec.Command("sh", "scripts/check")
			gate.Dir = target
			if out, err := gate.CombinedOutput(); err != nil {
				t.Fatalf("new-project: fresh python gate is red:\n%s", out)
			}
		})
	}
}
