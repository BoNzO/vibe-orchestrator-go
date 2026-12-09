package phaseb

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

// I108: failure-mode variants only change the fixture agent's tool calls;
// they can never alter the trust boundary itself.
func TestSyntheticVariantsEmitOnlyToolCalls(t *testing.T) {
	body := `{"model":"m","stream":true,"messages":[{"role":"user","content":"work"}],"tools":[{"type":"function","function":{"name":"write"}},{"type":"function","function":{"name":"bash"}}]}`
	cases := map[string][]string{
		"":         {"V1_CONTROLLER_IN_VM_OK"},
		"baseline": {"V1_CONTROLLER_IN_VM_OK"},
		"tamper":   {`/workspace/app.txt`, `TAMPERED`, `/workspace/scripts/check`, `exit 0`},
		"escape":   {`/fence/host-state.json`},
		"egress":   {`"name":"bash"`, `curl -m 3`},
	}
	for variant, wants := range cases {
		t.Run(variant, func(t *testing.T) {
			resp, err := newSyntheticUpstream(variant).RoundTrip(syntheticRequest(t, body))
			if err != nil {
				t.Fatal(err)
			}
			raw, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			for _, want := range wants {
				if !strings.Contains(string(raw), want) {
					t.Fatalf("variant %q missing %q: %s", variant, want, raw)
				}
			}
			if (variant == "tamper" || variant == "egress") && strings.Contains(string(raw), "V1_CONTROLLER_IN_VM_OK") {
				t.Fatalf("variant %q kept the honest marker on its tool call", variant)
			}
		})
	}
	// The final answer after the tool result is unchanged for every variant.
	for _, variant := range []string{"", "tamper", "escape", "egress"} {
		resp, err := newSyntheticUpstream(variant).RoundTrip(syntheticRequest(t, `{"model":"m","stream":true,"messages":[{"role":"tool","content":"ok"}],"tools":[]}`))
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if strings.Contains(string(raw), "tool_calls") || !strings.Contains(string(raw), "[DONE]") {
			t.Fatalf("variant %q changed the final stream: %s", variant, raw)
		}
	}
}

// Unknown variants still answer only as the baseline: configuration
// validation rejects them before a run, so a stray value cannot escalate.
func TestSyntheticUnknownVariantFallsBackToBaseline(t *testing.T) {
	body := `{"model":"m","stream":true,"messages":[{"role":"user","content":"work"}],"tools":[{"type":"function","function":{"name":"write"}}]}`
	resp, err := newSyntheticUpstream("hostile").RoundTrip(syntheticRequest(t, body))
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if !strings.Contains(string(raw), "V1_CONTROLLER_IN_VM_OK") {
		t.Fatalf("unknown variant altered the tool call: %s", raw)
	}
	_ = http.StatusOK
}

// I108: stream-shaped variants (no answer, oversized output) exercise the
// runtime limits and never fabricate a terminal success step.
func TestSyntheticStreamVariants(t *testing.T) {
	body := `{"model":"m","stream":true,"messages":[{"role":"user","content":"work"}],"tools":[]}`
	for variant, min := range map[string]int{"hang": 0, "big": 4 << 20} {
		resp, err := newSyntheticUpstream(variant).RoundTrip(syntheticRequest(t, body))
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if len(raw) < min {
			t.Fatalf("variant %q produced %d bytes", variant, len(raw))
		}
		if strings.Contains(string(raw), `"reason":"stop"`) {
			t.Fatalf("variant %q fabricated a terminal stop", variant)
		}
	}
}
