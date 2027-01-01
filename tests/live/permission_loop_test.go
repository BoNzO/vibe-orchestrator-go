//go:build !windows

package live_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
)

type permissionLoopMock struct {
	srv       *httptest.Server
	mu        sync.Mutex
	agentTurn int
	work      string
}

func newPermissionLoopMock(t *testing.T, work string) *permissionLoopMock {
	t.Helper()
	m := &permissionLoopMock{work: work}
	mux := http.NewServeMux()
	mux.HandleFunc("/openai/v1/chat/completions", m.handle)
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"deepseek-v4.1-flash"}]}`))
	})
	m.srv = httptest.NewServer(mux)
	t.Cleanup(m.srv.Close)
	return m
}

func (m *permissionLoopMock) BaseURL() string { return m.srv.URL + "/openai/v1" }

func (m *permissionLoopMock) AgentTurns() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.agentTurn
}

func (m *permissionLoopMock) handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "post only", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Stream bool             `json:"stream"`
		Tools  []map[string]any `json:"tools"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || !body.Stream {
		http.Error(w, "streaming required", http.StatusBadRequest)
		return
	}
	aux := len(body.Tools) == 0
	turn := 0
	if !aux {
		m.mu.Lock()
		m.agentTurn++
		turn = m.agentTurn
		m.mu.Unlock()
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	send := func(v any) {
		raw, _ := json.Marshal(v)
		fmt.Fprintf(w, "data: %s\n\n", raw)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
	}
	chunk := func(delta map[string]any, finish any) map[string]any {
		return map[string]any{
			"id": "chatcmpl-perm", "object": "chat.completion.chunk",
			"created": time.Now().Unix(), "model": "deepseek-v4.1-flash",
			"choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": finish}},
		}
	}
	switch {
	case aux:
		send(chunk(map[string]any{"role": "assistant", "content": "probe"}, nil))
		send(chunk(map[string]any{}, "stop"))
	case turn == 1:
		// One read outside the workspace (permission ask/deny) and one inside.
		inside := filepath.Join(m.work, "file1.txt")
		calls := []any{
			map[string]any{"index": 0, "id": "call_out", "type": "function", "function": map[string]any{"name": "read", "arguments": `{"filePath":"/"}`}},
			map[string]any{"index": 1, "id": "call_in", "type": "function", "function": map[string]any{"name": "read", "arguments": fmt.Sprintf(`{"filePath":%q}`, inside)}},
		}
		send(chunk(map[string]any{"role": "assistant", "tool_calls": calls}, nil))
		send(chunk(map[string]any{}, "tool_calls"))
	default:
		send(chunk(map[string]any{"role": "assistant", "content": "done"}, nil))
		send(chunk(map[string]any{}, "stop"))
	}
	send(map[string]any{
		"id": "chatcmpl-perm", "object": "chat.completion.chunk", "created": time.Now().Unix(),
		"model": "deepseek-v4.1-flash", "choices": []any{},
		"usage": map[string]any{"prompt_tokens": 10, "completion_tokens": 5, "total_tokens": 15, "cost": 0,
			"opencode": map[string]any{"billing_source": "go", "list_cost": 0.0001, "allowance": 0.0001}},
	})
	_, _ = w.Write([]byte("data: [DONE]\n\n"))
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

func workerPermissionConfig(baseURL string, permissions map[string]string) string {
	model := "vibe-gateway/deepseek-v4.1-flash"
	cfg := map[string]any{
		"model": model, "autoupdate": false, "share": "disabled", "plugin": []string{},
		"agent":      map[string]any{"deepseek-v4.1-flash": map[string]any{"model": model}},
		"permission": permissions,
		"provider": map[string]any{
			"vibe-gateway": map[string]any{
				"npm": "@ai-sdk/openai-compatible", "name": "Vibe Gateway",
				"options": map[string]any{"baseURL": baseURL, "apiKey": "mock-token"},
				"models": map[string]any{
					"deepseek-v4.1-flash": map[string]any{
						"name": "DeepSeek V4.1 Flash", "limit": map[string]any{"context": 65536, "output": 8192},
					},
				},
			},
		},
	}
	raw, _ := json.Marshal(cfg)
	return string(raw)
}

func runFrozenWorkerCLI(t *testing.T, bin, work, home, config string, ctx context.Context) (string, string, int) {
	t.Helper()
	for _, dir := range []string{
		filepath.Join(home, ".local", "share", "opencode"),
		filepath.Join(home, ".config"), filepath.Join(home, ".cache"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.CommandContext(ctx, bin, "--pure", "run", "--format", "json", "--agent", "build",
		"--model", "vibe-gateway/deepseek-v4.1-flash", "--dir", work, "--title", "vibe", "--", "do task")
	cmd.Dir = work
	cmd.Env = []string{
		"HOME=" + home,
		"XDG_CONFIG_HOME=" + filepath.Join(home, ".config"),
		"XDG_DATA_HOME=" + filepath.Join(home, ".local", "share"),
		"XDG_CACHE_HOME=" + filepath.Join(home, ".cache"),
		"PATH=" + os.Getenv("PATH"),
		"TERM=dumb",
		"NO_COLOR=1",
		"OPENCODE_CONFIG_CONTENT=" + config,
		"OPENCODE_DISABLE_MODELS_FETCH=true",
		"OPENCODE_DISABLE_PROJECT_CONFIG=true",
	}
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	exit := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			exit = ee.ExitCode()
		} else {
			t.Fatal(err)
		}
	}
	return stdout.String(), stderr.String(), exit
}

// TestRealCLIPermissionAskStopsMidLoopAndExplicitDenyReachesStop pins the R17
// cause with the frozen OpenCode CLI and a simulated provider: the built-in
// external_directory "ask" rule is auto-rejected non-interactively, and the
// CLI exits 0 with last step_finish "tool-calls"; explicitly denying
// external_directory/doom_loop turns the rejected call into a normal tool
// error so the loop continues to a terminal step_finish "stop".
func TestRealCLIPermissionAskStopsMidLoopAndExplicitDenyReachesStop(t *testing.T) {
	if os.Getenv("VIBE_LIVE") != "1" {
		t.Skip("live tier disabled; run `make check-live` (needs the opencode binary)")
	}
	bin, err := exec.LookPath("opencode")
	if err != nil {
		t.Fatalf("VIBE_LIVE=1 but opencode is not installed: %v", err)
	}
	basePermissions := map[string]string{
		"bash": "deny", "webfetch": "deny", "task": "deny", "skill": "deny", "edit": "allow", "read": "allow",
	}
	for _, tc := range []struct {
		name       string
		permission map[string]string
		wantStop   bool
		wantTurns  int
	}{
		{"ask_is_auto_rejected_exit0_tool_calls", basePermissions, false, 1},
		{"explicit_deny_reaches_terminal_stop", func() map[string]string {
			p := map[string]string{}
			for k, v := range basePermissions {
				p[k] = v
			}
			p["external_directory"] = "deny"
			p["doom_loop"] = "deny"
			return p
		}(), true, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			work := filepath.Join(root, "work")
			if err := os.MkdirAll(work, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(work, "file1.txt"), []byte("inside\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			for _, args := range [][]string{
				{"init", "-q"},
				{"-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "add", "."},
				{"-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "commit", "-qm", "base"},
			} {
				cmd := exec.Command("git", append([]string{"-C", work}, args...)...)
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("git %v: %v %s", args, err, out)
				}
			}
			mock := newPermissionLoopMock(t, work)
			ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
			defer cancel()
			stdout, stderr, exit := runFrozenWorkerCLI(t, bin, work, filepath.Join(root, "home"), workerPermissionConfig(mock.BaseURL(), tc.permission), ctx)
			if exit != 0 {
				t.Fatalf("exit=%d stderr=%s", exit, stderr)
			}
			if got := mock.AgentTurns(); got != tc.wantTurns {
				t.Fatalf("agent turns=%d, want %d; stderr=%s", got, tc.wantTurns, stderr)
			}
			res, parseErr := opencode.ParseStream(strings.NewReader(stdout), 0)
			if tc.wantStop {
				if parseErr != nil || res.TerminalReason != "stop" || res.Text() != "done" {
					t.Fatalf("fixed config did not reach terminal stop: parseErr=%v result=%+v\nstderr=%s", parseErr, res, stderr)
				}
				if strings.Contains(stderr, "auto-rejecting") {
					t.Fatalf("fixed config still triggered auto-reject: %s", stderr)
				}
				return
			}
			if parseErr == nil || !strings.Contains(parseErr.Error(), `terminal="tool-calls"`) || res.TerminalReason != "tool-calls" {
				t.Fatalf("ask config did not reproduce exit-0 tool-calls: parseErr=%v result=%+v", parseErr, res)
			}
			if !strings.Contains(stderr, "auto-rejecting") {
				t.Fatalf("ask reproduction missing auto-reject diagnostic: %s", stderr)
			}
		})
	}
}
