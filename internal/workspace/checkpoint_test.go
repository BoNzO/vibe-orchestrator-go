//go:build linux || darwin

package workspace_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

func TestCheckpointLifecycle(t *testing.T) {
	parent, source, base := wtRepo(t)
	ctx := context.Background()
	cp, err := workspace.CreateCheckpoint(ctx, source, "run-1", "attempt_1", base)
	if err != nil || cp.Ref != "refs/vibe/checkpoints/run-1/attempt_1" || cp.Commit != base {
		t.Fatalf("checkpoint: %+v %v", cp, err)
	}
	again, err := workspace.CreateCheckpoint(ctx, source, "run-1", "attempt_1", base)
	if err != nil || again != cp {
		t.Fatalf("retry: %+v %v", again, err)
	}
	wtWrite(t, filepath.Join(source.Root(), "app.txt"), "next\n")
	wtGit(t, source.Root(), "commit", "-qam", "next")
	next := wtGit(t, source.Root(), "rev-parse", "HEAD")
	if _, err := workspace.CreateCheckpoint(ctx, source, "run-1", "attempt_1", next); !errors.Is(err, workspace.ErrCheckpointConflict) {
		t.Fatalf("overwrite: %v", err)
	}
	if _, err := workspace.CreateCheckpoint(ctx, source, "run-1", "attempt_2", next); err != nil {
		t.Fatal(err)
	}
	// A replacement object must not change the checked-out snapshot.
	wtGit(t, source.Root(), "replace", base, next)
	dest := filepath.Join(parent, "restore")
	w, err := workspace.RestoreCheckpoint(ctx, source, "run-1", "attempt_1", base, dest)
	if err != nil || w.Head != base || w.Path != dest {
		t.Fatalf("restore: %+v %v", w, err)
	}
	got, err := os.ReadFile(filepath.Join(dest, "app.txt"))
	if err != nil || string(got) != "baseline\n" {
		t.Fatalf("restored bytes: %q %v", got, err)
	}
	wtWrite(t, filepath.Join(dest, "app.txt"), "interrupted\n")
	if _, err := workspace.RestoreCheckpoint(ctx, source, "run-1", "attempt_1", base, dest); err == nil {
		t.Fatal("overwrote existing checkout")
	}
	got, err = os.ReadFile(filepath.Join(dest, "app.txt"))
	if err != nil || string(got) != "interrupted\n" {
		t.Fatalf("interrupted changes: %q %v", got, err)
	}
	if head := wtGit(t, source.Root(), "rev-parse", "HEAD"); head != next {
		t.Fatal(head)
	}
	if status := wtGit(t, source.Root(), "status", "--porcelain"); status != "" {
		t.Fatal(status)
	}
}

func TestCheckpointRefusals(t *testing.T) {
	parent, source, base := wtRepo(t)
	ctx := context.Background()
	for _, id := range []string{"", "../bad", "a/b", "UPPER", "-bad", strings.Repeat("a", 129)} {
		if _, err := workspace.CreateCheckpoint(ctx, source, id, "one", base); err == nil {
			t.Fatalf("accepted ID %q", id)
		}
	}
	blob := wtGit(t, source.Root(), "rev-parse", "HEAD:app.txt")
	for _, oid := range []string{"HEAD", base[:8], strings.Repeat("z", len(base)), strings.Repeat("0", len(base)), blob} {
		if _, err := workspace.CreateCheckpoint(ctx, source, "run", "one", oid); err == nil {
			t.Fatalf("accepted object %q", oid)
		}
	}
	if _, err := workspace.CreateCheckpoint(ctx, nil, "run", "one", base); err == nil {
		t.Fatal("accepted nil lease")
	}
	if _, err := workspace.VerifyCheckpoint(ctx, source, "run", "missing", base); !errors.Is(err, workspace.ErrCheckpointConflict) {
		t.Fatalf("missing: %v", err)
	}
	ref := "refs/vibe/checkpoints/run/one"
	wtGit(t, source.Root(), "symbolic-ref", ref, "refs/heads/nonexistent")
	if _, err := workspace.CreateCheckpoint(ctx, source, "run", "one", base); !errors.Is(err, workspace.ErrCheckpointConflict) {
		t.Fatalf("symbolic: %v", err)
	}
	if got := wtGit(t, source.Root(), "symbolic-ref", ref); got != "refs/heads/nonexistent" {
		t.Fatal(got)
	}
	wtGit(t, source.Root(), "symbolic-ref", "--delete", ref)
	if _, err := workspace.CreateCheckpoint(ctx, source, "run", "one", base); err != nil {
		t.Fatal(err)
	}
	wtWrite(t, filepath.Join(source.Root(), "app.txt"), "new\n")
	wtGit(t, source.Root(), "commit", "-qam", "next")
	next := wtGit(t, source.Root(), "rev-parse", "HEAD")
	wtGit(t, source.Root(), "update-ref", ref, next, base)
	dest := filepath.Join(parent, "restore")
	if _, err := workspace.RestoreCheckpoint(ctx, source, "run", "one", base, dest); !errors.Is(err, workspace.ErrCheckpointConflict) {
		t.Fatalf("changed: %v", err)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("unexpected destination: %v", err)
	}
	if _, err := workspace.RestoreCheckpoint(ctx, source, "run", "one", next, source.Root()); err == nil {
		t.Fatal("accepted overlapping destination")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := workspace.CreateCheckpoint(canceled, source, "run", "two", base); err == nil {
		t.Fatal("accepted canceled context")
	}
}

func TestCheckpointRefSurvivesWorktreeRemoval(t *testing.T) {
	parent, source, base := wtRepo(t)
	ctx := context.Background()
	dest := filepath.Join(parent, "run")
	if _, err := workspace.CreateWorktree(ctx, source, dest); err != nil {
		t.Fatal(err)
	}
	target := wtLease(t, dest)
	wtWrite(t, filepath.Join(dest, "app.txt"), "candidate\n")
	wtGit(t, dest, "commit", "-qam", "candidate")
	candidate := wtGit(t, dest, "rev-parse", "HEAD")
	if _, err := workspace.CreateCheckpoint(ctx, source, "run", "candidate", candidate); err != nil {
		t.Fatal(err)
	}
	// Simulate a trusted controller returning the disposable checkout to baseline.
	wtGit(t, dest, "reset", "--hard", base)
	if err := workspace.RemoveBaselineWorktree(ctx, source, target, base); err != nil {
		t.Fatal(err)
	}
	restored := filepath.Join(parent, "restored")
	if _, err := workspace.RestoreCheckpoint(ctx, source, "run", "candidate", candidate, restored); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(restored, "app.txt"))
	if err != nil || string(data) != "candidate\n" {
		t.Fatalf("candidate: %q %v", data, err)
	}
}

func TestCheckpointConcurrentConflictingCreation(t *testing.T) {
	_, source, base := wtRepo(t)
	ctx := context.Background()
	wtWrite(t, filepath.Join(source.Root(), "app.txt"), "next\n")
	wtGit(t, source.Root(), "commit", "-qam", "next")
	next := wtGit(t, source.Root(), "rev-parse", "HEAD")
	type result struct {
		cp  workspace.Checkpoint
		err error
	}
	results := make(chan result, 2)
	start := make(chan struct{})
	// Deliberately bypass caller serialization to exercise Git's direct-ref CAS.
	for _, commit := range []string{base, next} {
		go func(oid string) {
			<-start
			cp, err := workspace.CreateCheckpoint(ctx, source, "run", "race", oid)
			results <- result{cp: cp, err: err}
		}(commit)
	}
	close(start)
	first, second := <-results, <-results
	if (first.err == nil) == (second.err == nil) {
		t.Fatalf("expected one winner: %+v %+v", first, second)
	}
	winner := first
	if winner.err != nil {
		winner = second
	}
	if _, err := workspace.VerifyCheckpoint(ctx, source, "run", "race", winner.cp.Commit); err != nil {
		t.Fatal(err)
	}
}
