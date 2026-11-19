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
