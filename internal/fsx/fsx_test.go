package fsx_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/fsx"
)

func TestContainAllowsInside(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	got, err := fsx.Contain(root, "sub/dir/file.txt")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(resolvedRoot, "sub", "dir", "file.txt")
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestContainRejectsTraversal(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	for _, p := range []string{"../escape.txt", "../../etc/passwd", "/etc/passwd"} {
		if _, err := fsx.Contain(root, p); err == nil {
			t.Fatalf("expected rejection for %q", p)
		}
	}
}

func TestContainRejectsSymlinkEscape(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	outside := t.TempDir()
	link := filepath.Join(root, "link")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := fsx.Contain(root, filepath.Join("link", "evil.txt")); err == nil {
		t.Fatal("expected rejection for symlink escape")
	}
}

func TestWriteFileAtomic(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "out.txt")
	if err := fsx.WriteFileAtomic(path, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "hello" {
		t.Fatalf("unexpected content: %q, %v", data, err)
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("unexpected perm: %v", fi.Mode().Perm())
	}
}

func TestRunDirCreatesLayout(t *testing.T) {
	t.Parallel()
	ws := t.TempDir()
	got, err := fsx.RunDir(ws, "run-1")
	if err != nil {
		t.Fatalf("RunDir must create the layout: %v", err)
	}
	// The runs root is created; the run leaf itself is created on
	// first write, and Contain resolves it either way (EvalSymlinks
	// may normalize ws itself, e.g. /var on macOS).
	realWS, err := filepath.EvalSymlinks(ws)
	if err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(filepath.Join(realWS, ".vibe", "runs")); err != nil || !fi.IsDir() {
		t.Fatalf("runs root missing: %v", err)
	}
	if got != filepath.Join(realWS, ".vibe", "runs", "run-1") {
		t.Fatalf("unexpected run dir: %q", got)
	}
	again, err := fsx.RunDir(ws, "run-1")
	if err != nil || again != got {
		t.Fatalf("RunDir must be idempotent: %v %q", err, again)
	}
}

func TestRunDirRejectsTraversal(t *testing.T) {
	t.Parallel()
	ws := t.TempDir()
	for _, bad := range []string{"", ".", "..", "a/b", `a\b`, "../x"} {
		if _, err := fsx.RunDir(ws, bad); err == nil {
			t.Fatalf("run id %q must be rejected", bad)
		}
	}
}

func TestRemoveRunDir(t *testing.T) {
	t.Parallel()
	ws := t.TempDir()
	gone, err := fsx.RunDir(ws, "gone")
	if err != nil {
		t.Fatal(err)
	}
	if err := fsx.WriteFileAtomic(filepath.Join(gone, "prd.md"), []byte("# gone"), 0o600); err != nil {
		t.Fatal(err)
	}
	keep, err := fsx.RunDir(ws, "keep")
	if err != nil {
		t.Fatal(err)
	}
	if err := fsx.WriteFileAtomic(filepath.Join(keep, "prd.md"), []byte("# keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	worktree := filepath.Join(ws, "code.go")
	if err := os.WriteFile(worktree, []byte("package main"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := fsx.RemoveRunDir(ws, "gone"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(gone); !os.IsNotExist(err) {
		t.Fatalf("run dir must be gone: %v", err)
	}
	for _, p := range []string{filepath.Join(keep, "prd.md"), worktree} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("must survive run deletion: %s: %v", p, err)
		}
	}
	// Removing a missing run dir succeeds.
	if err := fsx.RemoveRunDir(ws, "gone"); err != nil {
		t.Fatalf("missing dir: %v", err)
	}
}

func TestRemoveRunDirRejectsBadIDs(t *testing.T) {
	t.Parallel()
	ws := t.TempDir()
	for _, id := range []string{"", ".", "..", "a/b", `a\b`} {
		if err := fsx.RemoveRunDir(ws, id); err == nil {
			t.Fatalf("expected rejection for %q", id)
		}
	}
}

func TestRemoveRunDirRejectsSymlink(t *testing.T) {
	t.Parallel()
	ws := t.TempDir()
	outside := t.TempDir()
	target := filepath.Join(outside, "real")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "keep.txt"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(ws, ".vibe", "runs")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(root, "evil")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := fsx.RemoveRunDir(ws, "evil"); err == nil {
		t.Fatal("expected rejection for a symlinked run dir")
	}
	if data, err := os.ReadFile(filepath.Join(target, "keep.txt")); err != nil || string(data) != "keep" {
		t.Fatalf("symlink target must survive: %q %v", data, err)
	}
}
