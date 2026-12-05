//go:build linux || darwin

package workspace_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

func wtGit(t *testing.T, root string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", root, "-c", "core.hooksPath=/dev/null", "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func wtWrite(t *testing.T, p, content string) {
	t.Helper()
	if err := os.WriteFile(p, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func wtLease(t *testing.T, p string) *workspace.Lease {
	t.Helper()
	l, err := workspace.Acquire(p)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := l.Release(); err != nil {
			t.Error(err)
		}
	})
	return l
}

func wtRepo(t *testing.T) (string, *workspace.Lease, string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git required")
	}
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(parent, "source")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	wtGit(t, root, "init", "-q")
	wtWrite(t, filepath.Join(root, "app.txt"), "baseline\n")
	wtWrite(t, filepath.Join(root, ".gitignore"), "ignored.txt\n")
	wtGit(t, root, "add", ".")
	wtGit(t, root, "commit", "-qm", "baseline")
	return parent, wtLease(t, root), wtGit(t, root, "rev-parse", "HEAD")
}

func TestWorktreeLifecycle(t *testing.T) {
	parent, source, base := wtRepo(t)
	ctx := context.Background()
	dest := filepath.Join(parent, "run with spaces")
	w, err := workspace.CreateWorktree(ctx, source, dest)
	if err != nil {
		t.Fatal(err)
	}
	if w.Path != dest || w.Head != base {
		t.Fatalf("unexpected worktree: %+v", w)
	}
	if got := wtGit(t, dest, "rev-parse", "HEAD"); got != base {
		t.Fatal(got)
	}
	if got := wtGit(t, dest, "rev-parse", "--abbrev-ref", "HEAD"); got != "HEAD" {
		t.Fatal(got)
	}
	found, err := workspace.InspectWorktree(ctx, source, dest)
	if err != nil || found != w {
		t.Fatalf("inspect: %+v %v", found, err)
	}
	target := wtLease(t, dest)
	if err := workspace.RemoveBaselineWorktree(ctx, source, target, base); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("destination still exists: %v", err)
	}
	if got := wtGit(t, source.Root(), "rev-parse", "HEAD"); got != base {
		t.Fatal(got)
	}
	if got := wtGit(t, source.Root(), "status", "--porcelain"); got != "" {
		t.Fatal(got)
	}
}

func TestWorktreeCreationRefusals(t *testing.T) {
	parent, source, _ := wtRepo(t)
	ctx := context.Background()
	dest := filepath.Join(parent, "run")
	for _, p := range []string{"relative", source.Root(), filepath.Join(source.Root(), "nested"), filepath.Join(parent, "missing", "child")} {
		if _, err := workspace.CreateWorktree(ctx, source, p); err == nil {
			t.Fatalf("accepted %q", p)
		}
	}
	if _, err := workspace.CreateWorktree(ctx, nil, dest); err == nil {
		t.Fatal("accepted nil lease")
	}
	if err := os.Symlink(source.Root(), dest); err != nil {
		t.Fatal(err)
	}
	if _, err := workspace.CreateWorktree(ctx, source, dest); err == nil {
		t.Fatal("accepted symlink")
	}
	if err := os.Remove(dest); err != nil {
		t.Fatal(err)
	}
	wtWrite(t, filepath.Join(source.Root(), "untracked"), "data")
	if _, err := workspace.CreateWorktree(ctx, source, dest); err == nil {
		t.Fatal("accepted dirty source")
	}
	if err := os.Remove(filepath.Join(source.Root(), "untracked")); err != nil {
		t.Fatal(err)
	}
	wtWrite(t, filepath.Join(source.Root(), "app.txt"), "dirty")
	if _, err := workspace.CreateWorktree(ctx, source, dest); err == nil {
		t.Fatal("accepted modified source")
	}
	wtGit(t, source.Root(), "restore", "app.txt")
	if _, err := workspace.CreateWorktree(ctx, source, dest); err != nil {
		t.Fatal(err)
	}
	if _, err := workspace.CreateWorktree(ctx, source, dest); err == nil {
		t.Fatal("reused destination")
	}
	if _, err := workspace.CreateWorktree(ctx, source, filepath.Join(dest, "nested")); err == nil {
		t.Fatal("accepted nested worktree")
	}
	if _, err := workspace.InspectWorktree(ctx, source, source.Root()); err == nil {
		t.Fatal("adopted original")
	}
	if _, err := workspace.InspectWorktree(ctx, source, filepath.Join(parent, "missing")); err == nil {
		t.Fatal("adopted missing path")
	}
}

func TestWorktreePreservesChanges(t *testing.T) {
	parent, source, base := wtRepo(t)
	ctx := context.Background()
	dest := filepath.Join(parent, "run")
	if _, err := workspace.CreateWorktree(ctx, source, dest); err != nil {
		t.Fatal(err)
	}
	target := wtLease(t, dest)
	if err := workspace.RemoveBaselineWorktree(ctx, source, nil, base); err == nil {
		t.Fatal("accepted nil target")
	}
	if err := workspace.RemoveBaselineWorktree(ctx, source, target, "wrong"); err == nil {
		t.Fatal("accepted wrong baseline")
	}
	for _, name := range []string{"app.txt", "new.txt", "ignored.txt"} {
		wtWrite(t, filepath.Join(dest, name), "candidate")
		if err := workspace.RemoveBaselineWorktree(ctx, source, target, base); err == nil {
			t.Fatalf("removed %s", name)
		}
		if name == "app.txt" {
			wtGit(t, dest, "restore", name)
		} else if err := os.Remove(filepath.Join(dest, name)); err != nil {
			t.Fatal(err)
		}
	}
	wtWrite(t, filepath.Join(dest, "app.txt"), "candidate")
	wtGit(t, dest, "add", "app.txt")
	wtGit(t, dest, "commit", "-qm", "candidate")
	if err := workspace.RemoveBaselineWorktree(ctx, source, target, base); err == nil {
		t.Fatal("removed advanced worktree")
	}
	if got := wtGit(t, source.Root(), "rev-parse", "HEAD"); got != base {
		t.Fatal(got)
	}
}

func TestWorktreeInvalidRootAndEnvironment(t *testing.T) {
	parent, source, _ := wtRepo(t)
	ctx := context.Background()
	t.Setenv("GIT_DIR", filepath.Join(parent, "wrong"))
	if _, err := workspace.CreateWorktree(ctx, source, filepath.Join(parent, "run")); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(parent, "notgit")
	if err := os.Mkdir(other, 0700); err != nil {
		t.Fatal(err)
	}
	l := wtLease(t, other)
	if _, err := workspace.CreateWorktree(ctx, l, filepath.Join(parent, "no")); err == nil {
		t.Fatal("accepted non-Git")
	}
}

func TestWorktreeRejectsReplacement(t *testing.T) {
	parent, source, base := wtRepo(t)
	ctx := context.Background()
	dest := filepath.Join(parent, "run")
	if _, err := workspace.CreateWorktree(ctx, source, dest); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(dest, filepath.Join(parent, "preserved")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(dest, 0700); err != nil {
		t.Fatal(err)
	}
	wtGit(t, dest, "init", "-q")
	wtWrite(t, filepath.Join(dest, "app.txt"), "unrelated\n")
	wtGit(t, dest, "add", ".")
	wtGit(t, dest, "commit", "-qm", "unrelated")
	if _, err := workspace.InspectWorktree(ctx, source, dest); err == nil {
		t.Fatal("adopted replacement repository")
	}
	target := wtLease(t, dest)
	if err := workspace.RemoveBaselineWorktree(ctx, source, target, base); err == nil {
		t.Fatal("removed replacement repository")
	}
	if _, err := os.Stat(filepath.Join(dest, "app.txt")); err != nil {
		t.Fatal(err)
	}
}

func TestWorktreeCancelledContext(t *testing.T) {
	parent, source, _ := wtRepo(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	dest := filepath.Join(parent, "run")
	if _, err := workspace.CreateWorktree(ctx, source, dest); err == nil {
		t.Fatal("accepted cancelled context")
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("destination created: %v", err)
	}
}

func TestExecutionCloneCheckoutBase(t *testing.T) {
	parent, source, base := wtRepo(t)
	wtWrite(t, filepath.Join(source.Root(), "app.txt"), "second\n")
	wtGit(t, source.Root(), "add", ".")
	wtGit(t, source.Root(), "commit", "-qm", "second")
	next := wtGit(t, source.Root(), "rev-parse", "HEAD")
	dest := filepath.Join(parent, "execution")
	if err := workspace.CreateExecutionClone(context.Background(), source.Root(), dest, base); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(dest); err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("execution clone permissions: %v %v", info, err)
	}
	if got := wtGit(t, dest, "rev-parse", "HEAD"); got != base {
		t.Fatalf("clone head=%s want base", got)
	}
	if err := workspace.CheckoutExecutionBase(context.Background(), dest, next); err != nil {
		t.Fatal(err)
	}
	if got := wtGit(t, dest, "rev-parse", "HEAD"); got != next {
		t.Fatalf("checkout head=%s want next", got)
	}
	if got := wtGit(t, source.Root(), "rev-parse", "HEAD"); got != next {
		t.Fatalf("authoritative source changed: %s", got)
	}
}

func TestJournalInventoryDoesNotRewriteSharedIndex(t *testing.T) {
	_, source, head := wtRepo(t)
	root := source.Root()
	index := filepath.Join(root, ".git", "index")
	before, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	// An atomic replacement with identical bytes invalidates cached inode/stat
	// data, just as access from the other side of a shared VM mount does.
	files := strings.Fields(wtGit(t, root, "ls-files"))
	if len(files) == 0 {
		t.Fatal("fixture has no tracked file")
	}
	path := filepath.Join(root, files[0])
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	temp := path + ".replacement"
	if err := os.WriteFile(temp, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(temp, path); err != nil {
		t.Fatal(err)
	}
	if err := workspace.VerifyJournaledCheckpoints(context.Background(), root, nil, head); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("read-only journal inventory rewrote shared index")
	}
}
