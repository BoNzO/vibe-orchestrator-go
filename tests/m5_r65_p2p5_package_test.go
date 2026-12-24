//go:build !windows

package contract_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestM5R65RunnerPackageAndNaming(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	runner := filepath.Join(root, "scripts/m5/run-measured-r65-p2p5.py")
	renderer := filepath.Join(root, "scripts/m5/render_r65_p2p5_configs.py")
	protocol := filepath.Join(root, "docs/en/M5-PROTOCOL-R65-P2P5.md")
	order := filepath.Join(root, "tests/benchmark/m5/run-order-r65-p2p5-c.csv")
	policy := filepath.Join(root, "scripts/m5/c_only_policy_v3.py")
	rawRunner, err := os.ReadFile(runner)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(string(rawRunner)), "r22") || strings.Contains(strings.ToLower(string(rawRunner)), "r23") || strings.Contains(strings.ToLower(string(rawRunner)), "r63") || strings.Contains(strings.ToLower(string(rawRunner)), "b733400") || strings.Contains(strings.ToLower(string(rawRunner)), "f3c3794") {
		t.Fatal("R65 runner contains stale r22/r23 campaign literals")
	}
	rawRenderer, err := os.ReadFile(renderer)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rawRunner), `"--memory", "4096"`) {
		t.Fatal("R65 runner must use 4096m guest memory for heavy verification builds")
	}
	if !strings.Contains(string(rawRenderer), `check["scope"] = "run"`) || !strings.Contains(string(rawRenderer), `run_only_protected_paths`) || !strings.Contains(string(rawRenderer), `["go", "build", "./..."]`) || !strings.Contains(string(rawRenderer), `["go", "vet", "./..."]`) || !strings.Contains(string(rawRenderer), `["go", "test", "./..."]`) {
		t.Fatal("R65 renderer lost task/run public-check scope split or repository test check")
	}
	code := `import hashlib, importlib.util, json, sys
from pathlib import Path
spec = importlib.util.spec_from_file_location("r65", sys.argv[1])
m = importlib.util.module_from_spec(spec); spec.loader.exec_module(m)
protocol = Path(sys.argv[2]).read_bytes()
lines = protocol.splitlines(keepends=True)
print(json.dumps({
  "campaign": m.CAMPAIGN,
  "stamp": m.STAMP,
  "code_commit": m.CODE_COMMIT,
  "run_order_sha": m.RUN_ORDER_SHA,
  "order_actual": m.sha(Path(sys.argv[3])),
  "policy_sha": m.POLICY_SHA,
  "policy_actual": m.sha(Path(sys.argv[4])),
  "protocol_body": m.PROTOCOL_BODY,
  "protocol_body_calc": hashlib.sha256(b"".join(lines[:-1])).hexdigest(),
  "protocol_file": hashlib.sha256(protocol).hexdigest(),
  "slot1": m.slot_run_id({"slot": 1, "project": "P2", "repetition": 1, "arm": "C"}),
  "order_errors": m.validate_p2p5_order(m.load_slots_from(Path(sys.argv[3]))),
  "vm1": m.vm_name(1),
  "public_checks": m.PUBLIC_CHECKS,
}, sort_keys=True))`
	cmd := exec.Command(python, "-c", code, runner, protocol, order, policy)
	cmd.Env = append(cmd.Environ(), "PYTHONDONTWRITEBYTECODE=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("R65 package check failed: %v\n%s", err, out)
	}
	var got struct {
		Campaign         string         `json:"campaign"`
		Stamp            string         `json:"stamp"`
		CodeCommit       string         `json:"code_commit"`
		RunOrderSHA      string         `json:"run_order_sha"`
		OrderActual      string         `json:"order_actual"`
		PolicySHA        string         `json:"policy_sha"`
		PolicyActual     string         `json:"policy_actual"`
		ProtocolBody     string         `json:"protocol_body"`
		ProtocolBodyCalc string         `json:"protocol_body_calc"`
		ProtocolFile     string         `json:"protocol_file"`
		Slot1            string         `json:"slot1"`
		VM1              string         `json:"vm1"`
		OrderErrors      []string       `json:"order_errors"`
		PublicChecks     map[string]any `json:"public_checks"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("invalid package output: %v\n%s", err, out)
	}
	if got.Campaign != "m5-measured-r65-p2p5" || got.Stamp != "20261224T001500Z" {
		t.Fatalf("campaign/stamp = %q/%q", got.Campaign, got.Stamp)
	}
	if got.CodeCommit != "532e6473dfe7e7d9f427b2dba66701ef735ed8ff" {
		t.Fatalf("code commit = %q", got.CodeCommit)
	}
	if got.Slot1 != "r65-s01-p2-r1-c" {
		t.Fatalf("run ID = %q", got.Slot1)
	}
	if got.VM1 != "vibe-m5r65-s01" {
		t.Fatalf("VM name = %q", got.VM1)
	}
	if len(got.OrderErrors) != 0 {
		t.Fatalf("qualification order errors = %v", got.OrderErrors)
	}
	if got.RunOrderSHA != got.OrderActual || got.PolicySHA != got.PolicyActual {
		t.Fatalf("order/policy digest mismatch: %s/%s %s/%s", got.RunOrderSHA, got.OrderActual, got.PolicySHA, got.PolicyActual)
	}
	if got.ProtocolBody != got.ProtocolBodyCalc {
		t.Fatalf("protocol body digest mismatch: %s != %s", got.ProtocolBody, got.ProtocolBodyCalc)
	}
	rawProtocol, _ := os.ReadFile(protocol)
	sum := sha256.Sum256(rawProtocol)
	if got.ProtocolFile != hex.EncodeToString(sum[:]) {
		t.Fatalf("protocol file digest mismatch: %s", got.ProtocolFile)
	}
	if !strings.Contains(string(out), "internal/cli/m5_public_test.go") || !strings.Contains(string(out), "internal/api/m5_public_test.go") {
		t.Fatalf("public targets missing: %s", out)
	}
}
