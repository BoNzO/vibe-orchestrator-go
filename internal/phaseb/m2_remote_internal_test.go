package phaseb

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/controller"
	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

type remoteM2Fixture struct {
	t       *testing.T
	db      *storage.DB
	host    *gateway.Gateway
	client  *runtimeauthority.GuestClient
	guest   runtimeauthority.Guest
	gw      *remoteM2Gateway
	journal *remoteM2Journal
	ctx     context.Context
	done    chan error
}

func newRemoteM2Fixture(t *testing.T, intentID string) *remoteM2Fixture {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	journalPath := filepath.Join(root, "state.db")
	db, err := storage.Open(journalPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run-m2", "created", "hash", "prd.md"); err != nil {
		t.Fatal(err)
	}
	workspace := filepath.Join(root, "source")
	if err := os.Mkdir(workspace, 0o700); err != nil {
		t.Fatal(err)
	}
	i, err := db.PrepareExecutionIntent(ctx, intentID, "run-m2", workspace)
	if err != nil {
		t.Fatal(err)
	}
	i, err = db.RecordIntentCheckpoint(ctx, intentID, i.Revision, "refs/vibe/checkpoints/run-m2/"+intentID, strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, intentID, i.Revision); err != nil {
		t.Fatal(err)
	}
	continuity := filepath.Join(root, "continuity.json")
	if err := os.WriteFile(continuity, []byte(`{"version":1,"domains":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	store := runtimeauthority.NewStore(filepath.Join(root, "authority.json"))
	store.ContinuityPath = continuity
	record, token, err := store.Create(runtimeauthority.CreateRequest{
		DomainRoot: root, Journal: journalPath,
		VMName: "vm-m2", MachineID: "machine-m2", InstanceID: "instance-m2",
	})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(srv.Close)
	hostGateway, err := gateway.NewDurable(srv.URL, []byte("synthetic-key"), newSyntheticUpstream(""), db)
	if err != nil {
		t.Fatal(err)
	}
	storageJournal, err := runtimeauthority.NewStorageJournal(db, journalPath)
	if err != nil {
		t.Fatal(err)
	}
	storageJournal.WithM2CommandHandler(controller.NewHostM2CommandHandler(db, hostGateway))
	clientConn, serverConn := net.Pipe()
	done := make(chan error, 1)
	go func() { done <- runtimeauthority.ServeHostAuthorityWithJournal(ctx, serverConn, store, storageJournal) }()
	client, err := runtimeauthority.NewGuestClient(clientConn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = client.Close()
		select {
		case err := <-done:
			_ = err
		case <-time.After(2 * time.Second):
		}
	})
	guest := runtimeauthority.Guest{
		DomainRef: record.DomainRef, JournalRef: record.JournalRef,
		VMName: record.VMName, MachineID: record.MachineID, InstanceID: record.InstanceID,
		Epoch: record.Epoch, Token: token,
	}
	rg, err := newRemoteM2Gateway(client, guest)
	if err != nil {
		t.Fatal(err)
	}
	rj, err := newRemoteM2Journal(client, guest)
	if err != nil {
		t.Fatal(err)
	}
	return &remoteM2Fixture{t: t, db: db, host: hostGateway, client: client, guest: guest, gw: rg, journal: rj, ctx: ctx, done: done}
}

func (f *remoteM2Fixture) authorize(intentID string) string {
	f.t.Helper()
	token, err := f.gw.Authorize(intentID, gateway.Route{Provider: "opencode-go", Model: "fixture", Path: "/v1/chat/completions"}, gateway.Limits{
		MaxRequests: 4, MaxRequestBytes: 1 << 20, MaxResponseBytes: 8 << 20,
		MaxOutputTokens: 1024, Timeout: 30 * time.Second,
	}, time.Now().Add(time.Hour))
	if err != nil {
		f.t.Fatal(err)
	}
	return token
}

func (f *remoteM2Fixture) observe(intentID, token string) {
	f.t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"fixture","stream":false,"messages":[{"role":"user","content":"hi"}],"max_tokens":4}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Vibe-Intent", intentID)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	f.host.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		f.t.Fatalf("host gateway request: %d %s", rec.Code, rec.Body.String())
	}
}

func TestRemoteM2GrantSummaryRevoke(t *testing.T) {
	f := newRemoteM2Fixture(t, "intent-m2")
	token := f.authorize("intent-m2")
	state, err := f.journal.GatewayState(f.ctx, "intent-m2")
	if err != nil {
		t.Fatal(err)
	}
	if !state.HasGrant || state.State != "active" || state.Pending != 0 {
		t.Fatalf("remote grant state: %+v", state)
	}
	if _, err := f.gw.Summary("intent-m2"); !errors.Is(err, gateway.ErrAccountingUnavailable) {
		t.Fatalf("summary before observation: %v", err)
	}
	f.observe("intent-m2", token)
	usage, err := f.gw.Summary("intent-m2")
	if err != nil {
		t.Fatal(err)
	}
	if usage.Requests != 1 || usage.InputTokens <= 0 || usage.OutputTokens <= 0 || usage.BillingSource != "go" {
		t.Fatalf("remote summary: %+v", usage)
	}
	if err := f.journal.RevokeGateway(f.ctx, "intent-m2"); err != nil {
		t.Fatal(err)
	}
	state, err = f.journal.GatewayState(f.ctx, "intent-m2")
	if err != nil {
		t.Fatal(err)
	}
	if state.State != "revoked" {
		t.Fatalf("remote grant state after revoke: %+v", state)
	}
}

func TestRemoteM2GatewayRevokeAndActiveRevoke(t *testing.T) {
	f := newRemoteM2Fixture(t, "intent-gw")
	token := f.authorize("intent-gw")
	f.observe("intent-gw", token)
	if err := f.gw.Revoke("intent-gw"); err != nil {
		t.Fatal(err)
	}
	state, err := f.journal.GatewayState(f.ctx, "intent-gw")
	if err != nil {
		t.Fatal(err)
	}
	if state.State != "revoked" {
		t.Fatalf("gateway revoke state: %+v", state)
	}

	f2 := newRemoteM2Fixture(t, "intent-active")
	f2.authorize("intent-active")
	if err := f2.journal.RevokeGatewayActive(f2.ctx, "intent-active"); !errors.Is(err, storage.ErrGatewayUncertain) {
		t.Fatalf("active revoke: %v", err)
	}
	state, err = f2.journal.GatewayState(f2.ctx, "intent-active")
	if err != nil {
		t.Fatal(err)
	}
	if state.State != "uncertain" {
		t.Fatalf("active revoke state: %+v", state)
	}
}

func TestRemoteM2LostRevokeResponseIsRecoverable(t *testing.T) {
	f := newRemoteM2Fixture(t, "intent-lost")
	f.authorize("intent-lost")
	if err := f.journal.RevokeGateway(f.ctx, "intent-lost"); err != nil {
		t.Fatal(err)
	}
	// A lost response is retried. The durable state is already revoked, so the
	// conflict is recoverable by reading the state, exactly like the local path.
	err := f.journal.RevokeGateway(f.ctx, "intent-lost")
	if err == nil || !errors.Is(err, storage.ErrGatewayConflict) {
		t.Fatalf("retry after lost revoke response: %v", err)
	}
	state, err := f.journal.GatewayState(f.ctx, "intent-lost")
	if err != nil {
		t.Fatal(err)
	}
	if state.State != "revoked" {
		t.Fatalf("state after lost revoke retry: %+v", state)
	}
}

func TestRemoteM2ReconcileRevokesGrant(t *testing.T) {
	f := newRemoteM2Fixture(t, "intent-reconcile")
	f.authorize("intent-reconcile")
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(dir, "launcher")
	if err := os.MkdirAll(filepath.Join(root, ".outputs"), 0o700); err != nil {
		t.Fatal(err)
	}
	relay := filepath.Join(root, "relay")
	elf := make([]byte, 20)
	copy(elf, []byte("\x7fELF"))
	elf[4], elf[5], elf[18] = 2, 1, 0xb7
	if err := os.WriteFile(relay, elf, 0o500); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(elf)
	bin := filepath.Join(root, "podman")
	script := `#!/bin/sh
set -eu
shift 2
case "$1" in
info) echo true ;;
ps) exit 0 ;;
*) exit 0 ;;
esac
`
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	runtime, err := podmanruntime.New(bin, "dedicated", 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	launcher, err := podmanruntime.NewRemoteM2Launcher(runtime, f.journal, root, podmanruntime.OpenCodeM2ImageID, workspace.BaselineLimits{}, f.journal, f.gw, 1234, relay, hex.EncodeToString(sum[:]), podmanruntime.M2ModeMock, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	verdict, err := launcher.M2Reconcile(f.ctx, recovery.Intent{ID: "intent-reconcile", RunID: "run-m2", Workspace: "/workspace"})
	if err != nil {
		t.Fatal(err)
	}
	if verdict != "recovered-grant-revoked" {
		t.Fatalf("remote reconcile verdict=%q", verdict)
	}
	state, err := f.journal.GatewayState(f.ctx, "intent-reconcile")
	if err != nil {
		t.Fatal(err)
	}
	if state.State != "revoked" {
		t.Fatalf("remote reconcile did not revoke: %+v", state)
	}
}

// The relay to the host-only gateway forwards only authenticated, fixed-route
// requests. A worker that omits the bearer or intent is refused before any
// upstream connection.
func TestRelayForwardingRequiresAuthorization(t *testing.T) {
	relay, err := gateway.NewFixedRelay("http://127.0.0.1:1234", http.DefaultTransport)
	if err != nil {
		t.Fatal(err)
	}
	for _, headers := range []map[string]string{
		{},
		{"Authorization": "Bearer token"},
		{"X-Vibe-Intent": "intent"},
	} {
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		relay.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("relay accepted unauthenticated forwarding: %v -> %d", headers, rec.Code)
		}
	}
}

func TestHostGatewayLoopbackOnly(t *testing.T) {
	if err := verifyHostGatewayLoopback(&net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 1}); err != nil {
		t.Fatal(err)
	}
	if err := verifyHostGatewayLoopback(&net.TCPAddr{IP: net.ParseIP("0.0.0.0"), Port: 1}); err == nil {
		t.Fatal("public gateway bind accepted")
	}
	if err := verifyHostGatewayLoopback(&net.UnixAddr{Name: "x"}); err == nil {
		t.Fatal("non-TCP gateway listener accepted")
	}
	if _, err := gateway.NewFixedRelay("http://host.containers.internal:1234", nil); err != nil {
		t.Fatalf("verified loopback relay target rejected: %v", err)
	}
}

func TestRemoteM2OpenIncident(t *testing.T) {
	f := newRemoteM2Fixture(t, "intent-incident")
	incident, err := f.journal.OpenExecutionIncident(f.ctx, "intent-incident", "m2_grant_uncertain")
	if err != nil {
		t.Fatal(err)
	}
	if incident.Code != "m2_grant_uncertain" || incident.Status != "open" {
		t.Fatalf("remote incident: %+v", incident)
	}
	again, err := f.journal.OpenExecutionIncident(f.ctx, "intent-incident", "m2_grant_uncertain")
	if err != nil {
		t.Fatal(err)
	}
	if again.Revision != incident.Revision {
		t.Fatalf("incident reopened on retry: %d -> %d", incident.Revision, again.Revision)
	}
}
