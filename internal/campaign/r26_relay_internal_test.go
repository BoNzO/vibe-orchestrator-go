package campaign

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
)

func TestR26ReservationDenialThroughRelay(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 29, 8, 12, 44, 0, time.UTC)}
	l, db := openLedgerWithClock(t, clock)
	cfg := testConfig(clock)
	cfg.GlobalCapUSD, cfg.PerRunCapUSD = 5, 1
	cfg.Slots = cfg.Slots[:1]
	mustStart(t, l, cfg)
	mustAdmit(t, l, "m5", 1, "run-a")
	if err := db.CreateRun(ctx, db, "run-a", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "intent-a", "run-a", t.TempDir()); err != nil {
		t.Fatal(err)
	}
	guard, err := l.GatewayGuard("m5")
	if err != nil {
		t.Fatal(err)
	}
	const bound = 0.557056
	cost := 0.48338829
	mustReserve(t, l, "m5", "run-a", "previous", "model", bound)
	if err := l.ObserveCall(ctx, "m5", "run-a", "previous", Usage{CostUSD: &cost}); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { calls.Add(1); w.WriteHeader(500) }))
	defer provider.Close()
	g, err := gateway.New(provider.URL, []byte("fixture-key"), provider.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	g.SetCampaignGuard(guard)
	const path = "/openai/v1/chat/completions"
	token, err := g.Authorize("intent-a", gateway.Route{Provider: "opencode-go", Model: "claude-haiku-5-5", Path: path}, gateway.Limits{MaxRequests: 100, MaxRequestBytes: 327680, MaxResponseBytes: 1 << 20, MaxOutputTokens: 8192, MaxCostUSD: 1, MaxRequestCostUSD: bound, Timeout: time.Minute}, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	listener := httptest.NewServer(g)
	defer listener.Close()
	relay, err := gateway.NewFixedRelayForIntent(listener.URL, listener.Client().Transport, "intent-a")
	if err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{"campaign_budget_exhausted", "request_denied"} {
		req := httptest.NewRequest("POST", path, strings.NewReader(`{"model":"claude-haiku-5-5","stream":true,"max_tokens":8192}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		relay.ServeHTTP(rec, req)
		var got struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		if rec.Code != 403 || rec.Header().Get("Content-Type") != "application/json" || json.Unmarshal(rec.Body.Bytes(), &got) != nil || got.Error.Code != code || strings.Contains(rec.Body.String(), token) {
			t.Fatalf("want 403 %s, got %d %q", code, rec.Code, rec.Body.String())
		}
	}
	snap, err := l.Snapshot(ctx, "m5")
	if err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 0 || len(snap.Calls) != 1 || snap.Usage.CostUSD != cost || snap.Usage.ReservedUSD != 0 || snap.Usage.Unknown != 0 {
		t.Fatal("denial changed provider or accounting state")
	}
	mustReserve(t, l, "m5", "run-a", "fits", "model", 1-cost)
}
