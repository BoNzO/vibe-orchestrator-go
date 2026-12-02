package storage_test

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func gatewayIntent(t *testing.T, db *storage.DB, id, run string) {
	t.Helper()
	ctx := context.Background()
	if err := db.CreateRun(ctx, db, run, "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	i, err := db.PrepareExecutionIntent(ctx, id, run, filepath.Join(t.TempDir(), "workspace"))
	if err != nil {
		t.Fatal(err)
	}
	i, err = db.RecordIntentCheckpoint(ctx, id, i.Revision, "refs/vibe/checkpoints/"+run+"/"+id, strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, id, i.Revision); err != nil {
		t.Fatal(err)
	}
}

func gatewayPolicy(maxRequests int) storage.GatewayAuthorization {
	return storage.GatewayAuthorization{IntentID: "intent-a", TokenHash: strings.Repeat("b", 64), Provider: "opencode-go", Model: "coder", Path: "/v1/chat/completions", ExpiresAt: time.Now().Add(time.Hour).UTC(), MaxRequests: maxRequests, MaxRequestBytes: 4096, MaxResponseBytes: 4096, MaxOutputTokens: 1024, Timeout: time.Second}
}

func TestGatewayGrantMustCloseBeforeIntentSettlement(t *testing.T) {
	ctx := context.Background()
	db, _ := openMigrated(t)
	gatewayIntent(t, db, "intent-a", "run-a")
	policy := gatewayPolicy(2)
	if err := db.AuthorizeGateway(ctx, policy); err != nil {
		t.Fatal(err)
	}
	i, err := db.GetExecutionIntent(ctx, policy.IntentID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.SettleExecutionIntent(ctx, i.ID, i.Revision, i.Phase, "aborted", "verified-abort-evidence"); err == nil {
		t.Fatal("active grant settled")
	}
	if err := db.RevokeGateway(ctx, i.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.SettleExecutionIntent(ctx, i.ID, i.Revision, i.Phase, "aborted", "verified-abort-evidence"); err != nil {
		t.Fatalf("revoked grant blocked safe abort: %v", err)
	}
}

func TestGatewayReservationDuringOwnSubmittedWorkerStart(t *testing.T) {
	ctx := context.Background()
	db, _ := openMigrated(t)
	gatewayIntent(t, db, "intent-a", "run-a")
	policy := gatewayPolicy(2)
	if err := db.AuthorizeGateway(ctx, policy); err != nil {
		t.Fatal(err)
	}
	container, err := db.ExpectExecutionEffect(ctx, "intent-a", "container", "vibe-worker", "sha256:"+strings.Repeat("d", 64))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.RecordExecutionEffect(ctx, "intent-a", "container", "vibe-worker", container.Revision, strings.Repeat("c", 64)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExpectExecutionEffect(ctx, "intent-a", "runtime", "start:"+strings.Repeat("c", 64), strings.Repeat("c", 64)); err != nil {
		t.Fatal(err)
	}
	if ordinal, err := db.ReserveGatewayRequest(ctx, policy.IntentID, policy.TokenHash); err != nil || ordinal != 1 {
		t.Fatalf("the active worker's submitted start prevented its provider request: ordinal=%d err=%v", ordinal, err)
	}
	if err := db.ObserveGatewayRequest(ctx, policy.IntentID, 1, storage.GatewayUsage{InputTokens: 1, OutputTokens: 1, BillingSource: "go", AllowanceUSD: 0.001}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExpectExecutionEffect(ctx, "intent-a", "runtime", "stop:"+strings.Repeat("c", 64), strings.Repeat("c", 64)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ReserveGatewayRequest(ctx, policy.IntentID, policy.TokenHash); !errors.Is(err, storage.ErrGatewayConflict) {
		t.Fatalf("unacknowledged stop operation admitted another provider request: %v", err)
	}
}

func TestGatewayPendingRequestBlocksSettlementAfterRevocation(t *testing.T) {
	ctx := context.Background()
	db, _ := openMigrated(t)
	gatewayIntent(t, db, "intent-a", "run-a")
	policy := gatewayPolicy(2)
	if err := db.AuthorizeGateway(ctx, policy); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ReserveGatewayRequest(ctx, policy.IntentID, policy.TokenHash); err != nil {
		t.Fatal(err)
	}
	if err := db.RevokeGateway(ctx, policy.IntentID); !errors.Is(err, storage.ErrGatewayUncertain) {
		t.Fatalf("pending request was not uncertain: %v", err)
	}
	i, err := db.GetExecutionIntent(ctx, policy.IntentID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.SettleExecutionIntent(ctx, i.ID, i.Revision, i.Phase, "reconciled", "candidate-evidence"); err == nil {
		t.Fatal("uncertain provider request settled")
	}
}

func TestGatewayReservationSurvivesRestartAndBlocksReplay(t *testing.T) {
	ctx := context.Background()
	db, path := openMigrated(t)
	gatewayIntent(t, db, "intent-a", "run-a")
	policy := gatewayPolicy(1)
	if err := db.AuthorizeGateway(ctx, policy); err != nil {
		t.Fatal(err)
	}
	if ordinal, err := db.ReserveGatewayRequest(ctx, policy.IntentID, policy.TokenHash); err != nil || ordinal != 1 {
		t.Fatalf("reserve: %d %v", ordinal, err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := storage.Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	if err := reopened.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	var maxRequests int
	var requestBytes, responseBytes, outputTokens, timeoutMS int64
	if err := reopened.QueryRowContext(ctx, `SELECT max_requests,max_request_bytes,max_response_bytes,max_output_tokens,timeout_ms FROM gateway_authorizations WHERE intent_id=?`, policy.IntentID).Scan(&maxRequests, &requestBytes, &responseBytes, &outputTokens, &timeoutMS); err != nil || maxRequests != policy.MaxRequests || requestBytes != policy.MaxRequestBytes || responseBytes != policy.MaxResponseBytes || outputTokens != policy.MaxOutputTokens || timeoutMS != policy.Timeout.Milliseconds() {
		t.Fatalf("authorization limits changed after reopen: %d %d %d %d %d %v", maxRequests, requestBytes, responseBytes, outputTokens, timeoutMS, err)
	}
	if _, err := reopened.ReserveGatewayRequest(ctx, policy.IntentID, policy.TokenHash); !errors.Is(err, storage.ErrGatewayConflict) {
		t.Fatalf("request counter reset on reopen: %v", err)
	}
	if err := reopened.CreateRun(ctx, reopened, "run-b", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := reopened.PrepareExecutionIntent(ctx, "intent-b", "run-b", filepath.Join(t.TempDir(), "next")); !errors.Is(err, storage.ErrExecutionQuarantined) {
		t.Fatalf("uncertain provider request allowed new admission: %v", err)
	}
}

func TestGatewayReservationConcurrentControllers(t *testing.T) {
	ctx := context.Background()
	db, path := openMigrated(t)
	gatewayIntent(t, db, "intent-a", "run-a")
	policy := gatewayPolicy(1)
	if err := db.AuthorizeGateway(ctx, policy); err != nil {
		t.Fatal(err)
	}
	other, err := storage.Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = other.Close() })
	if err := other.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	var wins atomic.Int32
	var wg sync.WaitGroup
	for _, handle := range []*storage.DB{db, other} {
		wg.Add(1)
		go func(h *storage.DB) {
			defer wg.Done()
			if _, err := h.ReserveGatewayRequest(ctx, policy.IntentID, policy.TokenHash); err == nil {
				wins.Add(1)
			} else if !errors.Is(err, storage.ErrGatewayConflict) {
				t.Errorf("reserve: %v", err)
			}
		}(handle)
	}
	wg.Wait()
	if wins.Load() != 1 {
		t.Fatalf("concurrent reservations: %d", wins.Load())
	}
}

func TestGatewayUsageAndRevocationAreAudited(t *testing.T) {
	ctx := context.Background()
	db, path := openMigrated(t)
	gatewayIntent(t, db, "intent-a", "run-a")
	policy := gatewayPolicy(2)
	if err := db.AuthorizeGateway(ctx, policy); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ReserveGatewayRequest(ctx, policy.IntentID, policy.TokenHash); err != nil {
		t.Fatal(err)
	}
	usage := storage.GatewayUsage{InputTokens: 3, OutputTokens: 2, BillingSource: "go", AllowanceUSD: 0.002}
	if err := db.ObserveGatewayRequest(ctx, policy.IntentID, 1, usage); err != nil {
		t.Fatal(err)
	}
	if err := db.RevokeGateway(ctx, policy.IntentID); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := storage.Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	if err := reopened.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := reopened.ReserveGatewayRequest(ctx, policy.IntentID, policy.TokenHash); !errors.Is(err, storage.ErrGatewayConflict) {
		t.Fatalf("revoked token accepted after restart: %v", err)
	}
	got, err := reopened.GatewayUsage(ctx, policy.IntentID)
	if err != nil || got.Requests != 1 || got.InputTokens != 3 || got.OutputTokens != 2 || got.AllowanceUSD != 0.002 {
		t.Fatalf("usage not durable: %+v %v", got, err)
	}
	events, err := reopened.ListEvents(ctx, reopened, "run-a", 100)
	if err != nil || len(events) < 7 {
		t.Fatalf("gateway audit missing: %d %v", len(events), err)
	}
}

func TestGatewayRevocationWithPendingRequestKeepsAdmissionBlocked(t *testing.T) {
	ctx := context.Background()
	db, path := openMigrated(t)
	gatewayIntent(t, db, "intent-a", "run-a")
	p := gatewayPolicy(2)
	if err := db.AuthorizeGateway(ctx, p); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ReserveGatewayRequest(ctx, p.IntentID, p.TokenHash); err != nil {
		t.Fatal(err)
	}
	if err := db.RevokeGateway(ctx, p.IntentID); !errors.Is(err, storage.ErrGatewayUncertain) {
		t.Fatalf("pending request considered quiescent: %v", err)
	}
	if err := db.ObserveGatewayRequest(ctx, p.IntentID, 1, storage.GatewayUsage{InputTokens: 1, OutputTokens: 1, BillingSource: "go", AllowanceUSD: 0.001}); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := storage.Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	if err := reopened.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := reopened.CreateRun(ctx, reopened, "run-b", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := reopened.PrepareExecutionIntent(ctx, "intent-b", "run-b", filepath.Join(t.TempDir(), "new")); !errors.Is(err, storage.ErrExecutionQuarantined) {
		t.Fatalf("uncertain request lost after restart: %v", err)
	}
}

func TestGatewayActiveRevocationIsDurablyUncertain(t *testing.T) {
	ctx := context.Background()
	db, path := openMigrated(t)
	gatewayIntent(t, db, "intent-a", "run-a")
	p := gatewayPolicy(1)
	if err := db.AuthorizeGateway(ctx, p); err != nil {
		t.Fatal(err)
	}
	if err := db.RevokeGatewayActive(ctx, p.IntentID); !errors.Is(err, storage.ErrGatewayUncertain) {
		t.Fatalf("active revoke not uncertain: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := storage.Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	if err := reopened.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := reopened.CreateRun(ctx, reopened, "run-b", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := reopened.PrepareExecutionIntent(ctx, "intent-b", "run-b", filepath.Join(t.TempDir(), "next")); !errors.Is(err, storage.ErrExecutionQuarantined) {
		t.Fatalf("active revoke lost after restart: %v", err)
	}
}

func TestGatewayRunHasSingleIntentAndGrant(t *testing.T) {
	ctx := context.Background()
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	gatewayIntent(t, db, "intent-one", "run-one")
	if _, err := db.PrepareExecutionIntent(ctx, "intent-two", "run-one", filepath.Join(t.TempDir(), "second")); err == nil {
		t.Fatal("a second intent for the same run was accepted")
	}
	first := gatewayPolicy(2)
	first.IntentID, first.TokenHash = "intent-one", strings.Repeat("b", 64)
	if err := db.AuthorizeGateway(ctx, first); err != nil {
		t.Fatal(err)
	}
	// The grant is keyed by intent; a replay of the same intent cannot create
	// a fresh grant, so resume or a retry cannot renew the quota.
	if err := db.AuthorizeGateway(ctx, first); !errors.Is(err, storage.ErrGatewayConflict) {
		t.Fatalf("duplicate grant for the same intent accepted: %v", err)
	}
}

func TestRevokeAllGatewayClosesActiveGrants(t *testing.T) {
	ctx := context.Background()
	db, _ := openMigrated(t)
	gatewayIntent(t, db, "intent-a", "run-a")
	if err := db.AuthorizeGateway(ctx, gatewayPolicy(1)); err != nil {
		t.Fatal(err)
	}
	if err := db.RevokeAllGateway(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.RevokeGateway(ctx, "intent-a"); err == nil {
		t.Fatal("already revoked grant was revoked twice")
	}
	if err := db.RevokeAllGateway(ctx); err != nil {
		t.Fatalf("idempotent empty revoke: %v", err)
	}
}
