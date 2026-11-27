package podmanruntime_test

import (
	"context"
	"os"
	"path/filepath"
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
