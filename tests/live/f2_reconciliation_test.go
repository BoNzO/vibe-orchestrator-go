//go:build !windows

package live_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// auditVerifier is the trusted evidence source for the live proof: it computes
// the reconciliation proof from the durable journal, the real observer and the
// recorded termination. It refuses when any part is not provable.
type auditVerifier struct {
	t         *testing.T
	db        *storage.DB
	recovery  runtimeauthority.HostObservation
	journal   string
	artifacts []string
}

func (v auditVerifier) Verify(ctx context.Context, r runtimeauthority.Record) (runtimeauthority.Proof, error) {
	raw, err := os.ReadFile(v.journal)
	if err != nil {
		return runtimeauthority.Proof{}, err
	}
	sum := sha256.Sum256(raw)
	journalSHA := hex.EncodeToString(sum[:])
	if journalSHA != r.JournalSHA256 || r.Termination == nil {
		return runtimeauthority.Proof{}, errors.New("journal identity changed")
	}
	var unclassified, uncertain int
	if err := v.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM execution_effects WHERE state NOT IN ('observed','absent'))").Scan(&unclassified); err != nil {
		return runtimeauthority.Proof{}, err
	}
	if err := v.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM gateway_requests WHERE state IN ('expected','uncertain') UNION ALL SELECT 1 FROM gateway_authorizations WHERE state='uncertain')").Scan(&uncertain); err != nil {
		return runtimeauthority.Proof{}, err
	}
	manifest := ""
	names := append([]string{}, v.artifacts...)
	sort.Strings(names)
	for _, name := range names {
		data, err := os.ReadFile(name)
		if err != nil {
			return runtimeauthority.Proof{}, err
		}
		h := sha256.Sum256(data)
		manifest += filepath.Base(name) + ":" + hex.EncodeToString(h[:]) + "\n"
	}
	mh := sha256.Sum256([]byte(manifest))
	return runtimeauthority.Proof{
		TerminationInstance:       r.Termination.InstanceID,
		RecoveryInstance:          r.RecoveryInstanceID,
		JournalSHA256:             journalSHA,
		ArtifactManifestSHA256:    hex.EncodeToString(mh[:]),
		MachineStopped:            r.Termination.MachineState == "stopped",
		ProcessAbsent:             !r.Termination.ProcessAlive,
		SocketDead:                !r.Termination.SocketReachable,
		InstanceMatches:           r.RecoveryInstanceID != r.InstanceID && r.RecoveryInstanceID == v.recovery.InstanceID,
		NoRunningWriter:           v.recovery.RunningWorkers == 0,
		RestartPoliciesVerified:   v.recovery.RestartPoliciesVerified,
		JournalIntact:             journalSHA == r.JournalSHA256,
		EffectsClassified:         unclassified == 0,
		ProviderUncertainRecorded: uncertain == 0,
	}, nil
}

// TestLiveF2Reconciliation is opt-in (VIBE_M2_F2_VM). It proves the positive
// F.2 side on a dedicated VM with empty dedicated storage: restart prevention
// (no restart surface, zero writers), explicit owner-approved reconciliation
// and a reopened authority that admits again. The negative side (stale guest,
// revoked grant) is asserted on the same fixture.
func TestLiveF2Reconciliation(t *testing.T) {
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
	evidenceDir := os.Getenv("VIBE_M2_F2_EVIDENCE")
	if evidenceDir == "" {
		t.Fatal("VIBE_M2_F2_EVIDENCE must name the evidence directory")
	}
	evidence := &strings.Builder{}
	record := func(format string, args ...any) { fmt.Fprintf(evidence, format+"\n", args...) }
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	before, err := observer.Observe(ctx, vm)
	if err != nil || before.MachineState != "running" || before.RunningWorkers != 0 {
		t.Fatalf("dedicated VM is not clean: state=%q workers=%d err=%v", before.MachineState, before.RunningWorkers, err)
	}
	disabled := disableRestartSurface(t, ctx, podman, vm)
	if !before.RestartPoliciesVerified || disabled != "" {
		before, err = observer.Observe(ctx, vm)
		if err != nil || !before.RestartPoliciesVerified {
			t.Fatalf("restart prevention not proven: disabled=%q restart=%v err=%v", disabled, before.RestartPoliciesVerified, err)
		}
	}
	root, err := os.MkdirTemp(evidenceDir, "vibe-m2-f2-reconciliation-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("retained_fixture=%s", root)
	journal := filepath.Join(root, "journal.db")
	continuity := filepath.Join(root, "continuity.json")
	authority := filepath.Join(root, "authority.json")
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
	store := runtimeauthority.NewStore(authority)
	store.ContinuityPath = continuity
	created, token, err := store.Create(runtimeauthority.CreateRequest{DomainRoot: root, Journal: journal, VMName: vm, MachineID: before.MachineID, InstanceID: before.InstanceID})
	if err != nil {
		t.Fatal(err)
	}
	guest := runtimeauthority.Guest{DomainRoot: root, Journal: journal, VMName: vm, MachineID: before.MachineID, InstanceID: before.InstanceID, Epoch: created.Epoch, Token: token}
	if err := store.ValidateGuest(guest); err != nil {
		t.Fatal(err)
	}
	created, err = store.RequestFenceWithRevocation(created.Epoch, "live F.2 reconciliation fixture", db.RevokeAllGateway)
	if err != nil {
		t.Fatal(err)
	}
	var grantState string
	if err := db.QueryRowContext(ctx, "SELECT state FROM gateway_authorizations WHERE intent_id=?", intent.ID).Scan(&grantState); err != nil || grantState != "revoked" {
		t.Fatalf("grant not revoked: %q %v", grantState, err)
	}
	if _, err := db.ReserveGatewayRequest(ctx, grant.IntentID, grant.TokenHash); !errors.Is(err, storage.ErrGatewayConflict) {
		t.Fatalf("revoked grant accepted a request: %v", err)
	}
	if err := store.ValidateGuest(guest); !errors.Is(err, runtimeauthority.ErrStale) && !errors.Is(err, runtimeauthority.ErrState) {
		t.Fatalf("old guest still authorized after fencing: %v", err)
	}
	vmCommand(t, ctx, podman, "stop", vm)
	backend := runtimeauthority.ObservedBackend{Observer: observer}
	stopped, err := backend.Probe(ctx, vm)
	if err != nil || stopped.MachineState != "stopped" || stopped.ProcessAlive || stopped.SocketReachable {
		t.Fatalf("termination not observed: %+v %v", stopped, err)
	}
	created, err = store.RecordTermination(ctx, created.Epoch, backend)
	if err != nil || created.Termination == nil || created.Termination.InstanceID != before.InstanceID {
		t.Fatalf("durable termination missing: %v", err)
	}
	vmCommand(t, ctx, podman, "start", vm)
	var recovery runtimeauthority.HostObservation
	for ctx.Err() == nil {
		recovery, err = observer.Observe(ctx, vm)
		if err == nil && recovery.MachineState == "running" && recovery.SocketReachable {
			break
		}
		time.Sleep(time.Second)
	}
	if err != nil || recovery.InstanceID == "" || recovery.InstanceID == before.InstanceID {
		t.Fatalf("new incarnation unavailable: %+v %v", recovery, err)
	}
	created, err = store.BeginRecovery(created.Epoch, backend)
	if err != nil || created.State != runtimeauthority.StateRecoveryHold || created.RecoveryInstanceID != recovery.InstanceID {
		t.Fatalf("recovery hold not recorded: %v", err)
	}
	record("f2=recovery_hold")
	record("old_guest_rejected=true")
	record("grant_revoked=true stale_epoch=true")
	record("restart_verified=%v workers=%d restart_surface_disabled=%s", recovery.RestartPoliciesVerified, recovery.RunningWorkers, disabled)
	if _, err := store.VerifyRecoveryHold(ctx, observer); err != nil {
		t.Fatalf("isolated recovery incarnation not proven: %v", err)
	}
	verifier := auditVerifier{t: t, db: db, recovery: recovery, journal: journal, artifacts: []string{journal, continuity, authority}}
	created, err = store.PrepareReconciliation(ctx, created.Epoch, verifier)
	if err != nil || created.State != runtimeauthority.StateReconciled || created.Proof == nil || !created.Proof.Complete() {
		t.Fatalf("reconciliation not prepared: state=%q err=%v", created.State, err)
	}
	record("reconciled=true proof_complete=true")
	if _, _, err := store.Reopen(created.Epoch, false); !errors.Is(err, runtimeauthority.ErrUnauthorized) {
		t.Fatalf("reopen without owner approval accepted: %v", err)
	}
	reopened, newToken, err := store.Reopen(created.Epoch, true)
	if err != nil || reopened.State != runtimeauthority.StateReopened || newToken == "" {
		t.Fatalf("reopen failed: state=%q err=%v", reopened.State, err)
	}
	record("reopened=true state=%s epoch=%d", reopened.State, reopened.Epoch)
	if newToken == token {
		t.Fatal("reopen did not issue a new generation token")
	}
	if err := store.ValidateGuest(guest); err == nil {
		t.Fatal("old generation still authorized after reopen")
	}
	record("generation_rotated=true old_guest_rejected=true")
	record("run=completed")
	if err := os.WriteFile(filepath.Join(root, "f2-attestations.txt"), []byte(evidence.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Logf("f2 evidence:\n%s", evidence.String())
}

// disableRestartSurface removes the enabled podman units that would let the
// backend restart work by itself, and returns the disabled unit names. It is
// the live "restart prevention" step: the surface is found, removed and then
// re-attested by the observer.
func disableRestartSurface(t *testing.T, ctx context.Context, podman, vm string) string {
	t.Helper()
	var disabled []string
	for _, user := range [][]string{nil, {"--user"}} {
		args := append([]string{"machine", "ssh", vm, "--", "systemctl"}, user...)
		args = append(args, "list-unit-files", "--state=enabled", "--no-legend")
		out, err := exec.CommandContext(ctx, podman, args...).Output()
		if err != nil {
			t.Fatalf("list restart units: %v", err)
		}
		for _, line := range strings.Split(string(out), "\n") {
			fields := strings.Fields(line)
			if len(fields) == 0 || !strings.Contains(fields[0], "podman") {
				continue
			}
			disable := []string{"machine", "ssh", vm, "--"}
			if user == nil {
				disable = append(disable, "sudo")
			}
			disable = append(append(disable, "systemctl"), user...)
			disable = append(disable, "disable", "--now", fields[0])
			if out, err := exec.CommandContext(ctx, podman, disable...).CombinedOutput(); err != nil {
				t.Fatalf("disable %s: %v: %s", fields[0], err, out)
			}
			disabled = append(disabled, fields[0])
		}
	}
	return strings.Join(disabled, ",")
}
