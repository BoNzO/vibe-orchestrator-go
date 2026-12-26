package campaign

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
)

const failCampaignObserveTrigger = `CREATE TRIGGER campaign_calls_fail_observe BEFORE UPDATE ON campaign_calls BEGIN SELECT RAISE(ABORT, 'database or disk is full'); END;`

func TestCampaignObserveWriteFailurePreservesExpectedReservation(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, db := openLedgerWithClock(t, clock)
	cfg := testConfig(clock)
	cfg.Slots = cfg.Slots[:1]
	mustStart(t, l, cfg)
	mustAdmit(t, l, "m5", 1, "run-a")
	mustReserve(t, l, "m5", "run-a", "call-1", "model", 0.25)
	if _, err := db.ExecContext(ctx, failCampaignObserveTrigger); err != nil {
		t.Fatal(err)
	}
	cost := 0.1
	if err := l.ObserveCall(ctx, "m5", "run-a", "call-1", Usage{CostUSD: &cost, Provenance: ProvenanceMeasured}); err == nil || !strings.Contains(err.Error(), "database or disk is full") {
		t.Fatalf("write failure not reported: %v", err)
	}
	if err := l.ObserveCall(ctx, "m5", "run-a", "call-1", Usage{}); err == nil {
		t.Fatal("unknown observation succeeded during write failure")
	}
	snap, err := l.Snapshot(ctx, "m5")
	if err != nil {
		t.Fatal(err)
	}
	if snap.Usage.Calls != 1 || snap.Usage.Expected != 1 || snap.Usage.Observed != 0 || snap.Usage.Unknown != 0 || snap.Usage.ReservedUSD != 0.25 || snap.Usage.CostUSD != 0 || snap.Calls[0].State != CallExpected || snap.Calls[0].ReservedUSD != 0.25 {
		t.Fatalf("write failure lost expected call or reservation: %+v calls=%+v", snap.Usage, snap.Calls)
	}
	if err := l.CompleteRun(ctx, "m5", "run-a", RunCompleted); !errors.Is(err, ErrCallPending) {
		t.Fatalf("expected call no longer blocked completion: %v", err)
	}
	if _, err := db.ExecContext(ctx, `DROP TRIGGER campaign_calls_fail_observe`); err != nil {
		t.Fatal(err)
	}
	if err := l.ObserveCall(ctx, "m5", "run-a", "call-1", Usage{}); err != nil {
		t.Fatal(err)
	}
	snap, err = l.Snapshot(ctx, "m5")
	if err != nil {
		t.Fatal(err)
	}
	if snap.Usage.Unknown != 1 || snap.Usage.Expected != 0 || snap.Usage.ReservedUSD != 0.25 || snap.Calls[0].ReservedUSD != 0.25 {
		t.Fatalf("unknown observation lost reservation: %+v calls=%+v", snap.Usage, snap.Calls)
	}
	if err := l.CompleteRun(ctx, "m5", "run-a", RunCompleted); !errors.Is(err, ErrCostUnknown) {
		t.Fatalf("unknown call lost blocking state: %v", err)
	}
	installSimulatedAuthority(l)
	claim := signedClaim(t, l, "m5", "run-a", "", "call-1", "opencode-go", 0.1, strings.Repeat("b", 64), clock.t)
	if err := l.ReconcileCall(ctx, "m5", "run-a", "call-1", claim); err != nil {
		t.Fatal(err)
	}
	if err := l.CompleteRun(ctx, "m5", "run-a", RunCompleted); err != nil {
		t.Fatalf("complete after authoritative reconciliation: %v", err)
	}
}

func TestGatewayObserveWriteFailurePreservesExpectedReservation(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, db := openLedgerWithClock(t, clock)
	cfg := testConfig(clock)
	cfg.Slots = cfg.Slots[:1]
	mustStart(t, l, cfg)
	mustAdmit(t, l, "m5", 1, "run-a")
	if err := db.CreateRun(ctx, db, "run-a", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "intent-a", "run-a", t.TempDir()); err != nil {
		t.Fatal(err)
	}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"id":"probe","object":"chat.completion","model":"deepseek-v4.1-flash","choices":[{"index":0,"finish_reason":"stop","message":{"role":"assistant","content":"OK"}}],"usage":{"prompt_tokens":35,"completion_tokens":8,"cost":0,"opencode":{"billing_source":"go","list_cost":1.005e-05,"allowance":6.03e-06,"tokens":{"input":35,"output":8}}}}`)
	}))
	defer upstream.Close()
	g, err := gateway.New(upstream.URL, []byte("probe-key"), upstream.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	guard, err := l.GatewayGuard("m5")
	if err != nil {
		t.Fatal(err)
	}
	g.SetCampaignGuard(guard)
	limits := gateway.Limits{MaxRequests: 1, MaxRequestBytes: 4096, MaxResponseBytes: 4096, MaxOutputTokens: 32, MaxCostUSD: 1, MaxRequestCostUSD: 0.25, Timeout: time.Minute}
	token, err := g.Authorize("intent-a", gateway.Route{Provider: "opencode-go", Model: "deepseek-v4.1-flash", Path: "/v1/chat/completions"}, limits, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, failCampaignObserveTrigger); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"deepseek-v4.1-flash","stream":false,"max_tokens":8}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Vibe-Intent", "intent-a")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("write failure response: %d %s", rec.Code, rec.Body.String())
	}
	snap, err := l.Snapshot(ctx, "m5")
	if err != nil {
		t.Fatal(err)
	}
	if snap.Usage.Calls != 1 || snap.Usage.Expected != 1 || snap.Usage.Unknown != 0 || snap.Usage.ReservedUSD != 0.25 || snap.Calls[0].State != CallExpected {
		t.Fatalf("gateway write failure lost expected call/reservation: %+v calls=%+v", snap.Usage, snap.Calls)
	}
}
