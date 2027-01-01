package runtimeauthority

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
)

type errTransport struct{}

func (errTransport) RoundTrip(*http.Request) (*http.Response, error) { return nil, io.ErrUnexpectedEOF }

func TestFenceRevokesRealGatewayGrant(t *testing.T) {
	g, err := gateway.New("http://127.0.0.1:9", []byte("synthetic-key"), errTransport{})
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	route := gateway.Route{Provider: "opencode-go", Model: "test-model", Path: "/openai/v1/chat/completions"}
	limits := gateway.Limits{MaxRequests: 1, MaxRequestBytes: 1024, MaxResponseBytes: 1024, MaxOutputTokens: 16, MaxCostUSD: 0.01, Timeout: 5 * time.Second}
	token, err := g.Authorize("intent-1", route, limits, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	// A stale token is accepted before the fence (it reaches the synthetic
	// upstream boundary and fails there, not at authorization).
	staleReq := httptest.NewRequest(http.MethodPost, "/openai/v1/chat/completions", strings.NewReader(`{}`))
	staleReq.Header.Set("Authorization", "Bearer "+token)
	staleReq.Header.Set("X-Vibe-Intent", "intent-1")
	staleReq.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, staleReq)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("pre-fence request code=%d", rec.Code)
	}
	dir := t.TempDir()
	journal := filepath.Join(dir, "state.db")
	if err := os.WriteFile(journal, []byte("j"), 0o600); err != nil {
		t.Fatal(err)
	}
	cont := filepath.Join(dir, "continuity.json")
	if err := os.WriteFile(cont, []byte(`{"version":1,"domains":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s := NewStore(filepath.Join(dir, "authority.json"))
	s.ContinuityPath = cont
	rec0, _, err := s.Create(CreateRequest{DomainRoot: dir, Journal: journal, VMName: "vm", MachineID: "m", InstanceID: "i"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.RequestFenceWithRevocation(rec0.Epoch, "test", func(context.Context) error { return g.Revoke("intent-1") }); err != nil {
		t.Fatal(err)
	}
	// The real gateway no longer knows the intent/token.
	staleReq2 := httptest.NewRequest(http.MethodPost, "/openai/v1/chat/completions", strings.NewReader(`{}`))
	staleReq2.Header.Set("Authorization", "Bearer "+token)
	staleReq2.Header.Set("X-Vibe-Intent", "intent-1")
	staleReq2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	g.ServeHTTP(rec2, staleReq2)
	if rec2.Code != http.StatusUnauthorized {
		t.Fatalf("revoked token accepted, code=%d", rec2.Code)
	}
	if err := g.Revoke("intent-1"); err == nil {
		t.Fatal("revoked grant still known")
	}
}

type jsonTransport struct{}

func (jsonTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	body := `{"object":"chat.completion","choices":[],"usage":{"prompt_tokens":3,"completion_tokens":2,"cost":0.0,"opencode":{"billing_source":"go","list_cost":0,"allowance":0.0}}}`
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
}

func TestGatewaySyntheticInferenceAccounting(t *testing.T) {
	g, err := gateway.New("http://127.0.0.1:9", []byte("synthetic-key"), jsonTransport{})
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	route := gateway.Route{Provider: "opencode-go", Model: "synthetic-model", Path: "/openai/v1/chat/completions"}
	limits := gateway.Limits{MaxRequests: 1, MaxRequestBytes: 4096, MaxResponseBytes: 4096, MaxOutputTokens: 16, MaxCostUSD: 0.01, Timeout: 5 * time.Second}
	token, err := g.Authorize("intent-2", route, limits, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/openai/v1/chat/completions", strings.NewReader(`{"model":"synthetic-model","stream":false,"max_tokens":16,"messages":[]}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Vibe-Intent", "intent-2")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "chat.completion") {
		t.Fatalf("synthetic inference code=%d body=%s", rec.Code, rec.Body.String())
	}
	if _, err := g.Summary("intent-2"); err != nil {
		t.Fatalf("usage accounting: %v", err)
	}
	if err := g.Revoke("intent-2"); err != nil {
		t.Fatal(err)
	}
}
