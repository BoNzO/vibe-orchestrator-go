package gateway_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// durableTransitionFixture builds a durable gateway bound to the M1 journal,
// mirroring TestDurableGatewayBindsAuthorizedIntentAndUsage.
func durableTransitionFixture(t *testing.T, intent string) (*gateway.Gateway, string, string) {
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
	if err := db.CreateRun(ctx, db, "run-a", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	prepared, err := db.PrepareExecutionIntent(ctx, intent, "run-a", filepath.Join(t.TempDir(), "workspace"))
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
	checked, err := db.RecordIntentCheckpoint(ctx, prepared.ID, prepared.Revision, "refs/vibe/checkpoints/run-a/"+intent, strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, checked.ID, checked.Revision); err != nil {
		t.Fatal(err)
	}
	token, err := g.Authorize(checked.ID, gateway.Route{Provider: "opencode-go", Model: "coder", Path: "/v1/chat/completions"}, gateway.Limits{MaxRequests: 1, MaxRequestBytes: 4096, MaxResponseBytes: 4096, MaxOutputTokens: 1024, Timeout: time.Second}, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	return g, token, checked.ID
}

func streamingChatRequest(ctx context.Context, token, intent string) (*httptest.ResponseRecorder, *http.Request) {
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"coder","stream":true,"max_tokens":32,"messages":[{"role":"user","content":"title"}]}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Vibe-Intent", intent)
	if ctx != nil {
		req = req.WithContext(ctx)
	}
	return httptest.NewRecorder(), req
}

func gatewayTransitionsOnly(names []string) []string {
	var out []string
	for _, name := range names {
		if strings.Contains(name, "m2.gateway.") {
			out = append(out, name)
		}
	}
	return out
}

func equalTransitionNames(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestGatewayTransitionsOrderedReserveUpstreamObserve(t *testing.T) {
	g, token, intent := durableTransitionFixture(t, "intent-transitions")
	var got []string
	ctx := recovery.ObserveTransitions(context.Background(), func(name string) {
		got = append(got, name)
	})
	w, req := streamingChatRequest(ctx, token, intent)
	g.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("request: %d %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "[DONE]") {
		t.Fatalf("stream not forwarded: %s", w.Body.String())
	}
	want := []string{"before.m2.gateway.reserve", "after.m2.gateway.reserve", "before.m2.gateway.upstream", "after.m2.gateway.upstream", "before.m2.gateway.observe", "after.m2.gateway.observe"}
	if filtered := gatewayTransitionsOnly(got); !equalTransitionNames(filtered, want) {
		t.Fatalf("transition order: got %v want %v", filtered, want)
	}
	usage, err := g.Summary(intent)
	if err != nil || usage.Requests != 1 || usage.InputTokens != 3 || usage.OutputTokens != 2 {
		t.Fatalf("usage: %+v %v", usage, err)
	}
	// The revoke boundary is separate from the request path: revocation must
	// not replay request transitions. Its crash boundary belongs to the
	// launcher controller context, not to this handler.
	before := len(got)
	if err := g.Revoke(intent); err != nil {
		t.Fatal(err)
	}
	if len(got) != before {
		t.Fatalf("revoke emitted request transitions: %v", gatewayTransitionsOnly(got))
	}
}

func TestGatewayRequestIdenticalWithoutObserver(t *testing.T) {
	g, token, intent := durableTransitionFixture(t, "intent-no-observer")
	w, req := streamingChatRequest(context.Background(), token, intent)
	g.ServeHTTP(w, req)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "[DONE]") {
		t.Fatalf("request without observer: %d %s", w.Code, w.Body.String())
	}
	usage, err := g.Summary(intent)
	if err != nil || usage.Requests != 1 || usage.InputTokens != 3 || usage.OutputTokens != 2 || usage.BillingSource != "go" {
		t.Fatalf("usage without observer: %+v %v", usage, err)
	}
	if err := g.Revoke(intent); err != nil {
		t.Fatal(err)
	}
}
