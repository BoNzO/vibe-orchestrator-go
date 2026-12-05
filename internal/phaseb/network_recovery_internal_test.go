package phaseb

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func TestHostNetworkRecoveryPersistsEvidenceAndResolvesExactIncident(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run-recovery", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	i, err := db.PrepareExecutionIntent(ctx, "intent-recovery", "run-recovery", root)
	if err != nil {
		t.Fatal(err)
	}
	i, err = db.RecordIntentCheckpoint(ctx, i.ID, i.Revision, "refs/vibe/checkpoints/run-recovery/c1", strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	i, err = db.AuthorizeExecutionIntent(ctx, i.ID, i.Revision)
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256([]byte(i.ID))
	name := "vibe-m2-" + hex.EncodeToString(h[:12])
	for resource, expected := range map[string]string{"network:" + name: "internal-bridge", "network-create:" + name: name} {
		if _, err := db.ExpectExecutionEffect(ctx, i.ID, "runtime", resource, expected); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.QuarantineExecution(ctx, i.ID, "runtime_uncertain"); err != nil {
		t.Fatal(err)
	}
	id := strings.Repeat("b", 64)
	bin := filepath.Join(root, "podman")
	code := `#!/bin/sh
case "$*" in
  *info*format*) printf '/var/tmp/graph|/var/tmp/run|true\n' ;;
  *ps*all*) : ;;
  *network*ls*) printf 'podman\n` + name + `\n' ;;
  *network*inspect*) printf '[{"Name":"` + name + `","ID":"` + id + `","Driver":"bridge","Internal":true}]\n' ;;
  *) exit 1 ;;
esac
`
	if err := os.WriteFile(bin, []byte(code), 0700); err != nil {
		t.Fatal(err)
	}
	runtime, err := podmanruntime.NewMachine(bin, "fixture-vm", podmanruntime.StorageConfig{Root: "/var/tmp/graph", RunRoot: "/var/tmp/run"}, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	comp := &Composition{DB: db, Runtime: runtime, Config: Config{RunID: "run-recovery", VMName: "fixture-vm", StateRoot: root, PodmanStorageRoot: "/var/tmp/graph", PodmanRunRoot: "/var/tmp/run"}}
	proof, err := comp.ReconcileNetwork(ctx)
	if err != nil || proof.NetworkID != id {
		t.Fatalf("host recovery: %+v %v", proof, err)
	}
	if _, err := os.Stat(filepath.Join(root, "reconciliation", "network-"+hex.EncodeToString(h[:])+".json")); err != nil {
		t.Fatalf("host evidence missing: %v", err)
	}
	for _, effect := range []string{"network:" + name, "network-create:" + name} {
		effects, err := db.ListExecutionEffects(ctx, i.ID)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, e := range effects {
			found = found || e.Resource == effect && e.State == "observed" && e.Identity == id
		}
		if !found {
			t.Fatalf("effect %s was not reconciled", effect)
		}
	}
	relay := "vibe-m2-relay-" + hex.EncodeToString(h[:12])
	image := "sha256:" + strings.Repeat("c", 64)
	comp.Config.DeveloperImage = image
	for resource, expected := range map[string]string{"relay:" + relay: image, "relay-create:" + relay: relay} {
		if _, err := db.ExpectExecutionEffect(ctx, i.ID, "runtime", resource, expected); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.QuarantineExecution(ctx, i.ID, "runtime_uncertain"); err != nil {
		t.Fatal(err)
	}
	relayProof, err := comp.ReconcileAbsentRelay(ctx)
	if err != nil || relayProof.NetworkID != id {
		t.Fatalf("host absent relay recovery: %+v %v", relayProof, err)
	}
	if _, err := os.Stat(filepath.Join(root, "reconciliation", "relay-"+hex.EncodeToString(h[:])+".json")); err != nil {
		t.Fatalf("host relay evidence missing: %v", err)
	}
}
