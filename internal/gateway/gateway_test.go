package gateway_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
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

func TestGatewayRejectsProviderKeyUnusableInHTTPHeader(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer server.Close()
	if _, err := gateway.New(server.URL, []byte{0x00, 0xff}, server.Client().Transport); err == nil {
		t.Fatal("accepted a provider key that cannot be placed in an HTTP header")
	}
}

func testGateway(t *testing.T, upstream http.HandlerFunc) (*gateway.Gateway, *httptest.Server) {
	t.Helper()
	server := httptest.NewServer(upstream)
	t.Cleanup(server.Close)
	g, err := gateway.New(server.URL, []byte("trusted-provider-key"), server.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	return g, server
}

func testGrant(t *testing.T, g *gateway.Gateway, intent string, expires time.Time) string {
	t.Helper()
	token, err := g.Authorize(intent, gateway.Route{Provider: "opencode-go", Model: "coder", Path: "/openai/v1/responses"}, gateway.Limits{
		MaxRequests: 2, MaxRequestBytes: 4096, MaxResponseBytes: 4096, Timeout: time.Second,
	}, expires)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func request(t *testing.T, g *gateway.Gateway, token, intent, path, model string) *httptest.ResponseRecorder {
	t.Helper()
	payload := map[string]any{"model": model, "stream": true, "input": "write a file"}
	if strings.Contains(path, "chat/completions") {
		payload["max_tokens"] = 1024
	} else {
		payload["max_output_tokens"] = 1024
	}
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Vibe-Intent", intent)
	req.Header.Set("X-Opencode-Session", "session-1")
	w := httptest.NewRecorder()
	g.ServeHTTP(w, req)
	return w
}

func TestGatewayRejectsUnscopedTraffic(t *testing.T) {
	var calls atomic.Int32
	g, _ := testGateway(t, func(w http.ResponseWriter, _ *http.Request) { calls.Add(1); w.WriteHeader(http.StatusNoContent) })
	token := testGrant(t, g, "intent-a", time.Now().Add(time.Minute))
	for _, tc := range []struct{ token, intent, path, model string }{
		{"wrong", "intent-a", "/openai/v1/responses", "coder"},
		{token, "intent-b", "/openai/v1/responses", "coder"},
		{token, "intent-a", "/openai/v1/chat/completions", "coder"},
		{token, "intent-a", "/openai/v1/responses", "other"},
		{token, "intent-a", "/openai/v1/responses?target=http://host", "coder"},
	} {
		if got := request(t, g, tc.token, tc.intent, tc.path, tc.model).Code; got < 400 {
			t.Fatalf("unscoped request admitted: %+v: %d", tc, got)
		}
	}
	if calls.Load() != 0 {
		t.Fatal("unscoped request reached upstream")
	}
	if _, err := g.Authorize("intent-a", gateway.Route{Provider: "opencode-go", Model: "coder", Path: "/openai/v1/responses"}, gateway.Limits{MaxRequests: 1, MaxRequestBytes: 100, MaxResponseBytes: 100, Timeout: time.Second}, time.Now().Add(time.Minute)); err == nil {
		t.Fatal("intent token replaced before revocation")
	}
	if err := g.Revoke("intent-a"); err != nil {
		t.Fatal(err)
	}
	if got := request(t, g, token, "intent-a", "/openai/v1/responses", "coder").Code; got < 400 {
		t.Fatal("revoked token admitted")
	}
	expired := testGrant(t, g, "intent-expired", time.Now().Add(-time.Second))
	if got := request(t, g, expired, "intent-expired", "/openai/v1/responses", "coder").Code; got < 400 {
		t.Fatal("expired token admitted")
	}
}

func TestGatewayStreamsGoUsageWithoutLeakingProviderKey(t *testing.T) {
	var upstreamCalls atomic.Int32
	g, _ := testGateway(t, func(w http.ResponseWriter, r *http.Request) {
		upstreamCalls.Add(1)
		if r.URL.Path != "/openai/v1/responses" || r.Header.Get("Authorization") != "Bearer trusted-provider-key" || r.Header.Get("X-Opencode-Session") != "session-1" || r.Header.Get("X-Vibe-Intent") != "" {
			t.Errorf("upstream policy failed: %s %q", r.URL.Path, r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("X-Provider-Secret", "trusted-provider-key")
		_, _ = io.WriteString(w, "event: response.output_text.delta\ndata: {\"delta\":\"hello\"}\n\n")
		w.(http.Flusher).Flush()
		_, _ = io.WriteString(w, "event: response.completed\ndata: {\"response\":{\"usage\":{\"input_tokens\":4,\"output_tokens\":2,\"cost\":0,\"opencode\":{\"billing_source\":\"go\",\"list_cost\":0,\"allowance\":0.002}}}}\n\n")
	})
	token := testGrant(t, g, "intent-a", time.Now().Add(time.Minute))
	w := request(t, g, token, "intent-a", "/openai/v1/responses", "coder")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "response.completed") || w.Header().Get("X-Provider-Secret") != "" {
		t.Fatalf("stream was not safely forwarded: %d %s", w.Code, w.Body.String())
	}
	usage, err := g.Summary("intent-a")
	if err != nil || usage.Requests != 1 || usage.InputTokens != 4 || usage.OutputTokens != 2 || usage.BillingSource != "go" || usage.AllowanceUSD != 0.002 || usage.MonetaryCostUSD != 0 || upstreamCalls.Load() != 1 {
		t.Fatalf("usage: %+v %v", usage, err)
	}
	if err := g.Revoke("intent-a"); err != nil {
		t.Fatal(err)
	}
}

func TestGatewayChatCompletionJSONAccountsAuxiliaryRequest(t *testing.T) {
	g, _ := testGateway(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept") != "application/json" {
			t.Errorf("non-streaming request advertised %q", r.Header.Get("Accept"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":"fixture","object":"chat.completion","choices":[{"message":{"role":"assistant","content":"title"}}],"usage":{"prompt_tokens":5,"completion_tokens":2,"cost":0,"opencode":{"billing_source":"go","list_cost":0,"allowance":0.001}}}`)
	})
	token, err := g.Authorize("intent-title", gateway.Route{Provider: "opencode-go", Model: "coder", Path: "/v1/chat/completions"}, gateway.Limits{MaxRequests: 1, MaxRequestBytes: 4096, MaxResponseBytes: 4096, MaxOutputTokens: 1024, Timeout: time.Second}, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"coder","stream":false,"max_tokens":32,"messages":[{"role":"user","content":"title"}]}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Vibe-Intent", "intent-title")
	w := httptest.NewRecorder()
	g.ServeHTTP(w, req)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"content":"title"`) {
		t.Fatalf("completion: %d %s", w.Code, w.Body.String())
	}
	usage, err := g.Summary("intent-title")
	if err != nil || usage.Requests != 1 || usage.InputTokens != 5 || usage.OutputTokens != 2 {
		t.Fatalf("usage: %+v %v", usage, err)
	}
}

func TestGatewayChatCompletionJSONRejectsMissingUsage(t *testing.T) {
	g, _ := testGateway(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"object":"chat.completion","choices":[{"message":{"content":"title"}}]}`)
	})
	token, err := g.Authorize("intent-no-json-usage", gateway.Route{Provider: "opencode-go", Model: "coder", Path: "/v1/chat/completions"}, gateway.Limits{MaxRequests: 2, MaxRequestBytes: 4096, MaxResponseBytes: 4096, MaxOutputTokens: 1024, Timeout: time.Second}, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	requestJSON := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"coder","stream":false,"max_tokens":32,"messages":[]}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("X-Vibe-Intent", "intent-no-json-usage")
		w := httptest.NewRecorder()
		g.ServeHTTP(w, req)
		return w
	}
	if got := requestJSON().Code; got != http.StatusBadGateway {
		t.Fatalf("missing usage accepted: %d", got)
	}
	if _, err := g.Summary("intent-no-json-usage"); !errors.Is(err, gateway.ErrAccountingUnavailable) {
		t.Fatalf("accounting accepted: %v", err)
	}
	if got := requestJSON().Code; got < 400 {
		t.Fatalf("request replay accepted: %d", got)
	}
}

func TestGatewayFailsClosedOnMissingUsageAndLimits(t *testing.T) {
	var calls atomic.Int32
	g, _ := testGateway(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "event: response.completed\ndata: {\"response\":{}}\n\n")
	})
	token := testGrant(t, g, "intent-a", time.Now().Add(time.Minute))
	if got := request(t, g, token, "intent-a", "/openai/v1/responses", "coder").Code; got != http.StatusOK {
		t.Fatal(got)
	}
	if _, err := g.Summary("intent-a"); !errors.Is(err, gateway.ErrAccountingUnavailable) {
		t.Fatalf("missing usage accepted: %v", err)
	}
	if got := request(t, g, token, "intent-a", "/openai/v1/responses", "coder").Code; got < 400 {
		t.Fatal("failed accounting allowed another request")
	}
	if calls.Load() != 1 {
		t.Fatal("failed accounting reached provider again")
	}
	if err := g.Revoke("intent-a"); err != nil {
		t.Fatal(err)
	}
}

func TestGatewayRejectsRedirectOversizeAndRequestCap(t *testing.T) {
	var calls atomic.Int32
	g, _ := testGateway(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Location", "http://127.0.0.1:1/private")
		w.WriteHeader(http.StatusFound)
	})
	token := testGrant(t, g, "intent-redirect", time.Now().Add(time.Minute))
	if got := request(t, g, token, "intent-redirect", "/openai/v1/responses", "coder").Code; got != http.StatusBadGateway {
		t.Fatalf("redirect accepted: %d", got)
	}
	if calls.Load() != 1 {
		t.Fatal("redirect was followed")
	}
	if _, err := g.Summary("intent-redirect"); !errors.Is(err, gateway.ErrAccountingUnavailable) {
		t.Fatalf("redirect produced accounting: %v", err)
	}
	if err := g.Revoke("intent-redirect"); err != nil {
		t.Fatal(err)
	}

	var sent atomic.Int32
	good, _ := testGateway(t, func(w http.ResponseWriter, _ *http.Request) {
		sent.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "event: response.completed\ndata: {\"response\":{\"usage\":{\"input_tokens\":1,\"output_tokens\":1,\"cost\":0,\"opencode\":{\"billing_source\":\"go\",\"list_cost\":0,\"allowance\":0.001}}}}\n\n")
	})
	limited, err := good.Authorize("intent-limit", gateway.Route{Provider: "opencode-go", Model: "coder", Path: "/openai/v1/responses"}, gateway.Limits{MaxRequests: 1, MaxRequestBytes: 80, MaxResponseBytes: 4096, Timeout: time.Second}, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	tooLarge := httptest.NewRequest(http.MethodPost, "/openai/v1/responses", strings.NewReader(`{"model":"coder","stream":true,"input":"`+strings.Repeat("x", 200)+`"}`))
	tooLarge.Header.Set("Content-Type", "application/json")
	tooLarge.Header.Set("Authorization", "Bearer "+limited)
	tooLarge.Header.Set("X-Vibe-Intent", "intent-limit")
	w := httptest.NewRecorder()
	good.ServeHTTP(w, tooLarge)
	if w.Code != http.StatusBadRequest || sent.Load() != 0 {
		t.Fatalf("oversize request reached provider: %d", w.Code)
	}
	if got := request(t, good, limited, "intent-limit", "/openai/v1/responses", "coder").Code; got < 400 {
		t.Fatal("failed grant accepted another request")
	}
}

func TestGatewayRevocationContainsInFlightRequest(t *testing.T) {
	started := make(chan struct{})
	g, _ := testGateway(t, func(_ http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	})
	token := testGrant(t, g, "intent-cancel", time.Now().Add(time.Minute))
	finished := make(chan *httptest.ResponseRecorder, 1)
	go func() { finished <- request(t, g, token, "intent-cancel", "/openai/v1/responses", "coder") }()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("upstream request did not start")
	}
	if err := g.Revoke("intent-cancel"); !errors.Is(err, gateway.ErrUpstreamUncertain) {
		t.Fatalf("in-flight provider request treated as quiescent: %v", err)
	}
	select {
	case w := <-finished:
		if w.Code != http.StatusBadGateway {
			t.Fatalf("revoked request completed: %d", w.Code)
		}
	case <-time.After(time.Second):
		t.Fatal("revoked request remained active")
	}
	if got := request(t, g, token, "intent-cancel", "/openai/v1/responses", "coder").Code; got < 400 {
		t.Fatal("revoked token reused")
	}
}

func TestGatewayEnforcesResponseAndRequestCountLimits(t *testing.T) {
	var calls atomic.Int32
	g, _ := testGateway(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "event: response.completed\ndata: {\"response\":{\"usage\":{\"input_tokens\":1,\"output_tokens\":1,\"cost\":0,\"opencode\":{\"billing_source\":\"go\",\"list_cost\":0,\"allowance\":0.001}}}}\n\n")
	})
	token, err := g.Authorize("intent-once", gateway.Route{Provider: "opencode-go", Model: "coder", Path: "/openai/v1/responses"}, gateway.Limits{MaxRequests: 1, MaxRequestBytes: 4096, MaxResponseBytes: 4096, Timeout: time.Second}, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if got := request(t, g, token, "intent-once", "/openai/v1/responses", "coder").Code; got != http.StatusOK {
		t.Fatal(got)
	}
	if got := request(t, g, token, "intent-once", "/openai/v1/responses", "coder").Code; got < 400 || calls.Load() != 1 {
		t.Fatal("request ceiling bypassed")
	}
	if err := g.Revoke("intent-once"); err != nil {
		t.Fatal(err)
	}
	capToken, err := g.Authorize("intent-response-cap", gateway.Route{Provider: "opencode-go", Model: "coder", Path: "/openai/v1/responses"}, gateway.Limits{MaxRequests: 2, MaxRequestBytes: 4096, MaxResponseBytes: 32, Timeout: time.Second}, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	_ = request(t, g, capToken, "intent-response-cap", "/openai/v1/responses", "coder")
	if _, err := g.Summary("intent-response-cap"); !errors.Is(err, gateway.ErrAccountingUnavailable) {
		t.Fatalf("truncated stream treated as complete: %v", err)
	}
	if got := request(t, g, capToken, "intent-response-cap", "/openai/v1/responses", "coder").Code; got < 400 || calls.Load() != 2 {
		t.Fatal("response overflow did not fail closed")
	}
}

func TestGatewayRejectsAmbiguousModelAndIncompleteFinalAccounting(t *testing.T) {
	var calls atomic.Int32
	g, _ := testGateway(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "event: response.output_text.delta\ndata: {\"usage\":{\"input_tokens\":1,\"output_tokens\":1,\"cost\":0,\"opencode\":{\"billing_source\":\"go\",\"list_cost\":0,\"allowance\":0.001}}\n\nevent: response.completed\ndata: {\"response\":{}}\n\n")
	})
	token := testGrant(t, g, "intent-ambiguous", time.Now().Add(time.Minute))
	req := httptest.NewRequest(http.MethodPost, "/openai/v1/responses", strings.NewReader(`{"model":"other","model":"coder","stream":true}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Vibe-Intent", "intent-ambiguous")
	w := httptest.NewRecorder()
	g.ServeHTTP(w, req)
	if w.Code < 400 || calls.Load() != 0 {
		t.Fatal("duplicate model reached upstream")
	}
	if err := g.Revoke("intent-ambiguous"); err != nil {
		t.Fatal(err)
	}
	second := testGrant(t, g, "intent-incomplete", time.Now().Add(time.Minute))
	_ = request(t, g, second, "intent-incomplete", "/openai/v1/responses", "coder")
	if _, err := g.Summary("intent-incomplete"); !errors.Is(err, gateway.ErrAccountingUnavailable) {
		t.Fatalf("usage from nonfinal event accepted: %v", err)
	}
}

func TestGatewayAccountsChatCompletionFinalChunk(t *testing.T) {
	g, _ := testGateway(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/openai/v1/chat/completions" {
			t.Errorf("wrong route: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}]}\n\ndata: {\"choices\":[],\"usage\":{\"prompt_tokens\":2,\"completion_tokens\":3,\"cost\":0.01,\"opencode\":{\"billing_source\":\"balance\"}}}\n\ndata: [DONE]\n\n")
	})
	token, err := g.Authorize("intent-chat", gateway.Route{Provider: "opencode-go", Model: "coder", Path: "/openai/v1/chat/completions"}, gateway.Limits{MaxRequests: 1, MaxRequestBytes: 4096, MaxResponseBytes: 4096, Timeout: time.Second}, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if got := request(t, g, token, "intent-chat", "/openai/v1/chat/completions", "coder").Code; got != http.StatusOK {
		t.Fatal(got)
	}
	usage, err := g.Summary("intent-chat")
	if err != nil || usage.InputTokens != 2 || usage.OutputTokens != 3 || usage.MonetaryCostUSD != 0.01 || usage.BillingSource != "balance" {
		t.Fatalf("final chat usage: %+v %v", usage, err)
	}
}

func TestGatewayUsesM0ChatCompletionEndpoint(t *testing.T) {
	g, _ := testGateway(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("X-Opencode-Session") != "session-1" || r.Header.Get("User-Agent") != "vibe-orchestrator-m0/0.1" {
			t.Errorf("M0 protocol mismatch: path=%q session=%q agent=%q", r.URL.Path, r.Header.Get("X-Opencode-Session"), r.Header.Get("User-Agent"))
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"choices\":[],\"usage\":{\"prompt_tokens\":2,\"completion_tokens\":1,\"cost\":0,\"opencode\":{\"billing_source\":\"go\",\"list_cost\":0,\"allowance\":0.001}}}\n\ndata: [DONE]\n\n")
	})
	token, err := g.Authorize("intent-m0", gateway.Route{Provider: "opencode-go", Model: "coder", Path: "/v1/chat/completions"}, gateway.Limits{MaxRequests: 1, MaxRequestBytes: 4096, MaxResponseBytes: 4096, Timeout: time.Second}, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if got := request(t, g, token, "intent-m0", "/v1/chat/completions", "coder").Code; got != http.StatusOK {
		t.Fatalf("M0 path denied: %d", got)
	}
	if _, err := g.Summary("intent-m0"); err != nil {
		t.Fatal(err)
	}
}

func TestDurableGatewayBindsAuthorizedIntentAndUsage(t *testing.T) {
	ctx := context.Background()
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run-a", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	i, err := db.PrepareExecutionIntent(ctx, "intent-a", "run-a", filepath.Join(t.TempDir(), "workspace"))
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"choices\":[],\"usage\":{\"prompt_tokens\":3,\"completion_tokens\":2,\"cost\":0,\"opencode\":{\"billing_source\":\"go\",\"list_cost\":0,\"allowance\":0.002}}}\n\ndata: [DONE]\n\n")
	}))
	t.Cleanup(server.Close)
	g, err := gateway.NewDurable(server.URL, []byte("fixture-key"), server.Client().Transport, db)
	if err != nil {
		t.Fatal(err)
	}
	if !g.BoundToJournal(db) || g.BoundToJournal(nil) {
		t.Fatal("gateway journal identity not enforced")
	}
	route := gateway.Route{Provider: "opencode-go", Model: "coder", Path: "/v1/chat/completions"}
	limits := gateway.Limits{MaxRequests: 1, MaxRequestBytes: 4096, MaxResponseBytes: 4096, MaxOutputTokens: 1024, Timeout: time.Second}
	if _, err := g.Authorize(i.ID, route, limits, time.Now().Add(time.Minute)); err == nil {
		t.Fatal("unauthorized intent gained provider grant")
	}
	i, err = db.RecordIntentCheckpoint(ctx, i.ID, i.Revision, "refs/vibe/checkpoints/run-a/intent-a", strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, i.ID, i.Revision); err != nil {
		t.Fatal(err)
	}
	token, err := g.Authorize(i.ID, route, limits, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if got := request(t, g, token, i.ID, route.Path, route.Model).Code; got != http.StatusOK {
		t.Fatalf("request: %d", got)
	}
	u, err := db.GatewayUsage(ctx, i.ID)
	if err != nil || u.Requests != 1 || u.InputTokens != 3 || u.OutputTokens != 2 {
		t.Fatalf("durable usage: %+v %v", u, err)
	}
	if err := g.Revoke(i.ID); err != nil {
		t.Fatal(err)
	}
}

func TestGatewayRejectsUnboundedOrExcessiveGeneration(t *testing.T) {
	var calls atomic.Int32
	g, _ := testGateway(t, func(w http.ResponseWriter, _ *http.Request) { calls.Add(1); w.WriteHeader(http.StatusNoContent) })
	token, err := g.Authorize("intent-generation", gateway.Route{Provider: "opencode-go", Model: "coder", Path: "/v1/chat/completions"}, gateway.Limits{MaxRequests: 1, MaxRequestBytes: 4096, MaxResponseBytes: 4096, MaxOutputTokens: 1024, Timeout: time.Second}, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{`{"model":"coder","stream":true}`, `{"model":"coder","stream":true,"max_tokens":2048}`} {
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("X-Vibe-Intent", "intent-generation")
		w := httptest.NewRecorder()
		g.ServeHTTP(w, req)
		if w.Code < 400 || calls.Load() != 0 {
			t.Fatalf("unbounded generation reached upstream: %s", body)
		}
		if err := g.Revoke("intent-generation"); err != nil {
			t.Fatal(err)
		}
		token, err = g.Authorize("intent-generation", gateway.Route{Provider: "opencode-go", Model: "coder", Path: "/v1/chat/completions"}, gateway.Limits{MaxRequests: 1, MaxRequestBytes: 4096, MaxResponseBytes: 4096, MaxOutputTokens: 1024, Timeout: time.Second}, time.Now().Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestGatewayExpirationCancelsActiveRequest(t *testing.T) {
	started := make(chan struct{})
	g, _ := testGateway(t, func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-r.Context().Done():
		case <-time.After(time.Second):
		}
		w.WriteHeader(http.StatusGatewayTimeout)
	})
	token := testGrant(t, g, "intent-short", time.Now().Add(100*time.Millisecond))
	finished := make(chan *httptest.ResponseRecorder, 1)
	go func() { finished <- request(t, g, token, "intent-short", "/openai/v1/responses", "coder") }()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("upstream request did not start")
	}
	select {
	case <-finished:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("expired grant remained active")
	}
	if _, err := g.Summary("intent-short"); !errors.Is(err, gateway.ErrAccountingUnavailable) {
		t.Fatalf("expired request reported usage: %v", err)
	}
}
