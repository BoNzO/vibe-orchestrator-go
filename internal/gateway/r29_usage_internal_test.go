package gateway

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestR29CampaignChatRequestsUsage(t *testing.T) {
	for _, tc := range []struct {
		name, options string
		omit          bool
	}{
		{"missing", "", false},
		{"disabled", `,"stream_options":{"include_usage":false,"include_obfuscation":true}`, false},
		{"provider omits usage", `,"stream_options":{"include_usage":true}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				var body struct {
					Options map[string]bool `json:"stream_options"`
					Max     int             `json:"max_tokens"`
				}
				if json.NewDecoder(r.Body).Decode(&body) != nil || body.Max != 8 || tc.name == "disabled" && !body.Options["include_obfuscation"] {
					t.Error("request fields lost")
				}
				w.Header().Set("Content-Type", "text/event-stream")
				if body.Options["include_usage"] && !tc.omit {
					fmt.Fprint(w, `data: {"choices":[],"usage":{"prompt_tokens":2,"completion_tokens":3,"cost":0.01,"opencode":{"billing_source":"balance"}}}`+"\n\n")
				}
				fmt.Fprint(w, "data: [DONE]\n\n")
			}))
			defer server.Close()
			g, err := New(server.URL, []byte("fixture-key"), server.Client().Transport)
			if err != nil {
				t.Fatal(err)
			}
			guard := &fakeCampaignGuard{}
			g.SetCampaignGuard(guard)
			const path = "/openai/v1/chat/completions"
			token, err := g.Authorize("review", Route{Provider: "opencode-go", Model: "claude-haiku-5-5", Path: path}, Limits{MaxRequests: 3, MaxRequestBytes: 4096, MaxResponseBytes: 4096, MaxOutputTokens: 32, MaxCostUSD: 1, MaxRequestCostUSD: 0.557056, Timeout: time.Minute}, time.Now().Add(time.Minute))
			if err != nil {
				t.Fatal(err)
			}
			send := func() int {
				req := httptest.NewRequest("POST", path, strings.NewReader(`{"model":"claude-haiku-5-5","stream":true,"max_tokens":8`+tc.options+"}"))
				req.Header.Set("Authorization", "Bearer "+token)
				req.Header.Set("X-Vibe-Intent", "review")
				req.Header.Set("Content-Type", "application/json")
				rec := httptest.NewRecorder()
				g.ServeHTTP(rec, req)
				return rec.Code
			}
			if code := send(); code != 200 {
				t.Fatalf("status %d", code)
			}
			if tc.omit {
				if send() != 403 || len(guard.unknown) != 1 || len(guard.observe) != 0 || len(guard.released) != 0 {
					t.Fatal("missing usage must remain unknown and deny replay")
				}
			} else if len(guard.observe) != 1 || len(guard.unknown) != 0 {
				t.Fatal("stream ended without requested usage")
			}
			if calls.Load() != 1 || len(guard.reserveCalls) != 1 {
				t.Fatal("duplicate upstream call or reservation")
			}
		})
	}
}

func TestR29UsageOptionsBounds(t *testing.T) {
	raw := []byte(`{"stream":true,"messages":[{"content":"<a>"}],"stream_options":null}`)
	out, err := campaignChatUsage(raw, 4096)
	if err != nil || !strings.Contains(string(out), `"include_usage":true`) || !strings.Contains(string(out), "<a>") {
		t.Fatalf("invalid normalization: %s %v", out, err)
	}
	if _, err = campaignChatUsage(raw, int64(len(out)-1)); err == nil {
		t.Fatal("expanded request exceeded cap")
	}
	if _, err = campaignChatUsage([]byte(`{"stream":true,"stream_options":"invalid"}`), 4096); err == nil {
		t.Fatal("invalid options accepted")
	}
}

func TestR29IntermediateUsageIsNotSettlement(t *testing.T) {
	const stream = `data: {"choices":[{"delta":{"content":"x"}}],"usage":{"prompt_tokens":2,"completion_tokens":3,"cost":0.01,"opencode":{"billing_source":"balance"}}}` + "\n\ndata: [DONE]\n\n"
	var stripped int
	retained, err := copyChatBounded(httptest.NewRecorder(), strings.NewReader(stream), 4096, &stripped)
	if err != nil || stripped != 1 {
		t.Fatalf("stripped=%d err=%v", stripped, err)
	}
	if _, err = parseUsage(retained, "/openai/v1/chat/completions"); err == nil {
		t.Fatal("intermediate usage settled a call")
	}
}
