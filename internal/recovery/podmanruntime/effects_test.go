package podmanruntime_test

import (
	"context"
	"encoding/json"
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

// Role containers must export their snapshot into the canonical stage: a
// foreign mount path is refused even when the label matches, so inventory and
// attestation can never disagree about where the workspace came from.
func TestObserveRetainedRejectsForeignMountForCanonicalLabel(t *testing.T) {
	ctx := context.Background()
	l, i, lease, d := fakeLauncher(t)
	if _, err := l.Launch(ctx, i, lease, launchConfig()); err != nil {
		t.Fatal(err)
	}
	stopped := filepath.Join(d, "stopped")
	raw, err := os.ReadFile(stopped)
	if err != nil {
		t.Fatal(err)
	}
	var recs []map[string]any
	if err := json.Unmarshal(raw, &recs); err != nil {
		t.Fatal(err)
	}
	recs[0]["Mounts"].([]any)[0].(map[string]any)["Source"] = filepath.Join(filepath.Dir(i.Workspace), "run", "review-stage-x")
	updated, err := json.Marshal(recs)
	if err != nil {
		t.Fatal(err)
	}
	write(t, stopped, string(updated))
	if _, err := l.ObserveRetained(ctx, i); err == nil {
		t.Fatal("foreign mount with canonical label was accepted")
	}
}

func TestLaunchFailsClosedWhenGuestLabelsCannotBeMapped(t *testing.T) {
	ctx := context.Background()
	l, i, lease, _ := fakeLauncher(t)
	l.WithGuestPaths(func(string) (string, error) { return "", errors.New("outside fixture") })
	if _, err := l.Launch(ctx, i, lease, launchConfig()); err == nil {
		t.Fatal("unmappable label accepted")
	}
}

// A stage attested by a read-only profile can never be driven by the worker
// profile: the ownership collision must fail loudly, not as a mount mismatch.
func TestLaunchRejectsStageOwnedByReadOnlyProfile(t *testing.T) {
	ctx := context.Background()
	l, i, lease, d := fakeLauncher(t)
	for _, name := range []string{"created-state", "stopped"} {
		raw, err := os.ReadFile(filepath.Join(d, name))
		if err != nil {
			t.Fatal(err)
		}
		var recs []map[string]any
		if err := json.Unmarshal(raw, &recs); err != nil {
			t.Fatal(err)
		}
		labels := recs[0]["Config"].(map[string]any)["Labels"].(map[string]any)
		labels["io.vibe.role"] = "plan"
		labels["io.vibe.intent"] = "intent-ro"
		if err := os.WriteFile(filepath.Join(d, name), mustJSON(t, recs), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(t, filepath.Join(d, "created"), "1")
	write(t, filepath.Join(d, "exited"), "1")
	if _, err := l.Launch(ctx, i, lease, launchConfig()); err == nil || !strings.Contains(err.Error(), "read-only profile") {
		t.Fatalf("ownership collision not refused: %v", err)
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}
