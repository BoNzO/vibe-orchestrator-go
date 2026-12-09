package phasebinit_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/phaseb"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

var runtimeID = regexp.MustCompile(`^[0-9a-f]{64}$`)

func verifiedFixtureIdentity(ctx context.Context, root, vm string, observer runtimeauthority.HostObserver) (string, string, error) {
	for _, entry := range []struct {
		path string
		mode os.FileMode
	}{
		{root, 0o700},
		{filepath.Join(root, "state.db"), 0o600},
		{filepath.Join(root, "continuity.json"), 0o600},
	} {
		info, err := os.Lstat(entry.path)
		if err != nil {
			return "", "", err
		}
		if info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm() != entry.mode || (entry.mode == 0o700 && !info.IsDir()) || (entry.mode == 0o600 && !info.Mode().IsRegular()) {
			return "", "", fmt.Errorf("fixture: unsafe state permissions or type: %s", entry.path)
		}
	}
	if observer == nil {
		return "", "", fmt.Errorf("fixture: host VM observer unavailable")
	}
	o, err := observer.Observe(ctx, vm)
	if err != nil {
		return "", "", err
	}
	if o.VMName != vm || !runtimeID.MatchString(o.MachineID) || !runtimeID.MatchString(o.InstanceID) || o.MachineID == o.InstanceID ||
		o.MachineState != "running" || !o.ProcessAlive || !o.SocketReachable || o.RunningWorkers != 0 {
		return "", "", fmt.Errorf("fixture: VM identity or isolation not attested by runtime")
	}
	return o.MachineID, o.InstanceID, nil
}

type identityObserver struct {
	state runtimeauthority.HostObservation
}

func (o identityObserver) Observe(context.Context, string) (runtimeauthority.HostObservation, error) {
	return o.state, nil
}

func TestFixtureIdentityRequiresRealFormatAndPrivateState(t *testing.T) {
	root := t.TempDir()
	if err := os.Chmod(root, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{"state.db": []byte("journal"), "continuity.json": []byte(`{"version":1,"domains":[]}`)} {
		if err := os.WriteFile(filepath.Join(root, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	vm := "fixture-vm"
	good := runtimeauthority.HostObservation{VMName: vm, MachineID: strings.Repeat("a", 64), InstanceID: strings.Repeat("b", 64), MachineState: "running", ProcessAlive: true, SocketReachable: true, RestartPoliciesVerified: true}
	if _, _, err := verifiedFixtureIdentity(context.Background(), root, vm, identityObserver{state: good}); err != nil {
		t.Fatal(err)
	}
	initial := good
	initial.RestartPoliciesVerified = false
	if _, _, err := verifiedFixtureIdentity(context.Background(), root, vm, identityObserver{state: initial}); err != nil {
		t.Fatalf("initial fixture rejected for unavailable restart proof: %v", err)
	}
	for name, alter := range map[string]func(*runtimeauthority.HostObservation){
		"placeholder machine":  func(o *runtimeauthority.HostObservation) { o.MachineID = vm },
		"placeholder instance": func(o *runtimeauthority.HostObservation) { o.InstanceID = "phaseb-instance" },
		"other VM":             func(o *runtimeauthority.HostObservation) { o.VMName = "other" },
		"worker":               func(o *runtimeauthority.HostObservation) { o.RunningWorkers = 1 },
		"no socket":            func(o *runtimeauthority.HostObservation) { o.SocketReachable = false },
	} {
		t.Run(name, func(t *testing.T) {
			bad := good
			alter(&bad)
			if _, _, err := verifiedFixtureIdentity(context.Background(), root, vm, identityObserver{state: bad}); err == nil {
				t.Fatal("invalid live identity accepted")
			}
		})
	}
	if err := os.Chmod(filepath.Join(root, "continuity.json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := verifiedFixtureIdentity(context.Background(), root, vm, identityObserver{state: good}); err == nil {
		t.Fatal("public continuity file accepted")
	}
}

// TestInit runs only after the dedicated VM has started. It binds the test
// authority and both configs to the identity observed from the real runtime.
// minimalPlanSchema is the staged plan schema for the agentic variant; the
// mock upstream supplies a schema-valid plan and the reviewer approves.
const minimalPlanSchema = `{"type":"object","required":["schema_version","requirements","tasks"]}`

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
	machineID, instanceID, err := verifiedFixtureIdentity(context.Background(), abs, vm, runtimeauthority.NewRealPodmanObserver(podman))
	if err != nil {
		t.Fatal(err)
	}
	rec, token, err := store.Create(runtimeauthority.CreateRequest{DomainRoot: abs, Journal: journal, VMName: vm, MachineID: machineID, InstanceID: instanceID})
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(store.Path); err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0o600 {
		t.Fatalf("fixture authority permissions: %v", err)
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
		SyntheticVariant:  os.Getenv("VIBE_PHASEB_SYNTHETIC_VARIANT"),
		Authority:         filepath.Join(abs, "authority.json"), Continuity: cont,
		VMName: vm, MachineID: machineID, InstanceID: instanceID,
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
	// The dedicated storage domain is pinned by the live script so every
	// podman call (controller and image load) agrees on root/runroot.
	if root := os.Getenv("VIBE_PHASEB_STORAGE_ROOT"); root != "" {
		cfg.PodmanStorageRoot = root
	}
	if runroot := os.Getenv("VIBE_PHASEB_RUNROOT"); runroot != "" {
		cfg.PodmanRunRoot = runroot
	}
	// The agentic variant replaces the deterministic plan with isolated X/R
	// roles answered by the mock upstream (selected by model ID).
	if os.Getenv("VIBE_PHASEB_AGENTIC") == "1" {
		schema := filepath.Join(abs, "plan.schema.json")
		if err := os.WriteFile(schema, []byte(minimalPlanSchema), 0o600); err != nil {
			t.Fatal(err)
		}
		cfg.Plan = nil
		cfg.FixturePreAuthorized = true // synthetic fixture: approve its own X plan explicitly
		cfg.PlannerAgent, cfg.PlannerModel, cfg.PlanSchema = "plan", "vibe-fixture/plan", schema
		cfg.ReviewerAgent, cfg.ReviewerModel = "plan", "vibe-fixture/review"
		if err := cfg.Validate(); err != nil {
			t.Fatalf("agentic fixture invalid: %v", err)
		}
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
