//go:build !windows

package contract_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type probeRequest struct {
	Method string
	Header http.Header
	Body   []byte
}

func TestUSDProbeCurlRequestAndSanitizedDiagnostics(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}
	if _, err := exec.LookPath("curl"); err != nil {
		t.Skip("curl not installed")
	}
	script, err := filepath.Abs(filepath.Join("..", "scripts", "m5", "usd_probe.py"))
	if err != nil {
		t.Fatal(err)
	}
	requests := make(chan probeRequest, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		requests <- probeRequest{Method: r.Method, Header: r.Header.Clone(), Body: body}
		switch r.URL.Path {
		case "/ok":
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"id":"probe-ok","model":"deepseek-v4.1-flash","created":1797777700,"choices":[{"message":{"content":"OK"}}],"usage":{"completion_tokens":8,"cost":0,"opencode":{"allowance":6.03e-06,"billing_source":"go","list_cost":1.005e-05},"prompt_tokens":35,"total_tokens":43}}`)
		case "/forbidden":
			w.Header().Set("Server", "cloudflare")
			w.Header().Set("CF-RAY", "test-ray-123")
			w.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(w, "error code: 1010")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	root := t.TempDir()
	keyPath := filepath.Join(root, "provider.key")
	const secret = "probe-secret-value-123"
	if err := os.WriteFile(keyPath, []byte(secret+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	run := func(path string) (string, error) {
		t.Helper()
		diag := filepath.Join(root, strings.TrimPrefix(path, "/")+".json")
		cmd := exec.Command(python, script,
			"--campaign", "m5-test-probe",
			"--model", "opencode-go/deepseek-v4.1-flash",
			"--key-file", keyPath,
			"--endpoint", server.URL+path,
			"--diagnostic-out", diag,
		)
		cmd.Env = append(os.Environ(), "PYTHONDONTWRITEBYTECODE=1", "NO_PROXY=127.0.0.1,localhost", "no_proxy=127.0.0.1,localhost")
		out, err := cmd.CombinedOutput()
		raw, readErr := os.ReadFile(diag)
		if readErr != nil {
			t.Fatalf("diagnostic %s not written: %v; output=%s", path, readErr, out)
		}
		if strings.Contains(string(out), secret) || strings.Contains(string(raw), secret) {
			t.Fatalf("credential leaked in output/diagnostic for %s", path)
		}
		return string(raw), err
	}

	raw, err := run("/ok")
	if err != nil {
		t.Fatalf("successful probe failed: %v %s", err, raw)
	}
	var okDiag map[string]any
	if err := json.Unmarshal([]byte(raw), &okDiag); err != nil {
		t.Fatal(err)
	}
	if okDiag["outcome"] != "ok" || okDiag["http_status"].(float64) != 200 {
		t.Fatalf("success diagnostic wrong: %v", okDiag)
	}
	req := <-requests
	if req.Method != http.MethodPost || req.Header.Get("User-Agent") != "curl/8.7.1" || req.Header.Get("Accept") != "application/json" || req.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("request client/headers wrong: %s %+v", req.Method, req.Header)
	}
	if req.Header.Get("Authorization") != "Bearer "+secret {
		t.Fatal("request missing bearer credential from private key file")
	}
	var body map[string]any
	if err := json.Unmarshal(req.Body, &body); err != nil {
		t.Fatal(err)
	}
	if body["model"] != "opencode-go/deepseek-v4.1-flash" || body["stream"] != false || body["max_tokens"].(float64) != 32 {
		t.Fatalf("probe body wrong: %s", req.Body)
	}
	if headers, _ := okDiag["request"].(map[string]any)["headers"].(map[string]any); headers["Authorization"] != nil {
		t.Fatalf("diagnostic leaked authorization header: %v", okDiag["request"])
	}
	client, _ := okDiag["client"].(map[string]any)
	if client["name"] != "curl" || client["user_agent"] != "curl/8.7.1" {
		t.Fatalf("diagnostic client wrong: %v", client)
	}

	raw, err = run("/forbidden")
	if err == nil {
		t.Fatal("403 probe reported success")
	}
	<-requests
	var failDiag map[string]any
	if err := json.Unmarshal([]byte(raw), &failDiag); err != nil {
		t.Fatal(err)
	}
	if failDiag["outcome"] != "http_error" || failDiag["http_status"].(float64) != 403 || failDiag["error_code"] != "1010" || failDiag["cloudflare_ray"] != "test-ray-123" {
		t.Fatalf("failure diagnostic missing status/code/ray: %v", failDiag)
	}
}
