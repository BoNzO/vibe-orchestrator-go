package campaign

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
)

func TestUSDProbeAttributionThroughGatewayAndCampaign(t *testing.T) {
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
		_, _ = fmt.Fprint(w, `{"id":"probe","object":"chat.completion","model":"deepseek-v4.1-flash","choices":[{"index":0,"finish_reason":"length","message":{"role":"assistant","content":"OK"}}],"usage":{"prompt_tokens":35,"completion_tokens":8,"cost":0,"opencode":{"billing_source":"go","list_cost":1.005e-05,"allowance":6.03e-06,"tokens":{"input":35,"output":8,"reasoning":6,"cache_read":0,"cache_write_5m":0,"cache_write_1h":0}}}}`)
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
	limits := gateway.Limits{MaxRequests: 1, MaxRequestBytes: 4096, MaxResponseBytes: 4096, MaxOutputTokens: 32, MaxCostUSD: 1, MaxRequestCostUSD: 0.01, Timeout: time.Minute}
	token, err := g.Authorize("intent-a", gateway.Route{Provider: "opencode-go", Model: "deepseek-v4.1-flash", Path: "/v1/chat/completions"}, limits, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"deepseek-v4.1-flash","stream":false,"max_tokens":8}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Vibe-Intent", "intent-a")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("probe replay failed: %d %s", rec.Code, rec.Body.String())
	}
	snap, err := l.Snapshot(ctx, "m5")
	if err != nil {
		t.Fatal(err)
	}
	if snap.Usage.CostUSD != 0.00001005 || snap.Usage.AllowanceUSD != 0.00000603 || snap.Usage.Unknown != 0 || snap.Usage.Provenance != ProvenanceMeasured {
		t.Fatalf("campaign attribution: %+v", snap.Usage)
	}
	if len(snap.Calls) != 1 || snap.Calls[0].RunID != "run-a" || snap.Calls[0].CostUSD == nil || *snap.Calls[0].CostUSD != 0.00001005 || snap.Calls[0].InputTokens != 35 || snap.Calls[0].OutputTokens != 8 {
		t.Fatalf("call attribution: %+v", snap.Calls)
	}
	if snap.Runs[0].Usage.CostUSD != 0.00001005 || snap.Arms[0].Usage.CostUSD != 0.00001005 {
		t.Fatalf("run/arm attribution: %+v %+v", snap.Runs[0].Usage, snap.Arms[0].Usage)
	}
}
