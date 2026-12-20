//go:build !windows

package contract_test

import (
	"crypto/sha256"
	"encoding/hex"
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

type probeV3Request struct {
	Method string
	Path   string
	Header http.Header
	Body   []byte
}

func TestUSDProbeV3EntireRequestBothModelsAndDiagnostics(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}
	if _, err := exec.LookPath("curl"); err != nil {
		t.Skip("curl not installed")
	}
	script, err := filepath.Abs(filepath.Join("..", "scripts", "m5", "usd_probe_v3.py"))
	if err != nil {
		t.Fatal(err)
	}
	const endpointPath = "/inference/go/openai/v1/chat/completions"
	requests := make(chan probeV3Request, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.URL.Path != endpointPath && r.URL.Path != "/forbidden" {
			http.NotFound(w, r)
			return
		}
		requests <- probeV3Request{Method: r.Method, Path: r.URL.Path, Header: r.Header.Clone(), Body: body}
		if r.URL.Path == "/forbidden" {
			w.Header().Set("Server", "cloudflare")
			w.Header().Set("CF-RAY", "test-v3-ray")
			w.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(w, "error code: 1010")
			return
		}
		var req map[string]any
		_ = json.Unmarshal(body, &req)
		model, _ := req["model"].(string)
		listCost := 0.0
		switch model {
		case "deepseek-v4.1-flash":
			listCost = 1.005e-05
		case "claude-haiku-5-5":
			listCost = 3.6e-06
		default:
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, `{"error":{"type":"server_error","message":"model not included"}}`)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		resp := map[string]any{
			"id": "probe-" + model, "model": model, "created": 1797777700,
			"choices": []any{map[string]any{"message": map[string]any{"content": "OK"}}},
			"usage": map[string]any{
				"completion_tokens": 8, "cost": 0,
				"opencode":      map[string]any{"allowance": listCost * 0.6, "billing_source": "go", "list_cost": listCost},
				"prompt_tokens": 35, "total_tokens": 43,
			},
		}
		raw, _ := json.Marshal(resp)
		_, _ = w.Write(raw)
	}))
	defer server.Close()
	root := t.TempDir()
	keyPath := filepath.Join(root, "provider.key")
	const secret = "probe-v3-secret-value"
	if err := os.WriteFile(keyPath, []byte(secret+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	run := func(model, endpoint, diag string) (string, map[string]any, error) {
		t.Helper()
		cmd := exec.Command(python, script,
			"--campaign", "m5-test-probe-v3",
			"--model", model,
			"--key-file", keyPath,
			"--endpoint", endpoint,
			"--diagnostic-out", diag,
		)
		cmd.Env = append(os.Environ(), "PYTHONDONTWRITEBYTECODE=1", "NO_PROXY=127.0.0.1,localhost", "no_proxy=127.0.0.1,localhost")
		out, err := cmd.CombinedOutput()
		raw, readErr := os.ReadFile(diag)
		if readErr != nil {
			t.Fatalf("diagnostic not written: %v; output=%s", readErr, out)
		}
		if strings.Contains(string(out), secret) || strings.Contains(string(raw), secret) {
			t.Fatalf("credential leaked for %s", model)
		}
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		return string(out), doc, err
	}

	models := []struct {
		canonical string
		api       string
		listCost  float64
	}{
		{"opencode-go/deepseek-v4.1-flash", "deepseek-v4.1-flash", 1.005e-05},
		{"opencode-go/claude-haiku-5-5", "claude-haiku-5-5", 3.6e-06},
	}
	sessions := map[string]bool{}
	for _, tc := range models {
		diag := filepath.Join(root, tc.api+".json")
		_, doc, err := run(tc.canonical, server.URL+endpointPath, diag)
		if err != nil {
			t.Fatalf("%s probe failed: %v diag=%v", tc.canonical, err, doc)
		}
		req := <-requests
		if req.Method != http.MethodPost || req.Path != endpointPath {
			t.Fatalf("%s request line wrong: %s %s", tc.canonical, req.Method, req.Path)
		}
		if req.Header.Get("User-Agent") != "curl/8.7.1" || req.Header.Get("Accept") != "application/json" || req.Header.Get("Content-Type") != "application/json" || req.Header.Get("Authorization") != "Bearer "+secret {
			t.Fatalf("%s headers wrong: %+v", tc.canonical, req.Header)
		}
		intent := "probe:m5-test-probe-v3:" + tc.canonical
		sum := sha256.Sum256([]byte("vibe-provider-session:" + intent))
		wantSession := hex.EncodeToString(sum[:16])
		if got := req.Header.Get("X-Opencode-Session"); got != wantSession {
			t.Fatalf("%s session = %q, want %q", tc.canonical, got, wantSession)
		}
		if sessions[wantSession] {
			t.Fatalf("session reused across models: %s", wantSession)
		}
		sessions[wantSession] = true
		var body map[string]any
		if err := json.Unmarshal(req.Body, &body); err != nil {
			t.Fatal(err)
		}
		if body["model"] != tc.api || body["stream"] != false || body["max_tokens"].(float64) != 32 {
			t.Fatalf("%s body mismatch: %s", tc.canonical, req.Body)
		}
		msgs, _ := body["messages"].([]any)
		if len(msgs) != 1 || msgs[0].(map[string]any)["role"] != "user" || msgs[0].(map[string]any)["content"] != "Reply with exactly: OK" {
			t.Fatalf("%s messages mismatch: %s", tc.canonical, req.Body)
		}
		if doc["outcome"] != "ok" || doc["http_status"].(float64) != 200 || doc["requested_model"] != tc.canonical || doc["probe_intent"] != intent {
			t.Fatalf("%s diagnostic identity/status wrong: %v", tc.canonical, doc)
		}
		reqDoc := doc["request"].(map[string]any)
		if reqDoc["model"] != tc.api {
			t.Fatalf("%s diagnostic body model wrong: %v", tc.canonical, reqDoc)
		}
		headersDoc := reqDoc["headers"].(map[string]any)
		if headersDoc["Authorization"] != nil || headersDoc["x-opencode-session"] != wantSession {
			t.Fatalf("%s diagnostic headers wrong: %v", tc.canonical, headersDoc)
		}
		usage := doc["usage"].(map[string]any)["opencode"].(map[string]any)
		if usage["list_cost"].(float64) != tc.listCost || usage["billing_source"] != "go" {
			t.Fatalf("%s usage not read correctly: %v", tc.canonical, usage)
		}
	}

	_, failDoc, err := run("opencode-go/deepseek-v4.1-flash", server.URL+"/forbidden", filepath.Join(root, "forbidden.json"))
	if err == nil {
		t.Fatal("403 probe reported success")
	}
	<-requests
	if failDoc["outcome"] != "http_error" || failDoc["http_status"].(float64) != 403 || failDoc["error_code"] != "1010" || failDoc["cloudflare_ray"] != "test-v3-ray" {
		t.Fatalf("failure diagnostic missing fields: %v", failDoc)
	}
}
