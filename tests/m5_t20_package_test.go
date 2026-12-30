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

func TestM5T20PackageFrozenPolicyOrderAndDocs(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	order := filepath.Join(root, "tests/benchmark/m5/run-order-t20-diagnostic-r46.csv")
	orderRaw, err := os.ReadFile(order)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(orderRaw)
	orderSHA := hex.EncodeToString(sum[:])
	manifestRaw, err := os.ReadFile(filepath.Join(root, "tests/benchmark/m5/t20-package.json"))
	if err != nil {
		t.Fatal(err)
	}
	var pkg struct {
		CampaignID         string            `json:"campaign_id"`
		Protocol           string            `json:"protocol_version"`
		Candidate          string            `json:"candidate_commit"`
		RunOrderSHA        string            `json:"run_order_sha256"`
		Caps               map[string]any    `json:"caps"`
		Quota              map[string]any    `json:"quota_policy"`
		Replicas           map[string]any    `json:"replica_policy"`
		Binaries           map[string]string `json:"binaries"`
		RelaySHA           string            `json:"relay_sha256"`
		Modules            map[string]string `json:"module_digests"`
		FunctionalManifest string            `json:"functional_manifest_sha256"`
	}
	if err := json.Unmarshal(manifestRaw, &pkg); err != nil {
		t.Fatal(err)
	}
	if pkg.CampaignID != "m5-t20-diagnostic-r46" || pkg.Protocol != "M5-T20-DIAGNOSTIC" || pkg.Candidate != "e1b1556822118517b418d06438fb92fb6819c4f1" || pkg.RunOrderSHA != orderSHA {
		t.Fatalf("T20 manifest core pin mismatch: %+v order=%s", pkg, orderSHA)
	}
	if len(pkg.FunctionalManifest) != 64 {
		t.Fatalf("functional manifest digest missing: %+v", pkg)
	}
	if pkg.Caps["global_usd"] != 5.0 || pkg.Caps["per_run_usd"] != 1.0 || pkg.Caps["deadline_hours"] != 5.0 {
		t.Fatalf("caps mismatch: %+v", pkg.Caps)
	}
	if pkg.Quota["require_provider_quota"] != true || pkg.Quota["ttl_seconds"] != 900.0 || pkg.Quota["min_free_percent"] != 10.0 {
		t.Fatalf("quota policy mismatch: %+v", pkg.Quota)
	}
	if pkg.Replicas["max_per_slot"] != 1.0 || pkg.Replicas["max_per_campaign"] != 2.0 || pkg.Replicas["automatic"] != false {
		t.Fatalf("replica policy mismatch: %+v", pkg.Replicas)
	}
	for _, name := range []string{"vibe", "m5-quota-probe", "vibe-phaseb-linux-arm64", "vibe-m2-relay"} {
		if len(pkg.Binaries[name]) != 64 {
			t.Fatalf("binary digest missing for %s", name)
		}
	}
	if pkg.Binaries["vibe-m2-relay"] != pkg.RelaySHA || len(pkg.RelaySHA) != 64 {
		t.Fatalf("relay digest mismatch")
	}
	for _, name := range []string{"runner", "preflight", "functional_preflight", "policy", "capacity", "isolation", "vm_lifecycle", "subprocess", "evaluator", "renderer", "launcher", "protocol"} {
		if len(pkg.Modules[name]) != 64 {
			t.Fatalf("module digest missing for %s", name)
		}
	}
	for _, rel := range []string{
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC.md",
		"docs/en/M5-CAPACITY-PLAN-T20-DIAGNOSTIC.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-QUOTA-CLIENT-FIX.md",
		"docs/en/M5-T20-PREFLIGHT-FAILED-QUOTA-CLIENT.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-QUOTA-CLIENT-FIX.md",
		"docs/en/M5-OWNER-DECISION-T20-GO.md",
		"docs/en/M5-OWNER-DECISION-T20-GO-QUOTA-CLIENT-FIX.md",
		"docs/en/M5-T20-PRE-EXECUTION-VM-PREPARATION-FAILED.md",
		"docs/en/M5-T20-PODMAN-REHEARSAL.md",
		"docs/en/M5-T20-PODMAN-REHEARSAL-R2.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R2.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R2.md",
		"docs/en/M5-OWNER-DECISION-T20-R2-GO.md",
		"docs/en/M5-T20-R2-FAILED-MANDATORY-PROMPT-BUDGET.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R3.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R3.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R3.md",
		"docs/en/M5-OWNER-DECISION-T20-R3-GO.md",
		"docs/en/M5-T20-DIAGNOSTIC-R3.md",
		"docs/it/M5-T20-DIAGNOSTIC-PACKAGE.md",
		"docs/it/M5-T20-DIAGNOSTIC-QUOTA-CLIENT-FIX.md",
		"docs/it/M5-T20-PRE-EXECUTION-VM-PREPARATION-FAILED.md",
		"docs/it/M5-T20-PODMAN-REHEARSAL.md",
		"docs/it/M5-T20-PODMAN-REHEARSAL-R2.md",
		"docs/it/M5-T20-DIAGNOSTIC-R2.md",
		"docs/it/M5-T20-R2-FAILED-MANDATORY-PROMPT-BUDGET.md",
		"docs/it/M5-T20-DIAGNOSTIC-R3.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R3.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R3.md",
		"docs/it/M5-OWNER-DECISION-T20-R3-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R4.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R4.md",
		"docs/en/M5-T20-DIAGNOSTIC-R4.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R4.md",
		"docs/en/M5-OWNER-DECISION-T20-R4-GO.md",
		"docs/en/M5-T20-R4-REHEARSAL.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R4.md",
		"docs/it/M5-T20-DIAGNOSTIC-R4.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R4.md",
		"docs/it/M5-OWNER-DECISION-T20-R4-GO.md",
		"docs/it/M5-T20-R4-REHEARSAL.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R5.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R5.md",
		"docs/en/M5-T20-DIAGNOSTIC-R5.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R5.md",
		"docs/en/M5-OWNER-DECISION-T20-R5-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R5.md",
		"docs/it/M5-T20-DIAGNOSTIC-R5.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R5.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R14.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R8.md",
		"docs/en/M5-T20-DIAGNOSTIC-R8.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R8.md",
		"docs/en/M5-OWNER-DECISION-T20-R8-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R8.md",
		"docs/it/M5-T20-DIAGNOSTIC-R8.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R8.md",
		"docs/it/M5-OWNER-DECISION-T20-R8-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R14.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R9.md",
		"docs/en/M5-T20-DIAGNOSTIC-R9.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R9.md",
		"docs/en/M5-OWNER-DECISION-T20-R9-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R9.md",
		"docs/it/M5-T20-DIAGNOSTIC-R9.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R9.md",
		"docs/it/M5-OWNER-DECISION-T20-R9-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R14.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R10.md",
		"docs/en/M5-T20-DIAGNOSTIC-R10.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R10.md",
		"docs/en/M5-OWNER-DECISION-T20-R10-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R10.md",
		"docs/it/M5-T20-DIAGNOSTIC-R10.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R10.md",
		"docs/it/M5-OWNER-DECISION-T20-R10-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R14.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R11.md",
		"docs/en/M5-T20-DIAGNOSTIC-R11.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R11.md",
		"docs/en/M5-OWNER-DECISION-T20-R11-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R11.md",
		"docs/it/M5-T20-DIAGNOSTIC-R11.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R11.md",
		"docs/it/M5-OWNER-DECISION-T20-R11-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R14.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R12.md",
		"docs/en/M5-T20-DIAGNOSTIC-R12.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R12.md",
		"docs/en/M5-OWNER-DECISION-T20-R12-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R12.md",
		"docs/it/M5-T20-DIAGNOSTIC-R12.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R12.md",
		"docs/it/M5-OWNER-DECISION-T20-R12-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R14.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R13.md",
		"docs/en/M5-T20-DIAGNOSTIC-R13.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R13.md",
		"docs/en/M5-OWNER-DECISION-T20-R13-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R13.md",
		"docs/it/M5-T20-DIAGNOSTIC-R13.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R13.md",
		"docs/it/M5-OWNER-DECISION-T20-R13-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R14.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R14.md",
		"docs/en/M5-T20-DIAGNOSTIC-R14.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R14.md",
		"docs/en/M5-OWNER-DECISION-T20-R14-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R14.md",
		"docs/it/M5-T20-DIAGNOSTIC-R14.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R14.md",
		"docs/it/M5-OWNER-DECISION-T20-R14-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R15.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R15.md",
		"docs/en/M5-T20-DIAGNOSTIC-R15.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R15.md",
		"docs/en/M5-OWNER-DECISION-T20-R15-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R15.md",
		"docs/it/M5-T20-DIAGNOSTIC-R15.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R15.md",
		"docs/it/M5-OWNER-DECISION-T20-R15-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R16.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R16.md",
		"docs/en/M5-T20-DIAGNOSTIC-R16.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R16.md",
		"docs/en/M5-OWNER-DECISION-T20-R16-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R16.md",
		"docs/it/M5-T20-DIAGNOSTIC-R16.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R16.md",
		"docs/it/M5-OWNER-DECISION-T20-R16-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R17.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R17.md",
		"docs/en/M5-T20-DIAGNOSTIC-R17.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R17.md",
		"docs/en/M5-OWNER-DECISION-T20-R17-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R17.md",
		"docs/it/M5-T20-DIAGNOSTIC-R17.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R17.md",
		"docs/it/M5-OWNER-DECISION-T20-R17-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R18.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R18.md",
		"docs/en/M5-T20-DIAGNOSTIC-R18.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R18.md",
		"docs/en/M5-OWNER-DECISION-T20-R18-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R18.md",
		"docs/it/M5-T20-DIAGNOSTIC-R18.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R18.md",
		"docs/it/M5-OWNER-DECISION-T20-R18-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R19.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R19.md",
		"docs/en/M5-T20-DIAGNOSTIC-R19.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R19.md",
		"docs/en/M5-OWNER-DECISION-T20-R19-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R19.md",
		"docs/it/M5-T20-DIAGNOSTIC-R19.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R19.md",
		"docs/it/M5-OWNER-DECISION-T20-R19-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R20.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R20.md",
		"docs/en/M5-T20-DIAGNOSTIC-R20.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R20.md",
		"docs/en/M5-OWNER-DECISION-T20-R20-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R20.md",
		"docs/it/M5-T20-DIAGNOSTIC-R20.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R20.md",
		"docs/it/M5-OWNER-DECISION-T20-R20-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R21.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R21.md",
		"docs/en/M5-T20-DIAGNOSTIC-R21.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R21.md",
		"docs/en/M5-OWNER-DECISION-T20-R21-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R21.md",
		"docs/it/M5-T20-DIAGNOSTIC-R21.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R21.md",
		"docs/it/M5-OWNER-DECISION-T20-R21-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R22.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R22.md",
		"docs/en/M5-T20-DIAGNOSTIC-R22.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R22.md",
		"docs/en/M5-OWNER-DECISION-T20-R22-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R22.md",
		"docs/it/M5-T20-DIAGNOSTIC-R22.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R22.md",
		"docs/it/M5-OWNER-DECISION-T20-R22-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R23.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R23.md",
		"docs/en/M5-T20-DIAGNOSTIC-R23.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R23.md",
		"docs/en/M5-OWNER-DECISION-T20-R23-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R23.md",
		"docs/it/M5-T20-DIAGNOSTIC-R23.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R23.md",
		"docs/it/M5-OWNER-DECISION-T20-R23-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R24.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R24.md",
		"docs/en/M5-T20-DIAGNOSTIC-R24.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R24.md",
		"docs/en/M5-OWNER-DECISION-T20-R24-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R24.md",
		"docs/it/M5-T20-DIAGNOSTIC-R24.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R24.md",
		"docs/it/M5-OWNER-DECISION-T20-R24-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R25.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R25.md",
		"docs/en/M5-T20-DIAGNOSTIC-R25.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R25.md",
		"docs/en/M5-OWNER-DECISION-T20-R25-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R25.md",
		"docs/it/M5-T20-DIAGNOSTIC-R25.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R25.md",
		"docs/it/M5-OWNER-DECISION-T20-R25-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R26.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R26.md",
		"docs/en/M5-T20-DIAGNOSTIC-R26.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R26.md",
		"docs/en/M5-OWNER-DECISION-T20-R26-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R26.md",
		"docs/it/M5-T20-DIAGNOSTIC-R26.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R26.md",
		"docs/it/M5-OWNER-DECISION-T20-R26-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R27.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R27.md",
		"docs/en/M5-T20-DIAGNOSTIC-R27.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R27.md",
		"docs/en/M5-OWNER-DECISION-T20-R27-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R27.md",
		"docs/it/M5-T20-DIAGNOSTIC-R27.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R27.md",
		"docs/it/M5-OWNER-DECISION-T20-R27-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R28.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R28.md",
		"docs/en/M5-T20-DIAGNOSTIC-R28.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R28.md",
		"docs/en/M5-OWNER-DECISION-T20-R28-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R28.md",
		"docs/it/M5-T20-DIAGNOSTIC-R28.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R28.md",
		"docs/it/M5-OWNER-DECISION-T20-R28-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R29.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R29.md",
		"docs/en/M5-T20-DIAGNOSTIC-R29.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R29.md",
		"docs/en/M5-OWNER-DECISION-T20-R29-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R29.md",
		"docs/it/M5-T20-DIAGNOSTIC-R29.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R29.md",
		"docs/it/M5-OWNER-DECISION-T20-R29-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R41.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R30.md",
		"docs/en/M5-T20-DIAGNOSTIC-R30.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R30.md",
		"docs/en/M5-OWNER-DECISION-T20-R30-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R30.md",
		"docs/it/M5-T20-DIAGNOSTIC-R30.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R30.md",
		"docs/it/M5-OWNER-DECISION-T20-R30-GO.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R31.md",
		"docs/en/M5-T20-DIAGNOSTIC-R31.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R31.md",
		"docs/en/M5-OWNER-DECISION-T20-R31-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R31.md",
		"docs/it/M5-T20-DIAGNOSTIC-R31.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R31.md",
		"docs/it/M5-OWNER-DECISION-T20-R31-GO.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R32.md",
		"docs/en/M5-T20-DIAGNOSTIC-R32.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R32.md",
		"docs/en/M5-OWNER-DECISION-T20-R32-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R32.md",
		"docs/it/M5-T20-DIAGNOSTIC-R32.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R32.md",
		"docs/it/M5-OWNER-DECISION-T20-R32-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R41.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R33.md",
		"docs/en/M5-T20-DIAGNOSTIC-R33.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R33.md",
		"docs/en/M5-OWNER-DECISION-T20-R33-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R33.md",
		"docs/it/M5-T20-DIAGNOSTIC-R33.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R33.md",
		"docs/it/M5-OWNER-DECISION-T20-R33-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R41.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R34.md",
		"docs/en/M5-T20-DIAGNOSTIC-R34.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R34.md",
		"docs/en/M5-OWNER-DECISION-T20-R34-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R34.md",
		"docs/it/M5-T20-DIAGNOSTIC-R34.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R34.md",
		"docs/it/M5-OWNER-DECISION-T20-R34-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R41.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R35.md",
		"docs/en/M5-T20-DIAGNOSTIC-R35.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R35.md",
		"docs/en/M5-OWNER-DECISION-T20-R35-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R35.md",
		"docs/it/M5-T20-DIAGNOSTIC-R35.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R35.md",
		"docs/it/M5-OWNER-DECISION-T20-R35-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R41.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R36.md",
		"docs/en/M5-T20-DIAGNOSTIC-R36.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R36.md",
		"docs/en/M5-OWNER-DECISION-T20-R36-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R36.md",
		"docs/it/M5-T20-DIAGNOSTIC-R36.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R36.md",
		"docs/it/M5-OWNER-DECISION-T20-R36-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R41.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R37.md",
		"docs/en/M5-T20-DIAGNOSTIC-R37.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R37.md",
		"docs/en/M5-OWNER-DECISION-T20-R37-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R37.md",
		"docs/it/M5-T20-DIAGNOSTIC-R37.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R37.md",
		"docs/it/M5-OWNER-DECISION-T20-R37-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R41.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R38.md",
		"docs/en/M5-T20-DIAGNOSTIC-R38.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R38.md",
		"docs/en/M5-OWNER-DECISION-T20-R38-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R38.md",
		"docs/it/M5-T20-DIAGNOSTIC-R38.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R38.md",
		"docs/it/M5-OWNER-DECISION-T20-R38-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R41.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R39.md",
		"docs/en/M5-T20-DIAGNOSTIC-R39.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R39.md",
		"docs/en/M5-OWNER-DECISION-T20-R39-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R39.md",
		"docs/it/M5-T20-DIAGNOSTIC-R39.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R39.md",
		"docs/it/M5-OWNER-DECISION-T20-R39-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R41.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R40.md",
		"docs/en/M5-T20-DIAGNOSTIC-R40.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R40.md",
		"docs/en/M5-OWNER-DECISION-T20-R40-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R40.md",
		"docs/it/M5-T20-DIAGNOSTIC-R40.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R40.md",
		"docs/it/M5-OWNER-DECISION-T20-R40-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R41.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R41.md",
		"docs/en/M5-T20-DIAGNOSTIC-R41.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R41.md",
		"docs/en/M5-OWNER-DECISION-T20-R41-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R41.md",
		"docs/it/M5-T20-DIAGNOSTIC-R41.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R41.md",
		"docs/it/M5-OWNER-DECISION-T20-R41-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R42.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R42.md",
		"docs/en/M5-T20-DIAGNOSTIC-R42.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R42.md",
		"docs/en/M5-OWNER-DECISION-T20-R42-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R42.md",
		"docs/it/M5-T20-DIAGNOSTIC-R42.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R42.md",
		"docs/it/M5-OWNER-DECISION-T20-R42-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R43.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R43.md",
		"docs/en/M5-T20-DIAGNOSTIC-R43.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R43.md",
		"docs/en/M5-OWNER-DECISION-T20-R43-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R43.md",
		"docs/it/M5-T20-DIAGNOSTIC-R43.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R43.md",
		"docs/it/M5-OWNER-DECISION-T20-R43-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R44.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R44.md",
		"docs/en/M5-T20-DIAGNOSTIC-R44.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R44.md",
		"docs/en/M5-OWNER-DECISION-T20-R44-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R44.md",
		"docs/it/M5-T20-DIAGNOSTIC-R44.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R44.md",
		"docs/it/M5-OWNER-DECISION-T20-R44-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R45.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R45.md",
		"docs/en/M5-T20-DIAGNOSTIC-R45.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R45.md",
		"docs/en/M5-OWNER-DECISION-T20-R45-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R45.md",
		"docs/it/M5-T20-DIAGNOSTIC-R45.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R45.md",
		"docs/it/M5-OWNER-DECISION-T20-R45-GO.md",
		"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R46.md",
		"docs/en/M5-FREEZE-T20-DIAGNOSTIC-R46.md",
		"docs/en/M5-T20-DIAGNOSTIC-R46.md",
		"docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R46.md",
		"docs/en/M5-OWNER-DECISION-T20-R46-GO.md",
		"docs/it/M5-FREEZE-T20-DIAGNOSTIC-R46.md",
		"docs/it/M5-T20-DIAGNOSTIC-R46.md",
		"docs/it/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R46.md",
		"docs/it/M5-OWNER-DECISION-T20-R46-GO.md",
		"docs/it/M5-OWNER-DECISION-T20-R5-GO.md",
	} {
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			t.Fatalf("missing T20 doc %s", rel)
		}
	}
	goDoc, _ := os.ReadFile(filepath.Join(root, "docs/en/M5-OWNER-DECISION-T20-GO.md"))
	if !strings.Contains(string(goDoc), "DRAFT — NOT APPROVED") {
		t.Fatal("T20 owner GO draft must remain not approved during preparation")
	}
	code := `import csv, importlib.util, json, sys
spec = importlib.util.spec_from_file_location("p", sys.argv[1])
m = importlib.util.module_from_spec(spec); spec.loader.exec_module(m)
rows = list(csv.DictReader(open(sys.argv[2])))
print(json.dumps({"order_errors": m.validate_order(rows), "policy_errors": m.validate_policy(),
 "replica_bad": m.check_replica_policy(["root-old"], ["root-old"], True, 1, 0),
 "replica_ok": m.check_replica_policy(["root-old"], ["root-new"], True, 1, 0),
 "success_ok": m.diagnostic_success({"slots_completed":5,"public_gates_green":True,"verification_review_complete":True,"delivery_manifests_valid":True,"unknown_unresolved":0,"incidents_unresolved":0,"pending_intents":0,"accounting_verified":True,"budget_respected":True,"teardown_ok":True,"independent_diagnostic_evaluation":True,"critical_regressions":0}),
 "success_bad": m.diagnostic_success({"slots_completed":0,"unknown_unresolved":1}),
 "strict_false_string": m.diagnostic_success({"slots_completed":5,"public_gates_green":"false","verification_review_complete":True,"delivery_manifests_valid":True,"unknown_unresolved":0,"incidents_unresolved":0,"pending_intents":0,"accounting_verified":True,"budget_respected":True,"teardown_ok":True,"independent_diagnostic_evaluation":True,"critical_regressions":0}),
 "strict_null": m.diagnostic_success({"slots_completed":None,"public_gates_green":True,"verification_review_complete":True,"delivery_manifests_valid":True,"unknown_unresolved":0,"incidents_unresolved":0,"pending_intents":0,"accounting_verified":True,"budget_respected":True,"teardown_ok":True,"independent_diagnostic_evaluation":True,"critical_regressions":0}),
 "strict_bool_counter": m.diagnostic_success({"slots_completed":True,"public_gates_green":True,"verification_review_complete":True,"delivery_manifests_valid":True,"unknown_unresolved":0,"incidents_unresolved":0,"pending_intents":0,"accounting_verified":True,"budget_respected":True,"teardown_ok":True,"independent_diagnostic_evaluation":True,"critical_regressions":0}),
 "strict_negative": m.diagnostic_success({"slots_completed":5,"public_gates_green":True,"verification_review_complete":True,"delivery_manifests_valid":True,"unknown_unresolved":-1,"incidents_unresolved":0,"pending_intents":0,"accounting_verified":True,"budget_respected":True,"teardown_ok":True,"independent_diagnostic_evaluation":True,"critical_regressions":0}),
 "strict_missing": m.diagnostic_success({"slots_completed":1})}, sort_keys=True))`
	cmd := exec.Command(python, "-c", code, filepath.Join(root, "scripts/m5/t20_policy.py"), order)
	cmd.Env = append(cmd.Environ(), "PYTHONDONTWRITEBYTECODE=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("T20 policy check failed: %v\n%s", err, out)
	}
	var res struct {
		OrderErrors       []string `json:"order_errors"`
		PolicyErrors      []string `json:"policy_errors"`
		ReplicaBad        []string `json:"replica_bad"`
		ReplicaOK         []string `json:"replica_ok"`
		SuccessOK         []string `json:"success_ok"`
		SuccessBad        []string `json:"success_bad"`
		StrictFalse       []string `json:"strict_false_string"`
		StrictNull        []string `json:"strict_null"`
		StrictBoolCounter []string `json:"strict_bool_counter"`
		StrictNegative    []string `json:"strict_negative"`
		StrictMissing     []string `json:"strict_missing"`
	}
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatal(err)
	}
	if len(res.OrderErrors) != 0 || len(res.PolicyErrors) != 0 || len(res.ReplicaBad) == 0 || len(res.ReplicaOK) != 0 || len(res.SuccessOK) != 0 || len(res.SuccessBad) == 0 ||
		len(res.StrictFalse) == 0 || len(res.StrictNull) == 0 || len(res.StrictBoolCounter) == 0 || len(res.StrictNegative) == 0 || len(res.StrictMissing) == 0 {
		t.Fatalf("T20 policy checks unexpected: %+v", res)
	}
}

func TestM5T20RunnerHermeticExecutionPath(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(root, "tests/m5_t20_runner_hermetic.py")
	cmd := exec.Command(python, script)
	cmd.Env = append(cmd.Environ(), "PYTHONDONTWRITEBYTECODE=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("T20 hermetic runner test failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "T20_HERMETIC_RUNNER_TESTS_OK") {
		t.Fatalf("unexpected runner test output: %s", out)
	}
}

func TestM5T20OperationalLiveDependenciesIntegration(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(root, "tests/m5_t20_operational_tests.py")
	cmd := exec.Command(python, script)
	cmd.Env = append(cmd.Environ(), "PYTHONDONTWRITEBYTECODE=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("T20 operational integration test failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "T20_OPERATIONAL_TESTS_OK") {
		t.Fatalf("unexpected operational test output: %s", out)
	}
}

func TestM5T20QuotaChainHermetic(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(root, "tests/m5_t20_quota_chain_tests.py")
	cmd := exec.Command(python, script)
	cmd.Env = append(cmd.Environ(), "PYTHONDONTWRITEBYTECODE=1", "GOTOOLCHAIN=local", "GOPROXY=off")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("T20 quota chain test failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "T20_QUOTA_CHAIN_TESTS_OK") {
		t.Fatalf("unexpected quota chain test output: %s", out)
	}
}
