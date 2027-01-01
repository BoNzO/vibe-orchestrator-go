package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
)

func TestQuotaProbeProductionConstructorInitializes(t *testing.T) {
	client, err := newQuotaUsageClient([]byte("synthetic-readonly-key"))
	if err != nil {
		t.Fatalf("production quota probe constructor failed: %v", err)
	}
	if client == nil {
		t.Fatal("production quota probe constructor returned nil client")
	}
	client.Close()
}

type quotaRoundTripFunc func(*http.Request) (*http.Response, error)

func (f quotaRoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type parsedProbe struct {
	SchemaVersion int    `json:"schema_version"`
	ErrorClass    string `json:"error_class"`
	Decision      struct {
		Status              string          `json:"status"`
		Reason              string          `json:"reason"`
		MinFreePercent      int             `json:"min_free_percent"`
		TTLSeconds          int64           `json:"ttl_seconds"`
		Authoritatively     bool            `json:"authoritative_available"`
		PotentiallyReceived bool            `json:"potentially_received"`
		ProviderStatus      json.RawMessage `json:"provider_status"`
	} `json:"decision"`
	ObservedAt string          `json:"observed_at"`
	Meters     json.RawMessage `json:"meters"`
}

func runWithFactory(t *testing.T, factory func([]byte) (quotaUsageClient, error), args ...string) (int, parsedProbe, string) {
	t.Helper()
	old := newQuotaUsageClient
	newQuotaUsageClient = factory
	t.Cleanup(func() { newQuotaUsageClient = old })
	var stdout, stderr bytes.Buffer
	rc := run(args, &stdout, &stderr)
	var parsed parsedProbe
	if err := json.Unmarshal(stdout.Bytes(), &parsed); err != nil {
		t.Fatalf("probe output is not structured JSON (rc=%d stdout=%q stderr=%q): %v", rc, stdout.String(), stderr.String(), err)
	}
	return rc, parsed, stdout.String()
}

func canonicalTempDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func keyFile(t *testing.T, dir, name, content string, mode os.FileMode) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
	return path
}

func loopbackFactory(srv *httptest.Server) func([]byte) (quotaUsageClient, error) {
	return func(key []byte) (quotaUsageClient, error) {
		return gateway.NewUsageClient(srv.URL, key, srv.Client().Transport)
	}
}

func usageBody(rolling, weekly, monthly int) string {
	itoa := func(n int) string {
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
	return `{"usage":{"rolling":{"status":"ok","percent":` + itoa(rolling) + `,"resetsAt":"r"},"weekly":{"status":"ok","percent":` + itoa(weekly) + `,"resetsAt":"w"},"monthly":{"status":"ok","percent":` + itoa(monthly) + `,"resetsAt":"m"}}}`
}

func TestQuotaProbeCommandLoopbackCases(t *testing.T) {
	dir := canonicalTempDir(t)
	key := keyFile(t, dir, "provider.key", "synthetic-loopback-key\n", 0o600)
	cases := []struct {
		name       string
		statusCode int
		body       string
		transport  http.RoundTripper
		wantExit   int
		wantStatus string
		wantClass  string
	}{
		{"available", 200, usageBody(10, 20, 30), nil, 0, "quota_available", ""},
		{"insufficient", 200, usageBody(95, 20, 30), nil, 3, "quota_insufficient", "quota_insufficient"},
		{"weekly-exhausted", 200, usageBody(10, 100, 30), nil, 3, "rate_limited", "provider_refusal"},
		{"rolling-exhausted", 200, usageBody(100, 20, 30), nil, 3, "rate_limited", "provider_refusal"},
		{"monthly-exhausted", 200, usageBody(10, 20, 100), nil, 3, "rate_limited", "provider_refusal"},
		{"malformed-response", 200, `{"usage":`, nil, 3, "quota_unknown", "invalid_provider_response"},
		{"incomplete-response", 200, `{"usage":{"rolling":{"status":"ok","percent":10,"resetsAt":"r"}}}`, nil, 3, "quota_unknown", "invalid_provider_response"},
		{"http-401", 401, `{"error":{"type":"invalid_api_key"}}`, nil, 3, "auth_failed", "provider_refusal"},
		{"http-403", 403, `{"error":{"type":"forbidden"}}`, nil, 3, "auth_failed", "provider_refusal"},
		{"http-429-quota", 429, `{"error":{"type":"GoUsageLimitError"}}`, nil, 3, "quota_insufficient", "quota_insufficient"},
		{"http-429-rate", 429, `{"error":{"type":"rate_limit"}}`, nil, 3, "rate_limited", "provider_refusal"},
		{"timeout", 200, "", quotaRoundTripFunc(func(*http.Request) (*http.Response, error) { return nil, context.DeadlineExceeded }), 3, "timeout", "transport_failure"},
		{"connection-reset", 200, "", quotaRoundTripFunc(func(*http.Request) (*http.Response, error) { return nil, syscall.ECONNRESET }), 3, "connection_reset", "transport_failure"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var usageHits, inferenceHits int
			var srv *httptest.Server
			if tc.transport == nil {
				srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodGet || r.URL.Path != "/v1/usage" {
						inferenceHits++
					} else {
						usageHits++
					}
					if tc.statusCode == 200 {
						w.Header().Set("Content-Type", "application/json")
					}
					w.WriteHeader(tc.statusCode)
					_, _ = w.Write([]byte(tc.body))
				}))
				defer srv.Close()
			}
			var factory func([]byte) (quotaUsageClient, error)
			if srv != nil {
				factory = loopbackFactory(srv)
			} else {
				factory = func(key []byte) (quotaUsageClient, error) {
					return gateway.NewUsageClient("http://127.0.0.1:1", key, tc.transport)
				}
			}
			rc, parsed, raw := runWithFactory(t, factory, "--provider-key-file", key, "--min-free-percent", "10", "--ttl-seconds", "900")
			if rc != tc.wantExit {
				t.Fatalf("exit=%d want %d output=%s", rc, tc.wantExit, raw)
			}
			if parsed.SchemaVersion != 1 || parsed.ErrorClass != tc.wantClass || parsed.Decision.Status != tc.wantStatus {
				t.Fatalf("parsed=%+v want status=%s class=%s", parsed, tc.wantStatus, tc.wantClass)
			}
			if parsed.ObservedAt == "" || parsed.Decision.MinFreePercent != 10 || parsed.Decision.TTLSeconds != 900 || len(parsed.Meters) == 0 || len(parsed.Decision.ProviderStatus) == 0 {
				t.Fatalf("probe schema fields incomplete: %+v", parsed)
			}
			if inferenceHits != 0 {
				t.Fatalf("probe sent non-usage/inference request: %d", inferenceHits)
			}
			if srv != nil && usageHits != 1 {
				t.Fatalf("usage endpoint hits=%d want 1", usageHits)
			}
			if strings.Contains(raw, "provider.key") || strings.Contains(raw, "synthetic-loopback-key") {
				t.Fatalf("probe output leaked credential path/content: %s", raw)
			}
		})
	}
}

func TestQuotaProbeCredentialAndClientDiagnostics(t *testing.T) {
	dir := canonicalTempDir(t)
	valid := keyFile(t, dir, "provider.key", "synthetic-secret-value\n", 0o600)
	public := keyFile(t, dir, "public.key", "synthetic-secret-value", 0o644)
	badChar := keyFile(t, dir, "badchar.key", "synthetic secret", 0o600)
	empty := keyFile(t, dir, "empty.key", "", 0o600)
	link := filepath.Join(dir, "link.key")
	if err := os.Symlink(valid, link); err != nil {
		t.Fatal(err)
	}
	subdir := filepath.Join(dir, "credential-dir")
	if err := os.Mkdir(subdir, 0o700); err != nil {
		t.Fatal(err)
	}
	noClient := func(key []byte) (quotaUsageClient, error) {
		t.Fatal("quota client construction called for invalid credential")
		return nil, errors.New("unreachable")
	}
	for _, tc := range []struct {
		name  string
		args  []string
		exit  int
		class string
	}{
		{"path-missing-flag", nil, 2, "credential_unavailable"},
		{"credential-missing", []string{"--provider-key-file", filepath.Join(dir, "missing.key")}, 1, "credential_unavailable"},
		{"credential-public", []string{"--provider-key-file", public}, 1, "credential_invalid"},
		{"credential-invalid-char", []string{"--provider-key-file", badChar}, 1, "credential_invalid"},
		{"credential-empty", []string{"--provider-key-file", empty}, 1, "credential_invalid"},
		{"credential-symlink", []string{"--provider-key-file", link}, 1, "credential_invalid"},
		{"credential-nonregular", []string{"--provider-key-file", subdir}, 1, "credential_invalid"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rc, parsed, raw := runWithFactory(t, noClient, tc.args...)
			if rc != tc.exit || parsed.ErrorClass != tc.class || parsed.Decision.Status != "quota_unknown" {
				t.Fatalf("rc=%d class=%s decision=%s want exit=%d class=%s raw=%s", rc, parsed.ErrorClass, parsed.Decision.Status, tc.exit, tc.class, raw)
			}
			if strings.Contains(raw, "synthetic-secret-value") {
				t.Fatalf("credential content leaked: %s", raw)
			}
		})
	}
	t.Run("client-initialization-failed", func(t *testing.T) {
		factory := func([]byte) (quotaUsageClient, error) { return nil, errors.New("sensitive-internal-detail") }
		rc, parsed, raw := runWithFactory(t, factory, "--provider-key-file", valid)
		if rc != 1 || parsed.ErrorClass != "client_initialization_failed" || parsed.Decision.Status != "quota_unknown" {
			t.Fatalf("init failure rc=%d parsed=%+v raw=%s", rc, parsed, raw)
		}
		if strings.Contains(raw, "sensitive-internal-detail") || strings.Contains(raw, "synthetic-secret-value") {
			t.Fatalf("internal/credential detail leaked: %s", raw)
		}
	})
	t.Run("nil-client-internal-error", func(t *testing.T) {
		factory := func([]byte) (quotaUsageClient, error) { return nil, nil }
		rc, parsed, raw := runWithFactory(t, factory, "--provider-key-file", valid)
		if rc != 1 || parsed.ErrorClass != "internal_error" || parsed.Decision.Status != "quota_unknown" {
			t.Fatalf("nil client rc=%d parsed=%+v raw=%s", rc, parsed, raw)
		}
	})
	t.Run("no-ledger-created-before-init", func(t *testing.T) {
		probeDir := filepath.Join(dir, "isolated")
		if err := os.Mkdir(probeDir, 0o700); err != nil {
			t.Fatal(err)
		}
		isolatedKey := keyFile(t, probeDir, "provider.key", "synthetic-key", 0o600)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(usageBody(10, 20, 30)))
		}))
		defer srv.Close()
		rc, parsed, _ := runWithFactory(t, loopbackFactory(srv), "--provider-key-file", isolatedKey)
		if rc != 0 || parsed.Decision.Status != "quota_available" {
			t.Fatalf("pre-init probe failed rc=%d parsed=%+v", rc, parsed)
		}
		entries, err := os.ReadDir(probeDir)
		if err != nil || len(entries) != 1 || entries[0].Name() != "provider.key" {
			t.Fatalf("pre-init probe mutated filesystem / created ledger: entries=%v err=%v", entries, err)
		}
	})
}

func TestQuotaProbeCompiledBinaryOfflineSmoke(t *testing.T) {
	dir := canonicalTempDir(t)
	bin := filepath.Join(dir, "m5-quota-probe")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOTOOLCHAIN=local", "GOPROXY=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build quota probe binary: %v\n%s", err, out)
	}
	missing := filepath.Join(dir, "missing.key")
	out, err := exec.Command(bin, "--provider-key-file", missing).CombinedOutput()
	if err == nil {
		t.Fatalf("missing credential unexpectedly succeeded: %s", out)
	}
	if strings.Contains(string(out), "gateway initialization failed") {
		t.Fatalf("compiled binary still fails at gateway initialization: %s", out)
	}
	var parsed parsedProbe
	if err := json.Unmarshal(bytes.TrimSpace(out), &parsed); err != nil {
		t.Fatalf("compiled binary did not emit structured JSON: %v %s", err, out)
	}
	if parsed.SchemaVersion != 1 || parsed.ErrorClass != "credential_unavailable" || parsed.Decision.Status != "quota_unknown" {
		t.Fatalf("compiled binary credential diagnostic = %+v", parsed)
	}
}
