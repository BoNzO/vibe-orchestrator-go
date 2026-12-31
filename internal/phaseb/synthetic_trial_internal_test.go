package phaseb

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestSyntheticTrialRejectsUnexpectedRequests(t *testing.T) {
	for _, tc := range []struct {
		model, message string
		stream         bool
	}{
		{"unknown", "unrecognized", false},
		{"synthetic", "unrecognized", true},
		{"review", "unrecognized", true},
		{"plan", "unrecognized", true},
	} {
		body, err := json.Marshal(map[string]any{"model": tc.model, "stream": tc.stream, "messages": []map[string]string{{"role": "user", "content": tc.message}}})
		if err != nil {
			t.Fatal(err)
		}
		req, err := http.NewRequest(http.MethodPost, "http://127.0.0.1:9/v1/chat/completions", strings.NewReader(string(body)))
		if err != nil {
			t.Fatal(err)
		}
		resp, err := newSyntheticUpstream("trial-v1").RoundTrip(req)
		if err == nil {
			raw, readErr := io.ReadAll(resp.Body)
			t.Errorf("%s unexpectedly accepted: %s (%v)", tc.model, raw, readErr)
			if err := resp.Body.Close(); err != nil {
				t.Error(err)
			}
		}
	}
}

func TestSyntheticTrialTitleHasNoToolCall(t *testing.T) {
	req, err := http.NewRequest(http.MethodPost, "http://127.0.0.1:9/v1/chat/completions",
		strings.NewReader(`{"model":"plan","stream":false,"messages":[{"role":"user","content":"Generate a title for this session"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := newSyntheticUpstream(syntheticTrialV1).RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil || resp.Header.Get("Content-Type") != "application/json" || strings.Contains(string(raw), "tool_calls") {
		t.Fatalf("invalid auxiliary response: %s (%v)", raw, err)
	}
}

func TestSyntheticTrialConfigRequiresAcceptanceBinding(t *testing.T) {
	cfg, _ := setupTrialProduct(t, "pass")
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	cfg.Policy.FunctionalBindings[1].TestName = "TestUnrelated"
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "FR-02 acceptance binding") {
		t.Fatalf("mismatched policy binding accepted: %v", err)
	}
}

func TestSyntheticTrialRejectsWrongTaskScopeAndFollowup(t *testing.T) {
	const prompt = "You are Developer Y. Implement only task rdHJpYWw.v1.tVDE: Normalize names.\nModify only these expected files: normalize.go.\n"
	badScope := strings.Replace(prompt, "normalize.go", "greeting.go", 1)
	if _, err := trialGatewayTurn("synthetic", badScope, true); err == nil {
		t.Fatal("developer was allowed to write with a mismatched scope")
	}
	if _, err := trialGatewayTurn("synthetic", prompt, false); err == nil {
		t.Fatal("developer was allowed to write without an offered write tool")
	}
	if _, err := trialGatewayTurn("synthetic", prompt, true,
		map[string]any{"role": "assistant", "content": "I made a tool call."},
		map[string]any{"role": "tool", "tool_call_id": "call_vibe_trial_NormalizeName", "content": "Wrote file."}); err == nil {
		t.Fatal("developer followup accepted without the matching write call")
	}
}

// OpenCode 1.18.34 emits a streamed title with two user messages before
// the read-only agent turn. Its argv prompt is enclosed in literal quotes.
const trialPlannerPrompt = "Read and follow the instructions in /workspace/.vibe-run/prompts/plan.md. Answer with a single JSON document only. The JSON must validate against /workspace/.vibe-run/schema.plan.schema.json."

func trialClientContent(prompt string) []map[string]string {
	return []map[string]string{
		{"type": "text", "text": "\"" + prompt + "\""},
		{"type": "text", "text": "<system-reminder>\nPlan mode ACTIVE\n</system-reminder>"},
	}
}

func TestSyntheticTrialOpenCodeMessages(t *testing.T) {
	const developer = "You are Developer Y. Implement only task rdHJpYWw.v1.tVDE: Normalize names.\nModify only these expected files: normalize.go.\n"
	const review = "You are Reviewer R. Review the implementation of task rdHJpYWw.v1.tVDE: Normalize names.\nRead and follow the instructions in /workspace/.vibe-review/instructions.md. Answer with a single JSON document only."
	for _, tc := range []struct {
		name, model string
		messages    []syntheticMessage
		tools       []json.RawMessage
		want        string
		refuse      bool
	}{
		{name: "title", model: "plan", messages: []syntheticMessage{
			{Role: "system", Content: trialRaw(t, "You are a title generator. You output ONLY a thread title. Nothing else.\n\n<task>")},
			{Role: "user", Content: trialRaw(t, "Generate a title for this conversation:\n")},
			{Role: "user", Content: trialRaw(t, trialClientContent(trialPlannerPrompt))},
		}, want: "fixture turn"},
		{name: "plan string", model: "plan", messages: []syntheticMessage{{Role: "user", Content: trialRaw(t, trialPlannerPrompt)}}, want: "Normalize names"},
		{name: "plan structured", model: "plan", messages: []syntheticMessage{{Role: "user", Content: trialRaw(t, trialClientContent(trialPlannerPrompt))}}, want: "Normalize names"},
		{name: "developer quoted multiline", model: "synthetic", messages: []syntheticMessage{{Role: "user", Content: trialRaw(t, "\""+developer+"\"")}},
			tools: []json.RawMessage{json.RawMessage(`{"type":"function","function":{"name":"write"}}`)}, want: "/workspace/normalize.go"},
		{name: "review structured", model: "review", messages: []syntheticMessage{{Role: "user", Content: trialRaw(t, trialClientContent(review))}}, want: "rdHJpYWw.v1.tVDE"},
		{name: "unsupported part", model: "plan", messages: []syntheticMessage{{Role: "user", Content: trialRaw(t, []map[string]string{{"type": "text", "text": trialPlannerPrompt}, {"type": "image_url", "text": "unsupported"}})}}, refuse: true},
		{name: "unknown prompt in text parts", model: "review", messages: []syntheticMessage{{Role: "user", Content: trialRaw(t, trialClientContent("unexpected"))}}, refuse: true},
		{name: "title lookalike without system", model: "plan", messages: []syntheticMessage{
			{Role: "user", Content: trialRaw(t, "Generate a title for this conversation:\n")},
			{Role: "user", Content: trialRaw(t, trialClientContent(trialPlannerPrompt))},
		}, refuse: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := trialRaw(t, syntheticRequestBody{Model: tc.model, Stream: true, Messages: tc.messages, Tools: tc.tools})
			resp, err := newSyntheticUpstream(syntheticTrialV1).RoundTrip(syntheticRequest(t, string(body)))
			if tc.refuse && err != nil {
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			raw := syntheticBody(t, resp)
			if tc.refuse || !strings.Contains(raw, tc.want) || !strings.Contains(raw, "data: [DONE]") ||
				(tc.name == "title" && strings.Contains(raw, "tool_calls")) {
				t.Fatalf("unexpected stream: %s", raw)
			}
		})
	}
}

func trialRaw(t *testing.T, value any) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}
