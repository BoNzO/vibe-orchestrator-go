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

func TestR16RunnerPackageConstants(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}
	runner, err := filepath.Abs(filepath.Join("..", "scripts", "m5", "run-measured-r16.py"))
	if err != nil {
		t.Fatal(err)
	}
	protocol, err := filepath.Abs(filepath.Join("..", "docs", "en", "M5-PROTOCOL-R16.md"))
	if err != nil {
		t.Fatal(err)
	}
	order, err := filepath.Abs(filepath.Join("..", "tests", "benchmark", "m5", "run-order-r16-c-only.csv"))
	if err != nil {
		t.Fatal(err)
	}
	code := `import hashlib, importlib.util, json, sys
from pathlib import Path
spec = importlib.util.spec_from_file_location("r16_runner", sys.argv[1])
m = importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)
protocol = Path(sys.argv[2]).read_bytes()
body = hashlib.sha256(b"".join(protocol.splitlines(keepends=True)[:-1])).hexdigest()
print(json.dumps({
    "campaign": m.CAMPAIGN,
    "code_commit": m.CODE_COMMIT,
    "run_order_sha": m.RUN_ORDER_SHA,
    "policy_sha": m.POLICY_SHA,
    "protocol_body": m.PROTOCOL_BODY,
    "protocol_computed": body,
    "protocol_file_sha": hashlib.sha256(protocol).hexdigest(),
    "policy_actual": m.sha(m.POLICY_SCRIPT),
    "order_actual": m.sha(Path(sys.argv[3])),
    "global_cap": m.c_only_policy.C_GLOBAL_CAP_USD,
    "per_run_cap": m.c_only_policy.C_PER_RUN_CAP_USD,
    "cap_errors": m.c_only_policy.validate_caps(1.0, 1.0),
}, sort_keys=True))`
	cmd := exec.Command(python, "-c", code, runner, protocol, order)
	cmd.Env = append(cmd.Environ(), "PYTHONDONTWRITEBYTECODE=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("R16 runner package check failed: %v\n%s", err, out)
	}
	var got struct {
		Campaign     string   `json:"campaign"`
		CodeCommit   string   `json:"code_commit"`
		RunOrderSHA  string   `json:"run_order_sha"`
		PolicySHA    string   `json:"policy_sha"`
		ProtocolBody string   `json:"protocol_body"`
		ProtocolCalc string   `json:"protocol_computed"`
		ProtocolFile string   `json:"protocol_file_sha"`
		PolicyActual string   `json:"policy_actual"`
		OrderActual  string   `json:"order_actual"`
		GlobalCap    float64  `json:"global_cap"`
		PerRunCap    float64  `json:"per_run_cap"`
		CapErrors    []string `json:"cap_errors"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("invalid runner check output: %v\n%s", err, out)
	}
	if got.Campaign != "m5-measured-r16" || got.CodeCommit != "a4c29af2495e750de6c7005f24caf59f8e146d9b" {
		t.Fatalf("runner campaign/commit = %q/%q", got.Campaign, got.CodeCommit)
	}
	if got.ProtocolBody != got.ProtocolCalc || got.ProtocolBody != "6cc4612873886a93137eb8a1fc64371a92c0da54d2ef56496c451eb89ca98741" {
		t.Fatalf("protocol body digest drift: loaded=%s computed=%s", got.ProtocolBody, got.ProtocolCalc)
	}
	if got.ProtocolFile != "9bbf4cc0afb02a6ceb8458a2b10940ae0ca6beddd63fb0ac0da8dca24d612174" {
		t.Fatalf("protocol file digest drift: %s", got.ProtocolFile)
	}
	if got.RunOrderSHA != got.OrderActual || got.PolicySHA != got.PolicyActual {
		t.Fatalf("runner order/policy digest mismatch: order=%s/%s policy=%s/%s", got.RunOrderSHA, got.OrderActual, got.PolicySHA, got.PolicyActual)
	}
	if got.GlobalCap != 1.00 || got.PerRunCap != 1.00 || len(got.CapErrors) != 0 {
		t.Fatalf("runner caps invalid: global=%g per_run=%g errors=%v", got.GlobalCap, got.PerRunCap, got.CapErrors)
	}
}

func TestR17RunnerPackageConstants(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}
	runner, err := filepath.Abs(filepath.Join("..", "scripts", "m5", "run-measured-r17.py"))
	if err != nil {
		t.Fatal(err)
	}
	protocol, err := filepath.Abs(filepath.Join("..", "docs", "en", "M5-PROTOCOL-R17.md"))
	if err != nil {
		t.Fatal(err)
	}
	order, err := filepath.Abs(filepath.Join("..", "tests", "benchmark", "m5", "run-order-r17-c-only.csv"))
	if err != nil {
		t.Fatal(err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	wantRoot := filepath.Join(home, "AIorchestrator", "m5-baselines-20261220")
	code := `import hashlib, importlib.util, json, sys
from pathlib import Path
spec = importlib.util.spec_from_file_location("r17_runner", sys.argv[1])
m = importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)
protocol = Path(sys.argv[2]).read_bytes()
body = hashlib.sha256(b"".join(protocol.splitlines(keepends=True)[:-1])).hexdigest()
print(json.dumps({
    "campaign": m.CAMPAIGN,
    "code_commit": m.CODE_COMMIT,
    "run_order_sha": m.RUN_ORDER_SHA,
    "policy_sha": m.POLICY_SHA,
    "protocol_body": m.PROTOCOL_BODY,
    "protocol_computed": body,
    "protocol_file_sha": hashlib.sha256(protocol).hexdigest(),
    "policy_actual": m.sha(m.POLICY_SCRIPT),
    "order_actual": m.sha(Path(sys.argv[3])),
    "baseline_root": str(m.BASELINES_ROOT),
    "baseline_paths": {k: str(v) for k, v in m.BASELINES.items()},
    "global_cap": m.c_only_policy.C_GLOBAL_CAP_USD,
    "per_run_cap": m.c_only_policy.C_PER_RUN_CAP_USD,
    "cap_errors": m.c_only_policy.validate_caps(1.0, 1.0),
}, sort_keys=True))`
	cmd := exec.Command(python, "-c", code, runner, protocol, order)
	cmd.Env = append(cmd.Environ(), "PYTHONDONTWRITEBYTECODE=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("R17 runner package check failed: %v\n%s", err, out)
	}
	var got struct {
		Campaign      string            `json:"campaign"`
		CodeCommit    string            `json:"code_commit"`
		RunOrderSHA   string            `json:"run_order_sha"`
		PolicySHA     string            `json:"policy_sha"`
		ProtocolBody  string            `json:"protocol_body"`
		ProtocolCalc  string            `json:"protocol_computed"`
		ProtocolFile  string            `json:"protocol_file_sha"`
		PolicyActual  string            `json:"policy_actual"`
		OrderActual   string            `json:"order_actual"`
		BaselineRoot  string            `json:"baseline_root"`
		BaselinePaths map[string]string `json:"baseline_paths"`
		GlobalCap     float64           `json:"global_cap"`
		PerRunCap     float64           `json:"per_run_cap"`
		CapErrors     []string          `json:"cap_errors"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("invalid runner check output: %v\n%s", err, out)
	}
	if got.Campaign != "m5-measured-r17" || got.CodeCommit != "4849345c24efd87acd8e59565997483fda05c869" {
		t.Fatalf("runner campaign/commit = %q/%q", got.Campaign, got.CodeCommit)
	}
	if got.ProtocolBody != got.ProtocolCalc || got.ProtocolBody != "bfe85108dd4cb98c70fee6ad81417b189e721cd63ef12fa7443ec325d86cfef3" {
		t.Fatalf("protocol body digest drift: loaded=%s computed=%s", got.ProtocolBody, got.ProtocolCalc)
	}
	if got.ProtocolFile != "7d6fdd8767aa53b705a0d0b523e9c467bf2ecb1a705127ede35882c20715cace" {
		t.Fatalf("protocol file digest drift: %s", got.ProtocolFile)
	}
	if got.RunOrderSHA != got.OrderActual || got.PolicySHA != got.PolicyActual {
		t.Fatalf("runner order/policy digest mismatch: order=%s/%s policy=%s/%s", got.RunOrderSHA, got.OrderActual, got.PolicySHA, got.PolicyActual)
	}
	if got.BaselineRoot != wantRoot || len(got.BaselinePaths) != 5 {
		t.Fatalf("R17 baseline root/paths = %q %v, want %q", got.BaselineRoot, got.BaselinePaths, wantRoot)
	}
	for project, path := range got.BaselinePaths {
		if !strings.HasPrefix(path, wantRoot+string(filepath.Separator)) {
			t.Fatalf("%s baseline path %q outside persistent root %q", project, path, wantRoot)
		}
	}
	if strings.Contains(strings.ToLower(got.BaselineRoot), "/private/tmp") || strings.Contains(strings.ToLower(got.BaselineRoot), "/tmp/") {
		t.Fatalf("R17 baseline root uses ephemeral temp path: %s", got.BaselineRoot)
	}
	if got.GlobalCap != 1.00 || got.PerRunCap != 1.00 || len(got.CapErrors) != 0 {
		t.Fatalf("R17 runner caps invalid: global=%g per_run=%g errors=%v", got.GlobalCap, got.PerRunCap, got.CapErrors)
	}
}

func runCOnlyPolicyScript(t *testing.T, scriptName string, payload map[string]any) map[string]any {
	t.Helper()
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}
	script, err := filepath.Abs(filepath.Join("..", "scripts", "m5", scriptName))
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
		t.Fatalf("policy %s failed: %v\n%s", scriptName, err, out)
	}
	var got map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("policy %s output invalid: %v\n%s", scriptName, err, out)
	}
	return got
}

func TestCOnlyPolicyV2ExplicitCauseAndTwoSlotTransition(t *testing.T) {
	base := map[string]any{
		"teardown_ok": true, "run_status": "failed", "unknown_calls": 0,
		"open_incidents": 0, "pending_intents": 0, "observed_containers": 1,
		"lifecycle_intents": 1,
	}
	streamFailure := map[string]any{}
	for k, v := range base {
		streamFailure[k] = v
	}
	streamFailure["log"] = `phaseb: guest authority session wrapper failed; inner cause: exit status 1: admission launch: offline launcher: invalid event stream: exit 0 with last step tool-calls: opencode: incomplete run (terminal="tool-calls", malformed=0): permission requested: external_directory (/); auto-rejecting`
	got := runCOnlyPolicyScript(t, "c_only_policy_v2.py", map[string]any{"op": "decide", "phase": "slot1", "snapshot": streamFailure})
	if got["action"] != "continue" || !strings.Contains(got["reason"].(string), "exit 0 with last step tool-calls") || strings.Contains(got["reason"].(string), "guest authority session") {
		t.Fatalf("wrapped stream cause not explicit/continue: %v", got)
	}

	auditWrapper := map[string]any{}
	for k, v := range base {
		auditWrapper[k] = v
	}
	auditWrapper["log"] = `phaseb: guest authority session wrapper failed; inner cause: exit status 1: admission historical effects: discovery: expected or observed container missing`
	got = runCOnlyPolicyScript(t, "c_only_policy_v2.py", map[string]any{"op": "decide", "phase": "slot1", "snapshot": auditWrapper})
	if got["action"] != "stop" || !strings.Contains(got["reason"].(string), "historical audit failure") {
		t.Fatalf("audit cause behind wrapper not stopped explicitly: %v", got)
	}

	// Hermetic policy path for two consecutive C slots: slot 1 contained
	// stream failure proceeds; fresh-domain slot 2 reaches lifecycle and
	// verifies I169 even when a later defect occurs.
	slot2 := map[string]any{
		"teardown_ok": true, "run_status": "failed", "unknown_calls": 0,
		"open_incidents": 0, "pending_intents": 0, "observed_containers": 2,
		"lifecycle_intents": 1,
		"log":               `phaseb: guest authority session wrapper failed; inner cause: exit status 1: read-only launcher: attach failed: Bad Gateway: gateway relay: invalid response`,
	}
	got = runCOnlyPolicyScript(t, "c_only_policy_v2.py", map[string]any{"op": "decide", "phase": "slot2", "snapshot": slot2})
	if got["action"] != "end" || got["i169_verified"] != true || !strings.Contains(got["reason"].(string), "distinct later defect") {
		t.Fatalf("slot2 cross-domain lifecycle not verified with later defect separated: %v", got)
	}

	if got := runCOnlyPolicyScript(t, "c_only_policy_v2.py", map[string]any{"op": "caps", "global_cap": 1.00, "per_run_cap": 1.00}); len(policyErrors(t, got)) != 0 {
		t.Fatalf("v2 caps rejected: %v", got)
	}
}

func TestCOnlyPolicyV3I169UsesRecordedAdmissionNotRecoveryWords(t *testing.T) {
	// Mirrors R18: admission passed, lifecycle intent recorded, and later
	// recovery emits a generic "discovery:" word. The verdict must stay true.
	later := map[string]any{
		"teardown_ok": true, "run_status": "failed", "unknown_calls": 0,
		"open_incidents": 1, "pending_intents": 1, "observed_containers": 1,
		"lifecycle_intents": 1, "admission_passed": true,
		"log": `recovery evidence: discovery: result output: discovery: observed staging missing`,
	}
	got := runCOnlyPolicyScript(t, "c_only_policy_v3.py", map[string]any{"op": "decide", "phase": "slot2", "snapshot": later})
	if got["action"] != "end" || got["i169_verified"] != true || !strings.Contains(got["reason"].(string), "distinct later defect") {
		t.Fatalf("recorded admission passage overridden by later recovery word: %v", got)
	}
	// A truly failed historical admission is not verified.
	failedAudit := map[string]any{
		"teardown_ok": true, "run_status": "failed", "observed_containers": 1,
		"lifecycle_intents": 0, "admission_passed": false,
		"log": "admission historical effects: discovery: expected or observed container missing",
	}
	got = runCOnlyPolicyScript(t, "c_only_policy_v3.py", map[string]any{"op": "decide", "phase": "slot2", "snapshot": failedAudit})
	if got["action"] != "end" || got["i169_verified"] != false || !strings.Contains(got["reason"].(string), "failed historical admission audit") {
		t.Fatalf("failed admission audit misclassified: %v", got)
	}
	// Without a recorded admission passage even a clean log must fail closed.
	missing := map[string]any{
		"teardown_ok": true, "run_status": "completed", "observed_containers": 1,
		"lifecycle_intents": 0, "admission_passed": false, "log": "phaseb: guest run completed",
	}
	got = runCOnlyPolicyScript(t, "c_only_policy_v3.py", map[string]any{"op": "decide", "phase": "slot2", "snapshot": missing})
	if got["action"] != "end" || got["i169_verified"] != false || !strings.Contains(got["reason"].(string), "no recorded admission passage") {
		t.Fatalf("missing admission passage accepted: %v", got)
	}
	// Slot 1 still stops on a real historical audit failure before admission.
	slot1 := map[string]any{
		"teardown_ok": true, "run_status": "failed", "unknown_calls": 0,
		"open_incidents": 0, "pending_intents": 0, "observed_containers": 1,
		"lifecycle_intents": 0, "admission_passed": false,
		"log": "phaseb: guest authority session wrapper failed; inner cause: exit status 1: admission historical effects: discovery: expected or observed container missing",
	}
	got = runCOnlyPolicyScript(t, "c_only_policy_v3.py", map[string]any{"op": "decide", "phase": "slot1", "snapshot": slot1})
	if got["action"] != "stop" || !strings.Contains(got["reason"].(string), "historical audit failure") {
		t.Fatalf("slot1 audit failure not stopped: %v", got)
	}
}

func TestR18RunnerPackageConstants(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}
	runner, err := filepath.Abs(filepath.Join("..", "scripts", "m5", "run-measured-r18.py"))
	if err != nil {
		t.Fatal(err)
	}
	protocol, err := filepath.Abs(filepath.Join("..", "docs", "en", "M5-PROTOCOL-R18.md"))
	if err != nil {
		t.Fatal(err)
	}
	order, err := filepath.Abs(filepath.Join("..", "tests", "benchmark", "m5", "run-order-r18-c-only.csv"))
	if err != nil {
		t.Fatal(err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	wantRoot := filepath.Join(home, "AIorchestrator", "m5-baselines-20261220")
	code := `import hashlib, importlib.util, json, sys
from pathlib import Path
spec = importlib.util.spec_from_file_location("r18_runner", sys.argv[1])
m = importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)
protocol = Path(sys.argv[2]).read_bytes()
body = hashlib.sha256(b"".join(protocol.splitlines(keepends=True)[:-1])).hexdigest()
print(json.dumps({
    "campaign": m.CAMPAIGN,
    "code_commit": m.CODE_COMMIT,
    "run_order_sha": m.RUN_ORDER_SHA,
    "policy_sha": m.POLICY_SHA,
    "protocol_body": m.PROTOCOL_BODY,
    "protocol_computed": body,
    "protocol_file_sha": hashlib.sha256(protocol).hexdigest(),
    "policy_actual": m.sha(m.POLICY_SCRIPT),
    "order_actual": m.sha(Path(sys.argv[3])),
    "baseline_root": str(m.BASELINES_ROOT),
    "global_cap": m.c_only_policy.C_GLOBAL_CAP_USD,
    "per_run_cap": m.c_only_policy.C_PER_RUN_CAP_USD,
    "cap_errors": m.c_only_policy.validate_caps(1.0, 1.0),
}, sort_keys=True))`
	cmd := exec.Command(python, "-c", code, runner, protocol, order)
	cmd.Env = append(cmd.Environ(), "PYTHONDONTWRITEBYTECODE=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("R18 runner package check failed: %v\n%s", err, out)
	}
	var got struct {
		Campaign     string   `json:"campaign"`
		CodeCommit   string   `json:"code_commit"`
		RunOrderSHA  string   `json:"run_order_sha"`
		PolicySHA    string   `json:"policy_sha"`
		ProtocolBody string   `json:"protocol_body"`
		ProtocolCalc string   `json:"protocol_computed"`
		ProtocolFile string   `json:"protocol_file_sha"`
		PolicyActual string   `json:"policy_actual"`
		OrderActual  string   `json:"order_actual"`
		BaselineRoot string   `json:"baseline_root"`
		GlobalCap    float64  `json:"global_cap"`
		PerRunCap    float64  `json:"per_run_cap"`
		CapErrors    []string `json:"cap_errors"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("invalid runner check output: %v\n%s", err, out)
	}
	if got.Campaign != "m5-measured-r18" || got.CodeCommit != "9bf06567be10b4081f0ede33f1e3d174162a5271" {
		t.Fatalf("runner campaign/commit = %q/%q", got.Campaign, got.CodeCommit)
	}
	if got.ProtocolBody != got.ProtocolCalc || got.ProtocolBody != "775b2b0dc65a2d53e9f814ea1c4a71ee631553f22c5899a74811c6b1886810e8" {
		t.Fatalf("protocol body digest drift: loaded=%s computed=%s", got.ProtocolBody, got.ProtocolCalc)
	}
	if got.ProtocolFile != "d152753b1e08085ca3b652e5d7951620ffd681420a919c60dee513e39ca0dd3f" {
		t.Fatalf("protocol file digest drift: %s", got.ProtocolFile)
	}
	if got.RunOrderSHA != got.OrderActual || got.PolicySHA != got.PolicyActual {
		t.Fatalf("runner order/policy digest mismatch: order=%s/%s policy=%s/%s", got.RunOrderSHA, got.OrderActual, got.PolicySHA, got.PolicyActual)
	}
	if got.BaselineRoot != wantRoot {
		t.Fatalf("R18 baseline root = %q, want %q", got.BaselineRoot, wantRoot)
	}
	if got.GlobalCap != 1.00 || got.PerRunCap != 1.00 || len(got.CapErrors) != 0 {
		t.Fatalf("R18 runner caps invalid: global=%g per_run=%g errors=%v", got.GlobalCap, got.PerRunCap, got.CapErrors)
	}
}

func TestR19RunnerPackageConstants(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}
	runner, err := filepath.Abs(filepath.Join("..", "scripts", "m5", "run-measured-r19.py"))
	if err != nil {
		t.Fatal(err)
	}
	protocol, err := filepath.Abs(filepath.Join("..", "docs", "en", "M5-PROTOCOL-R19.md"))
	if err != nil {
		t.Fatal(err)
	}
	order, err := filepath.Abs(filepath.Join("..", "tests", "benchmark", "m5", "run-order-r19-c-only.csv"))
	if err != nil {
		t.Fatal(err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	wantRoot := filepath.Join(home, "AIorchestrator", "m5-baselines-20261220")
	code := `import hashlib, importlib.util, json, sys
from pathlib import Path
spec = importlib.util.spec_from_file_location("r19_runner", sys.argv[1])
m = importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)
protocol = Path(sys.argv[2]).read_bytes()
body = hashlib.sha256(b"".join(protocol.splitlines(keepends=True)[:-1])).hexdigest()
print(json.dumps({
    "campaign": m.CAMPAIGN,
    "code_commit": m.CODE_COMMIT,
    "run_order_sha": m.RUN_ORDER_SHA,
    "policy_sha": m.POLICY_SHA,
    "protocol_body": m.PROTOCOL_BODY,
    "protocol_computed": body,
    "protocol_file_sha": hashlib.sha256(protocol).hexdigest(),
    "policy_actual": m.sha(m.POLICY_SCRIPT),
    "policy_name": Path(m.POLICY_SCRIPT).name,
    "order_actual": m.sha(Path(sys.argv[3])),
    "baseline_root": str(m.BASELINES_ROOT),
    "global_cap": m.c_only_policy.C_GLOBAL_CAP_USD,
    "per_run_cap": m.c_only_policy.C_PER_RUN_CAP_USD,
    "cap_errors": m.c_only_policy.validate_caps(1.0, 1.0),
}, sort_keys=True))`
	cmd := exec.Command(python, "-c", code, runner, protocol, order)
	cmd.Env = append(cmd.Environ(), "PYTHONDONTWRITEBYTECODE=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("R19 runner package check failed: %v\n%s", err, out)
	}
	var got struct {
		Campaign     string   `json:"campaign"`
		CodeCommit   string   `json:"code_commit"`
		RunOrderSHA  string   `json:"run_order_sha"`
		PolicySHA    string   `json:"policy_sha"`
		ProtocolBody string   `json:"protocol_body"`
		ProtocolCalc string   `json:"protocol_computed"`
		ProtocolFile string   `json:"protocol_file_sha"`
		PolicyActual string   `json:"policy_actual"`
		PolicyName   string   `json:"policy_name"`
		OrderActual  string   `json:"order_actual"`
		BaselineRoot string   `json:"baseline_root"`
		GlobalCap    float64  `json:"global_cap"`
		PerRunCap    float64  `json:"per_run_cap"`
		CapErrors    []string `json:"cap_errors"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("invalid R19 runner check output: %v\n%s", err, out)
	}
	if got.Campaign != "m5-measured-r19" || got.CodeCommit != "2b3a2fc53e6f148ab3ccfec87bec1b72721401a4" {
		t.Fatalf("R19 runner campaign/commit = %q/%q", got.Campaign, got.CodeCommit)
	}
	if got.ProtocolBody != got.ProtocolCalc || got.ProtocolBody != "5a7851c5e8d0bbb6d8e138af140bda2250f6c9c474ff1cede80ed378f5ff5d9d" {
		t.Fatalf("R19 protocol body digest drift: loaded=%s computed=%s", got.ProtocolBody, got.ProtocolCalc)
	}
	if got.ProtocolFile != "9d5b3194db3ae5babe016e50fcb6328e4219b4e91d6fcc8bef10cdacfd48731e" {
		t.Fatalf("R19 protocol file digest drift: %s", got.ProtocolFile)
	}
	if got.RunOrderSHA != got.OrderActual || got.RunOrderSHA != "46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407" {
		t.Fatalf("R19 order digest mismatch: %s/%s", got.RunOrderSHA, got.OrderActual)
	}
	if got.PolicyName != "c_only_policy_v3.py" || got.PolicySHA != got.PolicyActual || got.PolicySHA != "98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93" {
		t.Fatalf("R19 policy digest mismatch: name=%s sha=%s actual=%s", got.PolicyName, got.PolicySHA, got.PolicyActual)
	}
	if got.BaselineRoot != wantRoot {
		t.Fatalf("R19 baseline root = %q, want %q", got.BaselineRoot, wantRoot)
	}
	if got.GlobalCap != 1.00 || got.PerRunCap != 1.00 || len(got.CapErrors) != 0 {
		t.Fatalf("R19 runner caps invalid: global=%g per_run=%g errors=%v", got.GlobalCap, got.PerRunCap, got.CapErrors)
	}
}

func TestR20RunnerPackageConstants(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}
	runner, err := filepath.Abs(filepath.Join("..", "scripts", "m5", "run-measured-r20.py"))
	if err != nil {
		t.Fatal(err)
	}
	protocol, err := filepath.Abs(filepath.Join("..", "docs", "en", "M5-PROTOCOL-R20.md"))
	if err != nil {
		t.Fatal(err)
	}
	order, err := filepath.Abs(filepath.Join("..", "tests", "benchmark", "m5", "run-order-r20-c-only.csv"))
	if err != nil {
		t.Fatal(err)
	}
	code := `import hashlib, importlib.util, json, sys
from pathlib import Path
spec = importlib.util.spec_from_file_location("r20_runner", sys.argv[1])
m = importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)
protocol = Path(sys.argv[2]).read_bytes()
body = hashlib.sha256(b"".join(protocol.splitlines(keepends=True)[:-1])).hexdigest()
print(json.dumps({
    "campaign": m.CAMPAIGN,
    "code_commit": m.CODE_COMMIT,
    "run_order_sha": m.RUN_ORDER_SHA,
    "policy_sha": m.POLICY_SHA,
    "protocol_body": m.PROTOCOL_BODY,
    "protocol_computed": body,
    "protocol_file_sha": hashlib.sha256(protocol).hexdigest(),
    "policy_actual": m.sha(m.POLICY_SCRIPT),
    "policy_name": Path(m.POLICY_SCRIPT).name,
    "probe_actual": m.sha(m.PROBE_SCRIPT),
    "probe_name": Path(m.PROBE_SCRIPT).name,
    "order_actual": m.sha(Path(sys.argv[3])),
    "global_cap": m.c_only_policy.C_GLOBAL_CAP_USD,
    "per_run_cap": m.c_only_policy.C_PER_RUN_CAP_USD,
    "cap_errors": m.c_only_policy.validate_caps(1.0, 1.0),
}, sort_keys=True))`
	cmd := exec.Command(python, "-c", code, runner, protocol, order)
	cmd.Env = append(cmd.Environ(), "PYTHONDONTWRITEBYTECODE=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("R20 runner package check failed: %v\n%s", err, out)
	}
	var got struct {
		Campaign     string   `json:"campaign"`
		CodeCommit   string   `json:"code_commit"`
		RunOrderSHA  string   `json:"run_order_sha"`
		PolicySHA    string   `json:"policy_sha"`
		ProtocolBody string   `json:"protocol_body"`
		ProtocolCalc string   `json:"protocol_computed"`
		ProtocolFile string   `json:"protocol_file_sha"`
		PolicyActual string   `json:"policy_actual"`
		PolicyName   string   `json:"policy_name"`
		ProbeActual  string   `json:"probe_actual"`
		ProbeName    string   `json:"probe_name"`
		OrderActual  string   `json:"order_actual"`
		GlobalCap    float64  `json:"global_cap"`
		PerRunCap    float64  `json:"per_run_cap"`
		CapErrors    []string `json:"cap_errors"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("invalid R20 runner check output: %v\n%s", err, out)
	}
	if got.Campaign != "m5-measured-r20" || got.CodeCommit != "f8bb299217fc1c3c7b1733454f83e6bdc58107a9" {
		t.Fatalf("R20 runner campaign/commit = %q/%q", got.Campaign, got.CodeCommit)
	}
	if got.ProtocolBody != got.ProtocolCalc || got.ProtocolBody != "bfd34be21f88837c9493e84e0bfde7b07df9dcfbe1441c226cfc2ab5215048bc" {
		t.Fatalf("R20 protocol body digest drift: loaded=%s computed=%s", got.ProtocolBody, got.ProtocolCalc)
	}
	if got.ProtocolFile != "3d04b518003afb1a552f6ed0d49e5df5ed97505459cbfa8e4b66628e0cb7d108" {
		t.Fatalf("R20 protocol file digest drift: %s", got.ProtocolFile)
	}
	if got.RunOrderSHA != got.OrderActual || got.RunOrderSHA != "46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407" {
		t.Fatalf("R20 order digest mismatch: %s/%s", got.RunOrderSHA, got.OrderActual)
	}
	if got.PolicyName != "c_only_policy_v3.py" || got.PolicySHA != got.PolicyActual || got.PolicySHA != "98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93" {
		t.Fatalf("R20 policy digest mismatch: name=%s sha=%s actual=%s", got.PolicyName, got.PolicySHA, got.PolicyActual)
	}
	if got.ProbeName != "usd_probe.py" || got.ProbeActual != "37caf4ca87a76529559dcdfa494941288a15967f1f40f0ad6ca0574b055791c3" {
		t.Fatalf("R20 probe digest mismatch: name=%s sha=%s", got.ProbeName, got.ProbeActual)
	}
	if got.GlobalCap != 1.00 || got.PerRunCap != 1.00 || len(got.CapErrors) != 0 {
		t.Fatalf("R20 runner caps invalid: global=%g per_run=%g errors=%v", got.GlobalCap, got.PerRunCap, got.CapErrors)
	}
}

func TestR21RunnerPackageConstants(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}
	runner, err := filepath.Abs(filepath.Join("..", "scripts", "m5", "run-measured-r21.py"))
	if err != nil {
		t.Fatal(err)
	}
	protocol, err := filepath.Abs(filepath.Join("..", "docs", "en", "M5-PROTOCOL-R21.md"))
	if err != nil {
		t.Fatal(err)
	}
	order, err := filepath.Abs(filepath.Join("..", "tests", "benchmark", "m5", "run-order-r21-c-only.csv"))
	if err != nil {
		t.Fatal(err)
	}
	code := `import hashlib, importlib.util, json, sys
from pathlib import Path
spec = importlib.util.spec_from_file_location("r21_runner", sys.argv[1])
m = importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)
protocol = Path(sys.argv[2]).read_bytes()
body = hashlib.sha256(b"".join(protocol.splitlines(keepends=True)[:-1])).hexdigest()
print(json.dumps({
    "campaign": m.CAMPAIGN,
    "code_commit": m.CODE_COMMIT,
    "run_order_sha": m.RUN_ORDER_SHA,
    "policy_sha": m.POLICY_SHA,
    "protocol_body": m.PROTOCOL_BODY,
    "protocol_computed": body,
    "protocol_file_sha": hashlib.sha256(protocol).hexdigest(),
    "policy_actual": m.sha(m.POLICY_SCRIPT),
    "policy_name": Path(m.POLICY_SCRIPT).name,
    "probe_actual": m.sha(m.PROBE_SCRIPT),
    "probe_name": Path(m.PROBE_SCRIPT).name,
    "order_actual": m.sha(Path(sys.argv[3])),
    "global_cap": m.c_only_policy.C_GLOBAL_CAP_USD,
    "per_run_cap": m.c_only_policy.C_PER_RUN_CAP_USD,
    "cap_errors": m.c_only_policy.validate_caps(1.0, 1.0),
}, sort_keys=True))`
	cmd := exec.Command(python, "-c", code, runner, protocol, order)
	cmd.Env = append(cmd.Environ(), "PYTHONDONTWRITEBYTECODE=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("R21 runner package check failed: %v\n%s", err, out)
	}
	var got struct {
		Campaign     string   `json:"campaign"`
		CodeCommit   string   `json:"code_commit"`
		RunOrderSHA  string   `json:"run_order_sha"`
		PolicySHA    string   `json:"policy_sha"`
		ProtocolBody string   `json:"protocol_body"`
		ProtocolCalc string   `json:"protocol_computed"`
		ProtocolFile string   `json:"protocol_file_sha"`
		PolicyActual string   `json:"policy_actual"`
		PolicyName   string   `json:"policy_name"`
		ProbeActual  string   `json:"probe_actual"`
		ProbeName    string   `json:"probe_name"`
		OrderActual  string   `json:"order_actual"`
		GlobalCap    float64  `json:"global_cap"`
		PerRunCap    float64  `json:"per_run_cap"`
		CapErrors    []string `json:"cap_errors"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("invalid R21 runner check output: %v\n%s", err, out)
	}
	if got.Campaign != "m5-measured-r21" || got.CodeCommit != "b93edacebee5a1541562bad249d8f135c24d35f0" {
		t.Fatalf("R21 runner campaign/commit = %q/%q", got.Campaign, got.CodeCommit)
	}
	if got.ProtocolBody != got.ProtocolCalc || got.ProtocolBody != "d71a67f50d148fd75d85a84b500508a19acbf285925a654a9343103fac6d7d12" {
		t.Fatalf("R21 protocol body digest drift: loaded=%s computed=%s", got.ProtocolBody, got.ProtocolCalc)
	}
	if got.ProtocolFile != "37352705ae6f780bd42d2d8e21fb594b212dfbca92d795fac6078256165a7fdf" {
		t.Fatalf("R21 protocol file digest drift: %s", got.ProtocolFile)
	}
	if got.RunOrderSHA != got.OrderActual || got.RunOrderSHA != "46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407" {
		t.Fatalf("R21 order digest mismatch: %s/%s", got.RunOrderSHA, got.OrderActual)
	}
	if got.PolicyName != "c_only_policy_v3.py" || got.PolicySHA != got.PolicyActual || got.PolicySHA != "98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93" {
		t.Fatalf("R21 policy digest mismatch: name=%s sha=%s actual=%s", got.PolicyName, got.PolicySHA, got.PolicyActual)
	}
	if got.ProbeName != "usd_probe_v2.py" || got.ProbeActual != "53c4f3cbd2f22b521b113c2d49e245b17be7027ebce18ff66f729f2d54dab36d" {
		t.Fatalf("R21 probe digest mismatch: name=%s sha=%s", got.ProbeName, got.ProbeActual)
	}
	if got.GlobalCap != 1.00 || got.PerRunCap != 1.00 || len(got.CapErrors) != 0 {
		t.Fatalf("R21 runner caps invalid: global=%g per_run=%g errors=%v", got.GlobalCap, got.PerRunCap, got.CapErrors)
	}
}

func TestR22RunnerPackageConstants(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}
	runner, err := filepath.Abs(filepath.Join("..", "scripts", "m5", "run-measured-r22.py"))
	if err != nil {
		t.Fatal(err)
	}
	protocol, err := filepath.Abs(filepath.Join("..", "docs", "en", "M5-PROTOCOL-R22.md"))
	if err != nil {
		t.Fatal(err)
	}
	order, err := filepath.Abs(filepath.Join("..", "tests", "benchmark", "m5", "run-order-r22-c-only.csv"))
	if err != nil {
		t.Fatal(err)
	}
	code := `import hashlib, importlib.util, json, sys
from pathlib import Path
spec = importlib.util.spec_from_file_location("r22_runner", sys.argv[1])
m = importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)
protocol = Path(sys.argv[2]).read_bytes()
body = hashlib.sha256(b"".join(protocol.splitlines(keepends=True)[:-1])).hexdigest()
print(json.dumps({
    "campaign": m.CAMPAIGN,
    "code_commit": m.CODE_COMMIT,
    "run_order_sha": m.RUN_ORDER_SHA,
    "policy_sha": m.POLICY_SHA,
    "protocol_body": m.PROTOCOL_BODY,
    "protocol_computed": body,
    "protocol_file_sha": hashlib.sha256(protocol).hexdigest(),
    "policy_actual": m.sha(m.POLICY_SCRIPT),
    "policy_name": Path(m.POLICY_SCRIPT).name,
    "probe_actual": m.sha(m.PROBE_SCRIPT),
    "probe_name": Path(m.PROBE_SCRIPT).name,
    "order_actual": m.sha(Path(sys.argv[3])),
    "global_cap": m.c_only_policy.C_GLOBAL_CAP_USD,
    "per_run_cap": m.c_only_policy.C_PER_RUN_CAP_USD,
    "cap_errors": m.c_only_policy.validate_caps(1.0, 1.0),
}, sort_keys=True))`
	cmd := exec.Command(python, "-c", code, runner, protocol, order)
	cmd.Env = append(cmd.Environ(), "PYTHONDONTWRITEBYTECODE=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("R22 runner package check failed: %v\n%s", err, out)
	}
	var got struct {
		Campaign     string   `json:"campaign"`
		CodeCommit   string   `json:"code_commit"`
		RunOrderSHA  string   `json:"run_order_sha"`
		PolicySHA    string   `json:"policy_sha"`
		ProtocolBody string   `json:"protocol_body"`
		ProtocolCalc string   `json:"protocol_computed"`
		ProtocolFile string   `json:"protocol_file_sha"`
		PolicyActual string   `json:"policy_actual"`
		PolicyName   string   `json:"policy_name"`
		ProbeActual  string   `json:"probe_actual"`
		ProbeName    string   `json:"probe_name"`
		OrderActual  string   `json:"order_actual"`
		GlobalCap    float64  `json:"global_cap"`
		PerRunCap    float64  `json:"per_run_cap"`
		CapErrors    []string `json:"cap_errors"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("invalid R22 runner check output: %v\n%s", err, out)
	}
	if got.Campaign != "m5-measured-r22" || got.CodeCommit != "cebfc7abd2041a8f253eaae11da2e9e3dbf0fffc" {
		t.Fatalf("R22 runner campaign/commit = %q/%q", got.Campaign, got.CodeCommit)
	}
	if got.ProtocolBody != got.ProtocolCalc || got.ProtocolBody != "d3f790f0fbd899df32e1231cccb5895342f0b4f8f91992ec126b0ae69a5a2dbb" {
		t.Fatalf("R22 protocol body digest drift: loaded=%s computed=%s", got.ProtocolBody, got.ProtocolCalc)
	}
	if got.ProtocolFile != "e419815362e28b0c6b1bb25d1d4c4ef9cf9b002d060d91fb3ce4ae6216fbdcc6" {
		t.Fatalf("R22 protocol file digest drift: %s", got.ProtocolFile)
	}
	if got.RunOrderSHA != got.OrderActual || got.RunOrderSHA != "46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407" {
		t.Fatalf("R22 order digest mismatch: %s/%s", got.RunOrderSHA, got.OrderActual)
	}
	if got.PolicyName != "c_only_policy_v3.py" || got.PolicySHA != got.PolicyActual || got.PolicySHA != "98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93" {
		t.Fatalf("R22 policy digest mismatch: name=%s sha=%s actual=%s", got.PolicyName, got.PolicySHA, got.PolicyActual)
	}
	if got.ProbeName != "usd_probe_v3.py" || got.ProbeActual != "ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28" {
		t.Fatalf("R22 probe digest mismatch: name=%s sha=%s", got.ProbeName, got.ProbeActual)
	}
	if got.GlobalCap != 1.00 || got.PerRunCap != 1.00 || len(got.CapErrors) != 0 {
		t.Fatalf("R22 runner caps invalid: global=%g per_run=%g errors=%v", got.GlobalCap, got.PerRunCap, got.CapErrors)
	}
}
