package campaign

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func openLedgerPath(t *testing.T, path string, clock *mutableClock) (*Ledger, *storage.DB) {
	t.Helper()
	db, err := storage.Open(path, clock)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	l, err := New(db)
	if err != nil {
		t.Fatal(err)
	}
	return l, db
}

func TestFaultInjectionCampaignCrashBoundaries(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	// After reservation, before send: crash + restart preserves the expected
	// reservation; deadline turns it unknown with no replay/release/completion.
	path := filepath.Join(t.TempDir(), "state.db")
	l, db := openLedgerPath(t, path, clock)
	cfg := isolationConfig(clock, 2)
	if err := l.Start(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	root := privateRoot(t)
	if err := l.AdmitRunWithRoot(ctx, cfg.ID, 1, "run-1", root, "fix-1"); err != nil {
		t.Fatal(err)
	}
	if err := l.ReserveCall(ctx, cfg.ID, "run-1", "call-1", "model", 0.5); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	l, db = openLedgerPath(t, path, clock)
	snap, err := l.Snapshot(ctx, cfg.ID)
	if err != nil || snap.Usage.Expected != 1 || snap.Usage.ReservedUSD != 0.5 || snap.Calls[0].State != CallExpected {
		t.Fatalf("reservation lost across restart: %+v err=%v", snap.Usage, err)
	}
	if err := l.ReserveCall(ctx, cfg.ID, "run-1", "call-1", "model", 0.5); !errors.Is(err, ErrCallReserved) {
		t.Fatalf("duplicate reservation after restart accepted: %v", err)
	}
	// Simulate an interrupted journal: reservation remains even if a second
	// process reopens again before the deadline expires.
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	l, db = openLedgerPath(t, path, clock)
	clock.t = clock.t.Add(2 * time.Hour)
	expired, err := l.EnforceDeadline(ctx, cfg.ID)
	if err != nil || !expired {
		t.Fatalf("deadline not enforced after restart: %v %v", expired, err)
	}
	snap, _ = l.Snapshot(ctx, cfg.ID)
	if snap.Calls[0].State != CallUnknown || snap.Usage.Unknown != 1 || snap.Usage.ReservedUSD != 0.5 {
		t.Fatalf("interrupted call not unknown with reservation: %+v", snap.Usage)
	}
	if err := l.ReserveCall(ctx, cfg.ID, "run-1", "call-2", "model", 0.1); !errors.Is(err, ErrCampaignDeadline) && !errors.Is(err, ErrCostUnknown) && !errors.Is(err, ErrCampaignClosed) {
		t.Fatalf("replay after unknown accepted: %v", err)
	}
	if err := l.CompleteRun(ctx, cfg.ID, "run-1", RunCompleted); !errors.Is(err, ErrCostUnknown) && !errors.Is(err, ErrRunNotRunning) {
		t.Fatalf("false completion after unknown: %v", err)
	}
	if snap.Runs[0].Status != RunTimedOut {
		t.Fatalf("expired run status = %s, want timed_out", snap.Runs[0].Status)
	}
	again, err := l.EnforceDeadline(ctx, cfg.ID)
	if err != nil || !again {
		t.Fatalf("deadline recovery not idempotent: %v %v", again, err)
	}
	if err := l.ReleaseCall(ctx, cfg.ID, "run-1", "call-1"); !errors.Is(err, ErrCallNotExpected) {
		t.Fatalf("unknown reservation released: %v", err)
	}
	_ = db.Close()

	// After terminal settlement, before binding: settlement persists across
	// restart and duplicate events never double-charge.
	path2 := filepath.Join(t.TempDir(), "settled.db")
	clock2 := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l2, db2 := openLedgerPath(t, path2, clock2)
	cfg2 := isolationConfig(clock2, 1)
	if err := l2.Start(ctx, cfg2); err != nil {
		t.Fatal(err)
	}
	if err := l2.AdmitRunWithRoot(ctx, cfg2.ID, 1, "run-s", privateRoot(t), "fix-s"); err != nil {
		t.Fatal(err)
	}
	if err := l2.ReserveCall(ctx, cfg2.ID, "run-s", "call-s", "model", 0.5); err != nil {
		t.Fatal(err)
	}
	cost := 0.3
	if err := l2.ObserveCall(ctx, cfg2.ID, "run-s", "call-s", Usage{CostUSD: &cost, BillingSource: "go"}); err != nil {
		t.Fatal(err)
	}
	if err := db2.Close(); err != nil {
		t.Fatal(err)
	}
	l2, db2 = openLedgerPath(t, path2, clock2)
	snap2, err := l2.Snapshot(ctx, cfg2.ID)
	if err != nil || snap2.Usage.Observed != 1 || snap2.Usage.CostUSD != 0.3 || snap2.Usage.ReservedUSD != 0 {
		t.Fatalf("settlement lost across restart: %+v err=%v", snap2.Usage, err)
	}
	if err := l2.ObserveCall(ctx, cfg2.ID, "run-s", "call-s", Usage{CostUSD: &cost, BillingSource: "go"}); !errors.Is(err, ErrCallObserved) {
		t.Fatalf("duplicate settlement after restart accepted: %v", err)
	}
	if err := l2.CompleteRun(ctx, cfg2.ID, "run-s", RunCompleted); err != nil {
		t.Fatal(err)
	}
	if err := l2.CompleteRun(ctx, cfg2.ID, "run-s", RunCompleted); !errors.Is(err, ErrRunNotRunning) {
		t.Fatalf("second completion accepted: %v", err)
	}
	_ = db2.Close()
}

func TestFaultInjectionExecutionDiskFullAndQuarantineRestart(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	path := filepath.Join(t.TempDir(), "exec.db")
	l, db := openLedgerPath(t, path, clock)
	cfg := isolationConfig(clock, 2)
	if err := l.Start(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	root1, root2 := privateRoot(t), privateRoot(t)
	admitOriginal(t, l, cfg.ID, 1, "exec-1", "run-1", root1, "fix-1")
	digest := strings.Repeat("a", 64)
	if err := l.InvalidateOriginalExecution(ctx, cfg.ID, "exec-1", digest); err != nil {
		t.Fatal(err)
	}
	proof := ReplicaProof{NoProviderRequestSent: true, NoUncertainEffects: true, NoProductiveWork: true, NoUnknownCost: true, ReservationReleased: true, EvidenceDigest: digest}
	if err := l.RegisterReplicaExecution(ctx, cfg.ID, "exec-1", "rep-1", "run-1r", root2, "fix-r1", proof); err != nil {
		t.Fatal(err)
	}
	if err := l.ReserveExecutionCall(ctx, cfg.ID, "rep-1", "rcall-1", "model", 0.5); err != nil {
		t.Fatal(err)
	}
	trigger := `CREATE TRIGGER fault_exec_call_update BEFORE UPDATE ON campaign_execution_calls BEGIN SELECT RAISE(ABORT, 'database or disk is full'); END;`
	if _, err := db.ExecContext(ctx, trigger); err != nil {
		t.Fatal(err)
	}
	cost := 0.25
	if err := l.ObserveExecutionCall(ctx, cfg.ID, "rep-1", "rcall-1", Usage{CostUSD: &cost, BillingSource: "go"}); err == nil || !strings.Contains(err.Error(), "database or disk is full") {
		t.Fatalf("disk full not surfaced: %v", err)
	}
	snap, err := l.Snapshot(ctx, cfg.ID)
	if err != nil || snap.Usage.Expected != 1 || snap.Usage.ReservedUSD != 0.5 || snap.Usage.CostUSD != 0 {
		t.Fatalf("disk full lost reservation: %+v err=%v", snap.Usage, err)
	}
	if err := l.CompleteRun(ctx, cfg.ID, "run-1", RunCompleted); !errors.Is(err, ErrCallPending) {
		t.Fatalf("disk full allowed completion: %v", err)
	}
	if _, err := db.ExecContext(ctx, `DROP TRIGGER fault_exec_call_update`); err != nil {
		t.Fatal(err)
	}
	if err := l.ObserveExecutionCall(ctx, cfg.ID, "rep-1", "rcall-1", Usage{CostUSD: &cost, BillingSource: "go"}); err != nil {
		t.Fatal(err)
	}
	if err := l.ObserveExecutionCall(ctx, cfg.ID, "rep-1", "rcall-1", Usage{CostUSD: &cost, BillingSource: "go"}); !errors.Is(err, ErrCallObserved) {
		t.Fatalf("duplicate execution settlement accepted: %v", err)
	}
	if err := l.CompleteRun(ctx, cfg.ID, "run-1", RunCompleted); err != nil {
		t.Fatal(err)
	}
	// Attach/unknown outcome quarantines the execution domain; restart
	// preserves it and blocks all admission/reservations globally.
	path2 := filepath.Join(t.TempDir(), "quarantine.db")
	l2, db2 := openLedgerPath(t, path2, clock)
	cfg2 := isolationConfig(clock, 2)
	if err := l2.Start(ctx, cfg2); err != nil {
		t.Fatal(err)
	}
	admitOriginal(t, l2, cfg2.ID, 1, "q-exec", "q-run", privateRoot(t), "q-fix")
	if err := l2.QuarantineExecutionDomain(ctx, cfg2.ID, "q-exec", "attach_active_worker"); err != nil {
		t.Fatal(err)
	}
	if err := db2.Close(); err != nil {
		t.Fatal(err)
	}
	l2, db2 = openLedgerPath(t, path2, clock)
	defer func() { _ = db2.Close() }()
	rows, err := l2.OpenDomainQuarantines(ctx, cfg2.ID)
	if err != nil || rows["q-exec"] != 1 {
		t.Fatalf("quarantine lost across restart: %+v err=%v", rows, err)
	}
	if err := l2.AdmitRun(ctx, cfg2.ID, 2, "q-run-2"); !errors.Is(err, ErrDomainQuarantined) {
		t.Fatalf("admission after quarantine restart accepted: %v", err)
	}
	if err := l2.ReserveCall(ctx, cfg2.ID, "q-run", "c", "model", 0.1); !errors.Is(err, ErrDomainQuarantined) {
		t.Fatalf("reservation after quarantine restart accepted: %v", err)
	}
	if err := l2.InvalidateOriginalExecution(ctx, cfg2.ID, "q-exec", digest); !errors.Is(err, ErrDomainQuarantined) {
		t.Fatalf("quarantined original invalidated into replica path: %v", err)
	}
	_ = db.Close()
}

type gatewayFaultFixture struct {
	l        *Ledger
	db       *storage.DB
	g        *gateway.Gateway
	token    string
	intent   string
	upstream *int32
}

func newGatewayFaultFixture(t *testing.T, clock *mutableClock, handler http.HandlerFunc) gatewayFaultFixture {
	t.Helper()
	ctx := context.Background()
	l, db := openLedgerWithClock(t, clock)
	cfg := isolationConfig(clock, 1)
	if err := l.Start(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	if err := l.AdmitRun(ctx, cfg.ID, 1, "run-1"); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run-1", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	const intent = "intent-fault"
	prepared, err := db.PrepareExecutionIntent(ctx, intent, "run-1", filepath.Join(t.TempDir(), "ws"))
	if err != nil {
		t.Fatal(err)
	}
	checked, err := db.RecordIntentCheckpoint(ctx, intent, prepared.Revision, "refs/vibe/checkpoints/run-1/"+intent, strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, intent, checked.Revision); err != nil {
		t.Fatal(err)
	}
	var count int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&count, 1)
		handler(w, r)
	}))
	t.Cleanup(upstream.Close)
	g, err := gateway.NewDurable(upstream.URL, []byte("provider-key"), upstream.Client().Transport, db)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(g.Close)
	guard, err := l.GatewayGuard(cfg.ID)
	if err != nil {
		t.Fatal(err)
	}
	g.SetCampaignGuard(guard)
	limits := gateway.Limits{MaxRequests: 1, MaxRequestBytes: 4096, MaxResponseBytes: 4096, MaxOutputTokens: 32, MaxCostUSD: 1, MaxRequestCostUSD: 0.25, Timeout: time.Minute}
	token, err := g.Authorize(intent, gateway.Route{Provider: "opencode-go", Model: "deepseek-v4.1-flash", Path: "/v1/chat/completions"}, limits, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	return gatewayFaultFixture{l: l, db: db, g: g, token: token, intent: intent, upstream: &count}
}

func serveGatewayRequest(g *gateway.Gateway, token, intent, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Vibe-Intent", intent)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, req)
	return rec
}

func TestFaultInjectionGatewayQuotaAndMidStreamResetStayUnknown(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	// Explicit 429 quota refusal before headers: remains unknown, reservation
	// kept, request expected, authorization uncertain, no replay/extra send.
	f := newGatewayFaultFixture(t, clock, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = fmt.Fprint(w, `{"error":{"type":"GoUsageLimitError","code":"GoUsageLimitError","message":"Weekly usage limit reached"}}`)
	})
	rec := serveGatewayRequest(f.g, f.token, f.intent, `{"model":"deepseek-v4.1-flash","stream":false,"max_tokens":8}`)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("quota refusal response = %d", rec.Code)
	}
	if atomic.LoadInt32(f.upstream) != 1 {
		t.Fatalf("upstream sends = %d, want 1", atomic.LoadInt32(f.upstream))
	}
	snap, err := f.l.Snapshot(ctx, "iso")
	if err != nil || snap.Usage.Unknown != 1 || snap.Usage.Observed != 0 || snap.Usage.ReservedUSD != 0.25 || snap.Calls[0].State != CallUnknown {
		t.Fatalf("quota refusal accounting: %+v err=%v", snap.Usage, err)
	}
	var reqState, authState string
	if err := f.db.QueryRowContext(ctx, `SELECT state FROM gateway_requests WHERE intent_id=?`, f.intent).Scan(&reqState); err != nil || reqState != "expected" {
		t.Fatalf("gateway request state = %q err=%v", reqState, err)
	}
	if err := f.g.Revoke(f.intent); !errors.Is(err, gateway.ErrUpstreamUncertain) {
		t.Fatalf("revoke did not report uncertainty: %v", err)
	}
	if err := f.db.QueryRowContext(ctx, `SELECT state FROM gateway_authorizations WHERE intent_id=?`, f.intent).Scan(&authState); err != nil || authState != "uncertain" {
		t.Fatalf("authorization state = %q err=%v", authState, err)
	}
	if err := f.l.ReserveCall(ctx, "iso", "run-1", "call-after", "model", 0.01); !errors.Is(err, ErrCostUnknown) && !errors.Is(err, ErrRunNotRunning) {
		t.Fatalf("replay reservation accepted: %v", err)
	}
	if err := f.l.CompleteRun(ctx, "iso", "run-1", RunCompleted); !errors.Is(err, ErrCostUnknown) {
		t.Fatalf("false completion after quota refusal: %v", err)
	}
	if diag := gateway.ClassifyProviderRefusal(http.StatusTooManyRequests, []byte(`{"error":{"type":"GoUsageLimitError"}}`)); diag.Class != gateway.RefusalQuotaExhausted || diag.ReplayAllowed {
		t.Fatalf("diagnostic mismatch: %+v", diag)
	}

	// Mid-stream reset after partial SSE without terminal usage: unknown, no
	// observed cost, reservation kept, no replay/extra send.
	f2 := newGatewayFaultFixture(t, clock, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprint(w, "data: {\"id\":\"x\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"partial\"},\"finish_reason\":null}]}\n\n")
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
		if hj, ok := w.(http.Hijacker); ok {
			if conn, _, err := hj.Hijack(); err == nil {
				_ = conn.Close()
			}
		}
	})
	rec2 := serveGatewayRequest(f2.g, f2.token, f2.intent, `{"model":"deepseek-v4.1-flash","stream":true,"max_tokens":8}`)
	if rec2.Code != http.StatusOK {
		t.Fatalf("mid-stream headers = %d", rec2.Code)
	}
	if atomic.LoadInt32(f2.upstream) != 1 {
		t.Fatalf("mid-stream upstream sends = %d, want 1", atomic.LoadInt32(f2.upstream))
	}
	snap2, err := f2.l.Snapshot(ctx, "iso")
	if err != nil || snap2.Usage.Unknown != 1 || snap2.Usage.Observed != 0 || snap2.Usage.ReservedUSD != 0.25 {
		t.Fatalf("mid-stream reset accounting: %+v err=%v", snap2.Usage, err)
	}
	if err := f2.g.Revoke(f2.intent); !errors.Is(err, gateway.ErrUpstreamUncertain) {
		t.Fatalf("mid-stream revoke did not report uncertainty: %v", err)
	}
	rec3 := serveGatewayRequest(f2.g, f2.token, f2.intent, `{"model":"deepseek-v4.1-flash","stream":true,"max_tokens":8}`)
	if rec3.Code == http.StatusOK || atomic.LoadInt32(f2.upstream) != 1 {
		t.Fatalf("mid-stream replay reached upstream: code=%d sends=%d", rec3.Code, atomic.LoadInt32(f2.upstream))
	}
	if err := f2.l.CompleteRun(ctx, "iso", "run-1", RunCompleted); !errors.Is(err, ErrCostUnknown) {
		t.Fatalf("false completion after mid-stream reset: %v", err)
	}
}

func TestFaultInjectionGatewayTerminalUsageSettlesOnce(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	f := newGatewayFaultFixture(t, clock, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"id":"probe","object":"chat.completion","model":"deepseek-v4.1-flash","choices":[{"index":0,"finish_reason":"stop","message":{"role":"assistant","content":"OK"}}],"usage":{"prompt_tokens":35,"completion_tokens":8,"cost":0,"opencode":{"billing_source":"go","list_cost":0.00001,"allowance":0.000006,"tokens":{"input":35,"output":8}}}}`)
	})
	rec := serveGatewayRequest(f.g, f.token, f.intent, `{"model":"deepseek-v4.1-flash","stream":false,"max_tokens":8}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("terminal response = %d %s", rec.Code, rec.Body.String())
	}
	if atomic.LoadInt32(f.upstream) != 1 {
		t.Fatalf("upstream sends = %d", atomic.LoadInt32(f.upstream))
	}
	snap, err := f.l.Snapshot(ctx, "iso")
	if err != nil || snap.Usage.Observed != 1 || snap.Usage.Unknown != 0 || snap.Usage.ReservedUSD != 0 || snap.Usage.CostUSD <= 0 {
		t.Fatalf("terminal settlement: %+v err=%v", snap.Usage, err)
	}
	callID := snap.Calls[0].CallID
	cost := snap.Usage.CostUSD
	if err := f.l.ObserveCall(ctx, "iso", "run-1", callID, Usage{CostUSD: &cost, BillingSource: "go"}); !errors.Is(err, ErrCallObserved) {
		t.Fatalf("duplicate terminal settlement accepted: %v", err)
	}
	snap2, _ := f.l.Snapshot(ctx, "iso")
	if snap2.Usage.CostUSD != snap.Usage.CostUSD || snap2.Usage.Observed != 1 {
		t.Fatalf("double charge after duplicate event: %+v", snap2.Usage)
	}
	if err := f.l.CompleteRun(ctx, "iso", "run-1", RunCompleted); err != nil {
		t.Fatalf("completion after terminal settlement refused: %v", err)
	}
	if rec2 := serveGatewayRequest(f.g, f.token, f.intent, `{"model":"deepseek-v4.1-flash","stream":false,"max_tokens":8}`); rec2.Code == http.StatusOK || atomic.LoadInt32(f.upstream) != 1 {
		t.Fatalf("request-cap replay reached upstream: code=%d sends=%d", rec2.Code, atomic.LoadInt32(f.upstream))
	}
}
