package gateway_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
)

func readyUsage(percent int) gateway.UsageStatus {
	return gateway.UsageStatus{
		Rolling: gateway.UsageMeter{Status: "ok", Percent: percent, ResetsAt: "2030-01-01T00:00:00Z"},
		Weekly:  gateway.UsageMeter{Status: "ok", Percent: percent, ResetsAt: "2030-01-06T00:00:00Z"},
		Monthly: gateway.UsageMeter{Status: "ok", Percent: percent, ResetsAt: "2030-02-01T00:00:00Z"},
	}
}

func TestEvaluateQuotaDistinguishesAllOperationalStates(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	ttl := 10 * time.Minute
	// available
	d := gateway.EvaluateQuota(readyUsage(20), nil, now.Add(-time.Minute), now, ttl, 10)
	if d.Status != gateway.QuotaAvailable || !d.AuthoritativeAvailable {
		t.Fatalf("available: %+v", d)
	}
	// insufficient headroom
	d = gateway.EvaluateQuota(readyUsage(95), nil, now, now, ttl, 10)
	if d.Status != gateway.QuotaInsufficient {
		t.Fatalf("insufficient: %+v", d)
	}
	// unknown / invalid meters / missing timestamp / future timestamp
	if d := gateway.EvaluateQuota(gateway.UsageStatus{}, nil, now, now, ttl, 10); d.Status != gateway.QuotaUnknown {
		t.Fatalf("unknown: %+v", d)
	}
	if d := gateway.EvaluateQuota(readyUsage(20), nil, time.Time{}, now, ttl, 10); d.Status != gateway.QuotaUnknown {
		t.Fatalf("missing timestamp: %+v", d)
	}
	if d := gateway.EvaluateQuota(readyUsage(20), nil, now.Add(time.Minute), now, ttl, 10); d.Status != gateway.QuotaUnknown {
		t.Fatalf("future timestamp: %+v", d)
	}
	// stale
	if d := gateway.EvaluateQuota(readyUsage(20), nil, now.Add(-11*time.Minute), now, ttl, 10); d.Status != gateway.QuotaStale {
		t.Fatalf("stale: %+v", d)
	}
	// rate limited window
	rl := readyUsage(20)
	rl.Weekly.Status = "rate-limited"
	rl.Weekly.Percent = 100
	if d := gateway.EvaluateQuota(rl, nil, now, now, ttl, 10); d.Status != gateway.QuotaRateLimited {
		t.Fatalf("rate-limited: %+v", d)
	}
	// probe error classes
	cases := []struct {
		err  error
		want gateway.QuotaStatus
	}{
		{&gateway.ProbeError{Class: gateway.RefusalQuotaExhausted, Message: "quota", PotentiallyReceived: true}, gateway.QuotaInsufficient},
		{&gateway.ProbeError{Class: gateway.RefusalRateLimit, Message: "rate", PotentiallyReceived: true}, gateway.QuotaRateLimited},
		{&gateway.ProbeError{Class: gateway.RefusalAuthentication, Message: "auth", PotentiallyReceived: true}, gateway.QuotaAuthFailed},
		{&gateway.ProbeError{Class: gateway.RefusalTimeout, Message: "timeout", PotentiallyReceived: true}, gateway.QuotaTimeout},
		{&gateway.ProbeError{Class: gateway.RefusalConnectionReset, Message: "reset", PotentiallyReceived: true}, gateway.QuotaConnectionReset},
		{&gateway.ProbeError{Class: gateway.RefusalUnknown, Message: "pre-send", PotentiallyReceived: false}, gateway.QuotaRefusedBeforeSend},
		{&gateway.ProbeError{Class: gateway.RefusalRelayError, Message: "relay", PotentiallyReceived: true}, gateway.QuotaPossiblyReceived},
		{errors.New("unexpected"), gateway.QuotaUnknown},
	}
	for _, tc := range cases {
		d := gateway.EvaluateQuota(readyUsage(20), tc.err, now, now, ttl, 10)
		if d.Status != tc.want || d.AuthoritativeAvailable {
			t.Fatalf("probe err %v -> %+v, want %s", tc.err, d, tc.want)
		}
	}
	// invalid policy fails closed
	if d := gateway.EvaluateQuota(readyUsage(20), nil, now, now, 0, 10); d.Status != gateway.QuotaUnknown {
		t.Fatalf("zero ttl: %+v", d)
	}
	if d := gateway.EvaluateQuota(readyUsage(20), nil, now, now, ttl, 101); d.Status != gateway.QuotaUnknown {
		t.Fatalf("invalid margin: %+v", d)
	}
}

func TestProbeUsageClassifiesQuotaRateAuthTimeoutResetAndInvalid(t *testing.T) {
	now := time.Now().UTC()
	cases := []struct {
		name       string
		status     int
		body       string
		wantStatus gateway.QuotaStatus
		wantClass  gateway.RefusalClass
	}{
		{"quota-429", 429, `{"error":{"type":"GoUsageLimitError","message":"weekly quota exhausted"}}`, gateway.QuotaInsufficient, gateway.RefusalQuotaExhausted},
		{"rate-429", 429, `{"error":{"type":"rate_limit","message":"slow down"}}`, gateway.QuotaRateLimited, gateway.RefusalRateLimit},
		{"auth-401", 401, `{"error":{"type":"invalid_api_key"}}`, gateway.QuotaAuthFailed, gateway.RefusalAuthentication},
		{"invalid-200", 200, `not-json`, gateway.QuotaUnknown, gateway.RefusalUnknown},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var paths []string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				paths = append(paths, r.URL.Path)
				if tc.status == 200 {
					w.Header().Set("Content-Type", "application/json")
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			g, err := gateway.New(srv.URL, []byte("probe-key"), srv.Client().Transport)
			if err != nil {
				t.Fatal(err)
			}
			status, perr := g.ProbeUsage(context.Background())
			d := gateway.EvaluateQuota(status, perr, now, now, time.Minute, 10)
			if d.Status != tc.wantStatus || d.Class != tc.wantClass {
				t.Fatalf("decision = %+v, want status=%s class=%s err=%v", d, tc.wantStatus, tc.wantClass, perr)
			}
			for _, p := range paths {
				if p != "/v1/usage" {
					t.Fatalf("probe sent unrelated path %q", p)
				}
			}
		})
	}
	// Timeout and connection reset probes.
	t.Run("timeout", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			<-r.Context().Done()
		}))
		defer srv.Close()
		g, _ := gateway.New(srv.URL, []byte("probe-key"), srv.Client().Transport)
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()
		status, perr := g.ProbeUsage(ctx)
		d := gateway.EvaluateQuota(status, perr, time.Now().UTC(), time.Now().UTC(), time.Minute, 10)
		if d.Status != gateway.QuotaTimeout && d.Status != gateway.QuotaPossiblyReceived && d.Status != gateway.QuotaConnectionReset {
			t.Fatalf("timeout decision = %+v err=%v", d, perr)
		}
	})
	t.Run("reset", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if hj, ok := w.(http.Hijacker); ok {
				if conn, _, err := hj.Hijack(); err == nil {
					_ = conn.Close()
				}
			}
		}))
		defer srv.Close()
		g, _ := gateway.New(srv.URL, []byte("probe-key"), srv.Client().Transport)
		status, perr := g.ProbeUsage(context.Background())
		d := gateway.EvaluateQuota(status, perr, time.Now().UTC(), time.Now().UTC(), time.Minute, 10)
		if d.Status != gateway.QuotaConnectionReset && d.Status != gateway.QuotaPossiblyReceived {
			t.Fatalf("reset decision = %+v err=%v", d, perr)
		}
	})
}
