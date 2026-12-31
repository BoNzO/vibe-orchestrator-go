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
