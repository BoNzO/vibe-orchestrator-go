package podmanruntime

// P0.2b hermetic tests for M2 resume reconciliation. No podman binary is
// used: a fake shell script answers inspect/ps/network calls from payload
// files, the effect ledger is an in-memory counter delegating to a real
// SQLite journal in t.TempDir, and gateway grants live in the same database.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// m2rLedger is an in-memory EffectLedger that delegates persistence to the
// real test journal so reconcile reads observe the same durable state the
// happy path would see, while mutation counts stay observable.
type m2rLedger struct {
	db                                         *storage.DB
	expectCalls, observeCalls, quarantineCalls int
}

func (m *m2rLedger) ExpectEffect(ctx context.Context, intentID, kind, resource, expected string) error {
	m.expectCalls++
	_, err := m.db.ExpectExecutionEffect(ctx, intentID, kind, resource, expected)
	return err
}

func (m *m2rLedger) ObserveEffect(ctx context.Context, intentID, kind, resource, identity string) error {
	m.observeCalls++
	_, err := m.db.RecordExecutionEffect(ctx, intentID, kind, resource, 1, identity)
	return err
}

func (m *m2rLedger) QuarantineEffect(ctx context.Context, intentID, code string) error {
	m.quarantineCalls++
	_, err := m.db.QuarantineExecution(ctx, intentID, code)
	return err
}

type m2rFixture struct {
	t        *testing.T
	dir      string
	root     string
	db       *storage.DB
	ledger   *m2rLedger
	launcher *OfflineLauncher
	intent   recovery.Intent
	network  string
	relay    string
	relayID  string
	netID    string
	relayBin string
}

func m2rNew(t *testing.T, intentID string) *m2rFixture {
	t.Helper()
	ctx := context.Background()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(dir, "launcher")
	if err := os.MkdirAll(filepath.Join(root, ".outputs"), 0700); err != nil {
		t.Fatal(err)
	}
	workspace := filepath.Join(dir, "source")
	if err := os.Mkdir(workspace, 0700); err != nil {
		t.Fatal(err)
	}
	script := `#!/bin/sh
set -eu
cd "$(dirname "$0")"
shift 2
printf '%s
' "$*" >> calls
case "$1" in
info) echo true ;;
ps) cat ps.txt 2>/dev/null || true ;;
container) cat "inspect-$3.json" ;;
network) cat network.json ;;
stop) echo stopped ;;
rm) rm -f "inspect-$2.json"; if [ -e ps.txt ]; then grep -v "^$2$" ps.txt > ps.txt.new || true; mv ps.txt.new ps.txt; fi; echo removed ;;
inspect) echo 0 ;;
*) echo "unexpected: $*" >&2; exit 9 ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "podman"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	db, err := storage.Open(filepath.Join(dir, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run", "created", "hash", "prd.md"); err != nil {
		t.Fatal(err)
	}
	i, err := db.PrepareExecutionIntent(ctx, intentID, "run", workspace)
	if err != nil {
		t.Fatal(err)
	}
	i, err = db.RecordIntentCheckpoint(ctx, i.ID, i.Revision, "refs/vibe/checkpoints/run/"+intentID, strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	i, err = db.AuthorizeExecutionIntent(ctx, i.ID, i.Revision)
	if err != nil {
		t.Fatal(err)
	}
	relayBin, relayHash := p03aRelayBinary(t, dir)
	r, err := New(filepath.Join(dir, "podman"), "dedicated", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	ledger := &m2rLedger{db: db}
	network, relay := m2Names(intentID)
	l := &OfflineLauncher{
		runtime: r.WithLedger(ledger),
		effects: ledger,
		journal: newLocalM2Journal(db),
		root:    root,
		image:   OpenCodeM2ImageID,
		m2:      &m2Profile{relayBinary: relayBin, relayHash: relayHash},
	}
	intent := recovery.Intent{ID: i.ID, RunID: i.RunID, Workspace: i.Workspace, Phase: i.Phase, Revision: i.Revision, CheckpointRef: i.CheckpointRef, CheckpointCommit: i.CheckpointCommit}
	return &m2rFixture{t: t, dir: dir, root: root, db: db, ledger: ledger, launcher: l, intent: intent, network: network, relay: relay, relayID: strings.Repeat("c", 64), netID: strings.Repeat("b", 64), relayBin: relayBin}
}

func (f *m2rFixture) seedObserved(kind, resource, expected, identity string) {
	f.t.Helper()
	ctx := context.Background()
	if _, err := f.db.ExpectExecutionEffect(ctx, f.intent.ID, kind, resource, expected); err != nil {
		f.t.Fatal(err)
	}
	if _, err := f.db.RecordExecutionEffect(ctx, f.intent.ID, kind, resource, 1, identity); err != nil {
		f.t.Fatal(err)
	}
}

func (f *m2rFixture) seedExpected(kind, resource, expected string) {
	f.t.Helper()
	if _, err := f.db.ExpectExecutionEffect(context.Background(), f.intent.ID, kind, resource, expected); err != nil {
		f.t.Fatal(err)
	}
}

func (f *m2rFixture) seedNetwork() {
	f.t.Helper()
	f.seedObserved("runtime", "network:"+f.network, "internal-bridge", f.netID)
	raw, err := json.Marshal([]any{map[string]any{"Name": f.network, "ID": f.netID, "Driver": "bridge", "Internal": true}})
	if err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.dir, "network.json"), raw, 0600); err != nil {
		f.t.Fatal(err)
	}
}

func (f *m2rFixture) seedRelay(status string, mutate func(map[string]any)) {
	f.t.Helper()
	f.seedObserved("runtime", "relay:"+f.relay, OpenCodeM2ImageID, f.relayID)
	running := status == "running"
	pid := 0
	if running {
		pid = 1
	}
	obj := map[string]any{
		"Id": f.relayID, "Image": OpenCodeM2ImageID, "Pod": "",
		"State": map[string]any{"Status": status, "Running": running, "Paused": false, "Restarting": false, "Pid": pid},
		"Config": map[string]any{
			"Entrypoint": []any{"/relay"},
			"Labels": map[string]any{
				"io.vibe.managed": "relay", "io.vibe.intent": f.intent.ID, "io.vibe.run": f.intent.RunID,
				"io.vibe.workspace": f.intent.Workspace, "io.vibe.stage": f.launcher.StagePath(f.intent.ID),
			},
		},
		"Mounts": []any{map[string]any{"Type": "bind", "Source": f.relayBin, "Destination": "/relay", "RW": false}},
		"HostConfig": map[string]any{
			"CapAdd": []any{}, "CapDrop": []any{"CAP_CHOWN", "CAP_DAC_OVERRIDE", "CAP_FOWNER", "CAP_FSETID", "CAP_KILL", "CAP_NET_BIND_SERVICE", "CAP_SETFCAP", "CAP_SETGID", "CAP_SETPCAP", "CAP_SETUID", "CAP_SYS_CHROOT"},
			"SecurityOpt":   []any{"no-new-privileges"},
			"RestartPolicy": map[string]any{"Name": "no"},
			"PidsLimit":     32,
			"Memory":        134217728,
			"MemorySwap":    134217728,
			"NanoCpus":      500000000,
			"NetworkMode":   f.network,
			"PidMode":       "private", "IpcMode": "private", "UtsMode": "private",
			"Privileged": false, "ReadonlyRootfs": true,
			"PublishAllPorts": false, "PortBindings": map[string]any{},
		},
		"NetworkSettings": map[string]any{"Networks": map[string]any{f.network: map[string]any{}, "podman": map[string]any{}}},
	}
	if mutate != nil {
		mutate(obj)
	}
	raw, err := json.Marshal([]any{obj})
	if err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.dir, "inspect-"+f.relayID+".json"), raw, 0600); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.dir, "ps.txt"), []byte(f.relayID+"\n"), 0600); err != nil {
		f.t.Fatal(err)
	}
}

func (f *m2rFixture) authorizeGrant() string {
	f.t.Helper()
	sum := sha256.Sum256([]byte(f.intent.ID + "-token"))
	tokenHash := hex.EncodeToString(sum[:])
	if err := f.db.AuthorizeGateway(context.Background(), storage.GatewayAuthorization{
		IntentID: f.intent.ID, TokenHash: tokenHash, Provider: "opencode-go", Model: "m",
		Path: "/v1/chat/completions", ExpiresAt: time.Now().Add(time.Hour),
		MaxRequests: 5, MaxRequestBytes: 100, MaxResponseBytes: 100, MaxOutputTokens: 10, Timeout: time.Minute,
	}); err != nil {
		f.t.Fatal(err)
	}
	return tokenHash
}

func (f *m2rFixture) grantState() string {
	f.t.Helper()
	var state string
	if err := f.db.QueryRowContext(context.Background(), `SELECT state FROM gateway_authorizations WHERE intent_id=?`, f.intent.ID).Scan(&state); err != nil {
		f.t.Fatal(err)
	}
	return state
}

func (f *m2rFixture) incidents() []storage.ExecutionIncident {
	f.t.Helper()
	incidents, err := f.db.UnresolvedExecutionIncidents(context.Background())
	if err != nil {
		f.t.Fatal(err)
	}
	return incidents
}

func (f *m2rFixture) calls() string {
	f.t.Helper()
	raw, err := os.ReadFile(filepath.Join(f.dir, "calls"))
	if os.IsNotExist(err) {
		return ""
	}
	if err != nil {
		f.t.Fatal(err)
	}
	return string(raw)
}

// m2rAssertNoNewMutations checks that a retry appended only non-mutating
// reads (info/ps/inspect): idempotence forbids new effects, not re-reads.
func m2rAssertNoNewMutations(t *testing.T, before, after string) {
	t.Helper()
	if !strings.HasPrefix(after, before) {
		t.Fatalf("calls log shrank:\nbefore:\n%s\nafter:\n%s", before, after)
	}
	for _, line := range strings.Split(strings.TrimPrefix(after, before), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		for _, prefix := range []string{"stop ", "rm ", "update ", "unpause ", "create ", "start "} {
			if strings.HasPrefix(line, prefix) {
				t.Fatalf("new runtime mutation on retry: %q", line)
			}
		}
	}
}
func m2rAssertQuarantine(t *testing.T, f *m2rFixture, verdict, code string) {
	t.Helper()
	incidents := f.incidents()
	if len(incidents) != 1 || incidents[0].IntentID != f.intent.ID || incidents[0].Code != code {
		t.Fatalf("quarantine not persisted: %+v", incidents)
	}
	_ = verdict
}

func TestLocalM2JournalEffectLedger(t *testing.T) {
	f := m2rNew(t, "m2r-journal")
	j := newLocalM2Journal(f.db)
	ctx := context.Background()
	if err := j.ExpectEffect(ctx, f.intent.ID, "output", "/tmp/m2-journal-output", strings.Repeat("a", 64)); err != nil {
		t.Fatal(err)
	}
	if err := j.ObserveEffect(ctx, f.intent.ID, "output", "/tmp/m2-journal-output", strings.Repeat("a", 64)); err != nil {
		t.Fatal(err)
	}
	if err := j.QuarantineEffect(ctx, f.intent.ID, "m2_test_incident"); err != nil {
		t.Fatal(err)
	}
}

func TestM2ReconcileLiveRelayDoesNotMutate(t *testing.T) {
	// Live-relay triage: reconcile with a running relay present must not
	// mutate anything (no stop, no remove, no revoke): it only quarantines
	// as m2_relay_running. This pins the P0.2c SIGKILL path semantics in a
	// hermetic replay of the observed live fixture state.
	f := m2rNew(t, "m2r-live-relay")
	f.seedNetwork()
	f.seedRelay("running", nil)
	f.authorizeGrant()
	before := f.ledger.expectCalls + f.ledger.observeCalls + f.ledger.quarantineCalls
	verdict, err := f.launcher.m2Reconcile(context.Background(), f.intent)
	if err != nil {
		t.Fatal(err)
	}
	if verdict != "quarantined-relay-running" {
		t.Fatalf("verdict=%q, want quarantined-relay-running", verdict)
	}
	if got := f.ledger.expectCalls + f.ledger.observeCalls; got != before {
		t.Fatalf("reconcile mutated the journal on a live relay: calls %d->%d", before, got)
	}
	if got := f.grantState(); got != "uncertain" {
		t.Fatalf("grant=%q, want uncertain", got)
	}
}

func TestM2ReconcileRelayCreatedNotStartedRecovered(t *testing.T) {
	f := m2rNew(t, "m2r-created")
	f.seedNetwork()
	f.seedRelay("created", nil)
	tokenHash := f.authorizeGrant()
	_ = tokenHash
	var transitions []string
	ctx := recovery.ObserveTransitions(context.Background(), func(name string) { transitions = append(transitions, name) })
	// Exercise the cross-package entry point used by offline resume.
	verdict, err := f.launcher.M2Reconcile(ctx, f.intent)
	if err != nil {
		t.Fatal(err)
	}
	if verdict != "recovered-relay-removed-grant-revoked" {
		t.Fatalf("verdict=%q", verdict)
	}
	if got := f.grantState(); got != "revoked" {
		t.Fatalf("grant state=%q", got)
	}
	calls := f.calls()
	if !strings.Contains(calls, "rm "+f.relayID) {
		t.Fatalf("relay not removed: %q", calls)
	}
	if strings.Contains(calls, "relay-stop") {
		t.Fatalf("created relay must not be stopped: %q", calls)
	}
	if len(f.incidents()) != 0 {
		t.Fatal("recovered path must not quarantine")
	}
	for _, want := range []string{"before.m2.reconcile", "before.m2.network.reconcile", "after.m2.network.reconcile", "before.m2.revoke", "after.m2.revoke", "after.m2.reconcile"} {
		found := false
		for _, got := range transitions {
			if got == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing transition %q in %q", want, transitions)
		}
	}
}

func TestM2ReconcileRelayExitedRecovered(t *testing.T) {
	f := m2rNew(t, "m2r-exited")
	f.seedNetwork()
	f.seedRelay("exited", nil)
	verdict, err := f.launcher.m2Reconcile(context.Background(), f.intent)
	if err != nil {
		t.Fatal(err)
	}
	if verdict != "recovered-relay-stopped-removed" {
		t.Fatalf("verdict=%q", verdict)
	}
	calls := f.calls()
	if !strings.Contains(calls, "stop --time=3 "+f.relayID) {
		t.Fatalf("relay not stopped: %q", calls)
	}
	if !strings.Contains(calls, "rm "+f.relayID) {
		t.Fatalf("relay not removed: %q", calls)
	}
	if len(f.incidents()) != 0 {
		t.Fatal("recovered path must not quarantine")
	}
}

func TestM2ReconcileRelayRunningQuarantined(t *testing.T) {
	f := m2rNew(t, "m2r-running")
	f.seedNetwork()
	f.seedRelay("running", nil)
	tokenHash := f.authorizeGrant()
	_ = tokenHash
	verdict, err := f.launcher.m2Reconcile(context.Background(), f.intent)
	if err != nil {
		t.Fatal(err)
	}
	if verdict != "quarantined-relay-running" {
		t.Fatalf("verdict=%q", verdict)
	}
	calls := f.calls()
	if strings.Contains(calls, "rm ") || strings.Contains(calls, "stop ") {
		t.Fatalf("live relay must never be stopped from recovery: %q", calls)
	}
	if got := f.grantState(); got != "uncertain" {
		t.Fatalf("ambiguous relay must contain the grant, got %q", got)
	}
	m2rAssertQuarantine(t, f, verdict, "m2_relay_running")
}

func TestM2ReconcileWorkerRunningQuarantined(t *testing.T) {
	f := m2rNew(t, "m2r-worker")
	workerID := strings.Repeat("d", 64)
	obj := map[string]any{
		"Id": workerID, "Image": OpenCodeM2ImageID, "Pod": "",
		"State":           map[string]any{"Status": "running", "Running": true, "Paused": false, "Restarting": false, "Pid": 42},
		"Config":          map[string]any{"Labels": map[string]any{"io.vibe.managed": "1", "io.vibe.intent": f.intent.ID, "io.vibe.run": f.intent.RunID, "io.vibe.workspace": f.intent.Workspace}},
		"HostConfig":      map[string]any{"RestartPolicy": map[string]any{"Name": "no"}},
		"NetworkSettings": map[string]any{"Networks": map[string]any{}},
	}
	raw, err := json.Marshal([]any{obj})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.dir, "inspect-"+workerID+".json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.dir, "ps.txt"), []byte(workerID+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	verdict, err := f.launcher.m2Reconcile(context.Background(), f.intent)
	if err != nil {
		t.Fatal(err)
	}
	if verdict != "quarantined-worker-running" {
		t.Fatalf("verdict=%q", verdict)
	}
	m2rAssertQuarantine(t, f, verdict, "m2_worker_running")
}

func TestM2ReconcileGrantRevokedWithoutPending(t *testing.T) {
	f := m2rNew(t, "m2r-grant")
	f.authorizeGrant()
	verdict, err := f.launcher.m2Reconcile(context.Background(), f.intent)
	if err != nil {
		t.Fatal(err)
	}
	if verdict != "recovered-grant-revoked" {
		t.Fatalf("verdict=%q", verdict)
	}
	if got := f.grantState(); got != "revoked" {
		t.Fatalf("grant state=%q", got)
	}
	if len(f.incidents()) != 0 {
		t.Fatal("recovered path must not quarantine")
	}
}

func TestM2ReconcileGrantPendingQuarantined(t *testing.T) {
	f := m2rNew(t, "m2r-pending")
	tokenHash := f.authorizeGrant()
	if _, err := f.db.ReserveGatewayRequest(context.Background(), f.intent.ID, tokenHash); err != nil {
		t.Fatal(err)
	}
	verdict, err := f.launcher.m2Reconcile(context.Background(), f.intent)
	if err != nil {
		t.Fatal(err)
	}
	if verdict != "quarantined-grant-uncertain" {
		t.Fatalf("verdict=%q", verdict)
	}
	if got := f.grantState(); got != "active" {
		t.Fatalf("pending grant must not be revoked, got %q", got)
	}
	m2rAssertQuarantine(t, f, verdict, "m2_grant_uncertain")
}

func TestM2ReconcileGrantUncertainStateQuarantined(t *testing.T) {
	f := m2rNew(t, "m2r-uncertain")
	tokenHash := f.authorizeGrant()
	if _, err := f.db.ReserveGatewayRequest(context.Background(), f.intent.ID, tokenHash); err != nil {
		t.Fatal(err)
	}
	if err := f.db.RevokeGateway(context.Background(), f.intent.ID); err == nil {
		t.Fatal("revocation with pending request must report uncertainty")
	}
	verdict, err := f.launcher.m2Reconcile(context.Background(), f.intent)
	if err != nil {
		t.Fatal(err)
	}
	if verdict != "quarantined-grant-uncertain" {
		t.Fatalf("verdict=%q", verdict)
	}
	m2rAssertQuarantine(t, f, verdict, "m2_grant_uncertain")
}

func TestM2ReconcileRuntimeUnackedQuarantined(t *testing.T) {
	f := m2rNew(t, "m2r-unacked")
	f.seedExpected("runtime", "relay-create:"+f.relay, OpenCodeM2ImageID)
	verdict, err := f.launcher.m2Reconcile(context.Background(), f.intent)
	if err != nil {
		t.Fatal(err)
	}
	if verdict != "quarantined-runtime-unacked" {
		t.Fatalf("verdict=%q", verdict)
	}
	if got := f.calls(); got != "" {
		t.Fatalf("unacked mutations must not be inspected further: %q", got)
	}
	m2rAssertQuarantine(t, f, verdict, "m2_runtime_unacked")
}

func TestM2ReconcileNetworkMismatchQuarantined(t *testing.T) {
	f := m2rNew(t, "m2r-netswap")
	f.seedNetwork()
	raw, err := json.Marshal([]any{map[string]any{"Name": f.network, "ID": strings.Repeat("e", 64), "Driver": "bridge", "Internal": true}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.dir, "network.json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	verdict, err := f.launcher.m2Reconcile(context.Background(), f.intent)
	if err != nil {
		t.Fatal(err)
	}
	if verdict != "quarantined-runtime-unacked" {
		t.Fatalf("verdict=%q", verdict)
	}
	m2rAssertQuarantine(t, f, verdict, "m2_runtime_unacked")
}

func TestM2ReconcileNetworkRetained(t *testing.T) {
	f := m2rNew(t, "m2r-netonly")
	f.seedNetwork()
	verdict, err := f.launcher.m2Reconcile(context.Background(), f.intent)
	if err != nil {
		t.Fatal(err)
	}
	if verdict != "retained-network" {
		t.Fatalf("verdict=%q", verdict)
	}
	calls := f.calls()
	if strings.Contains(calls, "rm ") || strings.Contains(calls, "stop ") {
		t.Fatalf("retained network must not be mutated: %q", calls)
	}
	if len(f.incidents()) != 0 {
		t.Fatal("retained path must not quarantine")
	}
}

func TestM2ReconcileRelayUnattestableQuarantined(t *testing.T) {
	f := m2rNew(t, "m2r-unattested")
	f.seedNetwork()
	f.seedRelay("created", func(o map[string]any) {
		mounts := o["Mounts"].([]any)
		mounts[0].(map[string]any)["Source"] = "/tmp/evil"
	})
	verdict, err := f.launcher.m2Reconcile(context.Background(), f.intent)
	if err != nil {
		t.Fatal(err)
	}
	if verdict != "quarantined-relay-uncertain" {
		t.Fatalf("verdict=%q", verdict)
	}
	m2rAssertQuarantine(t, f, verdict, "m2_relay_uncertain")
}

func TestM2ReconcileNoM2Effects(t *testing.T) {
	f := m2rNew(t, "m2r-empty")
	verdict, err := f.launcher.m2Reconcile(context.Background(), f.intent)
	if err != nil {
		t.Fatal(err)
	}
	if verdict != "no-m2-effects" {
		t.Fatalf("verdict=%q", verdict)
	}
}

func TestM2ReconcileIdempotent(t *testing.T) {
	f := m2rNew(t, "m2r-idem")
	f.seedNetwork()
	f.seedRelay("exited", nil)
	f.authorizeGrant()
	first, err := f.launcher.m2Reconcile(context.Background(), f.intent)
	if err != nil {
		t.Fatal(err)
	}
	if first != "recovered-relay-stopped-removed-grant-revoked" {
		t.Fatalf("first verdict=%q", first)
	}
	expectCalls, observeCalls, quarantineCalls := f.ledger.expectCalls, f.ledger.observeCalls, f.ledger.quarantineCalls
	calls := f.calls()
	second, err := f.launcher.M2Reconcile(context.Background(), f.intent)
	if err != nil {
		t.Fatal(err)
	}
	if second != first {
		t.Fatalf("idempotence violated: first=%q second=%q", first, second)
	}
	if f.ledger.expectCalls != expectCalls || f.ledger.observeCalls != observeCalls || f.ledger.quarantineCalls != quarantineCalls {
		t.Fatalf("second run wrote new effects: expect %d->%d observe %d->%d quarantine %d->%d",
			expectCalls, f.ledger.expectCalls, observeCalls, f.ledger.observeCalls, quarantineCalls, f.ledger.quarantineCalls)
	}
	if got := f.calls(); got != calls {
		m2rAssertNoNewMutations(t, calls, got)
	}
	if got := f.grantState(); got != "revoked" {
		t.Fatalf("grant state=%q", got)
	}
}

func TestM2ReconcileQuarantineIdempotent(t *testing.T) {
	f := m2rNew(t, "m2r-qidem")
	f.seedNetwork()
	f.seedRelay("running", nil)
	first, err := f.launcher.m2Reconcile(context.Background(), f.intent)
	if err != nil {
		t.Fatal(err)
	}
	if first != "quarantined-relay-running" {
		t.Fatalf("first verdict=%q", first)
	}
	incidents := f.incidents()
	revision := incidents[0].Revision
	calls := f.calls()
	second, err := f.launcher.m2Reconcile(context.Background(), f.intent)
	if err != nil {
		t.Fatal(err)
	}
	if second != first {
		t.Fatalf("idempotence violated: first=%q second=%q", first, second)
	}
	incidents = f.incidents()
	if len(incidents) != 1 || incidents[0].Revision != revision {
		t.Fatalf("second run wrote new quarantine: %+v", incidents)
	}
	m2rAssertNoNewMutations(t, calls, f.calls())
}

func TestM2ReconcileWithGatewaySummary(t *testing.T) {
	f := m2rNew(t, "m2r-gwsum")
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()
	g, err := gateway.New(srv.URL, []byte("synthetic-key"), srv.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	f.launcher.m2.gateway = g
	f.authorizeGrant()
	verdict, err := f.launcher.m2Reconcile(context.Background(), f.intent)
	if err != nil {
		t.Fatal(err)
	}
	if verdict != "recovered-grant-revoked" {
		t.Fatalf("verdict=%q", verdict)
	}
}
