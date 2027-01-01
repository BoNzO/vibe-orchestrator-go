package gateway

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeCampaignGuard struct {
	mu           sync.Mutex
	reserveCalls []string
	observe      []Usage
	unknown      []string
	released     []string
	reserveErr   error
	observeErr   error
	nextCallID   string
}

func (f *fakeCampaignGuard) Reserve(_ context.Context, intent, model string, boundUSD float64) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reserveCalls = append(f.reserveCalls, fmt.Sprintf("%s:%s:%g", intent, model, boundUSD))
	if f.reserveErr != nil {
		return "", f.reserveErr
	}
	if f.nextCallID != "" {
		return f.nextCallID, nil
	}
	return "call-1", nil
}

func (f *fakeCampaignGuard) Release(_ context.Context, intent, callID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.released = append(f.released, intent+":"+callID)
	return nil
}

func (f *fakeCampaignGuard) Observe(_ context.Context, intent, callID string, usage Usage) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.observeErr != nil {
		return f.observeErr
	}
	f.observe = append(f.observe, usage)
	return nil
}

func (f *fakeCampaignGuard) ObserveUnknown(_ context.Context, intent, callID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.unknown = append(f.unknown, intent+":"+callID)
	return nil
}

func TestGatewayCampaignGuardReservesAndObserves(t *testing.T) {
	upstreamCalls := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		upstreamCalls++
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"object":"chat.completion","usage":{"prompt_tokens":2,"completion_tokens":3,"cost":0.01,"opencode":{"billing_source":"balance"}}}`)
	}))
	defer upstream.Close()
	g, err := New(upstream.URL, []byte("provider-key"), upstream.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	guard := &fakeCampaignGuard{nextCallID: "call-1"}
	g.SetCampaignGuard(guard)
	limits := Limits{MaxRequests: 2, MaxRequestBytes: 4096, MaxResponseBytes: 4096, MaxOutputTokens: 32, MaxCostUSD: 1, MaxRequestCostUSD: 0.1, Timeout: time.Minute}
	token, err := g.Authorize("intent-a", Route{Provider: "opencode-go", Model: "deepseek-v4.1-flash", Path: "/v1/chat/completions"}, limits, time.Now().Add(time.Minute))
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
		t.Fatalf("campaign guarded request failed: %d %s", rec.Code, rec.Body.String())
	}
	if len(guard.reserveCalls) != 1 || guard.reserveCalls[0] != "intent-a:deepseek-v4.1-flash:0.1" {
		t.Fatalf("reserve calls: %v", guard.reserveCalls)
	}
	if len(guard.observe) != 1 || guard.observe[0].MonetaryCostUSD != 0.01 {
		t.Fatalf("observe calls: %+v", guard.observe)
	}
	if upstreamCalls != 1 {
		t.Fatalf("upstream calls = %d", upstreamCalls)
	}

	guard.reserveErr = errors.New("cap")
	req2 := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"deepseek-v4.1-flash","stream":false,"max_tokens":8}`))
	req2.Header.Set("Authorization", "Bearer "+token)
	req2.Header.Set("X-Vibe-Intent", "intent-a")
	req2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	g.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusForbidden || upstreamCalls != 1 {
		t.Fatalf("campaign denial did not stop upstream: code=%d upstream=%d", rec2.Code, upstreamCalls)
	}
}

func TestGatewayCampaignGuardRequiresBoundAndRecordsUnknown(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"choices":[]}`)
	}))
	defer upstream.Close()
	g, err := New(upstream.URL, []byte("provider-key"), upstream.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	guard := &fakeCampaignGuard{nextCallID: "call-x"}
	g.SetCampaignGuard(guard)
	limits := Limits{MaxRequests: 1, MaxRequestBytes: 4096, MaxResponseBytes: 4096, MaxOutputTokens: 32, MaxCostUSD: 1, Timeout: time.Minute}
	token, err := g.Authorize("intent-a", Route{Provider: "opencode-go", Model: "model", Path: "/v1/chat/completions"}, limits, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"model","stream":false,"max_tokens":8}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Vibe-Intent", "intent-a")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden || len(guard.reserveCalls) != 0 {
		t.Fatalf("missing request bound accepted: code=%d calls=%v", rec.Code, guard.reserveCalls)
	}
}

func TestGatewayCampaignGuardRecordsUnknownWhenUsageUnavailable(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"choices":[]}`)
	}))
	defer upstream.Close()
	g, err := New(upstream.URL, []byte("provider-key"), upstream.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	guard := &fakeCampaignGuard{nextCallID: "call-unknown"}
	g.SetCampaignGuard(guard)
	limits := Limits{MaxRequests: 1, MaxRequestBytes: 4096, MaxResponseBytes: 4096, MaxOutputTokens: 32, MaxCostUSD: 1, MaxRequestCostUSD: 0.1, Timeout: time.Minute}
	token, err := g.Authorize("intent-a", Route{Provider: "opencode-go", Model: "model", Path: "/v1/chat/completions"}, limits, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"model","stream":false,"max_tokens":8}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Vibe-Intent", "intent-a")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("missing usage accepted: %d", rec.Code)
	}
	if len(guard.unknown) != 1 || guard.unknown[0] != "intent-a:call-unknown" {
		t.Fatalf("unknown not recorded: %v", guard.unknown)
	}
}

func TestNewCampaignRequiresGuardAndUsesProductionUpstream(t *testing.T) {
	g, err := NewCampaign("https://opencode.ai/inference/go", []byte("provider-key"), &fakeCampaignGuard{})
	if err != nil {
		t.Fatal(err)
	}
	if g.ledger != nil || g.campaign == nil {
		t.Fatalf("campaign gateway wiring: ledger=%v guard=%v", g.ledger, g.campaign)
	}
	if _, err := NewCampaign("https://opencode.ai/inference/go", []byte("provider-key"), nil); err == nil {
		t.Fatal("missing campaign guard accepted")
	}
	if _, err := NewCampaign("http://127.0.0.1:1", []byte("provider-key"), &fakeCampaignGuard{}); err == nil {
		t.Fatal("fixture upstream accepted for production campaign gateway")
	}
}
