package podmanruntime_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestObserveRetained(t *testing.T) {
	ctx := context.Background()
	l, i, lease, d := fakeLauncher(t)
	if got, err := l.ObserveRetained(ctx, i); err != nil || len(got) != 0 {
		t.Fatalf("empty: %v %v", got, err)
	}
	if _, err := l.Launch(ctx, i, lease, launchConfig()); err != nil {
		t.Fatal(err)
	}
	if got, err := l.ObserveRetained(ctx, i); err != nil || len(got) != 1 || got[0].ID != id || got[0].Stage != l.StagePath(i.ID) || got[0].Status != "exited" {
		t.Fatalf("retained: %v %v", got, err)
	}
	bad := i
	bad.RunID = "unknown"
	if _, err := l.ObserveRetained(ctx, bad); err == nil {
		t.Fatal("accepted wrong run")
	}
	write(t, filepath.Join(d, "stopped"), "invalid")
	if _, err := l.ObserveRetained(ctx, i); err == nil {
		t.Fatal("accepted invalid inspect")
	}
	if err := os.Remove(filepath.Join(d, "created")); err != nil {
		t.Fatal(err)
	}
}

func TestObserveRetainedMapsHostPathsToGuest(t *testing.T) {
	ctx := context.Background()
	l, i, lease, d := fakeLauncher(t)
	if _, err := l.Launch(ctx, i, lease, launchConfig()); err != nil {
		t.Fatal(err)
	}
	hostRoot := filepath.Dir(i.Workspace)
	stopped := filepath.Join(d, "stopped")
	raw, err := os.ReadFile(stopped)
	if err != nil {
		t.Fatal(err)
	}
	mapped := strings.ReplaceAll(string(raw), hostRoot, "/fence")
	write(t, stopped, mapped)
	l.WithObservationPaths(func(path string) (string, error) {
		rel, err := filepath.Rel(hostRoot, path)
		if err != nil || rel == ".." || strings.HasPrefix(rel, "../") {
			return "", errors.New("outside fixture")
		}
		return filepath.Join("/fence", rel), nil
	})
	got, err := l.ObserveRetained(ctx, i)
	if err != nil || len(got) != 1 || got[0].Stage != l.StagePath(i.ID) {
		t.Fatalf("mapped inventory: %+v %v", got, err)
	}
	write(t, stopped, strings.ReplaceAll(mapped, "/fence/source", "/foreign/source"))
	if _, err := l.ObserveRetained(ctx, i); err == nil {
		t.Fatal("foreign workspace accepted")
	}
}
