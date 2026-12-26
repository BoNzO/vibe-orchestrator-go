package gateway_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"syscall"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
)

type timeoutErr struct{}

func (timeoutErr) Error() string   { return "i/o timeout" }
func (timeoutErr) Timeout() bool   { return true }
func (timeoutErr) Temporary() bool { return true }

func TestRefusalClassificationIsDistinctDiagnosticOnly(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		want   gateway.RefusalClass
		code   string
	}{
		{"quota", 429, `{"error":{"type":"GoUsageLimitError","code":"GoUsageLimitError","message":"Weekly usage limit reached"}}`, gateway.RefusalQuotaExhausted, "GoUsageLimitError"},
		{"rate", 429, `{"error":{"type":"rate_limit_exceeded","message":"too many requests"}}`, gateway.RefusalRateLimit, "rate_limit_exceeded"},
		{"auth", 401, `{"error":{"type":"invalid_api_key","message":"bad key"}}`, gateway.RefusalAuthentication, "invalid_api_key"},
		{"authz", 403, `{"error":"forbidden"}`, gateway.RefusalAuthorization, ""},
		{"model", 404, `{"error":{"code":"model_not_found"}}`, gateway.RefusalModelUnavailable, "model_not_found"},
		{"model400", 400, `{"error":{"message":"unknown model requested"}}`, gateway.RefusalModelUnavailable, ""},
		{"relay", 502, `bad gateway`, gateway.RefusalRelayError, ""},
		{"unknown", 418, `teapot`, gateway.RefusalUnknown, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := gateway.ClassifyProviderRefusal(tc.status, []byte(tc.body))
			if got.Class != tc.want || got.ProviderCode != tc.code {
				t.Fatalf("classification = %+v, want class=%s code=%s", got, tc.want, tc.code)
			}
			if !got.BillableUncertain || got.AuthoritativeNoBilling || got.ReplayAllowed {
				t.Fatalf("refusal must remain unknown/no-replay: %+v", got)
			}
		})
	}
	transport := []struct {
		name string
		err  error
		want gateway.RefusalClass
	}{
		{"timeout", context.DeadlineExceeded, gateway.RefusalTimeout},
		{"nettimeout", timeoutErr{}, gateway.RefusalTimeout},
		{"reset", fmt.Errorf("read: %w", syscall.ECONNRESET), gateway.RefusalConnectionReset},
		{"eof", errors.New("unexpected EOF"), gateway.RefusalConnectionReset},
		{"relay", errors.New("dns failure"), gateway.RefusalRelayError},
		{"nil", nil, gateway.RefusalUnknown},
	}
	for _, tc := range transport {
		got := gateway.ClassifyTransportFailure(tc.err)
		if got.Class != tc.want || got.ReplayAllowed || !got.BillableUncertain {
			t.Fatalf("%s: %+v", tc.name, got)
		}
	}
	if got := gateway.ClassifyStreamFailure(false, nil); got.Class != gateway.RefusalIncompleteResponse || got.ReplayAllowed {
		t.Fatalf("incomplete stream = %+v", got)
	}
	if got := gateway.ClassifyStreamFailure(true, errors.New("missing usage")); got.Class != gateway.RefusalMissingUsage || got.ReplayAllowed {
		t.Fatalf("missing usage = %+v", got)
	}
	if got := gateway.ClassifyStreamFailure(true, nil); got.Class != gateway.RefusalUnknown {
		t.Fatalf("terminal without error = %+v", got)
	}
	var _ net.Error = timeoutErr{}
}

func TestUsageHeadroomRequiresAllWindowsAndMargin(t *testing.T) {
	ok := gateway.UsageStatus{
		Rolling: gateway.UsageMeter{Status: "ok", Percent: 40, ResetsAt: "x"},
		Weekly:  gateway.UsageMeter{Status: "ok", Percent: 30, ResetsAt: "y"},
		Monthly: gateway.UsageMeter{Status: "ok", Percent: 20, ResetsAt: "z"},
	}
	if !ok.Ready() || !ok.HeadroomOK(50) {
		t.Fatal("valid headroom refused")
	}
	if ok.HeadroomOK(61) {
		t.Fatal("insufficient rolling headroom accepted")
	}
	limited := ok
	limited.Weekly.Status = "rate-limited"
	limited.Weekly.Percent = 100
	if limited.Ready() || limited.HeadroomOK(0) {
		t.Fatal("rate-limited window accepted")
	}
	if ok.HeadroomOK(-1) || ok.HeadroomOK(101) {
		t.Fatal("invalid margin accepted")
	}
}
