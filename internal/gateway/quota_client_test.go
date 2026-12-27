package gateway_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
)

func TestUsageClientProductionConstructorAndReadOnlySurface(t *testing.T) {
	// Regression: inference gateway.New must keep refusing production+nil transport.
	if _, err := gateway.New("https://opencode.ai/inference/go", []byte("synthetic-key"), nil); err == nil || !strings.Contains(err.Error(), "durable ledger required") {
		t.Fatalf("gateway.New production nil transport regression: %v", err)
	}
	client, err := gateway.NewUsageClient("https://opencode.ai/inference/go", []byte("synthetic-key"), nil)
	if err != nil {
		t.Fatalf("read-only usage client production constructor failed: %v", err)
	}
	if client == nil {
		t.Fatal("nil usage client")
	}
	defer client.Close()
	typ := reflect.TypeOf(client)
	forbidden := map[string]bool{"Authorize": true, "Revoke": true, "ServeHTTP": true, "SetCampaignGuard": true}
	for i := 0; i < typ.NumMethod(); i++ {
		name := typ.Method(i).Name
		if forbidden[name] {
			t.Fatalf("usage client exposes inference method %s", name)
		}
		if name != "Close" && name != "ProbeUsage" {
			t.Fatalf("usage client unexpected method %s", name)
		}
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestUsageClientProbeDecisionCases(t *testing.T) {
	usage := func(rolling, weekly, monthly int, weeklyStatus string) string {
		if weeklyStatus == "" {
			weeklyStatus = "ok"
		}
		return `{"usage":{"rolling":{"status":"ok","percent":` + itoa(rolling) + `,"resetsAt":"r"},"weekly":{"status":"` + weeklyStatus + `","percent":` + itoa(weekly) + `,"resetsAt":"w"},"monthly":{"status":"ok","percent":` + itoa(monthly) + `,"resetsAt":"m"}}}`
	}
	cases := []struct {
		name       string
		status     int
		body       string
		transport  http.RoundTripper
		wantState  gateway.QuotaStatus
		wantClass  string
		wantErr    bool
		wantStatus bool
	}{
		{"available", 200, usage(10, 20, 30, ""), nil, gateway.QuotaAvailable, "", false, true},
		{"insufficient", 200, usage(95, 20, 30, ""), nil, gateway.QuotaInsufficient, "quota_insufficient", false, true},
		{"weekly-exhausted", 200, usage(10, 100, 30, ""), nil, gateway.QuotaRateLimited, "provider_refusal", false, true},
		{"rolling-exhausted", 200, usage(100, 20, 30, ""), nil, gateway.QuotaRateLimited, "provider_refusal", false, true},
		{"monthly-exhausted", 200, usage(10, 20, 100, ""), nil, gateway.QuotaRateLimited, "provider_refusal", false, true},
		{"malformed-json", 200, `{"usage":`, nil, gateway.QuotaUnknown, "invalid_provider_response", true, false},
		{"incomplete-json", 200, `{"usage":{"rolling":{"status":"ok","percent":10,"resetsAt":"r"}}}`, nil, gateway.QuotaUnknown, "invalid_provider_response", true, false},
		{"http-401", 401, `{"error":{"type":"invalid_api_key"}}`, nil, gateway.QuotaAuthFailed, "provider_refusal", true, false},
		{"http-403", 403, `{"error":{"type":"forbidden"}}`, nil, gateway.QuotaAuthFailed, "provider_refusal", true, false},
		{"http-429-quota", 429, `{"error":{"type":"GoUsageLimitError"}}`, nil, gateway.QuotaInsufficient, "quota_insufficient", true, false},
		{"http-429-rate", 429, `{"error":{"type":"rate_limit"}}`, nil, gateway.QuotaRateLimited, "provider_refusal", true, false},
		{"timeout", 200, usage(10, 20, 30, ""), roundTripFunc(func(*http.Request) (*http.Response, error) { return nil, context.DeadlineExceeded }), gateway.QuotaTimeout, "transport_failure", true, false},
		{"connection-reset", 200, usage(10, 20, 30, ""), roundTripFunc(func(*http.Request) (*http.Response, error) { return nil, syscall.ECONNRESET }), gateway.QuotaConnectionReset, "transport_failure", true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var hits, inference int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v1/usage" || r.Method != http.MethodGet {
					inference++
				}
				hits++
				if tc.status == 200 {
					w.Header().Set("Content-Type", "application/json")
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			transport := tc.transport
			if transport == nil {
				transport = srv.Client().Transport
			}
			client, err := gateway.NewUsageClient(srv.URL, []byte("synthetic-key"), transport)
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			ctx := context.Background()
			if tc.transport != nil {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, time.Second)
				defer cancel()
			}
			status, probeErr := client.ProbeUsage(ctx)
			if (probeErr != nil) != tc.wantErr {
				t.Fatalf("probe error=%v wantErr=%v", probeErr, tc.wantErr)
			}
			now := time.Now().UTC()
			decision := gateway.EvaluateQuota(status, probeErr, now, now, 15*time.Minute, 10)
			if decision.Status != tc.wantState {
				t.Fatalf("decision status=%s want %s (%+v err=%v)", decision.Status, tc.wantState, decision, probeErr)
			}
			if got := gateway.QuotaDiagnosticClass(decision, probeErr); got != tc.wantClass {
				t.Fatalf("diagnostic class=%q want %q", got, tc.wantClass)
			}
			if tc.wantStatus && !status.Ready() && decision.Status == gateway.QuotaAvailable {
				t.Fatal("available decision with not-ready status")
			}
			if hits == 0 && tc.transport == nil {
				t.Fatal("loopback usage endpoint not contacted")
			}
			if inference != 0 {
				t.Fatalf("usage client sent non-usage/inference request: %d", inference)
			}
		})
	}
}

func TestLoadProviderKeyFileValidationClasses(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	valid := filepath.Join(dir, "provider.key")
	if err := os.WriteFile(valid, []byte("synthetic-key\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	raw, err := gateway.LoadProviderKeyFile(valid)
	if err != nil || string(raw) != "synthetic-key" {
		t.Fatalf("valid credential load: %q %v", raw, err)
	}
	if _, err := gateway.LoadProviderKeyFile(filepath.Join(dir, "missing.key")); gateway.CredentialErrorClass(err) != gateway.CredentialUnavailable {
		t.Fatalf("missing credential class=%q err=%v", gateway.CredentialErrorClass(err), err)
	}
	public := filepath.Join(dir, "public.key")
	if err := os.WriteFile(public, []byte("synthetic-key"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.key")
	if err := os.Symlink(valid, link); err != nil {
		t.Fatal(err)
	}
	subdir := filepath.Join(dir, "credential-dir")
	if err := os.Mkdir(subdir, 0o700); err != nil {
		t.Fatal(err)
	}
	badChar := filepath.Join(dir, "badchar.key")
	if err := os.WriteFile(badChar, []byte("SECRET TOKEN"), 0o600); err != nil {
		t.Fatal(err)
	}
	empty := filepath.Join(dir, "empty.key")
	if err := os.WriteFile(empty, []byte(""), 0o600); err != nil {
		t.Fatal(err)
	}
	oversized := filepath.Join(dir, "large.key")
	if err := os.WriteFile(oversized, []byte(strings.Repeat("x", 4097)), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, path := range map[string]string{"public": public, "symlink": link, "directory": subdir, "badchar": badChar, "empty": empty, "oversized": oversized, "relative": "relative.key"} {
		if _, err := gateway.LoadProviderKeyFile(path); gateway.CredentialErrorClass(err) != gateway.CredentialInvalid {
			t.Fatalf("%s credential class=%q err=%v", name, gateway.CredentialErrorClass(err), err)
		}
	}
	if _, err := gateway.LoadProviderKeyFile(badChar); err != nil && strings.Contains(err.Error(), "SECRET") {
		t.Fatalf("credential error leaked content: %v", err)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
