package phasebinit_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/phaseb"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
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
	relayHash := os.Getenv("VIBE_RELAY_HASH")
	if dev == "" || ver == "" || relayHash == "" {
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
	// Host state stays at the fixture root, outside the /fence upload. It is
	// never copied or mounted into the VM.
	journal := filepath.Join(abs, "state.db")
	db, err := storage.Open(journal, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(context.Background()); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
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
	plan := &contracts.Plan{SchemaVersion: contracts.SchemaVersion,
		Requirements: []contracts.Requirement{{ID: "FR-01", Text: "controller produces app.txt", AcceptanceCriteria: "exact V1_CONTROLLER_IN_VM_OK marker with trailing newline"}},
		Tasks:        []contracts.PlanTask{{ID: "controller-marker", Title: "Controller marker", RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"app.txt contains exactly V1_CONTROLLER_IN_VM_OK followed by newline"}, ExpectedFiles: []string{"app.txt"}, Verification: []string{"./scripts/check"}}},
	}

	schema, err := os.ReadFile(filepath.Join("..", "..", "internal/contracts/schema/review.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(abs, "review.schema.json"), schema, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := phaseb.Config{
		Root: abs, RunID: runID,
		Source: filepath.Join(abs, "source"), Control: filepath.Join(abs, "control"),
		Stages: filepath.Join(abs, "stages"), Records: filepath.Join(abs, "records"),
		Proofs: filepath.Join(abs, "proofs"), Protected: filepath.Join(abs, "protected"),
		DependencyPaths: []string{"go.mod"},
		Podman:          podman, Connection: vm, Machine: vm,
		RemoteController: "/var/tmp/vibe-phaseb",
		DeveloperImage:   dev, VerifierImage: ver,
		RelayBinary: filepath.Join(abs, "vibe-m2-relay"), RelayHash: relayHash,
		SyntheticUpstream: "http://127.0.0.1:9",
		Authority:         filepath.Join(abs, "authority.json"), Continuity: cont,
		VMName: vm, MachineID: vm, InstanceID: "phaseb-instance",
		Epoch: rec.Epoch, DomainRef: rec.DomainRef, JournalRef: rec.JournalRef, GuestToken: token,
		ReviewSchema: filepath.Join(abs, "review.schema.json"),
		GateCommand:  []string{"./scripts/check"}, Baseline: strings.TrimSpace(string(head)),
		PRD: "# PRD\nFR-01: fixture\n", Plan: plan,
		Criteria: verification.Criteria{Requirements: []verification.Criterion{{ID: "C1", Text: "exact controller marker", Mandatory: true}}},
		Policy: verification.Policy{Checks: []verification.Check{
			{ID: "trusted-task", Command: []string{"./scripts/check"}, Mandatory: true, Covers: []string{"C1"}, Scope: verification.ScopeTask},
			{ID: "trusted-final", Command: []string{"./scripts/check"}, Mandatory: true, Covers: []string{"C1"}, Scope: verification.ScopeRun},
		}, ProtectedPaths: []string{"scripts/check"}},
		Agent: "build", Model: "vibe-fixture/synthetic", Message: "Create /workspace/app.txt containing exactly V1_CONTROLLER_IN_VM_OK followed by a newline.",
		GuestConfig: "/fence/guest-config.json",
	}
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(abs, "phaseb.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	// The guest config is the only configuration file that crosses the VM
	// boundary. GuestSettings strips host authority/continuity and remaps every
	// fixture path to the /fence mount.
	guest := cfg.GuestSettings()
	guest.Podman = "/usr/bin/podman"
	guest.Connection = ""
	// The host rewrites the guest config with the actual random loopback
	// gateway port before the run; 8080 keeps the prepared fixture valid.
	guest.GatewayPort = 8080
	guest.GuestConfig = "/fence/guest-config.json"
	guestRaw, err := json.MarshalIndent(guest, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(abs, "guest-config.json"), guestRaw, 0o600); err != nil {
		t.Fatal(err)
	}
}

func env(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}
