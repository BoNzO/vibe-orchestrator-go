package live_test

// Hermetic mock of an OpenAI-compatible Chat Completions endpoint.
//
// Proven shape (ADR-0015): streaming SSE is mandatory — a non-streaming
// reply leaves the agent looping with step_finish reason "unknown".
//
// OpenCode also makes auxiliary calls (session title) with no tools
// offered; those are answered with plain text. Only a request that
// offers tools and carries no role "tool" message is the agent's first
// turn and gets the scripted tool call; a request carrying the tool
// result gets the final answer.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

const mockModel = "mock-model"

type mockProvider struct {
	srv       *httptest.Server
	mu        sync.Mutex
	agentTurn int
	auxCalls  int
	messages  []map[string]any
	requests  []string
	toolName  string
	toolArgs  string
	answer    string
}

// newMockProvider starts a local server that scripts one tool call
// followed by a final answer.
func newMockProvider(t *testing.T, toolName, toolArgs, answer string) *mockProvider {
	t.Helper()
	m := &mockProvider{toolName: toolName, toolArgs: toolArgs, answer: answer}
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/models", m.handleModels)
	mux.HandleFunc("/v1/chat/completions", m.handleCompletions)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		t.Logf("mock: unexpected request %s %s", r.Method, r.URL.Path)
		http.Error(w, "mock: unsupported path", http.StatusNotFound)
	})
	m.srv = httptest.NewServer(mux)
	t.Cleanup(m.srv.Close)
	return m
}

// BaseURL is the value for provider.options.baseURL.
func (m *mockProvider) BaseURL() string { return m.srv.URL + "/v1" }

// AgentTurns reports how many requests were real agent turns: a
// tool-call round trip needs at least two.
func (m *mockProvider) AgentTurns() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.agentTurn
}

// AuxCalls reports how many auxiliary (no tools offered) requests were
// served, such as the session-title call.
func (m *mockProvider) AuxCalls() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.auxCalls
}

// ToolResult returns the content of the last role "tool" message, which
// is how OpenCode reports the tool outcome back to the model.
func (m *mockProvider) ToolResult() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := len(m.messages) - 1; i >= 0; i-- {
		if m.messages[i]["role"] != "tool" {
			continue
		}
		if s, ok := m.messages[i]["content"].(string); ok {
			return s
		}
		encoded, err := json.Marshal(m.messages[i]["content"])
		if err != nil {
			return fmt.Sprintf("%v", m.messages[i]["content"])
		}
		return string(encoded)
	}
	return ""
}

// Requests returns a compact summary of every request (diagnostics).
func (m *mockProvider) Requests() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.requests...)
}

func (m *mockProvider) handleModels(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"object": "list",
		"data": []any{map[string]any{
			"id": mockModel, "object": "model",
			"created": time.Now().Unix(), "owned_by": "mock",
		}},
	})
}

func (m *mockProvider) handleCompletions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "mock: POST only", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Stream   bool             `json:"stream"`
		Messages []map[string]any `json:"messages"`
		Tools    []map[string]any `json:"tools"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "mock: bad request body", http.StatusBadRequest)
		return
	}
	if !body.Stream {
		// Fail loud: silently answering here would hang the run instead.
		http.Error(w, "mock: streaming is required (SSE), non-streaming makes the agent loop", http.StatusBadRequest)
		return
	}

	hasToolResult := false
	for _, msg := range body.Messages {
		if msg["role"] == "tool" {
			hasToolResult = true
			break
		}
	}

	m.mu.Lock()
	m.messages = body.Messages
	roles := make([]string, 0, len(body.Messages))
	for _, msg := range body.Messages {
		roles = append(roles, fmt.Sprintf("%v", msg["role"]))
	}
	m.requests = append(m.requests, fmt.Sprintf("roles=%v tools=%d", roles, len(body.Tools)))
	aux := len(body.Tools) == 0
	if aux {
		m.auxCalls++
	} else {
		m.agentTurn++
	}
	firstAgentTurn := !aux && !hasToolResult
	m.mu.Unlock()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	flusher, _ := w.(http.Flusher)
	send := func(v any) {
		b, err := json.Marshal(v)
		if err != nil {
			return
		}
		fmt.Fprintf(w, "data: %s\n\n", b)
		if flusher != nil {
			flusher.Flush()
		}
	}

	switch {
	case aux:
		send(chunk(map[string]any{"role": "assistant", "content": "live contract probe"}, nil))
		send(chunk(map[string]any{}, "stop"))
	case firstAgentTurn:
		send(chunk(map[string]any{
			"role": "assistant",
			"tool_calls": []any{map[string]any{
				"index": 0, "id": "call_mock_1", "type": "function",
				"function": map[string]any{"name": m.toolName, "arguments": ""},
			}},
		}, nil))
		send(chunk(map[string]any{
			"tool_calls": []any{map[string]any{
				"index":    0,
				"function": map[string]any{"arguments": m.toolArgs},
			}},
		}, nil))
		send(chunk(map[string]any{}, "tool_calls"))
	default:
		send(chunk(map[string]any{"role": "assistant", "content": m.answer}, nil))
		send(chunk(map[string]any{}, "stop"))
	}

	// Usage arrives in its own chunk with an empty choices array.
	send(map[string]any{
		"id": "chatcmpl-mock", "object": "chat.completion.chunk",
		"created": time.Now().Unix(), "model": mockModel,
		"choices": []any{},
		"usage": map[string]any{
			"prompt_tokens": 10, "completion_tokens": 5, "total_tokens": 15,
		},
	})
	fmt.Fprint(w, "data: [DONE]\n\n")
	if flusher != nil {
		flusher.Flush()
	}
}

func chunk(delta map[string]any, finish any) map[string]any {
	return map[string]any{
		"id": "chatcmpl-mock", "object": "chat.completion.chunk",
		"created": time.Now().Unix(), "model": mockModel,
		"choices": []any{map[string]any{
			"index": 0, "delta": delta, "finish_reason": finish,
		}},
	}
}
