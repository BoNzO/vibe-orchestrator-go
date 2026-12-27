//go:build linux || darwin

package workspace_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

func candidateFixture(t *testing.T) (*workspace.Lease, *workspace.Lease, string) {
	t.Helper()
	parent, source, base := wtRepo(t)
	dir := filepath.Join(parent, "agent")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	return source, wtLease(t, dir), base
}

func candidateLimits() workspace.CandidateLimits {
	return workspace.CandidateLimits{MaxChanges: 10, MaxFileBytes: 100, MaxTotalBytes: 200}
}

func TestCandidateImport(t *testing.T) {
	source, agent, _ := candidateFixture(t)
	root := source.Root()
	// Configure a clean filter that would corrupt bytes if ordinary git add ran.
	wtWrite(t, filepath.Join(root, ".gitattributes"), "*.txt filter=example\n")
	wtGit(t, root, "add", ".gitattributes")
	wtGit(t, root, "commit", "-qm", "attributes")
	base := wtGit(t, root, "rev-parse", "HEAD")
	wtGit(t, root, "config", "filter.example.clean", "sed s/raw/filtered/g")
	indexBefore, err := os.ReadFile(filepath.Join(root, ".git", "index"))
	if err != nil {
		t.Fatal(err)
	}
	wtWrite(t, filepath.Join(agent.Root(), "app.txt"), "raw\n")
	if err := os.Mkdir(filepath.Join(agent.Root(), "bin"), 0700); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(agent.Root(), "bin", "run script")
	if err := os.WriteFile(exe, []byte("#!/bin/sh\n"), 0700); err != nil {
		t.Fatal(err)
	}
	wtWrite(t, filepath.Join(agent.Root(), "unapproved.txt"), "not selected")
	changes := []workspace.CandidateChange{{Path: "app.txt"}, {Path: "bin/run script"}, {Path: ".gitignore", Delete: true}}
	ctx := context.Background()
	cp, err := workspace.ImportCandidate(ctx, source, agent, "run", "candidate", base, changes, candidateLimits())
	if err != nil {
		t.Fatal(err)
	}
	if got := wtGit(t, root, "show", cp.Commit+":app.txt"); got != "raw" {
		t.Fatal(got)
	}
	if got := wtGit(t, root, "rev-parse", cp.Commit+"^"); got != base {
		t.Fatal(got)
	}
	if err := workspace.VerifyCandidateScope(ctx, root, base, cp.Commit, []string{"app.txt", "bin/run script", ".gitignore"}); err != nil {
		t.Fatal(err)
	}
	if err := workspace.VerifyCandidateScope(ctx, root, base, cp.Commit, []string{"app.txt"}); err == nil {
		t.Fatal("candidate outside persisted task scope accepted")
	}
	listing := wtGit(t, root, "ls-tree", "-r", cp.Commit)
	if !strings.Contains(listing, "100755 blob") || strings.Contains(listing, ".gitignore") || strings.Contains(listing, "unapproved") || !strings.Contains(listing, ".gitattributes") {
		t.Fatal(listing)
	}
	if got := wtGit(t, root, "rev-parse", "HEAD"); got != base {
		t.Fatal(got)
	}
	indexAfter, err := os.ReadFile(filepath.Join(root, ".git", "index"))
	if err != nil || string(indexAfter) != string(indexBefore) {
		t.Fatalf("original index changed: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(root, "app.txt"))
	if err != nil || string(raw) != "baseline\n" {
		t.Fatalf("source changed: %q %v", raw, err)
	}
	if _, err := workspace.VerifyCheckpoint(ctx, source, "run", "candidate", cp.Commit); err != nil {
		t.Fatal(err)
	}
	again, err := workspace.ImportCandidate(ctx, source, agent, "run", "candidate", base, changes, candidateLimits())
	if err != nil || again != cp {
		t.Fatalf("retry %+v %v", again, err)
	}
	wtWrite(t, filepath.Join(agent.Root(), "app.txt"), "different")
	if _, err := workspace.ImportCandidate(ctx, source, agent, "run", "candidate", base, changes, candidateLimits()); !errors.Is(err, workspace.ErrCheckpointConflict) {
		t.Fatalf("overwrite: %v", err)
	}
}

func TestCandidateRejectsPathsAndLayout(t *testing.T) {
	source, agent, base := candidateFixture(t)
	ctx := context.Background()
	for _, path := range []string{"", "../outside", "/abs", "a//b", "a/./b", ".GiT/config", "a/.git/file", "git~1", "a\\b", "x:y", "é.txt", "CON.txt", "end.", " leading", "trailing ", strings.Repeat("x", 256)} {
		if _, err := workspace.ImportCandidate(ctx, source, agent, "run", "reject", base, []workspace.CandidateChange{{Path: path}}, candidateLimits()); err == nil {
			t.Fatalf("accepted path %q", path)
		}
	}
	for _, changes := range [][]workspace.CandidateChange{
		{{Path: "APP.txt"}}, {{Path: "app.txt/sub"}}, {{Path: "a/b"}, {Path: "A/c"}}, {{Path: "a"}, {Path: "a"}}, {{Path: "a"}, {Path: "A"}}, {{Path: "missing", Delete: true}},
	} {
		if _, err := workspace.ImportCandidate(ctx, source, agent, "run", "reject", base, changes, candidateLimits()); err == nil {
			t.Fatalf("accepted %+v", changes)
		}
	}
	if _, err := workspace.ImportCandidate(ctx, source, agent, "../bad", "reject", base, nil, candidateLimits()); err == nil {
		t.Fatal("accepted bad id")
	}
	if _, err := workspace.ImportCandidate(ctx, source, agent, "run", "reject", "HEAD", nil, candidateLimits()); err == nil {
		t.Fatal("accepted non-full commit")
	}
	if _, err := workspace.ImportCandidate(ctx, source, nil, "run", "reject", base, nil, candidateLimits()); err == nil {
		t.Fatal("accepted nil agent")
	}
	if _, err := workspace.ImportCandidate(ctx, source, source, "run", "reject", base, nil, candidateLimits()); err == nil {
		t.Fatal("accepted overlapping root")
	}
	if _, err := workspace.ImportCandidate(ctx, nil, agent, "run", "reject", base, nil, candidateLimits()); err == nil {
		t.Fatal("accepted nil source")
	}
	dest := filepath.Join(filepath.Dir(source.Root()), "registered")
	if _, err := workspace.CreateWorktree(ctx, source, dest); err != nil {
		t.Fatal(err)
	}
	if _, err := workspace.ImportCandidate(ctx, source, wtLease(t, dest), "run", "reject", base, nil, candidateLimits()); err == nil {
		t.Fatal("accepted registered worktree")
	}
	wtWrite(t, filepath.Join(agent.Root(), ".git"), "fake")
	if _, err := workspace.ImportCandidate(ctx, source, agent, "run", "reject", base, nil, candidateLimits()); err == nil {
		t.Fatal("accepted Git metadata")
	}
	if _, err := workspace.VerifyCheckpoint(ctx, source, "run", "reject", base); !errors.Is(err, workspace.ErrCheckpointConflict) {
		t.Fatal(err)
	}
}

func TestCandidateRejectsUnsafeFiles(t *testing.T) {
	source, agent, base := candidateFixture(t)
	root := agent.Root()
	outside := filepath.Join(source.Root(), "app.txt")
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(source.Root(), filepath.Join(root, "dirlink")); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(outside, filepath.Join(root, "hard")); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(root, "fifo"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "dir"), 0700); err != nil {
		t.Fatal(err)
	}
	wtWrite(t, filepath.Join(root, "large"), strings.Repeat("x", 101))
	wtWrite(t, filepath.Join(root, "one"), strings.Repeat("x", 80))
	wtWrite(t, filepath.Join(root, "two"), strings.Repeat("x", 80))
	for _, path := range []string{"link", "dirlink/app.txt", "hard", "fifo", "dir", "large", "missing", "one/sub"} {
		if _, err := workspace.ImportCandidate(context.Background(), source, agent, "run", "reject", base, []workspace.CandidateChange{{Path: path}}, candidateLimits()); err == nil {
			t.Fatalf("accepted unsafe file %q", path)
		}
	}
	for _, limits := range []workspace.CandidateLimits{{}, {MaxChanges: 1, MaxFileBytes: 100, MaxTotalBytes: 200}, {MaxChanges: 2, MaxFileBytes: 100, MaxTotalBytes: 100}} {
		if _, err := workspace.ImportCandidate(context.Background(), source, agent, "run", "reject", base, []workspace.CandidateChange{{Path: "one"}, {Path: "two"}}, limits); err == nil {
			t.Fatalf("accepted limit %+v", limits)
		}
	}
	if _, err := workspace.VerifyCheckpoint(context.Background(), source, "run", "reject", base); !errors.Is(err, workspace.ErrCheckpointConflict) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := workspace.ImportCandidate(ctx, source, agent, "run", "reject", base, nil, candidateLimits()); err == nil {
		t.Fatal("accepted canceled context")
	}
}

func TestCandidateRejectsTrackedFileMissingFromStage(t *testing.T) {
	source, agent, base := candidateFixture(t)
	if _, err := os.Lstat(filepath.Join(agent.Root(), "app.txt")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("fixture stage unexpectedly contains tracked baseline file: %v", err)
	}
	_, err := workspace.ImportCandidate(context.Background(), source, agent, "run", "missing-stage", base, []workspace.CandidateChange{{Path: "app.txt"}}, candidateLimits())
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("tracked baseline file absent from stage was not refused as absent: %v", err)
	}
	if got := wtGit(t, source.Root(), "show", base+":app.txt"); got != "baseline" {
		t.Fatalf("baseline changed after refused import: %q", got)
	}
	if _, err := workspace.VerifyCheckpoint(context.Background(), source, "run", "missing-stage", base); !errors.Is(err, workspace.ErrCheckpointConflict) {
		t.Fatalf("refused import left a checkpoint: %v", err)
	}
}

func TestCandidateBaselineSymlinkPolicy(t *testing.T) {
	t.Run("safe relative link retained", func(t *testing.T) {
		source, agent, _ := candidateFixture(t)
		if err := os.MkdirAll(filepath.Join(source.Root(), "skills", ".agents"), 0700); err != nil {
			t.Fatal(err)
		}
		wtWrite(t, filepath.Join(source.Root(), "skills", ".agents", "note.txt"), "hidden")
		if err := os.MkdirAll(filepath.Join(source.Root(), ".agents"), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("../skills/.agents", filepath.Join(source.Root(), ".agents", "skills")); err != nil {
			t.Fatal(err)
		}
		wtGit(t, source.Root(), "add", ".")
		wtGit(t, source.Root(), "commit", "-qm", "safe link")
		base := wtGit(t, source.Root(), "rev-parse", "HEAD")
		cp, err := workspace.ImportCandidate(context.Background(), source, agent, "run", "safe-link", base, nil, candidateLimits())
		if err != nil {
			t.Fatal(err)
		}
		listing := wtGit(t, source.Root(), "ls-tree", "-r", cp.Commit)
		if !strings.Contains(listing, "120000 blob") || !strings.Contains(listing, ".agents/skills") {
			t.Fatalf("safe symlink not preserved: %s", listing)
		}
	})
	for name, target := range map[string]string{
		"absolute": "/etc/passwd",
		"escape":   "../../outside",
		"metadata": ".git/config",
		"dangling": "missing",
		"self":     "link",
	} {
		t.Run("reject "+name, func(t *testing.T) {
			source, agent, _ := candidateFixture(t)
			if err := os.Symlink(target, filepath.Join(source.Root(), "link")); err != nil {
				t.Fatal(err)
			}
			wtGit(t, source.Root(), "add", "link")
			wtGit(t, source.Root(), "commit", "-qm", "unsafe link")
			base := wtGit(t, source.Root(), "rev-parse", "HEAD")
			if _, err := workspace.ImportCandidate(context.Background(), source, agent, "run", "reject", base, nil, candidateLimits()); err == nil {
				t.Fatalf("accepted unsafe symlink target %q", target)
			}
		})
	}
}

func TestCandidateAllowsParenthesizedAndBracketedPaths(t *testing.T) {
	source, agent, _ := candidateFixture(t)
	for _, rel := range []string{"docs/app/(home)/page.tsx", "docs/app/docs/[[...slug]]/page.tsx"} {
		srcPath := filepath.Join(source.Root(), rel)
		if err := os.MkdirAll(filepath.Dir(srcPath), 0700); err != nil {
			t.Fatal(err)
		}
		wtWrite(t, srcPath, "baseline")
	}
	wtGit(t, source.Root(), "add", ".")
	wtGit(t, source.Root(), "commit", "-qm", "route paths")
	base := wtGit(t, source.Root(), "rev-parse", "HEAD")
	for _, rel := range []string{"docs/app/(home)/page.tsx", "docs/app/docs/[[...slug]]/page.tsx"} {
		path := filepath.Join(agent.Root(), rel)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		wtWrite(t, path, "candidate")
	}
	cp, err := workspace.ImportCandidate(context.Background(), source, agent, "run", "route-paths", base, []workspace.CandidateChange{{Path: "docs/app/(home)/page.tsx"}, {Path: "docs/app/docs/[[...slug]]/page.tsx"}}, candidateLimits())
	if err != nil {
		t.Fatal(err)
	}
	if got := wtGit(t, source.Root(), "show", cp.Commit+":docs/app/(home)/page.tsx"); got != "candidate" {
		t.Fatalf("route path content: %q", got)
	}
}

func TestWorkerImportBeforeWriteBoundary(t *testing.T) {
	source, agent, base := candidateFixture(t)
	ctx := context.Background()
	calls := 0
	journalErr := errors.New("journal unavailable")
	record := func() error { calls++; return journalErr }
	try := func(changes ...workspace.CandidateChange) error {
		_, err := workspace.ImportWorkerCandidate(ctx, source, agent, "run", "worker", base, changes, candidateLimits(), record)
		return err
	}
	tracked := workspace.CandidateChange{Path: "app.txt"}
	if err := try(tracked); !errors.Is(err, workspace.ErrNoWorkerCandidate) || calls != 0 {
		t.Fatalf("missing tracked path: %v", err)
	}
	if err := os.Symlink("app.txt", filepath.Join(agent.Root(), "unsafe")); err != nil {
		t.Fatal(err)
	}
	if err := try(tracked, workspace.CandidateChange{Path: "unsafe"}); err == nil || errors.Is(err, workspace.ErrNoWorkerCandidate) || calls != 0 {
		t.Fatalf("unsafe path masked by omission: %v", err)
	}
	wtWrite(t, filepath.Join(agent.Root(), "app.txt"), "baseline\n")
	if err := try(tracked); !errors.Is(err, workspace.ErrNoWorkerCandidate) || calls != 0 {
		t.Fatalf("unchanged: %v", err)
	}
	if err := os.Chmod(filepath.Join(agent.Root(), "app.txt"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := try(tracked); !errors.Is(err, journalErr) || calls != 1 {
		t.Fatalf("mode-only change: %v", err)
	}
	if err := try(workspace.CandidateChange{Path: "app.txt", Delete: true}); !errors.Is(err, journalErr) || calls != 2 {
		t.Fatalf("explicit deletion: %v", err)
	}
	if _, err := workspace.VerifyCheckpoint(ctx, source, "run", "worker", base); !errors.Is(err, workspace.ErrCheckpointConflict) {
		t.Fatalf("unexpected checkpoint: %v", err)
	}
}

func TestReworkRejectsTamperedCheckpointAndOutOfScopeCumulativeDiff(t *testing.T) {
	source, agent, base := candidateFixture(t)
	ctx := context.Background()
	changes := []workspace.CandidateChange{{Path: "app.txt"}, {Path: "b.txt"}}
	wtWrite(t, filepath.Join(agent.Root(), "app.txt"), "keep\n")
	wtWrite(t, filepath.Join(agent.Root(), "b.txt"), "wrong\n")
	cp, err := workspace.ImportCandidate(ctx, source, agent, "run", "candidate-one", base, changes, candidateLimits())
	if err != nil {
		t.Fatal(err)
	}
	if workspace.VerifyCandidateCommit(ctx, source.Root(), "run", cp.Ref, base, base) == nil {
		t.Fatal("tampered checkpoint")
	}
	if workspace.VerifyCandidateScope(ctx, source.Root(), base, cp.Commit, []string{"b.txt"}) == nil {
		t.Fatal("accepted out of scope diff")
	}
	parent := filepath.Join(filepath.Dir(agent.Root()), "private")
	if err := os.Mkdir(parent, 0700); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(parent, "second")
	if _, err := workspace.ExportBaseline(ctx, source, cp.Commit, root, workspace.BaselineLimits{MaxFiles: 100, MaxFileBytes: 4096, MaxTotalBytes: 65536}); err != nil {
		t.Fatal(err)
	}
	next := wtLease(t, root)
	calls := 0
	attempt := func() (workspace.Checkpoint, error) {
		return workspace.ImportWorkerDelta(ctx, source, next, "run", "candidate-two", base, cp.Commit, changes, candidateLimits(), func() error { calls++; return nil })
	}
	if _, err := attempt(); !errors.Is(err, workspace.ErrNoWorkerCandidate) || calls != 0 {
		t.Fatalf("no-op %v %d", err, calls)
	}
	wtWrite(t, filepath.Join(root, "b.txt"), "fixed\n")
	fixed, err := attempt()
	if err != nil || calls != 1 {
		t.Fatalf("delta %v calls=%d", err, calls)
	}
	if wtGit(t, source.Root(), "show", fixed.Commit+":app.txt") != "keep" || wtGit(t, source.Root(), "show", cp.Commit+":b.txt") != "wrong" || wtGit(t, source.Root(), "rev-parse", fixed.Commit+"^") != base {
		t.Fatal("rework changed history or lost valid work")
	}
}

// Exercise the same export/import with different file layouts. Each worker
// only writes the failing file. The untouched file must survive from C1.
func TestReworkPreservesUnaffectedChangesAcrossProjects(t *testing.T) {
	for _, tc := range []struct{ project, keep, fix, valid, wrong, right string }{
		{"P1", "duplicate_input.go", "duplicate_input_test.go", "parser.WithInputStats(ctx, nil)", "B-1:2", "B-1:2 B-2:2"},
		{"P2", "service.go", "api_test.go", "owner == caller && room != empty", "cancel twice:204", "cancel twice:reject"},
		{"P3", "reindex.go", "main_test.go", "index.Rebuild()", "Updated: 0", "Updated: 1"},
		{"P4", "compat.go", "router.go", "loadLegacyConfig()", "flag:config", "reuse global config"},
		{"P5", "reserve.go", "release.go", "checkCapacityAndOwner()", "release(id)", "releaseOwned(id, owner)"},
	} {
		t.Run(tc.project, func(t *testing.T) {
			ctx := context.Background()
			source, agent, base := candidateFixture(t)
			changes := []workspace.CandidateChange{{Path: tc.keep}, {Path: tc.fix}}
			wtWrite(t, filepath.Join(agent.Root(), tc.keep), tc.valid)
			wtWrite(t, filepath.Join(agent.Root(), tc.fix), tc.wrong)
			c, err := workspace.ImportCandidate(ctx, source, agent, "run", "candidate-first", base, changes, candidateLimits())
			if err != nil {
				t.Fatal(err)
			}
			tree, err := workspace.VerifyReworkTree(ctx, source, "run", "next", c.Ref, c.Commit, base, []string{tc.keep, tc.fix})
			if err != nil {
				t.Fatal(err)
			}
			parent := filepath.Join(filepath.Dir(agent.Root()), "private")
			if err := os.Mkdir(parent, 0700); err != nil {
				t.Fatal(err)
			}
			dest := filepath.Join(parent, "next")
			limits := workspace.BaselineLimits{MaxFiles: 100, MaxFileBytes: 4096, MaxTotalBytes: 65536}
			if _, err := tree.Export(ctx, source, "run", "foreign", base, dest, limits); err == nil {
				t.Fatal("foreign intent exported")
			}
			if _, err := tree.Export(ctx, source, "run", "next", base, dest, limits); err != nil {
				t.Fatal(err)
			}
			if _, err := tree.Export(ctx, source, "run", "next", base, dest, limits); err == nil {
				t.Fatal("existing workspace reused")
			}
			next := wtLease(t, dest)
			wtWrite(t, filepath.Join(dest, tc.fix), tc.right)
			result, err := workspace.ImportWorkerDelta(ctx, source, next, "run", "candidate-next", base, c.Commit, changes, candidateLimits(), func() error { return nil })
			if err != nil {
				t.Fatal(err)
			}
			if wtGit(t, source.Root(), "show", result.Commit+":"+tc.keep) != tc.valid || wtGit(t, source.Root(), "show", result.Commit+":"+tc.fix) != tc.right {
				t.Fatal("rework lost changes")
			}
		})
	}
}
