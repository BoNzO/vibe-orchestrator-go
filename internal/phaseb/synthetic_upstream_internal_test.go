package phaseb

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func syntheticRequest(t *testing.T, body string) *http.Request {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, "http://127.0.0.1:9/v1/chat/completions", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	return req
}

func syntheticBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	return string(raw)
}

// The title request is a plain JSON completion with no tools and must not
// depend on any network.
func TestSyntheticUpstreamTitleContract(t *testing.T) {
	req := syntheticRequest(t, `{"model":"m","stream":false,"messages":[{"role":"user","content":"title"}]}`)
	resp, err := newSyntheticUpstream("").RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") {
		t.Fatalf("title response: %d %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	raw := syntheticBody(t, resp)
	var body struct {
		Object string `json:"object"`
		Usage  struct {
			InputTokens  int64 `json:"prompt_tokens"`
			OutputTokens int64 `json:"completion_tokens"`
			OpenCode     struct {
				Billing string `json:"billing_source"`
			} `json:"opencode"`
		} `json:"usage"`
	}
	if err := json.Unmarshal([]byte(raw), &body); err != nil {
		t.Fatal(err)
	}
	if body.Object != "chat.completion" || body.Usage.OpenCode.Billing != "go" || body.Usage.InputTokens <= 0 {
		t.Fatalf("title contract: %s", raw)
	}
}

// The first agent turn offers tools and receives a streamed tool call; the
// final turn after a tool result receives a streamed answer. Both streams carry
// usage, billing_source and [DONE].
func TestSyntheticUpstreamStreamContract(t *testing.T) {
	toolBody := `{"model":"m","stream":true,"messages":[{"role":"user","content":"work"}],"tools":[{"type":"function","function":{"name":"read"}}]}`
	resp, err := newSyntheticUpstream("").RoundTrip(syntheticRequest(t, toolBody))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatalf("tool response type: %q", resp.Header.Get("Content-Type"))
	}
	toolStream := syntheticBody(t, resp)
	for _, want := range []string{"tool_calls", "call_vibe_fixture", `"usage"`, `"billing_source":"go"`, "data: [DONE]"} {
		if !strings.Contains(toolStream, want) {
			t.Fatalf("tool stream missing %q: %s", want, toolStream)
		}
	}

	finalBody := `{"model":"m","stream":true,"messages":[{"role":"user","content":"work"},{"role":"tool","content":"result"}],"tools":[{"type":"function","function":{"name":"read"}}]}`
	resp, err = newSyntheticUpstream("").RoundTrip(syntheticRequest(t, finalBody))
	if err != nil {
		t.Fatal(err)
	}
	finalStream := syntheticBody(t, resp)
	for _, want := range []string{"fixture complete", `"usage"`, `"billing_source":"go"`, "data: [DONE]"} {
		if !strings.Contains(finalStream, want) {
			t.Fatalf("final stream missing %q: %s", want, finalStream)
		}
	}
}

// A malformed or unauthenticated-shaped request is rejected without touching
// the network.
func TestSyntheticUpstreamRejectsInvalidRequest(t *testing.T) {
	if resp, err := newSyntheticUpstream("").RoundTrip(syntheticRequest(t, "{")); err == nil {
		if resp != nil {
			_ = resp.Body.Close()
		}
		t.Fatal("malformed body accepted")
	}
	if resp, err := newSyntheticUpstream("").RoundTrip(&http.Request{}); err == nil {
		if resp != nil {
			_ = resp.Body.Close()
		}
		t.Fatal("empty request accepted")
	}
}

func TestSyntheticUpstreamWritesControllerMarker(t *testing.T) {
	resp, err := newSyntheticUpstream("").RoundTrip(syntheticRequest(t, `{"model":"m","stream":true,"messages":[{"role":"user","content":"work"}],"tools":[{"type":"function","function":{"name":"write"}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	raw := syntheticBody(t, resp)
	first := strings.TrimPrefix(strings.Split(raw, "\n")[0], "data: ")
	var event struct {
		Choices []struct {
			Delta struct {
				ToolCalls []struct {
					Function struct {
						Name      string
						Arguments string
					} `json:"function"`
				} `json:"tool_calls"`
			} `json:"delta"`
		} `json:"choices"`
	}
	if err := json.Unmarshal([]byte(first), &event); err != nil {
		t.Fatal(err)
	}
	if len(event.Choices) != 1 || len(event.Choices[0].Delta.ToolCalls) != 1 {
		t.Fatal("missing tool call")
	}
	call := event.Choices[0].Delta.ToolCalls[0].Function
	var args struct {
		FilePath string
		Content  string
	}
	if err := json.Unmarshal([]byte(call.Arguments), &args); err != nil {
		t.Fatal(err)
	}
	if call.Name != "write" || args.FilePath != "/workspace/app.txt" || args.Content != "V1_CONTROLLER_IN_VM_OK\n" {
		t.Fatalf("wrong fixture mutation: %s %+v", call.Name, args)
	}
}

// X and R get role-specific final answers selected by the model ID; Y keeps
// the worker tool-call stream. The plan and review must decode.
func TestSyntheticUpstreamRoleAnswers(t *testing.T) {
	planBody := `{"model":"plan","stream":true,"messages":[{"role":"user","content":"plan"}],"tools":[{"type":"function","function":{"name":"read"}}]}`
	resp, err := newSyntheticUpstream("").RoundTrip(syntheticRequest(t, planBody))
	if err != nil {
		t.Fatal(err)
	}
	planStream := syntheticBody(t, resp)
	if !strings.Contains(planStream, "controller-marker") || !strings.Contains(planStream, "data: [DONE]") {
		t.Fatalf("plan stream: %s", planStream)
	}
	reviewBody := `{"model":"review","stream":true,"messages":[{"role":"user","content":"review"}],"tools":[{"type":"function","function":{"name":"read"}}]}`
	resp, err = newSyntheticUpstream("").RoundTrip(syntheticRequest(t, reviewBody))
	if err != nil {
		t.Fatal(err)
	}
	reviewStream := syntheticBody(t, resp)
	if !strings.Contains(reviewStream, `\"verdict\":\"APPROVE\"`) || !strings.Contains(reviewStream, "data: [DONE]") {
		t.Fatalf("review stream: %s", reviewStream)
	}
	workerBody := `{"model":"synthetic","stream":true,"messages":[{"role":"user","content":"work"}],"tools":[{"type":"function","function":{"name":"write"}}]}`
	resp, err = newSyntheticUpstream("").RoundTrip(syntheticRequest(t, workerBody))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(syntheticBody(t, resp), "tool_calls") {
		t.Fatal("worker stream lost the tool call")
	}
}

// Review prompts (reviewer and supervisor) must yield a review that echoes the
// run-scoped task id, including when the content arrives as structured parts.
func TestSyntheticUpstreamReviewEchoesTaskID(t *testing.T) {
	body := `{"model":"synthetic","stream":true,"messages":[{"role":"user","content":"You are Reviewer R. Review the implementation of task t1.\nSet \"task_id\" to \"run.t1\"."}],"tools":[{"type":"function","function":{"name":"write"}}]}`
	resp, err := newSyntheticUpstream("").RoundTrip(syntheticRequest(t, body))
	if err != nil {
		t.Fatal(err)
	}
	stream := syntheticBody(t, resp)
	if !strings.Contains(stream, `\"task_id\":\"run.t1\"`) || !strings.Contains(stream, `\"verdict\":\"APPROVE\"`) {
		t.Fatalf("review stream: %s", stream)
	}
	structured := `{"model":"synthetic","stream":true,"messages":[{"role":"user","content":[{"type":"text","text":"You are Architect X supervising task t1. Set \"task_id\" to \"run.t1\"."}]}]}`
	resp, err = newSyntheticUpstream("").RoundTrip(syntheticRequest(t, structured))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(syntheticBody(t, resp), `\"task_id\":\"run.t1\"`) {
		t.Fatal("structured content not parsed")
	}
}

// The isolated reviewer receives a short message naming its prompt file; the
// run-scoped task id lives in that path.
func TestSyntheticUpstreamReviewReadsTaskIDFromPromptFile(t *testing.T) {
	body := `{"model":"review","stream":true,"messages":[{"role":"user","content":"Read and follow the instructions in /run/.vibe-review/review-run-phaseb.v1.t42-1-review.md. Answer."}]}`
	resp, err := newSyntheticUpstream("").RoundTrip(syntheticRequest(t, body))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(syntheticBody(t, resp), `\"task_id\":\"run-phaseb.v1.t42\"`) {
		t.Fatal("task id not derived from the prompt file")
	}
}
