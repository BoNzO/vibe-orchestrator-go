package gateway_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
)

func TestFixedRelayForwardsOnlyGatewayRouteAndClosesStream(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" || r.URL.RawQuery != "" || r.ContentLength < 1 || r.Header.Get("Authorization") != "Bearer synthetic-token" || r.Header.Get("X-Vibe-Intent") != "intent-1" {
			t.Errorf("unexpected forwarded request: %s %s", r.Method, r.URL.String())
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"choices\":[]}\n\ndata: [DONE]\n\n")
	}))
	defer upstream.Close()
	relay, err := gateway.NewFixedRelay(upstream.URL, upstream.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"fixture"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer synthetic-token")
	request.Header.Set("X-Vibe-Intent", "intent-1")
	w := httptest.NewRecorder()
	relay.ServeHTTP(w, request)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "[DONE]") {
		t.Fatalf("stream: %d %s", w.Code, w.Body.String())
	}
	for _, path := range []string{"/", "/v1/chat/completions?target=http://host", "/admin", "http://example.com/v1/chat/completions"} {
		r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{}`))
		r.Header.Set("Authorization", "Bearer synthetic-token")
		r.Header.Set("X-Vibe-Intent", "intent-1")
		w := httptest.NewRecorder()
		relay.ServeHTTP(w, r)
		if w.Code < 400 {
			t.Fatalf("relay admitted %s: %d", path, w.Code)
		}
	}
}

func TestFixedRelayFlushesSSEBeforeUpstreamCompletes(t *testing.T) {
	first := make(chan struct{})
	release := make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: first\n\n")
		w.(http.Flusher).Flush()
		close(first)
		<-release
		_, _ = io.WriteString(w, "data: [DONE]\n\n")
	}))
	relay, err := gateway.NewFixedRelay(upstream.URL, upstream.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(relay)
	defer func() { close(release); server.Close(); upstream.Close() }()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+"/v1/chat/completions", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer synthetic-token")
	req.Header.Set("X-Vibe-Intent", "intent-1")
	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	<-first
	buf := make([]byte, len("data: first\n\n"))
	if _, err := io.ReadFull(resp.Body, buf); err != nil || string(buf) != "data: first\n\n" {
		t.Fatalf("first SSE event was buffered: %q %v", buf, err)
	}
}

func TestFixedRelayAbortsTruncatedSSE(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: incomplete\n\n")
	}))
	defer upstream.Close()
	relay, err := gateway.NewFixedRelay(upstream.URL, upstream.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(relay)
	defer server.Close()
	req, err := http.NewRequest(http.MethodPost, server.URL+"/v1/chat/completions", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer synthetic-token")
	req.Header.Set("X-Vibe-Intent", "intent-1")
	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, err = io.ReadAll(resp.Body)
	if err == nil {
		t.Fatal("truncated SSE delivered as clean EOF")
	}
}

func TestFixedRelayAbortsOversizeResponse(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, strings.Repeat("x", (8<<20)+1))
	}))
	defer upstream.Close()
	relay, err := gateway.NewFixedRelay(upstream.URL, upstream.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(relay)
	defer server.Close()
	req, err := http.NewRequest(http.MethodPost, server.URL+"/v1/chat/completions", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer synthetic-token")
	req.Header.Set("X-Vibe-Intent", "intent-1")
	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, err = io.Copy(io.Discard, resp.Body)
	if err == nil {
		t.Fatal("oversize response delivered as clean EOF")
	}
}

func TestFixedRelayCancelsUpstreamWhenWorkerDisconnects(t *testing.T) {
	canceled := make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: first\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
		close(canceled)
	}))
	defer upstream.Close()
	relay, err := gateway.NewFixedRelay(upstream.URL, upstream.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(relay)
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+"/v1/chat/completions", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer synthetic-token")
	req.Header.Set("X-Vibe-Intent", "intent-1")
	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, len("data: first\n\n"))
	if _, err := io.ReadFull(resp.Body, buf); err != nil {
		t.Fatal(err)
	}
	cancel()
	_ = resp.Body.Close()
	select {
	case <-canceled:
	case <-time.After(2 * time.Second):
		t.Fatal("upstream request survived worker disconnect")
	}
}

func TestFixedRelayAbortsUpstreamDisconnect(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		conn, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		_, _ = io.WriteString(conn, "HTTP/1.1 200 OK\r\nContent-Type: text/event-stream\r\nContent-Length: 100\r\n\r\ndata: partial\n\n")
		_ = conn.Close()
	}))
	defer upstream.Close()
	relay, err := gateway.NewFixedRelay(upstream.URL, upstream.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(relay)
	defer server.Close()
	req, err := http.NewRequest(http.MethodPost, server.URL+"/v1/chat/completions", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer synthetic-token")
	req.Header.Set("X-Vibe-Intent", "intent-1")
	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, err = io.ReadAll(resp.Body)
	if err == nil {
		t.Fatal("upstream disconnect delivered as clean EOF")
	}
}

func TestFixedRelayRejectsOversizeRequestBeforeUpstream(t *testing.T) {
	called := false
	upstream := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	defer upstream.Close()
	relay, err := gateway.NewFixedRelay(upstream.URL, upstream.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(strings.Repeat("x", (1<<20)+1)))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", "Bearer synthetic-token")
	r.Header.Set("X-Vibe-Intent", "intent-1")
	w := httptest.NewRecorder()
	relay.ServeHTTP(w, r)
	if w.Code != http.StatusRequestEntityTooLarge || called {
		t.Fatalf("oversize request reached gateway: %d %v", w.Code, called)
	}
}

// I112: a pinned intent is authoritative: a harness that cannot set the
// header reaches the gateway, and a worker value never overrides it.
func TestFixedRelayPinnedIntentOverridesWorkerHeader(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Vibe-Intent") != "intent-pinned" {
			t.Errorf("pinned intent lost: %q", r.Header.Get("X-Vibe-Intent"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer upstream.Close()
	relay, err := gateway.NewFixedRelayForIntent(upstream.URL, upstream.Client().Transport, "intent-pinned")
	if err != nil {
		t.Fatal(err)
	}
	for _, sent := range []string{"", "intent-other"} {
		r := httptest.NewRequest(http.MethodPost, "/openai/v1/chat/completions", strings.NewReader(`{"model":"m"}`))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Authorization", "Bearer synthetic-token")
		if sent != "" {
			r.Header.Set("X-Vibe-Intent", sent)
		}
		w := httptest.NewRecorder()
		relay.ServeHTTP(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("sent %q: %d %s", sent, w.Code, w.Body.String())
		}
	}
	if _, err := gateway.NewFixedRelayForIntent(upstream.URL, upstream.Client().Transport, "../bad"); err == nil {
		t.Fatal("invalid pinned intent accepted")
	}
}
