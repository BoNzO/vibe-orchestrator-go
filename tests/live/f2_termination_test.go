//go:build !windows

package live_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// TestLiveF2Termination is opt-in. It stops and restarts only the named
// experimental VM, leaving a private authority/journal fixture for inspection.
func TestLiveF2Termination(t *testing.T) {
	vm := os.Getenv("VIBE_M2_F2_VM")
	if vm == "" {
		t.Skip("experimental F.2 VM not selected")
	}
	podman, err := exec.LookPath("podman")
	if err != nil {
		t.Fatal(err)
	}
	observer, err := runtimeauthority.NewRealPodmanObserverWithStorage(podman, os.Getenv("VIBE_M2_F2_STORAGE_ROOT"), os.Getenv("VIBE_M2_F2_RUNROOT"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	before, err := observer.Observe(ctx, vm)
	if err != nil || before.MachineState != "running" || !before.ProcessAlive || !before.SocketReachable {
		t.Fatalf("initial backend unavailable: state=%q err=%v", before.MachineState, err)
	}
	root, err := os.MkdirTemp("/private/tmp", "vibe-m2-f2-live-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("retained_fixture=%s", root)
	journal := filepath.Join(root, "journal.db")
	continuity := filepath.Join(root, "continuity.json")
	if err := os.WriteFile(continuity, []byte(`{"version":1,"domains":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	db, err := storage.Open(journal, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run-f2", "created", "h", "synthetic-prd.md"); err != nil {
		t.Fatal(err)
	}
	intent, err := db.PrepareExecutionIntent(ctx, "intent-f2", "run-f2", filepath.Join(root, "synthetic-workspace"))
	if err != nil {
		t.Fatal(err)
	}
	intent, err = db.RecordIntentCheckpoint(ctx, intent.ID, intent.Revision, "refs/vibe/checkpoints/run-f2/intent-f2", strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, intent.ID, intent.Revision); err != nil {
		t.Fatal(err)
	}
	grant := storage.GatewayAuthorization{IntentID: intent.ID, TokenHash: strings.Repeat("b", 64), Provider: "opencode-go", Model: "muse-spark-1.3-contributor", Path: "/openai/v1/chat/completions", ExpiresAt: time.Now().Add(time.Hour), MaxRequests: 1, MaxRequestBytes: 4096, MaxResponseBytes: 4096, MaxOutputTokens: 256, Timeout: time.Second}
	if err := db.AuthorizeGateway(ctx, grant); err != nil {
		t.Fatal(err)
	}
	store := runtimeauthority.NewStore(filepath.Join(root, "authority.json"))
	store.ContinuityPath = continuity
	record, token, err := store.Create(runtimeauthority.CreateRequest{DomainRoot: root, Journal: journal, VMName: vm, MachineID: before.MachineID, InstanceID: before.InstanceID})
	if err != nil {
		t.Fatal(err)
	}
	guest := runtimeauthority.Guest{DomainRoot: root, Journal: journal, VMName: vm, MachineID: before.MachineID, InstanceID: before.InstanceID, Epoch: record.Epoch, Token: token}
	if err := store.ValidateGuest(guest); err != nil {
		t.Fatal(err)
	}
	record, err = store.RequestFenceWithRevocation(record.Epoch, "live F.2 synthetic fixture", db.RevokeAllGateway)
	if err != nil {
		t.Fatal(err)
	}
	var grantState string
	if err := db.QueryRowContext(ctx, "SELECT state FROM gateway_authorizations WHERE intent_id=?", intent.ID).Scan(&grantState); err != nil || grantState != "revoked" {
		t.Fatalf("gateway grant not revoked: state=%q err=%v", grantState, err)
	}
	if _, err := db.ReserveGatewayRequest(ctx, grant.IntentID, grant.TokenHash); !errors.Is(err, storage.ErrGatewayConflict) {
		t.Fatalf("revoked grant accepted a request: %v", err)
	}
	if err := store.ValidateGuest(guest); !errors.Is(err, runtimeauthority.ErrStale) && !errors.Is(err, runtimeauthority.ErrState) {
		t.Fatalf("old guest still authorized after fencing: %v", err)
	}
	vmCommand(t, ctx, podman, "stop", vm)
	defer func() {
		// Best-effort restart on a failed assertion. The caller must keep a
		// persistent host session open if its Podman proxy is session-scoped.
		_ = exec.Command(podman, "machine", "start", vm).Run()
	}()
	backend := runtimeauthority.ObservedBackend{Observer: observer}
	stopped, err := backend.Probe(ctx, vm)
	if err != nil || stopped.MachineState != "stopped" || stopped.ProcessAlive || stopped.SocketReachable {
		t.Fatalf("termination not observed: state=%q alive=%v socket=%v err=%v", stopped.MachineState, stopped.ProcessAlive, stopped.SocketReachable, err)
	}
	record, err = store.RecordTermination(ctx, record.Epoch, backend)
	if err != nil || record.Termination == nil || record.Termination.InstanceID != before.InstanceID {
		t.Fatalf("durable termination missing: %v", err)
	}
	vmCommand(t, ctx, podman, "start", vm)
	var after runtimeauthority.HostObservation
	for ctx.Err() == nil {
		after, err = observer.Observe(ctx, vm)
		if err == nil && after.MachineState == "running" && after.SocketReachable {
			break
		}
		time.Sleep(time.Second)
	}
	if err != nil || after.MachineState != "running" || after.MachineID != before.MachineID || after.InstanceID == before.InstanceID {
		t.Fatalf("new incarnation unavailable: state=%q err=%v", after.MachineState, err)
	}
	record, err = store.BeginRecovery(record.Epoch, backend)
	if err != nil || record.State != runtimeauthority.StateRecoveryHold || record.RecoveryInstanceID != after.InstanceID {
		t.Fatalf("recovery hold not recorded: %v", err)
	}
	if _, err := store.VerifyRecoveryHold(ctx, observer); err == nil {
		t.Fatal("unsafe backend admitted despite retained workers or unverified restart policy")
	}
	t.Logf("machine_identity_stable=true new_incarnation=true old_guest_rejected=true retained_workers=%d restart_verified=%v", after.RunningWorkers, after.RestartPoliciesVerified)
}

func vmCommand(t *testing.T, ctx context.Context, podman, action, vm string) {
	t.Helper()
	out, err := exec.CommandContext(ctx, podman, "machine", action, vm).CombinedOutput()
	if err != nil {
		t.Fatalf("podman machine %s: %v: %s", action, err, out)
	}
}
