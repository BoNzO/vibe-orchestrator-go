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
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

type fixedRecoveryObserver struct {
	state runtimeauthority.HostObservation
}

func (o fixedRecoveryObserver) Observe(context.Context, string) (runtimeauthority.HostObservation, error) {
	return o.state, nil
}

func authorizeRecoveryFixture(t *testing.T, comp *Composition) {
	t.Helper()
	ctx := context.Background()
	root := comp.Config.stateRoot()
	if comp.Config.Root == "" {
		comp.Config.Root = root
	}
	continuity := filepath.Join(root, "continuity.json")
	if err := os.WriteFile(continuity, []byte(`{"version":1,"domains":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	store := runtimeauthority.NewStore(filepath.Join(root, "authority.json"))
	store.ContinuityPath = continuity
	initial := "instance-before-recovery"
	comp.Config.MachineID, comp.Config.InstanceID = "machine-1", initial
	r, _, err := store.Create(runtimeauthority.CreateRequest{DomainRoot: root, Journal: filepath.Join(root, "state.db"), VMName: comp.Config.VMName, MachineID: comp.Config.MachineID, InstanceID: initial})
	if err != nil {
		t.Fatal(err)
	}
	r, err = store.RequestFenceWithRevocation(r.Epoch, "fixture recovery", func(context.Context) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	r, err = store.RecordTermination(ctx, r.Epoch, fixedBackend{state: runtimeauthority.BackendState{VMName: r.VMName, MachineID: r.MachineID, InstanceID: initial, MachineState: "stopped"}})
	if err != nil {
		t.Fatal(err)
	}
	recovered := "instance-after-recovery"
	r, err = store.BeginRecovery(r.Epoch, fixedBackend{state: runtimeauthority.BackendState{VMName: r.VMName, MachineID: r.MachineID, InstanceID: recovered, MachineState: "running"}})
	if err != nil {
		t.Fatal(err)
	}
	comp.Config.Epoch = r.Epoch
	comp.Store = store
	comp.recoveryObserver = fixedRecoveryObserver{state: runtimeauthority.HostObservation{VMName: r.VMName, MachineID: r.MachineID, InstanceID: recovered, MachineState: "running", ProcessAlive: true, SocketReachable: true, RestartPoliciesVerified: true}}
}

func TestRecoveryGuardBindsJournalAndDomain(t *testing.T) {
	root := t.TempDir()
	journal := filepath.Join(root, "state.db")
	if err := os.WriteFile(journal, []byte("journal"), 0o600); err != nil {
		t.Fatal(err)
	}
	comp := &Composition{Config: Config{Root: root, StateRoot: root, VMName: "fixture-vm"}}
	authorizeRecoveryFixture(t, comp)
	if err := comp.requireRecoveryHold(context.Background()); err != nil {
		t.Fatal(err)
	}
	other := t.TempDir()
	comp.Config.StateRoot = other
	if err := comp.requireRecoveryHold(context.Background()); err == nil {
		t.Fatal("different journal root accepted")
	}
	comp.Config.StateRoot = root
	comp.Config.Root = other
	if err := comp.requireRecoveryHold(context.Background()); err != nil {
		t.Fatalf("host upload root incorrectly treated as authority domain: %v", err)
	}
}

type fixedBackend struct{ state runtimeauthority.BackendState }

func (b fixedBackend) Probe(context.Context, string) (runtimeauthority.BackendState, error) {
	return b.state, nil
}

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
	runtime, err := podmanruntime.NewMachine(bin, "fixture-vm", podmanruntime.StorageConfig{Root: "/var/tmp/graph", RunRoot: "/var/tmp/run"}, 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	comp := &Composition{DB: db, Runtime: runtime, Config: Config{RunID: "run-recovery", VMName: "fixture-vm", StateRoot: root, PodmanStorageRoot: "/var/tmp/graph", PodmanRunRoot: "/var/tmp/run"}}
	authorizeRecoveryFixture(t, comp)
	proof, err := comp.ReconcileNetwork(ctx)
	if err != nil || proof.NetworkID != id {
		t.Fatalf("host recovery: %+v %v", proof, err)
	}
	if files, err := filepath.Glob(filepath.Join(root, "reconciliation", "network-"+hex.EncodeToString(h[:])+"-*.json")); err != nil || len(files) != 1 {
		t.Fatalf("host evidence files = %v, %v", files, err)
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
	if _, err := db.ExecContext(ctx, `CREATE TRIGGER reject_relay_recovery BEFORE UPDATE ON execution_effects WHEN NEW.state='absent' BEGIN SELECT RAISE(ABORT, 'fixture failure'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := comp.ReconcileAbsentRelay(ctx); err == nil {
		t.Fatal("relay journal failure was not reported")
	}
	if _, err := db.ExecContext(ctx, `DROP TRIGGER reject_relay_recovery`); err != nil {
		t.Fatal(err)
	}
	relayProof, err := comp.ReconcileAbsentRelay(ctx)
	if err != nil || relayProof.NetworkID != id {
		t.Fatalf("host absent relay recovery: %+v %v", relayProof, err)
	}
	if files, err := filepath.Glob(filepath.Join(root, "reconciliation", "relay-"+hex.EncodeToString(h[:])+"-*.json")); err != nil || len(files) != 2 {
		t.Fatalf("host relay evidence files = %v, %v", files, err)
	}
}

func TestHostNetworkRecoveryRetriesAfterJournalFailure(t *testing.T) {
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
	if err := db.CreateRun(ctx, db, "run-retry", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	i, err := db.PrepareExecutionIntent(ctx, "intent-retry", "run-retry", root)
	if err != nil {
		t.Fatal(err)
	}
	i, err = db.RecordIntentCheckpoint(ctx, i.ID, i.Revision, "refs/vibe/checkpoints/run-retry/c1", strings.Repeat("a", 40))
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
	runtime, err := podmanruntime.NewMachine(bin, "fixture-vm", podmanruntime.StorageConfig{Root: "/var/tmp/graph", RunRoot: "/var/tmp/run"}, 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	comp := &Composition{DB: db, Runtime: runtime, Config: Config{RunID: "run-retry", VMName: "fixture-vm", StateRoot: root, PodmanStorageRoot: "/var/tmp/graph", PodmanRunRoot: "/var/tmp/run"}}
	authorizeRecoveryFixture(t, comp)
	if _, err := db.ExecContext(ctx, `CREATE TRIGGER reject_recovery BEFORE UPDATE ON execution_effects WHEN NEW.state='observed' BEGIN SELECT RAISE(ABORT, 'fixture failure'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := comp.ReconcileNetwork(ctx); err == nil {
		t.Fatal("journal failure was not reported")
	}
	pattern := filepath.Join(root, "reconciliation", "network-"+hex.EncodeToString(h[:])+"-*.json")
	files, err := filepath.Glob(pattern)
	if err != nil || len(files) != 1 {
		t.Fatalf("first durable proof files = %v, %v", files, err)
	}
	firstPath := files[0]
	first, err := os.ReadFile(firstPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `DROP TRIGGER reject_recovery`); err != nil {
		t.Fatal(err)
	}
	proof, err := comp.ReconcileNetwork(ctx)
	if err != nil || proof.NetworkID != id {
		t.Fatalf("retry after journal recovery: %+v %v", proof, err)
	}
	files, err = filepath.Glob(pattern)
	if err != nil || len(files) != 2 {
		t.Fatalf("retry proof files = %v, %v", files, err)
	}
	matched := false
	for _, path := range files {
		content, readErr := os.ReadFile(path)
		if readErr != nil {
			t.Fatal(readErr)
		}
		digest := sha256.Sum256(content)
		matched = matched || hex.EncodeToString(digest[:]) == proof.EvidenceSHA256
	}
	if !matched {
		t.Fatal("resolved incident does not reference a persisted proof")
	}
	firstAfter, err := os.ReadFile(firstPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(firstAfter) != string(first) {
		t.Fatal("first recovery observation was overwritten")
	}
}
