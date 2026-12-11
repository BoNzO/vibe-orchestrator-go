package discovery_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/discovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

// RC3: a common journal discovers historical and current runs in their own
// authoritative stage roots; it never re-roots history under the current root.
func TestDiscoveryMultiRunOwnRoots(t *testing.T) {
	ctx := context.Background()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(root, "src")
	stageA := filepath.Join(root, "stage-a")
	stageB := filepath.Join(root, "stage-b")
	records := filepath.Join(root, "records")
	for _, p := range []string{src, stageA, stageB, records, filepath.Join(stageA, ".outputs"), filepath.Join(stageB, ".outputs")} {
		mkdir(t, p)
	}
	git(t, src, "init", "-q")
	git(t, src, "config", "user.name", "Fixture")
	git(t, src, "config", "user.email", "fixture@example.invalid")
	write(t, filepath.Join(src, "app"), "base")
	git(t, src, "add", "app")
	git(t, src, "commit", "-qm", "base")
	base := git(t, src, "rev-parse", "HEAD")
	lease, err := workspace.Acquire(src)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lease.Release() })
	cpA, err := workspace.CreateCheckpoint(ctx, lease, "run-a", "intent-a", base)
	if err != nil {
		t.Fatal(err)
	}
	cpB, err := workspace.CreateCheckpoint(ctx, lease, "run-b", "intent-b", base)
	if err != nil {
		t.Fatal(err)
	}
	first := recovery.Intent{ID: "intent-a", RunID: "run-a", Workspace: src, Phase: "settled", Revision: 4, CheckpointRef: cpA.Ref, CheckpointCommit: base}
	second := recovery.Intent{ID: "intent-b", RunID: "run-b", Workspace: src, Phase: "authorized", Revision: 3, CheckpointRef: cpB.Ref, CheckpointCommit: base}
	// Intent identity uses the sha256 of the intent id.
	hA := sha256hex("intent-a")
	hB := sha256hex("intent-b")
	pathA := filepath.Join(stageA, hA)
	pathB := filepath.Join(stageB, hB)
	mkdir(t, pathA)
	mkdir(t, pathB)
	write(t, filepath.Join(pathA, "app"), "a")
	write(t, filepath.Join(pathB, "app"), "b")
	o := &observer{parent: stageB}
	o.effects = []podmanruntime.RetainedEffect{
		{IntentID: first.ID, ID: strings.Repeat("a", 64), Status: "exited", Stage: pathA},
		{IntentID: second.ID, ID: strings.Repeat("b", 64), Status: "exited", Stage: pathB},
	}
	j := &journal{rows: []recovery.Intent{second}, history: []recovery.Intent{first, second}}
	j.effects = map[string][]discovery.Effect{
		first.ID: {
			{Kind: "checkpoint", Resource: first.CheckpointRef, ExpectedIdentity: base, State: "observed", Identity: base},
			{Kind: "staging", Resource: pathA, ExpectedIdentity: base, State: "observed", Identity: base},
			{Kind: "container", Resource: "vibe-" + hA, ExpectedIdentity: "image", State: "observed", Identity: strings.Repeat("a", 64)},
		},
		second.ID: {
			{Kind: "checkpoint", Resource: second.CheckpointRef, ExpectedIdentity: base, State: "observed", Identity: base},
			{Kind: "staging", Resource: pathB, ExpectedIdentity: base, State: "observed", Identity: base},
			{Kind: "container", Resource: "vibe-" + hB, ExpectedIdentity: "image", State: "observed", Identity: strings.Repeat("b", 64)},
		},
	}
	d, err := discovery.New(j, o, records)
	if err != nil {
		t.Fatal(err)
	}
	got, err := d.Discover(ctx, second)
	if err != nil || len(got.Roots) != 1 || got.Roots[0] != pathB {
		t.Fatalf("multi-root discovery: %+v %v", got, err)
	}
	if err := os.Rename(pathA, pathA+"-hidden"); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Discover(ctx, second); err == nil {
		t.Fatal("missing historical stage accepted")
	}
}

func sha256hex(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}
