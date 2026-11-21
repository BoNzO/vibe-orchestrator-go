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
