//go:build linux || darwin

package workspace_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

func TestVerifyExclusiveEffects(t *testing.T) {
	_, lease, base := wtRepo(t)
	ctx := context.Background()
	root := lease.Root()
	if err := workspace.VerifyExclusiveEffects(ctx, root, "run", "intent", "prepared", "", ""); err != nil {
		t.Fatal(err)
	}
	cp, err := workspace.CreateCheckpoint(ctx, lease, "run", "intent", base)
	if err != nil {
		t.Fatal(err)
	}
	for _, phase := range []string{"checkpointed", "authorized"} {
		if err := workspace.VerifyExclusiveEffects(ctx, root, "run", "intent", phase, cp.Ref, cp.Commit); err != nil {
			t.Fatal(err)
		}
	}
	if err := workspace.VerifyExclusiveEffects(ctx, root, "run", "intent", "prepared", "", ""); err == nil {
		t.Fatal("unrecorded ref accepted")
	}
	if err := workspace.VerifyExclusiveEffects(ctx, root, "run", "intent", "authorized", cp.Ref, "bad"); err == nil {
		t.Fatal("wrong commit accepted")
	}
	wtWrite(t, filepath.Join(root, "app.txt"), "dirty")
	if err := workspace.VerifyExclusiveEffects(ctx, root, "run", "intent", "authorized", cp.Ref, cp.Commit); err == nil {
		t.Fatal("dirty checkout accepted")
	}
	wtGit(t, root, "checkout", "--", "app.txt")
	if _, err := workspace.CreateCheckpoint(ctx, lease, "run", "other", base); err != nil {
		t.Fatal(err)
	}
	if err := workspace.VerifyExclusiveEffects(ctx, root, "run", "intent", "authorized", cp.Ref, cp.Commit); err == nil {
		t.Fatal("extra ref accepted")
	}
}
