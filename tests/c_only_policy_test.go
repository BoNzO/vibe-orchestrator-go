//go:build !windows

package contract_test

import (
	"encoding/csv"
	"encoding/json"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runCOnlyPolicy(t *testing.T, payload map[string]any) map[string]any {
	t.Helper()
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}
	script, err := filepath.Abs(filepath.Join("..", "scripts", "m5", "c_only_policy.py"))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(python, script)
	cmd.Stdin = strings.NewReader(string(raw))
	cmd.Env = append(cmd.Environ(), "PYTHONDONTWRITEBYTECODE=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("policy command failed: %v\n%s", err, out)
	}
	var got map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("policy output invalid: %v\n%s", err, out)
	}
	return got
}

func policyErrors(t *testing.T, result map[string]any) []string {
	t.Helper()
	raw, ok := result["errors"].([]any)
	if !ok {
		t.Fatalf("errors field missing: %v", result)
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		out = append(out, item.(string))
	}
	return out
}

func TestCOnlyPolicyCapsAndOrder(t *testing.T) {
	result := runCOnlyPolicy(t, map[string]any{"op": "caps", "global_cap": 1.00, "per_run_cap": 1.00})
	if errs := policyErrors(t, result); len(errs) != 0 {
		t.Fatalf("1.00/1.00 caps rejected: %v", errs)
	}
	maxReservation, ok := result["max_single_reservation_usd"].(float64)
	if !ok || math.Abs(maxReservation-0.557056) > 1e-12 {
		t.Fatalf("max single reservation = %v, want 0.557056", result["max_single_reservation_usd"])
	}
	bounds, ok := result["bounds"].(map[string]any)
	if !ok || math.Abs(bounds["deepseek-v4.1-flash"].(float64)-0.1081344) > 1e-12 {
		t.Fatalf("model bounds = %v", result["bounds"])
	}

	result = runCOnlyPolicy(t, map[string]any{"op": "caps", "global_cap": 1.00, "per_run_cap": 3.21})
	if errs := policyErrors(t, result); len(errs) == 0 || !strings.Contains(strings.Join(errs, ";"), "per-run cap") {
		t.Fatalf("per-run cap above global accepted: %v", errs)
	}
	result = runCOnlyPolicy(t, map[string]any{
		"op": "caps", "global_cap": 1.00, "per_run_cap": 1.00,
		"bounds": map[string]any{"claude-haiku-5-5": 1.2},
	})
	if errs := policyErrors(t, result); len(errs) == 0 || !strings.Contains(strings.Join(errs, ";"), "exceeds global cap") {
		t.Fatalf("reservation above global cap accepted: %v", errs)
	}

	f, err := os.Open(filepath.Join("..", "tests", "benchmark", "m5", "run-order-r16-c-only.csv"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	records, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	header := records[0]
	var rows []map[string]any
	for _, record := range records[1:] {
		row := map[string]any{}
		for i, name := range header {
			row[name] = record[i]
		}
		rows = append(rows, row)
	}
	result = runCOnlyPolicy(t, map[string]any{"op": "order", "rows": rows})
	if errs := policyErrors(t, result); len(errs) != 0 {
		t.Fatalf("R16 C-only run order rejected: %v", errs)
	}
	rows[0]["arm"] = "A"
	result = runCOnlyPolicy(t, map[string]any{"op": "order", "rows": rows})
	if errs := policyErrors(t, result); len(errs) == 0 || !strings.Contains(strings.Join(errs, ";"), "arm") {
		t.Fatalf("A/B slot in C-only order accepted: %v", errs)
	}
}

func TestCOnlyPolicyStopRule(t *testing.T) {
	completed := func(log string) map[string]any {
		return map[string]any{
			"teardown_ok": true, "run_status": "completed", "unknown_calls": 0,
			"open_incidents": 0, "pending_intents": 0, "observed_containers": 1,
			"lifecycle_intents": 0, "log": log,
		}
	}
	planRejected := completed("orchestrator: plan failed: DAG rejected: unsupported candidate path")
	planRejected["run_status"] = "failed"
	auditFailure := completed("phaseb: guest authority session: exit status 1: admission historical effects: discovery: expected or observed container missing")
	unknownCost := completed("")
	unknownCost["unknown_calls"] = 1
	incident := completed("")
	incident["open_incidents"] = 1
	attach502 := completed("read-only launcher: attach failed: Bad Gateway: gateway relay: invalid response")
	requestCap := completed("gateway: deny request_cap")
	noContainer := completed("")
	noContainer["observed_containers"] = 0
	unrecognized := completed("vibe: m5 run failed: exit status 1")
	unrecognized["run_status"] = "failed"

	slot1Cases := []struct {
		name       string
		snapshot   map[string]any
		action     string
		reasonPart string
	}{
		{"completed_continues", completed("phaseb: guest run stopped at completed"), "continue", "proceed to fresh-domain slot2"},
		{"product_plan_failure_continues", planRejected, "continue", "product outcome recorded"},
		{"audit_failure_stops", auditFailure, "stop", "historical audit failure"},
		{"unknown_cost_stops", unknownCost, "stop", "unknown cost"},
		{"incident_stops", incident, "stop", "open incident"},
		{"relay_502_stops", attach502, "stop", "infrastructure/budget failure"},
		{"request_cap_stops", requestCap, "stop", "infrastructure/budget failure"},
		{"missing_container_stops", noContainer, "stop", "precondition missing"},
		{"unrecognized_failure_stops", unrecognized, "stop", "fail closed"},
	}
	for _, tc := range slot1Cases {
		got := runCOnlyPolicy(t, map[string]any{"op": "decide", "phase": "slot1", "snapshot": tc.snapshot})
		if got["action"] != tc.action || got["i169_verified"] != false || !strings.Contains(got["reason"].(string), tc.reasonPart) {
			t.Fatalf("%s: got %v, want action=%s reason containing %q", tc.name, got, tc.action, tc.reasonPart)
		}
	}

	slot2Cases := []struct {
		name     string
		snapshot map[string]any
		verified bool
	}{
		{"lifecycle_reached_verified", map[string]any{
			"teardown_ok": true, "run_status": "completed", "observed_containers": 1,
			"lifecycle_intents": 1, "log": "phaseb: guest run completed",
		}, true},
		{"later_502_still_verified_with_defect", map[string]any{
			"teardown_ok": true, "run_status": "failed", "observed_containers": 2,
			"lifecycle_intents": 2, "log": "read-only launcher: attach failed: Bad Gateway: gateway relay: invalid response",
		}, true},
		{"plan_only_not_verified", map[string]any{
			"teardown_ok": true, "run_status": "failed", "observed_containers": 1,
			"lifecycle_intents": 0, "log": "orchestrator: plan failed: DAG rejected: unsupported candidate path",
		}, false},
		{"audit_failure_not_verified", map[string]any{
			"teardown_ok": true, "run_status": "failed", "observed_containers": 1,
			"lifecycle_intents": 0, "log": "admission historical effects: discovery: expected or observed container missing",
		}, false},
	}
	for _, tc := range slot2Cases {
		got := runCOnlyPolicy(t, map[string]any{"op": "decide", "phase": "slot2", "snapshot": tc.snapshot})
		if got["action"] != "end" || got["i169_verified"] != tc.verified {
			t.Fatalf("%s: got %v, want end i169_verified=%v", tc.name, got, tc.verified)
		}
		if tc.name == "later_502_still_verified_with_defect" && !strings.Contains(got["reason"].(string), "distinct later defect") {
			t.Fatalf("later defect not separated: %v", got)
		}
	}
	if got := runCOnlyPolicy(t, map[string]any{"op": "resume", "decision": map[string]any{"action": "continue"}}); got["allowed"] != true {
		t.Fatalf("continue decision resume refused: %v", got)
	}
	if got := runCOnlyPolicy(t, map[string]any{"op": "resume", "decision": map[string]any{"action": "stop"}}); got["allowed"] != false {
		t.Fatalf("stop decision allowed automatic resume: %v", got)
	}
}
