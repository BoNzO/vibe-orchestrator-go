//go:build linux || darwin

package workspace_test

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

func mustAcquire(t *testing.T, p string) *workspace.Lease {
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
func mustBusy(t *testing.T, p string) {
	t.Helper()
	l, err := workspace.Acquire(p)
	if l != nil {
		_ = l.Release()
	}
	if !errors.Is(err, workspace.ErrBusy) {
		t.Fatalf("expected busy for %s, got %v", p, err)
	}
}
func mkdir(t *testing.T, p string) {
	t.Helper()
	if err := os.MkdirAll(p, 0700); err != nil {
		t.Fatal(err)
	}
}
func TestOverlapAndSiblings(t *testing.T) {
	root := t.TempDir()
	a := filepath.Join(root, "a")
	child := filepath.Join(a, "child")
	b := filepath.Join(root, "b")
	mkdir(t, child)
	mkdir(t, b)
	l := mustAcquire(t, a)
	mustBusy(t, a)
	mustBusy(t, root)
	mustBusy(t, child)
	sibling := mustAcquire(t, b)
	if err := l.Release(); err != nil {
		t.Fatal(err)
	}
	mustBusy(t, root)
	if err := sibling.Release(); err != nil {
		t.Fatal(err)
	}
	parent := mustAcquire(t, root)
	mustBusy(t, a)
	mustBusy(t, b)
	if err := parent.Release(); err != nil {
		t.Fatal(err)
	}
	mustAcquire(t, child)
	mustBusy(t, a)
}
func TestAliasAndInvalid(t *testing.T) {
	root := t.TempDir()
	a := filepath.Join(root, "actual")
	mkdir(t, a)
	alias := filepath.Join(root, "alias")
	if err := os.Symlink(a, alias); err != nil {
		t.Fatal(err)
	}
	l := mustAcquire(t, alias)
	canonical, err := filepath.EvalSymlinks(a)
	if err != nil {
		t.Fatal(err)
	}
	if l.Root() != canonical {
		t.Fatalf("root %q want %q", l.Root(), canonical)
	}
	mustBusy(t, a)
	if err := l.Release(); err != nil {
		t.Fatal(err)
	}
	mustAcquire(t, a)
	mustBusy(t, alias)
	file := filepath.Join(root, "file")
	if err := os.WriteFile(file, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"", file, filepath.Join(root, "missing")} {
		if got, err := workspace.Acquire(p); err == nil {
			_ = got.Release()
			t.Fatalf("accepted invalid path %q", p)
		}
	}
}
func TestConcurrentAcquisition(t *testing.T) {
	root := t.TempDir()
	start := make(chan struct{})
	results := make(chan error, 24)
	hold := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 24; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			l, err := workspace.Acquire(root)
			results <- err
			if err == nil {
				<-hold
				_ = l.Release()
			}
		}()
	}
	close(start)
	wins := 0
	for i := 0; i < 24; i++ {
		err := <-results
		if err == nil {
			wins++
		} else if !errors.Is(err, workspace.ErrBusy) {
			t.Error(err)
		}
	}
	close(hold)
	wg.Wait()
	if wins != 1 {
		t.Fatalf("winners=%d", wins)
	}
	mustAcquire(t, root)
}
func TestProcessCrash(t *testing.T) {
	if os.Getenv("VIBE_WORKSPACE_HELPER") == "1" {
		l, err := workspace.Acquire(os.Getenv("VIBE_WORKSPACE_ROOT"))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		defer func() {
			if err := l.Release(); err != nil {
				t.Error(err)
			}
		}()
		fmt.Println("READY")
		time.Sleep(time.Minute)
		return
	}
	root := t.TempDir()
	child := filepath.Join(root, "child")
	mkdir(t, child)
	cmd := exec.Command(os.Args[0], "-test.run=^TestProcessCrash$")
	cmd.Env = append(os.Environ(), "VIBE_WORKSPACE_HELPER=1", "VIBE_WORKSPACE_ROOT="+child)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	ready := make(chan string, 1)
	go func() { var s string; _, _ = fmt.Fscan(out, &s); ready <- s }()
	select {
	case s := <-ready:
		if s != "READY" {
			t.Fatalf("helper: %q", s)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("helper timeout")
	}
	mustBusy(t, root)
	mustBusy(t, child)
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	mustAcquire(t, root)
}
func TestReleaseIdempotent(t *testing.T) {
	root := t.TempDir()
	l := mustAcquire(t, root)
	if err := l.Release(); err != nil {
		t.Fatal(err)
	}
	next := mustAcquire(t, root)
	if err := l.Release(); err != nil {
		t.Fatal(err)
	}
	mustBusy(t, root)
	_ = next.Release()
}

func TestIndependentGitWorktrees(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git unavailable")
	}
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	mkdir(t, repo)
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.invalid", "GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.invalid")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	git("init", "-q")
	git("-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null", "commit", "--allow-empty", "-qm", "base")
	a := filepath.Join(root, "a")
	b := filepath.Join(root, "b")
	git("worktree", "add", "--detach", a, "HEAD")
	git("worktree", "add", "--detach", b, "HEAD")
	mustAcquire(t, a)
	mustAcquire(t, b)
	mustBusy(t, root)
	// Only worktree directory locks are tested. Shared .git metadata must be
	// controlled separately by the checkpoint manager and execution sandbox.
}
