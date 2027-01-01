package contract_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The repository hook must isolate Git's repository-local environment when it
// runs inside a linked worktree. Temporary repositories in the gate must never
// commit into the worktree that is being committed.
func TestPreCommitHookIsolatesLinkedWorktree(t *testing.T) {
	git := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	repo, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	git(repo, "init", "-q")
	git(repo, "config", "user.name", "HookFixture")
	git(repo, "config", "user.email", "hook@example.invalid")
	if err := os.WriteFile(filepath.Join(repo, "base"), []byte("base\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	git(repo, "add", "base")
	git(repo, "commit", "-qm", "base")

	realRoot, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		t.Fatal(err)
	}
	hook, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(realRoot)), ".githooks", "pre-commit"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo, ".githooks"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, ".githooks", "pre-commit"), hook, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo, "scripts"), 0o700); err != nil {
		t.Fatal(err)
	}
	check := fmt.Sprintf(`#!/bin/sh
set -eu
for v in GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_COMMON_DIR GIT_PREFIX; do
  eval "val=\${$v-}"
  [ -z "$val" ] || { echo "leaked $v=$val" >&2; exit 1; }
done
printf '%%s\n' "$(git rev-parse --show-toplevel)" > "%s"
`, filepath.Join(repo, "hook-root.txt"))
	if err := os.WriteFile(filepath.Join(repo, "scripts", "check"), []byte(check), 0o700); err != nil {
		t.Fatal(err)
	}
	git(repo, "add", ".githooks/pre-commit", "scripts/check")
	git(repo, "commit", "-qm", "hook fixture")
	base := git(repo, "rev-parse", "HEAD")
	git(repo, "config", "core.hooksPath", ".githooks")
	wt := filepath.Join(repo, "wt")
	git(repo, "worktree", "add", "-q", "-b", "hook-feature", wt)
	if err := os.WriteFile(filepath.Join(wt, "change"), []byte("change\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	git(wt, "add", "change")
	git(wt, "commit", "-qm", "through hook")
	if got := git(wt, "rev-parse", "HEAD"); got == base || got == "" {
		t.Fatalf("hook commit not created: base=%s head=%s", base, got)
	}
	if got := git(wt, "rev-parse", "--abbrev-ref", "HEAD"); got != "hook-feature" {
		t.Fatalf("branch moved: %s", got)
	}
	if got := git(repo, "rev-parse", "HEAD"); got != base {
		t.Fatalf("main branch moved: %s", got)
	}
	root, err := os.ReadFile(filepath.Join(repo, "hook-root.txt"))
	if err != nil || strings.TrimSpace(string(root)) != wt {
		t.Fatalf("hook root=%q err=%v want %s", root, err, wt)
	}
	if out := git(wt, "status", "--porcelain"); out != "" {
		t.Fatalf("worktree dirty after hook: %s", out)
	}
}
