package gateway

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func TestTrustedUpstreamAndPublicDNS(t *testing.T) {
	if _, err := New("https://opencode.ai/inference/go", []byte("fixture-key"), nil); err == nil {
		t.Fatal("production gateway accepted volatile accounting")
	}
	if _, err := New("https://opencode.ai/inference/go", []byte("fixture-key"), http.DefaultTransport); err == nil {
		t.Fatal("production upstream accepted a caller-supplied transport")
	}
	for _, url := range []string{"http://opencode.ai/inference/go", "https://example.com/inference/go", "https://opencode.ai/inference/go?to=elsewhere", "https://user@opencode.ai/inference/go"} {
		if _, err := New(url, []byte("fixture-key"), nil); err == nil {
			t.Fatalf("untrusted upstream accepted: %s", url)
		}
	}
	if _, err := dialPublic(context.Background(), "tcp", "127.0.0.1:80"); err == nil {
		t.Fatal("loopback DNS accepted")
	}
	if _, err := dialPublic(context.Background(), "tcp", "bad-address"); err == nil {
		t.Fatal("invalid upstream address accepted")
	}
	for _, ip := range []string{"127.0.0.1", "10.0.0.1", "169.254.169.254", "100.64.0.1", "::1"} {
		if publicIP(netip.MustParseAddr(ip)) {
			t.Fatalf("nonpublic IP accepted: %s", ip)
		}
	}
	if !publicIP(netip.MustParseAddr("1.1.1.1")) {
		t.Fatal("public IP rejected")
	}
}

func TestParseChatUsage(t *testing.T) {
	stream := []byte("data: {\"choices\":[],\"usage\":{\"prompt_tokens\":2,\"completion_tokens\":3,\"cost\":0.01,\"opencode\":{\"billing_source\":\"balance\"}}}\n\ndata: [DONE]\n\n")
	usage, err := parseUsage(stream, "/openai/v1/chat/completions")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if usage.MonetaryCostUSD != 0.01 {
		t.Fatalf("usage: %+v", usage)
	}
}

func TestUsageRejectsUnknownBillingAndNonFiniteCost(t *testing.T) {
	in, out, cost := int64(1), int64(2), 0.01
	usage := usageRecord{InputTokens: &in, OutputTokens: &out, Cost: &cost}
	usage.OpenCode.BillingSource = "byok"
	if _, err := usage.summary(); err == nil {
		t.Fatal("unapproved billing source accepted")
	}
	usage.OpenCode.BillingSource = "balance"
	if got, err := usage.summary(); err != nil || got.MonetaryCostUSD != cost || got.AllowanceUSD != 0 {
		t.Fatalf("monetary usage not distinguished: %+v %v", got, err)
	}
}

func TestUsageProbeReadsOfficialMeters(t *testing.T) {
	var gotAuth, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth, gotPath = r.Header.Get("Authorization"), r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"usage":{"rolling":{"status":"ok","percent":10,"resetsAt":"2030-01-01T00:00:00Z"},"weekly":{"status":"ok","percent":20,"resetsAt":"2030-01-06T00:00:00Z"},"monthly":{"status":"ok","percent":30,"resetsAt":"2030-02-01T00:00:00Z"}}}`))
	}))
	defer srv.Close()
	if _, err := NewDurable(srv.URL, []byte("probe-key"), srv.Client().Transport, nil); err == nil {
		t.Fatal("durable gateway accepted a nil journal")
	}
	g, err := New(srv.URL, []byte("probe-key"), srv.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	status, err := g.ProbeUsage(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer probe-key" || gotPath != "/v1/usage" || !status.Ready() || status.Monthly.Percent != 30 {
		t.Fatalf("probe mismatch: auth=%q path=%q status=%+v", gotAuth, gotPath, status)
	}
}

func TestUsageProbeRefusesRateLimitedOrInvalid(t *testing.T) {
	for _, body := range []string{
		`{"usage":{"rolling":{"status":"rate-limited","percent":100,"resetsAt":"x"},"weekly":{"status":"ok","percent":0,"resetsAt":"y"},"monthly":{"status":"ok","percent":0,"resetsAt":"z"}}}`,
		`{"usage":{"rolling":{"status":"ok","percent":0},"weekly":{"status":"ok","percent":0,"resetsAt":"y"},"monthly":{"status":"ok","percent":0,"resetsAt":"z"}}}`,
		`not-json`,
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(body))
		}))
		g, err := New(srv.URL, []byte("probe-key"), srv.Client().Transport)
		if err != nil {
			srv.Close()
			t.Fatal(err)
		}
		status, err := g.ProbeUsage(context.Background())
		srv.Close()
		if err == nil && status.Ready() {
			t.Fatalf("invalid or rate-limited meter accepted: %s", body)
		}
	}
}

func TestAdmitStopsAtObservedCostCap(t *testing.T) {
	g, err := New("http://127.0.0.1:1", []byte("cap-key"), http.DefaultTransport)
	if err != nil {
		t.Fatal(err)
	}
	limits := Limits{MaxRequests: 4, MaxRequestBytes: 1024, MaxResponseBytes: 1024, MaxOutputTokens: 32, MaxCostUSD: 0.01, Timeout: time.Minute}
	token, err := g.Authorize("intent-cap", Route{Provider: "opencode-go", Model: "m", Path: "/v1/chat/completions"}, limits, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	g.mu.Lock()
	g.byIntent["intent-cap"].usage.MonetaryCostUSD = 0.01
	g.mu.Unlock()
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"m","stream":false,"max_tokens":8}`))
	req.Header.Set("X-Vibe-Intent", "intent-cap")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	if _, _, _, status := g.admit(req); status != http.StatusForbidden {
		t.Fatalf("cost cap not enforced: status=%d", status)
	}
}

func TestStrictRequestRejectsCostMultiplyingFields(t *testing.T) {
	path := "/v1/chat/completions"
	if !validBody([]byte(`{"model":"m","stream":true,"max_tokens":8}`), "m", path, 32, true) {
		t.Fatal("baseline real request rejected")
	}
	for _, extra := range []string{`"n":2`, `"best_of":2`, `"num_choices":3`, `"reasoning_effort":"medium"`, `"reasoning_effort":"high"`, `"thinking":true`} {
		body := []byte(`{"model":"m","stream":true,"max_tokens":8,` + extra + `}`)
		if validBody(body, "m", path, 32, true) {
			t.Fatalf("strict profile accepted cost-multiplying field %s", extra)
		}
		if !validBody(body, "m", path, 32, false) {
			t.Fatalf("mock profile unexpectedly rejected %s", extra)
		}
	}
}

func gatewayBillingFixture(t *testing.T, run, intent, source string) (*Gateway, *storage.DB, string) {
	t.Helper()
	ctx := context.Background()
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, run, "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	i, err := db.PrepareExecutionIntent(ctx, intent, run, filepath.Join(t.TempDir(), "ws"))
	if err != nil {
		t.Fatal(err)
	}
	i, err = db.RecordIntentCheckpoint(ctx, intent, i.Revision, "refs/vibe/checkpoints/"+run+"/"+intent, strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, intent, i.Revision); err != nil {
		t.Fatal(err)
	}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"object":"chat.completion","usage":{"prompt_tokens":4,"completion_tokens":2,"cost":0.0001,"opencode":{"billing_source":%q,"list_cost":0.0001,"allowance":0.001}}}`, source)
	}))
	t.Cleanup(upstream.Close)
	g, err := NewDurable(upstream.URL, []byte("provider-key"), upstream.Client().Transport, db)
	if err != nil {
		t.Fatal(err)
	}
	limits := Limits{MaxRequests: 2, MaxRequestBytes: 4096, MaxResponseBytes: 4096, MaxOutputTokens: 32, Timeout: time.Minute, StrictRequest: true, RequireIncludedAllowance: true}
	token, err := g.Authorize(intent, Route{Provider: "opencode-go", Model: "m", Path: "/v1/chat/completions"}, limits, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	return g, db, token
}

func TestBillingOutsideIncludedAllowanceBlocksAndQuarantines(t *testing.T) {
	g, db, token := gatewayBillingFixture(t, "run-balance", "intent-balance", "balance")
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"m","stream":false,"max_tokens":8}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Vibe-Intent", "intent-balance")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("balance source not refused: %d", rec.Code)
	}
	if _, err := g.Summary("intent-balance"); err == nil {
		t.Fatal("run with a balance source reported success")
	}
	var observed, incidents int
	ctx := context.Background()
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM gateway_requests WHERE intent_id='intent-balance' AND state='observed'`).Scan(&observed); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM execution_incidents WHERE intent_id='intent-balance' AND status='open' AND code='billing_source_incompatible'`).Scan(&incidents); err != nil {
		t.Fatal(err)
	}
	if observed != 1 || incidents != 1 {
		t.Fatalf("usage/incident not durable: observed=%d incidents=%d", observed, incidents)
	}
}

func TestBillingIncludedAllowanceCompletes(t *testing.T) {
	g, db, token := gatewayBillingFixture(t, "run-go", "intent-go", "go")
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"m","stream":false,"max_tokens":8}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Vibe-Intent", "intent-go")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("included allowance refused: %d %s", rec.Code, rec.Body.String())
	}
	if usage, err := g.Summary("intent-go"); err != nil || usage.BillingSource != "go" {
		t.Fatalf("included allowance accounting: %+v %v", usage, err)
	}
	var incidents int
	if err := db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM execution_incidents WHERE intent_id='intent-go'`).Scan(&incidents); err != nil || incidents != 0 {
		t.Fatalf("unexpected incident: %d %v", incidents, err)
	}
}

func TestGatewayOverLimitResponseLeavesUnknownRequestUncertain(t *testing.T) {
	ctx := context.Background()
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	const run, intent = "run-over", "intent-over"
	if err := db.CreateRun(ctx, db, run, "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	prepared, err := db.PrepareExecutionIntent(ctx, intent, run, filepath.Join(t.TempDir(), "ws"))
	if err != nil {
		t.Fatal(err)
	}
	checked, err := db.RecordIntentCheckpoint(ctx, intent, prepared.Revision, "refs/vibe/checkpoints/"+run+"/"+intent, strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, intent, checked.Revision); err != nil {
		t.Fatal(err)
	}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		// A normalized block larger than the frozen explicit response cap.
		_, _ = fmt.Fprintf(w, "data: {\"id\":\"x\",\"choices\":[{\"index\":0,\"delta\":{\"content\":%q},\"finish_reason\":null}]}\n\n", strings.Repeat("x", 600))
	}))
	t.Cleanup(upstream.Close)
	g, err := NewDurable(upstream.URL, []byte("provider-key"), upstream.Client().Transport, db)
	if err != nil {
		t.Fatal(err)
	}
	guard := &fakeCampaignGuard{nextCallID: "call-over"}
	g.SetCampaignGuard(guard)
	limits := Limits{MaxRequests: 2, MaxRequestBytes: 4096, MaxResponseBytes: 256, MaxOutputTokens: 32, MaxCostUSD: 1, MaxRequestCostUSD: 0.1, Timeout: time.Minute, StrictRequest: true}
	token, err := g.Authorize(intent, Route{Provider: "opencode-go", Model: "m", Path: "/v1/chat/completions"}, limits, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"m","stream":true,"max_tokens":8}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Vibe-Intent", intent)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("stream headers were not committed before the cap: %d", rec.Code)
	}
	// The provider request was submitted and its final usage is unknown: the
	// deferred request stays expected, the campaign call becomes unknown with
	// its reservation, and no monetary cost is fabricated.
	if len(guard.unknown) != 1 || guard.unknown[0] != intent+":call-over" || len(guard.observe) != 0 {
		t.Fatalf("over-limit response accounting wrong: unknown=%v observe=%v", guard.unknown, guard.observe)
	}
	if _, err := g.Summary(intent); !errors.Is(err, ErrAccountingUnavailable) {
		t.Fatalf("over-limit response reported available accounting: %v", err)
	}
	var observed, expected, monetary int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(monetary_cost_usd),0) FROM gateway_requests WHERE intent_id=? AND state='observed'`, intent).Scan(&observed, &monetary); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM gateway_requests WHERE intent_id=? AND state='expected'`, intent).Scan(&expected); err != nil {
		t.Fatal(err)
	}
	if observed != 0 || expected != 1 || monetary != 0 {
		t.Fatalf("over-limit response left observed=%d expected=%d cost=%d", observed, expected, monetary)
	}
	if err := g.Revoke(intent); !errors.Is(err, ErrUpstreamUncertain) {
		t.Fatalf("revoking the unknown over-limit request did not stay uncertain: %v", err)
	}
	var state string
	if err := db.QueryRowContext(ctx, `SELECT state FROM gateway_authorizations WHERE intent_id=?`, intent).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != "uncertain" {
		t.Fatalf("authorization state = %q, want uncertain", state)
	}
}

func durableArmCGatewayFixture(t *testing.T, run, intent string, upstreamHandler http.HandlerFunc) (*Gateway, *storage.DB, string, *fakeCampaignGuard) {
	t.Helper()
	ctx := context.Background()
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, run, "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	prepared, err := db.PrepareExecutionIntent(ctx, intent, run, filepath.Join(t.TempDir(), "ws"))
	if err != nil {
		t.Fatal(err)
	}
	checked, err := db.RecordIntentCheckpoint(ctx, intent, prepared.Revision, "refs/vibe/checkpoints/"+run+"/"+intent, strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, intent, checked.Revision); err != nil {
		t.Fatal(err)
	}
	upstream := httptest.NewServer(upstreamHandler)
	t.Cleanup(upstream.Close)
	g, err := NewDurable(upstream.URL, []byte("provider-key"), upstream.Client().Transport, db)
	if err != nil {
		t.Fatal(err)
	}
	guard := &fakeCampaignGuard{nextCallID: "call-" + intent}
	g.SetCampaignGuard(guard)
	limits := Limits{
		MaxRequests: 2, MaxRequestBytes: 1 << 20, MaxResponseBytes: 1 << 20,
		MaxOutputTokens: 8192, MaxCostUSD: 3.21, MaxRequestCostUSD: 0.557056,
		Timeout: time.Minute, StrictRequest: true, RequireIncludedAllowance: true,
	}
	token, err := g.Authorize(intent, Route{Provider: "opencode-go", Model: "m", Path: "/v1/chat/completions"}, limits, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	return g, db, token, guard
}

func chatArmCRequest(t *testing.T, g *Gateway, token, intent string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"m","stream":true,"max_tokens":8}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Vibe-Intent", intent)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, req)
	return rec
}

func TestGatewayArmCResponseUnderCeilingAccountsFinalUsage(t *testing.T) {
	ctx := context.Background()
	const run, intent = "run-under", "intent-under"
	g, db, token, guard := durableArmCGatewayFixture(t, run, intent, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		// Larger than the old 512 KiB ceiling, below the new 1 MiB normalized cap.
		_, _ = fmt.Fprintf(w, "data: {\"id\":\"x\",\"choices\":[{\"index\":0,\"delta\":{\"content\":%q},\"finish_reason\":null}]}\n\n", strings.Repeat("x", 600<<10))
		_, _ = io.WriteString(w, "data: {\"id\":\"x\",\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}],\"usage\":{\"prompt_tokens\":2,\"completion_tokens\":3,\"cost\":0.0001,\"opencode\":{\"billing_source\":\"go\",\"list_cost\":0.0001,\"allowance\":0.001}}}\n\n")
		_, _ = io.WriteString(w, "data: [DONE]\n\n")
	})
	rec := chatArmCRequest(t, g, token, intent)
	if rec.Code != http.StatusOK || len(rec.Body.Bytes()) <= 512<<10 || !strings.Contains(rec.Body.String(), "[DONE]") {
		t.Fatalf("under-ceiling stream failed: code=%d bytes=%d", rec.Code, len(rec.Body.Bytes()))
	}
	if len(guard.observe) != 1 || len(guard.unknown) != 0 || guard.observe[0].InputTokens != 2 || guard.observe[0].OutputTokens != 3 {
		t.Fatalf("under-ceiling accounting wrong: observe=%+v unknown=%v", guard.observe, guard.unknown)
	}
	if len(guard.reserveCalls) != 1 || guard.reserveCalls[0] != intent+":m:0.557056" {
		t.Fatalf("under-ceiling reservation did not use the new worst-case bound: %v", guard.reserveCalls)
	}
	usage, err := g.Summary(intent)
	if err != nil || usage.Requests != 1 || usage.InputTokens != 2 || usage.OutputTokens != 3 || usage.MonetaryCostUSD != 0.0001 || usage.BillingSource != "go" {
		t.Fatalf("under-ceiling summary = %+v err=%v", usage, err)
	}
	var observed, expected int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM gateway_requests WHERE intent_id=? AND state='observed'`, intent).Scan(&observed); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM gateway_requests WHERE intent_id=? AND state='expected'`, intent).Scan(&expected); err != nil {
		t.Fatal(err)
	}
	if observed != 1 || expected != 0 {
		t.Fatalf("under-ceiling ledger observed=%d expected=%d", observed, expected)
	}
	if err := g.Revoke(intent); err != nil {
		t.Fatalf("under-ceiling revoke = %v", err)
	}
}

func TestGatewayArmCOverCeilingLeavesUnknownWithReservation(t *testing.T) {
	ctx := context.Background()
	const run, intent = "run-over-armc", "intent-over-armc"
	g, db, token, guard := durableArmCGatewayFixture(t, run, intent, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprintf(w, "data: {\"id\":\"x\",\"choices\":[{\"index\":0,\"delta\":{\"content\":%q},\"finish_reason\":null}]}\n\n", strings.Repeat("x", (1<<20)+128))
	})
	rec := chatArmCRequest(t, g, token, intent)
	if rec.Code != http.StatusOK {
		t.Fatalf("stream headers were not committed before the cap: %d", rec.Code)
	}
	if len(guard.unknown) != 1 || guard.unknown[0] != intent+":call-"+intent || len(guard.observe) != 0 {
		t.Fatalf("over-ceiling accounting wrong: unknown=%v observe=%v", guard.unknown, guard.observe)
	}
	if len(guard.reserveCalls) != 1 || guard.reserveCalls[0] != intent+":m:0.557056" {
		t.Fatalf("over-ceiling reservation did not use the new worst-case bound: %v", guard.reserveCalls)
	}
	if _, err := g.Summary(intent); !errors.Is(err, ErrAccountingUnavailable) {
		t.Fatalf("over-ceiling response reported available accounting: %v", err)
	}
	var observed, expected, monetary int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(monetary_cost_usd),0) FROM gateway_requests WHERE intent_id=? AND state='observed'`, intent).Scan(&observed, &monetary); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM gateway_requests WHERE intent_id=? AND state='expected'`, intent).Scan(&expected); err != nil {
		t.Fatal(err)
	}
	if observed != 0 || expected != 1 || monetary != 0 {
		t.Fatalf("over-ceiling response left observed=%d expected=%d cost=%d", observed, expected, monetary)
	}
	if err := g.Revoke(intent); !errors.Is(err, ErrUpstreamUncertain) {
		t.Fatalf("revoking over-ceiling request did not stay uncertain: %v", err)
	}
	var state string
	if err := db.QueryRowContext(ctx, `SELECT state FROM gateway_authorizations WHERE intent_id=?`, intent).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != "uncertain" {
		t.Fatalf("authorization state = %q, want uncertain", state)
	}
}

func TestCopyChatBoundedKeepsRawAndNormalizedCeilingsSeparate(t *testing.T) {
	block := []byte("data: {\"choices\":[{\"delta\":{},\"finish_reason\":null}],\"usage\":{\"prompt_tokens\":1}}\n\n")
	stream := bytes.Repeat(block, 4)
	rawRec := httptest.NewRecorder()
	if _, err := copyChatBoundedWithRawLimit(rawRec, bytes.NewReader(stream), 1<<20, int64(len(block)+1), nil); err == nil || !strings.Contains(err.Error(), "response limit: raw=") {
		t.Fatalf("raw ceiling was not enforced independently: %v", err)
	}
	normRec := httptest.NewRecorder()
	if _, err := copyChatBoundedWithRawLimit(normRec, bytes.NewReader(stream), 8, 1<<20, nil); err == nil || !strings.Contains(err.Error(), "response limit: normalized=") {
		t.Fatalf("normalized ceiling was not enforced independently: %v", err)
	}
}

func TestCloseWipesCredentialAndGrants(t *testing.T) {
	g, err := New("http://127.0.0.1:1", []byte("provider-secret"), http.DefaultTransport)
	if err != nil {
		t.Fatal(err)
	}
	limits := Limits{MaxRequests: 1, MaxRequestBytes: 64, MaxResponseBytes: 64, MaxOutputTokens: 8, Timeout: time.Minute}
	if _, err := g.Authorize("intent-close", Route{Provider: "opencode-go", Model: "m", Path: "/v1/chat/completions"}, limits, time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	g.Close()
	if len(g.secret) != 0 || len(g.byIntent) != 0 || len(g.byToken) != 0 {
		t.Fatalf("close left gateway state: secret=%d intents=%d tokens=%d", len(g.secret), len(g.byIntent), len(g.byToken))
	}
}

func TestGatewaySessionAuthority(t *testing.T) {
	run := func(require bool, workerSession string) string {
		var got string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got = r.Header.Get("X-Opencode-Session")
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"object":"chat.completion","usage":{"prompt_tokens":1,"completion_tokens":1,"cost":0,"opencode":{"billing_source":"go","list_cost":0,"allowance":0.001}}}`))
		}))
		defer srv.Close()
		g, err := New(srv.URL, []byte("provider-key"), srv.Client().Transport)
		if err != nil {
			t.Fatal(err)
		}
		limits := Limits{MaxRequests: 1, MaxRequestBytes: 1024, MaxResponseBytes: 1024, MaxOutputTokens: 8, Timeout: time.Minute, RequireSession: require}
		token, err := g.Authorize("intent-session", Route{Provider: "opencode-go", Model: "m", Path: "/v1/chat/completions"}, limits, time.Now().Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"m","stream":false,"max_tokens":8}`))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("X-Vibe-Intent", "intent-session")
		req.Header.Set("Content-Type", "application/json")
		if workerSession != "" {
			req.Header.Set("X-Opencode-Session", workerSession)
		}
		rec := httptest.NewRecorder()
		g.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("request failed: %d %s", rec.Code, rec.Body.String())
		}
		return got
	}
	sum := sha256.Sum256([]byte("vibe-provider-session:intent-session"))
	want := hex.EncodeToString(sum[:16])
	for _, tc := range []struct {
		name, worker string
	}{
		{"absent", ""},
		{"invalid", "bad session!"},
		{"worker-chosen-valid", "worker-chosen-session-123"},
	} {
		if got := run(true, tc.worker); got != want {
			t.Fatalf("%s: session=%q, want trusted intent session %q", tc.name, got, want)
		}
	}
	if got := run(false, "worker-session-abc"); got != "worker-session-abc" {
		t.Fatalf("mock profile did not forward a valid worker session: %q", got)
	}
	if got := run(false, ""); got != "" {
		t.Fatalf("mock profile injected a session: %q", got)
	}
}

func TestUpstreamErrorSummaryIsBounded(t *testing.T) {
	if got := upstreamErrorSummary([]byte(`{"error":{"type":"invalid_request_error","code":"bad_model","message":"model not enabled"}}`)); !strings.Contains(got, "invalid_request_error") || !strings.Contains(got, "bad_model") || !strings.Contains(got, "model not enabled") {
		t.Fatalf("summary=%q", got)
	}
	if got := upstreamErrorSummary([]byte(`not-json`)); got != "body=unparsed" {
		t.Fatalf("unparsed summary=%q", got)
	}
	long := strings.Repeat("x", 500)
	if got := upstreamErrorSummary([]byte(`{"error":{"message":"` + long + `"}}`)); len(got) > 300 {
		t.Fatalf("summary not bounded: %d", len(got))
	}
}

func TestRequestStructureNeverIncludesContent(t *testing.T) {
	body := []byte(`{"model":"m","stream":true,"max_tokens":8,"messages":[{"role":"user","content":"SECRET PROMPT"}],"tools":[{"type":"function"},{"type":"function"}]}`)
	got := requestStructure(body)
	if !strings.Contains(got, "model=\"m\"") || !strings.Contains(got, "stream=true") || !strings.Contains(got, "max_tokens=8") || !strings.Contains(got, "tools=2") {
		t.Fatalf("structure=%q", got)
	}
	if strings.Contains(got, "SECRET") || strings.Contains(got, "content") || strings.Contains(got, "function") {
		t.Fatalf("structure leaked content: %q", got)
	}
	if requestStructure([]byte("nope")) != "body=unparsed" {
		t.Fatal("unparsed body not reported")
	}
}

func TestParseChatUsageAcceptsFinishReasonChunk(t *testing.T) {
	stream := []byte("data: {\"id\":\"x\",\"object\":\"chat.completion.chunk\",\"choices\":[{\"index\":0,\"finish_reason\":null,\"delta\":{\"role\":\"assistant\",\"content\":\"hi\"}}]}\n\n" +
		"data: {\"id\":\"x\",\"object\":\"chat.completion.chunk\",\"choices\":[{\"index\":0,\"finish_reason\":\"stop\",\"delta\":{}}],\"usage\":{\"prompt_tokens\":37,\"completion_tokens\":2,\"cost\":0,\"opencode\":{\"billing_source\":\"go\",\"list_cost\":0,\"allowance\":0.0000081}}}\n\n" +
		"data: [DONE]\n\n")
	usage, err := parseUsage(stream, "/openai/v1/chat/completions")
	if err != nil || usage.BillingSource != "go" || usage.InputTokens != 37 || usage.OutputTokens != 2 {
		t.Fatalf("real-shaped stream rejected: %+v %v", usage, err)
	}
}

func TestStrictAllowlistAcceptsObservedShapeAndRejectsUnknown(t *testing.T) {
	allowed := []byte(`{"model":"m","messages":[],"stream":true,"stream_options":{"include_usage":true},"tools":[],"tool_choice":"auto","max_tokens":8}`)
	if !validBody(allowed, "m", "/openai/v1/chat/completions", 8, true) {
		t.Fatal("observed OpenCode shape rejected by the allowlist")
	}
	for _, extra := range []string{`"service_tier":"flex"`, `"metadata":{"a":1}`, `"store":true`, `"logprobs":true`, `"n":1`, `"best_of":1`, `"reasoning_effort":"high"`, `"thinking":false`} {
		body := []byte(`{"model":"m","messages":[],"stream":true,"max_tokens":8,` + extra + `}`)
		if validBody(body, "m", "/openai/v1/chat/completions", 8, true) {
			t.Fatalf("strict allowlist admitted %s", extra)
		}
	}
}

// I113: request validation is engine-scoped: FreeHand's documented
// openai-chat shape is accepted with model/path/output bound, unknown fields
// are still refused, and the OpenCode shape is unchanged.
func TestValidBodyForFreeHand(t *testing.T) {
	ok := `{"model":"m","stream":true,"messages":[{"role":"user","content":"x"}],"tools":[{"type":"function"}],"stream_options":{"include_usage":true},"reasoning_effort":"low","thinking":{"type":"enabled"},"max_tokens":0}`
	if !validBodyFor("freehand", []byte(ok), "m", "/openai/v1/chat/completions", 1024, true) {
		t.Fatal("documented FreeHand body refused")
	}
	bad := []string{
		`{"model":"other","stream":true,"messages":[{"role":"user","content":"x"}]}`,
		`{"model":"m","stream":false,"messages":[{"role":"user","content":"x"}]}`,
		`{"model":"m","stream":true,"messages":[]}`,
		`{"model":"m","stream":true,"messages":[{"role":"user","content":"x"}],"n":2}`,
		`{"model":"m","stream":true,"messages":[{"role":"user","content":"x"}],"max_tokens":2048}`,
	}
	for _, body := range bad {
		if validBodyFor("freehand", []byte(body), "m", "/openai/v1/chat/completions", 1024, true) {
			t.Fatalf("unsafe body accepted: %s", body)
		}
	}
}

// The failure dump is opt-in, path-checked and 0600; without the env it
// writes nothing.
func TestDumpFailureStreamIsOptIn(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/stream.bin"
	t.Setenv("VIBE_GATEWAY_DUMP", "")
	dumpFailureStream([]byte("data: x\n"))
	if _, err := os.Stat(path); err == nil {
		t.Fatal("dump written without the env")
	}
	t.Setenv("VIBE_GATEWAY_DUMP", "relative/path")
	dumpFailureStream([]byte("data: x\n"))
	if _, err := os.Stat("relative/path"); err == nil {
		t.Fatal("relative dump path accepted")
	}
	t.Setenv("VIBE_GATEWAY_DUMP", path)
	dumpFailureStream([]byte("data: partial\n"))
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("dump mode: %v %v", info, err)
	}
	raw, _ := os.ReadFile(path)
	if string(raw) != "data: partial\n" {
		t.Fatalf("dump content: %q", raw)
	}
}

// I114: a worker that hangs up only after the provider's terminal marker does
// not invalidate a completed call; a short stream still fails closed.
func TestShouldFailStream(t *testing.T) {
	done := []byte("data: {\"choices\":[]}\n\ndata: [DONE]\n\n")
	if shouldFailStream(nil, done) {
		t.Fatal("nil error failed")
	}
	if shouldFailStream(errClientClosed, done) {
		t.Fatal("client close after [DONE] treated as upstream failure")
	}
	if !shouldFailStream(errClientClosed, []byte("data: {\"choices\":[")) {
		t.Fatal("client close before [DONE] accepted")
	}
	if !shouldFailStream(errors.New("read"), done) {
		t.Fatal("read error masked by a terminal marker")
	}
}

type failingWriter struct {
	wrote bool
	head  http.Header
}

func (f *failingWriter) Header() http.Header {
	if f.head == nil {
		f.head = http.Header{}
	}
	return f.head
}
func (f *failingWriter) Write(p []byte) (int, error) {
	if f.wrote {
		return 0, errors.New("broken pipe")
	}
	f.wrote = true
	return len(p), nil
}
func (f *failingWriter) WriteHeader(int) {}

type chunkReader struct{ chunks [][]byte }

func (c *chunkReader) Read(p []byte) (int, error) {
	if len(c.chunks) == 0 {
		return 0, io.EOF
	}
	n := copy(p, c.chunks[0])
	c.chunks = c.chunks[1:]
	return n, nil
}

func TestCopyBoundedClassifiesClientClose(t *testing.T) {
	src := &chunkReader{chunks: [][]byte{[]byte("data: one\n\n"), []byte("data: [DONE]\n\n")}}
	stream, err := copyBounded(&failingWriter{}, src, 1<<20)
	if !errors.Is(err, errClientClosed) {
		t.Fatalf("err = %v, want errClientClosed", err)
	}
	if !strings.Contains(string(stream), "[DONE]") {
		t.Fatalf("retained bytes lost: %q", stream)
	}
	if shouldFailStream(err, stream) {
		t.Fatal("completed call failed on client close")
	}
}

func TestCopyChatBoundedAcceptsNormalizedStreamAtNewMeasuredCeiling(t *testing.T) {
	// The R2 slot 11 failure was 67 bytes over the old 1 MiB normalized cap;
	// a stream of that size must fit the prospective 2 MiB measured ceiling,
	// while a stream over the ceiling still fails closed.
	content := strings.Repeat("x", (1<<20)+128)
	stream := []byte("data: {\"id\":\"x\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"" + content + "\"},\"finish_reason\":null}]}\n\ndata: [DONE]\n\n")
	rec := httptest.NewRecorder()
	retained, err := copyChatBounded(rec, bytes.NewReader(stream), 2<<20, nil)
	if err != nil || len(retained) <= 1<<20 || len(retained) > 2<<20 {
		t.Fatalf("normalized stream at prospective ceiling: len=%d err=%v", len(retained), err)
	}
	rec2 := httptest.NewRecorder()
	if _, err := copyChatBounded(rec2, bytes.NewReader(stream), 1<<20, nil); err == nil || !strings.Contains(err.Error(), "response limit") {
		t.Fatalf("stream over old cap did not fail closed: %v", err)
	}
}

func TestUsageListCostIsModelConsumptionUnderGoAllowance(t *testing.T) {
	raw := []byte(`{"id":"probe","object":"chat.completion","choices":[{"index":0,"finish_reason":"length","message":{"role":"assistant","content":"OK"}}],"usage":{"prompt_tokens":35,"completion_tokens":8,"total_tokens":43,"cost":0,"opencode":{"billing_source":"go","list_cost":0.00001005,"allowance":0.00000603,"tokens":{"input":35,"output":8,"reasoning":7,"cache_read":0,"cache_write_5m":0,"cache_write_1h":0}}}}`)
	usage, err := parseJSONUsage(raw)
	if err != nil {
		t.Fatal(err)
	}
	if usage.MonetaryCostUSD != 0.00001005 || usage.AllowanceUSD != 0.00000603 || usage.BillingSource != "go" {
		t.Fatalf("list cost not separated from allowance: %+v", usage)
	}
	if usage.InputTokens != 35 || usage.OutputTokens != 8 {
		t.Fatalf("tokens: %+v", usage)
	}
}

func TestUsageMissingListCostUnderGoFailsClosed(t *testing.T) {
	in, out, cost, allowance := int64(10), int64(2), 0.0, 0.0001
	usage := usageRecord{InputTokens: &in, OutputTokens: &out, Cost: &cost}
	usage.OpenCode.BillingSource = "go"
	usage.OpenCode.Allowance = &allowance
	if _, err := usage.summary(); !errors.Is(err, ErrAccountingUnavailable) {
		t.Fatalf("missing list_cost accepted: %v", err)
	}
	usage.OpenCode.BillingSource = "balance"
	if got, err := usage.summary(); err != nil || got.MonetaryCostUSD != 0 {
		t.Fatalf("explicit balance cost not used as fallback: %+v %v", got, err)
	}
}

func TestAuthorizeExplicitCostCeiling(t *testing.T) {
	g, err := New("http://127.0.0.1:1", []byte("cap-key"), http.DefaultTransport)
	if err != nil {
		t.Fatal(err)
	}
	limits := Limits{MaxRequests: 16, MaxRequestBytes: 1024, MaxResponseBytes: 1024, MaxOutputTokens: 32, MaxCostUSD: 3.21, MaxRequestCostUSD: 0.1, Timeout: time.Minute}
	if _, err := g.Authorize("intent-explicit", Route{Provider: "opencode-go", Model: "m", Path: "/v1/chat/completions"}, limits, time.Now().Add(time.Minute)); err != nil {
		t.Fatalf("explicit funded cost ceiling rejected: %v", err)
	}
	limits.MaxCostUSD = 3.22
	if _, err := g.Authorize("intent-too-high", Route{Provider: "opencode-go", Model: "m", Path: "/v1/chat/completions"}, limits, time.Now().Add(time.Minute)); err == nil {
		t.Fatal("authorization above explicit cost ceiling accepted")
	}
}

func TestParseChatUsageIgnoresIntermediateUsageChunks(t *testing.T) {
	stream := []byte("data: {\"id\":\"x\",\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\"}}],\"usage\":{\"prompt_tokens\":10,\"completion_tokens\":1}}\n\n" +
		"data: {\"id\":\"x\",\"choices\":[],\"usage\":{\"prompt_tokens\":10,\"completion_tokens\":3,\"cost\":0,\"opencode\":{\"billing_source\":\"go\",\"list_cost\":0.0001,\"allowance\":0.0002}}}\n\n" +
		"data: [DONE]\n\n")
	usage, err := parseUsage(stream, "/openai/v1/chat/completions")
	if err != nil || usage.InputTokens != 10 || usage.OutputTokens != 3 || usage.MonetaryCostUSD != 0.0001 {
		t.Fatalf("incremental usage stream rejected: %+v %v", usage, err)
	}
}

func TestChatStreamNormalizesRepeatedUsage(t *testing.T) {
	intermediate := []byte("data: {\"choices\":[{\"delta\":{\"content\":\"x\"},\"finish_reason\":null}],\"usage\":{\"prompt_tokens\":10,\"completion_tokens\":1}}\n\n")
	got := normalizeChatBlock(intermediate)
	if bytes.Contains(got, []byte(`"usage"`)) || !bytes.Contains(got, []byte(`"content":"x"`)) {
		t.Fatalf("intermediate usage not stripped: %s", got)
	}
	final := []byte("data: {\"choices\":[],\"usage\":{\"prompt_tokens\":10,\"completion_tokens\":3,\"cost\":0,\"opencode\":{\"billing_source\":\"go\",\"list_cost\":0.0001,\"allowance\":0.0002}}}\n\n")
	emptyFinish := []byte("data: {\"choices\":[{\"delta\":{\"content\":\"y\"},\"finish_reason\":\"\"}],\"usage\":{\"prompt_tokens\":10,\"completion_tokens\":1}}\n\n")
	if got := normalizeChatBlock(emptyFinish); bytes.Contains(got, []byte(`"usage"`)) || !bytes.Contains(got, []byte(`"content":"y"`)) {
		t.Fatalf("empty finish_reason usage not stripped: %s", got)
	}
	if got := normalizeChatBlock(final); !bytes.Contains(got, []byte(`"usage"`)) {
		t.Fatalf("final usage stripped: %s", got)
	}
	finish := []byte("data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}],\"usage\":{\"prompt_tokens\":10,\"completion_tokens\":3,\"cost\":0,\"opencode\":{\"billing_source\":\"go\",\"list_cost\":0.0001,\"allowance\":0.0002}}}\n\n")
	if got := normalizeChatBlock(finish); !bytes.Contains(got, []byte(`"usage"`)) {
		t.Fatalf("finish-reason usage stripped: %s", got)
	}
}

func gatewayTimeoutFixture(t *testing.T, run, intent string, timeout time.Duration, handler http.HandlerFunc) (*Gateway, *storage.DB, string) {
	t.Helper()
	ctx := context.Background()
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, run, "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	i, err := db.PrepareExecutionIntent(ctx, intent, run, filepath.Join(t.TempDir(), "ws"))
	if err != nil {
		t.Fatal(err)
	}
	i, err = db.RecordIntentCheckpoint(ctx, intent, i.Revision, "refs/vibe/checkpoints/"+run+"/"+intent, strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, intent, i.Revision); err != nil {
		t.Fatal(err)
	}
	upstream := httptest.NewServer(handler)
	t.Cleanup(upstream.Close)
	g, err := NewDurable(upstream.URL, []byte("provider-key"), upstream.Client().Transport, db)
	if err != nil {
		t.Fatal(err)
	}
	limits := Limits{MaxRequests: 2, MaxRequestBytes: 4096, MaxResponseBytes: 4096, MaxOutputTokens: 32, Timeout: timeout, StrictRequest: true, RequireIncludedAllowance: true, RequireSession: true}
	token, err := g.Authorize(intent, Route{Provider: "opencode-go", Model: "m", Path: "/v1/chat/completions"}, limits, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	return g, db, token
}

func timeoutChatRequest(intent, token string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"m","stream":true,"max_tokens":8}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Vibe-Intent", intent)
	req.Header.Set("Content-Type", "application/json")
	return req
}

func TestGatewayDeadlineAfterTerminalChatUsageIsAccounted(t *testing.T) {
	g, db, token := gatewayTimeoutFixture(t, "run-terminal-timeout", "intent-terminal-timeout", time.Second, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}]}\n\n")
		_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}],\"usage\":{\"prompt_tokens\":5,\"completion_tokens\":2,\"cost\":0,\"opencode\":{\"billing_source\":\"go\",\"list_cost\":0.0002,\"allowance\":0.0001}}}\n\n")
		_, _ = io.WriteString(w, "data: [DONE]\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	})
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, timeoutChatRequest("intent-terminal-timeout", token))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "[DONE]") {
		t.Fatalf("terminal stream not delivered: %d %s", rec.Code, rec.Body.String())
	}
	usage, err := g.Summary("intent-terminal-timeout")
	if err != nil || usage.Requests != 1 || usage.InputTokens != 5 || usage.OutputTokens != 2 || usage.BillingSource != "go" || usage.MonetaryCostUSD != 0.0002 {
		t.Fatalf("terminal usage not recovered: %+v %v", usage, err)
	}
	var state string
	if err := db.QueryRowContext(context.Background(), `SELECT state FROM gateway_requests WHERE intent_id='intent-terminal-timeout'`).Scan(&state); err != nil || state != "observed" {
		t.Fatalf("request not observed: %q %v", state, err)
	}
	var incidents int
	if err := db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM execution_incidents WHERE intent_id='intent-terminal-timeout'`).Scan(&incidents); err != nil || incidents != 0 {
		t.Fatalf("recovered terminal stream left incident: %d %v", incidents, err)
	}
	if err := g.Revoke("intent-terminal-timeout"); err != nil {
		t.Fatalf("revoke recovered terminal stream: %v", err)
	}
}

func TestGatewayDeadlineBeforeTerminalUsageStaysUnknownNoReplay(t *testing.T) {
	var calls int
	g, db, token := gatewayTimeoutFixture(t, "run-partial-timeout", "intent-partial-timeout", time.Second, func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"partial\"}}]}\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	})
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, timeoutChatRequest("intent-partial-timeout", token))
	if rec.Code != http.StatusOK {
		t.Fatalf("partial stream status: %d", rec.Code)
	}
	if _, err := g.Summary("intent-partial-timeout"); err == nil {
		t.Fatal("partial timed-out stream produced settled usage")
	}
	replay := httptest.NewRecorder()
	g.ServeHTTP(replay, timeoutChatRequest("intent-partial-timeout", token))
	if replay.Code < 400 || calls != 1 {
		t.Fatalf("replay admitted after timeout: status=%d calls=%d", replay.Code, calls)
	}
	if err := g.Revoke("intent-partial-timeout"); !errors.Is(err, ErrUpstreamUncertain) {
		t.Fatalf("revoke partial timeout = %v, want upstream uncertain", err)
	}
	var reqState, authState string
	if err := db.QueryRowContext(context.Background(), `SELECT state FROM gateway_requests WHERE intent_id='intent-partial-timeout'`).Scan(&reqState); err != nil || reqState != "expected" {
		t.Fatalf("request state = %q %v, want expected fail-closed", reqState, err)
	}
	if err := db.QueryRowContext(context.Background(), `SELECT state FROM gateway_authorizations WHERE intent_id='intent-partial-timeout'`).Scan(&authState); err != nil || authState != "uncertain" {
		t.Fatalf("authorization state = %q %v, want uncertain", authState, err)
	}
	var observed int
	if err := db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM gateway_requests WHERE intent_id='intent-partial-timeout' AND state='observed'`).Scan(&observed); err != nil || observed != 0 {
		t.Fatalf("unknown request attributed observed usage: %d %v", observed, err)
	}
}

// I191 / ADR 0049: the real gateway admits only the exact low reasoning
// effort variant; any other reasoning control value stays refused and output
// bounds are unchanged.
func TestStrictAllowlistAllowsOnlyLowReasoningEffort(t *testing.T) {
	base := []byte(`{"model":"m","messages":[],"stream":true,"max_tokens":8,"reasoning_effort":"low"}`)
	if !validBody(base, "m", "/openai/v1/chat/completions", 8, true) {
		t.Fatal("bounded low reasoning effort rejected")
	}
	for _, extra := range []string{`"reasoning_effort":"high"`, `"reasoning_effort":"medium"`, `"reasoning_effort":"LOW"`, `"reasoning_effort":{"effort":"low"}`, `"reasoning_effort":1`, `"reasoning":true`, `"enable_thinking":false`} {
		body := []byte(`{"model":"m","messages":[],"stream":true,"max_tokens":8,` + extra + `}`)
		if validBody(body, "m", "/openai/v1/chat/completions", 8, true) {
			t.Fatalf("strict gateway admitted %s", extra)
		}
	}
	if validBody([]byte(`{"model":"m","messages":[],"stream":true,"max_tokens":9,"reasoning_effort":"low"}`), "m", "/openai/v1/chat/completions", 8, true) {
		t.Fatal("low reasoning bypassed output bound")
	}
}

// TestProductionGatewayDisablesHTTP2 pins the R59 slot-4 reliability fix:
// long-lived production provider traffic uses HTTP/1.1 so a peer HTTP/2
// PROTOCOL_ERROR reset cannot turn a completed reviewer call into unknown.
func TestProductionGatewayDisablesHTTP2(t *testing.T) {
	g, err := NewCampaign("https://opencode.ai/inference/go", []byte("provider-key"), &fakeCampaignGuard{})
	if err != nil {
		t.Fatal(err)
	}
	tr, ok := g.client.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("production transport type = %T", g.client.Transport)
	}
	if tr.ForceAttemptHTTP2 || tr.TLSNextProto == nil || len(tr.TLSNextProto) != 0 {
		t.Fatalf("production gateway must not negotiate HTTP/2: ForceAttemptHTTP2=%v TLSNextProto=%d", tr.ForceAttemptHTTP2, len(tr.TLSNextProto))
	}
}
