//go:build linux || darwin

package workspace_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

func exportLimits() workspace.BaselineLimits {
	return workspace.BaselineLimits{MaxFiles: 20, MaxFileBytes: 4096, MaxTotalBytes: 8192}
}

func TestExportBaselineRaw(t *testing.T) {
	parent, source, _ := wtRepo(t)
	if err := os.Chmod(parent, 0700); err != nil {
		t.Fatal(err)
	}
	root := source.Root()
	ctx := context.Background()
	wtWrite(t, filepath.Join(root, ".gitattributes"), "*.txt filter=example\n")
	if err := os.Mkdir(filepath.Join(root, "bin"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "bin", "script"), []byte("#!/bin/sh\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "binary"), []byte{0, 1, 255, 10}, 0600); err != nil {
		t.Fatal(err)
	}
	wtGit(t, root, "add", ".")
	wtGit(t, root, "commit", "-qm", "raw content")
	base := wtGit(t, root, "rev-parse", "HEAD")
	wtGit(t, root, "config", "filter.example.smudge", "sed s/baseline/filtered/g")
	// Export the commit, never the current checkout or its ignored files.
	wtWrite(t, filepath.Join(root, "app.txt"), "dirty checkout\n")
	wtWrite(t, filepath.Join(root, "ignored.txt"), "not exported")
	indexBefore, err := os.ReadFile(filepath.Join(root, ".git", "index"))
	if err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(parent, "agent")
	result, err := workspace.ExportBaseline(ctx, source, base, dest, exportLimits())
	if err != nil || result.Root != dest || result.Commit != base || result.Files != 5 || result.Bytes <= 0 {
		t.Fatalf("export: %+v %v", result, err)
	}
	for p, want := range map[string][]byte{"app.txt": []byte("baseline\n"), "binary": {0, 1, 255, 10}, "bin/script": []byte("#!/bin/sh\n")} {
		got, err := os.ReadFile(filepath.Join(dest, p))
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s: %q %v", p, got, err)
		}
	}
	mode, err := os.Stat(filepath.Join(dest, "bin", "script"))
	if err != nil || mode.Mode().Perm() != 0700 {
		t.Fatalf("executable mode: %v %v", mode, err)
	}
	for _, p := range []string{".git", "ignored.txt"} {
		if _, err := os.Lstat(filepath.Join(dest, p)); !os.IsNotExist(err) {
			t.Fatalf("unexpected exported file %s: %v", p, err)
		}
	}
	got, err := os.ReadFile(filepath.Join(root, "app.txt"))
	if err != nil || string(got) != "dirty checkout\n" {
		t.Fatal("source checkout changed")
	}
	indexAfter, err := os.ReadFile(filepath.Join(root, ".git", "index"))
	if err != nil || !bytes.Equal(indexBefore, indexAfter) {
		t.Fatal("source index changed")
	}
	if wtGit(t, root, "rev-parse", "HEAD") != base {
		t.Fatal("source HEAD changed")
	}
	if _, err := workspace.ExportBaseline(ctx, source, base, dest, exportLimits()); err == nil {
		t.Fatal("existing output overwritten")
	}
}

func TestExportBaselineRejects(t *testing.T) {
	parent, source, base := wtRepo(t)
	if err := os.Chmod(parent, 0700); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	dest := filepath.Join(parent, "agent")
	limits := exportLimits()
	for _, l := range []workspace.BaselineLimits{{}, {MaxFiles: 1, MaxFileBytes: 100, MaxTotalBytes: 100}, {MaxFiles: 20, MaxFileBytes: 1, MaxTotalBytes: 100}, {MaxFiles: 20, MaxFileBytes: 100, MaxTotalBytes: 1}, {MaxFiles: 100001, MaxFileBytes: 1, MaxTotalBytes: 1}} {
		if _, err := workspace.ExportBaseline(ctx, source, base, dest, l); err == nil {
			t.Fatalf("invalid/exceeded limits: %+v", l)
		}
	}
	if _, err := os.Lstat(dest); !os.IsNotExist(err) {
		t.Fatal("preflight created output")
	}
	if _, err := workspace.ExportBaseline(ctx, nil, base, dest, limits); err == nil {
		t.Fatal("nil source accepted")
	}
	if _, err := workspace.ExportBaseline(ctx, source, "HEAD", dest, limits); err == nil {
		t.Fatal("non-full commit accepted")
	}
	public := filepath.Join(parent, "public")
	if err := os.Mkdir(public, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(public, 0755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(parent, "alias")
	if err := os.Symlink(parent, link); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"relative", filepath.Join(source.Root(), "agent"), filepath.Join(link, "agent"), filepath.Join(public, "agent"), filepath.Join(parent, "missing", "agent")} {
		if _, err := workspace.ExportBaseline(ctx, source, base, path, limits); err == nil {
			t.Fatalf("unsafe target %s", path)
		}
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := workspace.ExportBaseline(cancelled, source, base, dest, limits); err == nil {
		t.Fatal("cancelled context accepted")
	}
	registered := filepath.Join(parent, "registered")
	if _, err := workspace.CreateWorktree(ctx, source, registered); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(registered, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := workspace.ExportBaseline(ctx, source, base, filepath.Join(registered, "agent"), limits); err == nil {
		t.Fatal("registered worktree destination accepted")
	}
	// Unsafe symlink targets remain outside the baseline export contract.
	if err := os.Symlink("../outside", filepath.Join(source.Root(), "symlink")); err != nil {
		t.Fatal(err)
	}
	wtGit(t, source.Root(), "add", "symlink")
	wtGit(t, source.Root(), "commit", "-qm", "unsafe link")
	if _, err := workspace.ExportBaseline(ctx, source, wtGit(t, source.Root(), "rev-parse", "HEAD"), dest, limits); err == nil {
		t.Fatal("unsafe symlink baseline accepted")
	}
}

func TestExportBaselineSafeSymlink(t *testing.T) {
	parent, source, _ := wtRepo(t)
	if err := os.Chmod(parent, 0700); err != nil {
		t.Fatal(err)
	}
	root := source.Root()
	if err := os.MkdirAll(filepath.Join(root, "skills", ".agents"), 0700); err != nil {
		t.Fatal(err)
	}
	wtWrite(t, filepath.Join(root, "skills", ".agents", "note.txt"), "hidden")
	if err := os.MkdirAll(filepath.Join(root, ".agents"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../skills/.agents", filepath.Join(root, ".agents", "skills")); err != nil {
		t.Fatal(err)
	}
	wtGit(t, root, "add", ".")
	wtGit(t, root, "commit", "-qm", "safe link")
	base := wtGit(t, root, "rev-parse", "HEAD")
	dest := filepath.Join(parent, "agent")
	result, err := workspace.ExportBaseline(context.Background(), source, base, dest, exportLimits())
	if err != nil || result.Files != 4 {
		t.Fatalf("export: %+v %v", result, err)
	}
	info, err := os.Lstat(filepath.Join(dest, ".agents", "skills"))
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("safe symlink not materialized: %v %v", info, err)
	}
	target, err := os.Readlink(filepath.Join(dest, ".agents", "skills"))
	if err != nil || target != "../skills/.agents" {
		t.Fatalf("symlink target %q %v", target, err)
	}
	if data, err := os.ReadFile(filepath.Join(dest, "skills", ".agents", "note.txt")); err != nil || string(data) != "hidden" {
		t.Fatalf("symlink target content %q %v", data, err)
	}
}

func TestExportSHA256(t *testing.T) {
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(parent, 0700); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(parent, "sha256")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	wtGit(t, root, "init", "-q", "--object-format=sha256")
	wtWrite(t, filepath.Join(root, "file"), "sha256 blob")
	wtGit(t, root, "add", "file")
	wtGit(t, root, "commit", "-qm", "baseline")
	base := wtGit(t, root, "rev-parse", "HEAD")
	dest := filepath.Join(parent, "export")
	result, err := workspace.ExportBaseline(context.Background(), wtLease(t, root), base, dest, exportLimits())
	if err != nil || len(result.Commit) != 64 || result.Files != 1 {
		t.Fatalf("sha256 export: %+v %v", result, err)
	}
	data, err := os.ReadFile(filepath.Join(dest, "file"))
	if err != nil || string(data) != "sha256 blob" {
		t.Fatalf("sha256 data: %q %v", data, err)
	}
}
