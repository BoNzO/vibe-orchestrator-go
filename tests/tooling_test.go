//go:build !windows

package contract_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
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

// Bootstrap is the first thing a newcomer runs on a real project: it
// must be hermetic and either green or loud. The stub CLI stands in
// for a real OpenCode install; XDG_STATE_HOME keeps the trial state
// database out of the developer's real state dir.
func TestBootstrapTrial(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not installed")
	}
	binDir := t.TempDir()
	stub := filepath.Join(binDir, "opencode")
	if err := os.WriteFile(stub, []byte("#!/bin/sh\necho 1.18.34\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("XDG_STATE_HOME", t.TempDir())

	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	run := func(target string, args ...string) (string, int) {
		cmd := exec.Command(filepath.Join(root, "scripts", "bootstrap-trial"), append([]string{target}, args...)...)
		cmd.Dir = root
		out, err := cmd.CombinedOutput()
		if err == nil {
			return string(out), 0
		}
		if exit, ok := err.(*exec.ExitError); ok {
			return string(out), exit.ExitCode()
		}
		t.Fatalf("bootstrap: %v\n%s", err, out)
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

	target := filepath.Join(t.TempDir(), "trial")
	out, code := run(target,
		"--architect-model", "a/m", "--developer-model", "d/m", "--reviewer-model", "r/m",
		"--with-prd")
	if code != 0 {
		t.Fatalf("bootstrap exit=%d:\n%s", code, out)
	}
	mustContain(filepath.Join(target, "vibe.yaml"), "model: a/m")
	mustContain(filepath.Join(target, "vibe.yaml"), "model: d/m")
	mustContain(filepath.Join(target, "vibe.yaml"), "model: r/m")
	for _, p := range []string{".vibe", ".vibe/runs", "scripts/check", "prd.md"} {
		if _, err := os.Stat(filepath.Join(target, p)); err != nil {
			t.Fatalf("bootstrap: missing %s: %v", p, err)
		}
	}
	if fi, err := os.Stat(filepath.Join(target, "scripts", "check")); err != nil || fi.Mode().Perm()&0o111 == 0 {
		t.Fatalf("bootstrap: scripts/check not executable: %v", err)
	}
	mustContain(filepath.Join(target, "prd.md"), "FR-01")
	mustContain(filepath.Join(target, ".vibe", ".gitignore"), "*")
	if !strings.Contains(out, "trial ready") {
		t.Fatalf("bootstrap: no next-steps summary:\n%s", out)
	}

	// A second run on the same workspace must refuse, never overwrite.
	if _, code := run(target,
		"--architect-model", "a/m", "--developer-model", "d/m", "--reviewer-model", "r/m"); code == 0 {
		t.Fatal("bootstrap: second run on an initialized workspace must fail")
	}

	// Without --with-prd no PRD is invented.
	plain := filepath.Join(t.TempDir(), "plain")
	if out, code := run(plain,
		"--architect-model", "a/m", "--developer-model", "d/m", "--reviewer-model", "r/m"); code != 0 {
		t.Fatalf("bootstrap without --with-prd exit=%d:\n%s", code, out)
	}
	if _, err := os.Stat(filepath.Join(plain, "prd.md")); !os.IsNotExist(err) {
		t.Fatal("bootstrap: prd.md must not exist without --with-prd")
	}
}
