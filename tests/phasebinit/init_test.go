package phasebinit_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/phaseb"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

// TestInit is the fixture preparation harness invoked by
// scripts/phase-b/run-live-fixture.sh. It creates only test authority/config.
func TestInit(t *testing.T) {
	root := os.Getenv("VIBE_PHASEB_ROOT_INIT")
	if root == "" {
		t.Skip("fixture init not requested")
	}
	vm := env("VIBE_PHASEB_VM_INIT", "vibe-phaseb")
	runID := env("VIBE_PHASEB_RUN_INIT", "run-phaseb")
	podman := env("VIBE_PHASEB_PODMAN_INIT", "/usr/bin/podman")
	dev := os.Getenv("VIBE_DEVELOPER_IMAGE_ID")
	ver := os.Getenv("VIBE_VERIFIER_IMAGE_ID")
	relay := os.Getenv("VIBE_RELAY_BIN")
	relayHash := os.Getenv("VIBE_RELAY_HASH")
	if dev == "" || ver == "" || relay == "" || relayHash == "" {
		t.Fatal("pinned artifacts required")
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"control", "stages/.outputs", "records", "proofs", "protected/scripts", "source/scripts"} {
		if err := os.MkdirAll(filepath.Join(abs, p), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	journal := filepath.Join(abs, "state.db")
	if _, err := os.Stat(journal); os.IsNotExist(err) {
		if err := os.WriteFile(journal, []byte("fixture"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cont := filepath.Join(abs, "continuity.json")
	if _, err := os.Stat(cont); os.IsNotExist(err) {
		if err := os.WriteFile(cont, []byte(`{"version":1,"domains":[]}`), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	store := runtimeauthority.NewStore(filepath.Join(abs, "authority.json"))
	store.ContinuityPath = cont
	rec, token, err := store.Create(runtimeauthority.CreateRequest{DomainRoot: abs, Journal: journal, VMName: vm, MachineID: vm, InstanceID: "phaseb-instance"})
	if err != nil {
		t.Fatal(err)
	}
	head, err := exec.Command("git", "-C", filepath.Join(abs, "source"), "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal("fixture repository missing")
	}
	plan := &contracts.Plan{SchemaVersion: contracts.SchemaVersion, Requirements: []contracts.Requirement{{ID: "FR-01", Text: "produce fixture", AcceptanceCriteria: "A and B"}}, Tasks: []contracts.PlanTask{{ID: "t1", Title: "A", RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"A"}, ExpectedFiles: []string{"a.txt"}, Verification: []string{"go version"}}, {ID: "t2", Title: "B", DependsOn: []string{"t1"}, RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"B"}, ExpectedFiles: []string{"b.txt"}, Verification: []string{"go version"}}}}
	schema, err := os.ReadFile(filepath.Join("..", "..", "internal/contracts/schema/review.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(abs, "review.schema.json"), schema, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := phaseb.Config{Root: abs, RunID: runID, Source: filepath.Join(abs, "source"), Control: filepath.Join(abs, "control"), Stages: filepath.Join(abs, "stages"), Records: filepath.Join(abs, "records"), Proofs: filepath.Join(abs, "proofs"), Protected: filepath.Join(abs, "protected"), DependencyPaths: []string{"go.mod"}, Podman: podman, Machine: vm, RemoteController: "/usr/local/bin/vibe-phaseb", DeveloperImage: dev, VerifierImage: ver, RelayBinary: relay, RelayHash: relayHash, SyntheticUpstream: "http://127.0.0.1:9", Authority: filepath.Join(abs, "authority.json"), Continuity: cont, VMName: vm, MachineID: vm, InstanceID: "phaseb-instance", Epoch: rec.Epoch, GuestToken: token, ReviewSchema: filepath.Join(abs, "review.schema.json"), GateCommand: []string{"./scripts/check"}, Baseline: strings.TrimSpace(string(head)), PRD: "# PRD\nFR-01: fixture\n", Plan: plan, Criteria: verification.Criteria{Requirements: []verification.Criterion{{ID: "C1", Text: "A", Mandatory: true}, {ID: "C2", Text: "B", Mandatory: true}}}, Policy: verification.Policy{Checks: []verification.Check{{ID: "trusted-task", Command: []string{"trusted-task"}, Mandatory: true, Covers: []string{"C1"}, Scope: verification.ScopeTask}, {ID: "trusted-final", Command: []string{"trusted-final"}, Mandatory: true, Covers: []string{"C2"}, Scope: verification.ScopeRun}}, ProtectedPaths: []string{"scripts/check"}}, Agent: "build", Model: "vibe-fixture/synthetic", Message: "implement A and B"}
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(abs, "phaseb.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

func env(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}
