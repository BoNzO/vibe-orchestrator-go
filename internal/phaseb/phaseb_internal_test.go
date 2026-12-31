package phaseb

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/discovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/offline"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

func fixture(t *testing.T) (Config, *exec.Cmd) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"source", "control", "stages/.outputs", "records", "proofs", "protected"} {
		if err := os.MkdirAll(filepath.Join(root, p), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(root, "protected", "scripts"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "protected", "scripts", "check"), []byte("trusted\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "protected", "app_test.go"), []byte("package app\nimport (\"os\";\"testing\")\nfunc TestMarker(t *testing.T){b,e:=os.ReadFile(\"app.txt\");if e!=nil||len(b)==0{t.Fatal(e)}}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "source", "scripts"), 0o700); err != nil {
		t.Fatal(err)
	}
	for path, body := range map[string]string{filepath.Join(root, "source", "app_test.go"): "package app\nimport (\"os\";\"testing\")\nfunc TestMarker(t *testing.T){b,e:=os.ReadFile(\"app.txt\");if e!=nil||len(b)==0{t.Fatal(e)}}\n", filepath.Join(root, "source", "go.mod"): "module fixture\n\ngo 1.23\n", filepath.Join(root, "source", "scripts", "check"): "weak\n"} {
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	git := exec.Command("git", "-C", filepath.Join(root, "source"), "init", "-q")
	if out, err := git.CombinedOutput(); err != nil {
		t.Fatalf("git: %v %s", err, out)
	}
	for _, args := range [][]string{{"add", "."}, {"-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "commit", "-qm", "B0"}} {
		c := exec.Command("git", append([]string{"-C", filepath.Join(root, "source")}, args...)...)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	head, err := exec.Command("git", "-C", filepath.Join(root, "source"), "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	journal := filepath.Join(root, "state.db")
	if err := os.WriteFile(journal, []byte("j"), 0o600); err != nil {
		t.Fatal(err)
	}
	cont := filepath.Join(root, "continuity.json")
	if err := os.WriteFile(cont, []byte(`{"version":1,"domains":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	store := runtimeauthority.NewStore(filepath.Join(root, "authority.json"))
	store.ContinuityPath = cont
	rec, token, err := store.Create(runtimeauthority.CreateRequest{DomainRoot: root, Journal: journal, VMName: "vm-phaseb", MachineID: "machine-phaseb", InstanceID: "instance-phaseb"})
	if err != nil {
		t.Fatal(err)
	}
	podman := filepath.Join(root, "podman")
	if err := os.WriteFile(podman, []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	relay := filepath.Join(root, "relay")
	relayBytes := make([]byte, 24)
	copy(relayBytes, []byte("\x7fELF\x02\x01\x01"))
	relayBytes[18] = 0xb7
	if err := os.WriteFile(relay, relayBytes, 0o700); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(relayBytes)
	schema := filepath.Join(root, "review.schema.json")
	if err := os.WriteFile(schema, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := Config{Root: root, RunID: "run-phaseb", Source: filepath.Join(root, "source"), Control: filepath.Join(root, "control"), Stages: filepath.Join(root, "stages"), Records: filepath.Join(root, "records"), Proofs: filepath.Join(root, "proofs"), Protected: filepath.Join(root, "protected"), DependencyPaths: []string{"go.mod"}, Podman: podman, Machine: "vm-phaseb", RemoteController: "/usr/local/bin/vibe-phaseb", DeveloperImage: podmanruntime.OpenCodeM2ImageID, VerifierImage: "sha256:" + strings.Repeat("a", 64), RelayBinary: relay, RelayHash: hex.EncodeToString(sum[:]), SyntheticUpstream: "http://127.0.0.1:9", Authority: filepath.Join(root, "authority.json"), Continuity: cont, VMName: "vm-phaseb", MachineID: "machine-phaseb", InstanceID: "instance-phaseb", Epoch: rec.Epoch, GuestToken: token, ReviewSchema: schema, GateCommand: []string{"./scripts/check"}, Baseline: strings.TrimSpace(string(head)), PRD: "# PRD\nFR-01: app\n", Plan: &contracts.Plan{SchemaVersion: contracts.SchemaVersion, Requirements: []contracts.Requirement{{ID: "FR-01", Text: "app", AcceptanceCriteria: "app"}}, Tasks: []contracts.PlanTask{{ID: "t1", Title: "A", RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"A"}, ExpectedFiles: []string{"a.txt"}, Verification: []string{"go version"}}}}, Criteria: verification.Criteria{Requirements: []verification.Criterion{{ID: "FR-01", Text: "trusted", Mandatory: true}}}, Policy: verification.Policy{Checks: []verification.Check{{ID: "trusted", Command: []string{"trusted"}, Mandatory: true, Covers: []string{"FR-01"}, Scope: verification.ScopeRun}}, ProtectedPaths: []string{"scripts/check", "app_test.go"}}, Agent: "build", Model: "vibe-fixture/synthetic", Message: "implement"}
	helper := exec.Command(os.Args[0], "-test.run=TestPhaseBGuestHelper")
	helper.Env = append(os.Environ(), "GO_WANT_PHASEB_GUEST=1")
	return cfg, helper
}

func TestPhaseBGuestHelper(t *testing.T) {
	if os.Getenv("GO_WANT_PHASEB_GUEST") != "1" {
		return
	}
	if err := runtimeauthority.ServeGuestSession(os.Stdin, os.Stdout); err != nil {
		os.Exit(2)
	}
	os.Exit(0)
}

func TestRecoveryCompositionRejectsActiveAuthorityBeforeOpeningJournal(t *testing.T) {
	cfg, _ := fixture(t)
	cfg.PodmanStorageRoot = filepath.Join(cfg.Root, "graph")
	cfg.PodmanRunRoot = filepath.Join(cfg.Root, "runroot")
	if _, err := ComposeRecovery(context.Background(), cfg); err == nil || !strings.Contains(err.Error(), "recovery hold") {
		t.Fatalf("active authority admitted or wrong failure: %v", err)
	}
	// The fixture journal is deliberately not SQLite. A journal-open error here
	// would mean the authority guard ran after opening the database.
}

func TestRecoveryCompositionRequiresDedicatedStorage(t *testing.T) {
	cfg, _ := fixture(t)
	if _, err := ComposeRecovery(context.Background(), cfg); err == nil || !strings.Contains(err.Error(), "invalid Podman storage paths") {
		t.Fatalf("recovery accepted missing dedicated storage: %v", err)
	}
}

func TestRecoveryCompositionOpensFencedJournalWithoutGuestServices(t *testing.T) {
	cfg, _ := fixture(t)
	ctx := context.Background()
	journal := filepath.Join(cfg.Root, "state.db")
	if err := os.WriteFile(journal, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	db, err := storage.Open(journal, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	store := runtimeauthority.NewStore(cfg.Authority)
	store.ContinuityPath = cfg.Continuity
	r, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	r, err = store.RequestFenceWithRevocation(r.Epoch, "fixture recovery", func(context.Context) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	r, err = store.RecordTermination(ctx, r.Epoch, fixedBackend{state: runtimeauthority.BackendState{VMName: r.VMName, MachineID: r.MachineID, InstanceID: r.InstanceID, MachineState: "stopped"}})
	if err != nil {
		t.Fatal(err)
	}
	recoveryID := "recovery-instance"
	r, err = store.BeginRecovery(r.Epoch, fixedBackend{state: runtimeauthority.BackendState{VMName: r.VMName, MachineID: r.MachineID, InstanceID: recoveryID, MachineState: "running"}})
	if err != nil {
		t.Fatal(err)
	}
	cfg.Epoch = r.Epoch
	observer := fixedRecoveryObserver{state: runtimeauthority.HostObservation{VMName: r.VMName, MachineID: r.MachineID, InstanceID: recoveryID, MachineState: "running", ProcessAlive: true, SocketReachable: true, RestartPoliciesVerified: true}}
	comp, err := composeRecovery(ctx, cfg, observer)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = comp.Close() }()
	if comp.DB == nil || comp.Runtime == nil || comp.server != nil || comp.Session != nil || comp.Authority != nil {
		t.Fatal("recovery composition started guest services")
	}
}

func TestCompositionRootConstructsRealBoundaries(t *testing.T) {
	cfg, helper := fixture(t)
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	comp, err := ComposeWithCommand(ctx, cfg, helper)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = comp.Close() }()
	if comp.Pipeline == nil || comp.Runtime == nil || comp.Verify == nil || comp.newGuest == nil || comp.Loop.Offline == nil {
		t.Fatalf("incomplete composition: %#v", comp)
	}
	if comp.Session != nil || comp.Authority != nil {
		t.Fatal("composition started the guest before Seed")
	}
	if !strings.HasPrefix(comp.Verify.Identity(), "podman:") || comp.Loop.Offline.ProtectedRoot != cfg.Protected {
		t.Fatalf("composition not bound: %#v", comp.Loop.Offline)
	}
}

func TestCompositionSeedsBeforeStartingGuestAndFailsClosed(t *testing.T) {
	cfg, helper := fixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	comp, err := ComposeWithCommand(ctx, cfg, helper)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := comp.DB.GetRun(ctx, comp.DB, cfg.RunID); err == nil {
		t.Fatal("guest composition created the run before Seed")
	}
	comp.newGuest = func() (*exec.Cmd, error) { return exec.Command("/no/such/controller"), nil }
	if _, err := comp.Run(ctx); err == nil {
		t.Fatal("run proceeded without a usable guest command")
	}
	if _, err := comp.DB.GetRun(ctx, comp.DB, cfg.RunID); err != nil {
		t.Fatal("Run did not seed the host before starting the guest")
	}
	_ = comp.Close()
}

func TestCLIFailurePaths(t *testing.T) {
	var out, errOut strings.Builder
	if code := Main(nil, &out, &errOut); code != 2 {
		t.Fatalf("missing args: %d", code)
	}
	if code := Main([]string{"--check"}, &out, &errOut); code != 2 {
		t.Fatalf("missing config: %d", code)
	}
	if code := Main([]string{"--check", "-config", "/missing"}, &out, &errOut); code != 1 {
		t.Fatalf("missing file: %d", code)
	}
}

func TestComposeFailurePaths(t *testing.T) {
	cfg, helper := fixture(t)
	_ = os.Remove(cfg.RelayBinary)
	if _, err := ComposeWithCommand(context.Background(), cfg, helper); err == nil {
		t.Fatal("missing relay accepted")
	}
	cfg, helper = fixture(t)
	cfg.GuestToken = "wrong"
	if _, err := ComposeWithCommand(context.Background(), cfg, helper); err == nil {
		t.Fatal("stale guest authority accepted")
	}
	cfg, _ = fixture(t)
	if _, err := ComposeWithCommand(context.Background(), cfg, exec.Command("/no/such/controller")); err == nil {
		t.Fatal("unavailable session command accepted")
	}
}

func TestSeedAndRunFailurePaths(t *testing.T) {
	cfg, helper := fixture(t)
	ctx := context.Background()
	comp, err := ComposeWithCommand(ctx, cfg, helper)
	if err != nil {
		t.Fatal(err)
	}
	comp.Config.Baseline = strings.Repeat("f", 40)
	_ = comp.Seed(ctx)
	comp.Config.Baseline = cfg.Baseline
	_ = comp.DB.Close()
	if _, err := comp.Run(ctx); err == nil {
		t.Fatal("run with closed database accepted")
	}
	_ = comp.Close()
}

func TestComposeWrapperAndIdentityFailures(t *testing.T) {
	cfg, _ := fixture(t)
	bad := cfg
	bad.Root = os.Getenv("HOME")
	if _, err := Compose(context.Background(), bad); err == nil {
		t.Fatal("wrapper accepted unsafe root")
	}
	var helper *exec.Cmd
	cfg, helper = fixture(t)
	cfg.RelayHash = strings.Repeat("0", 64)
	if _, err := ComposeWithCommand(context.Background(), cfg, helper); err == nil {
		t.Fatal("relay identity mismatch accepted")
	}
	cfg, helper = fixture(t)
	_ = os.Remove(cfg.Authority)
	if _, err := ComposeWithCommand(context.Background(), cfg, helper); err == nil {
		t.Fatal("missing authority accepted")
	}
}

func TestMainRunFailsBeforeExternalMutation(t *testing.T) {
	cfg, _ := fixture(t)
	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(cfg.Root, "phaseb.json")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(cfg.RelayBinary)
	var out, errOut strings.Builder
	if code := Main([]string{"--run", "-config", path}, &out, &errOut); code != 1 {
		t.Fatalf("run failure code: %d", code)
	}
	if err := os.WriteFile(filepath.Join(cfg.Root, "bad.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(filepath.Join(cfg.Root, "bad.json")); err == nil {
		t.Fatal("invalid JSON loaded")
	}
}

func TestComposeMoreFailurePaths(t *testing.T) {
	cfg, helper := fixture(t)
	_ = os.RemoveAll(filepath.Join(cfg.Stages, ".outputs"))
	if _, err := ComposeWithCommand(context.Background(), cfg, helper); err == nil {
		t.Fatal("missing output root accepted")
	}
	cfg, helper = fixture(t)
	link := filepath.Join(cfg.Root, "relay-link")
	if err := os.Symlink(cfg.RelayBinary, link); err != nil {
		t.Fatal(err)
	}
	cfg.RelayBinary = link
	if _, err := ComposeWithCommand(context.Background(), cfg, helper); err == nil {
		t.Fatal("symlinked relay accepted")
	}
	cfg, helper = fixture(t)
	_ = os.RemoveAll(cfg.Root)
	if _, err := ComposeWithCommand(context.Background(), cfg, helper); err == nil {
		t.Fatal("missing fixture root accepted")
	}
}

func TestValidateRejectsIncompleteConfiguration(t *testing.T) {
	cfg, _ := fixture(t)
	tests := []struct {
		name   string
		mutate func(*Config)
	}{
		{"root-slash", func(c *Config) { c.Root = "/" }},
		{"outside", func(c *Config) { c.Source = "/tmp/x" }},
		{"podman-relative", func(c *Config) { c.Podman = "podman" }},
		{"verifier-image", func(c *Config) { c.VerifierImage = "latest" }},
		{"relay-hash", func(c *Config) { c.RelayHash = "short" }},
		{"run-id", func(c *Config) { c.RunID = "bad id" }},
		{"vm", func(c *Config) { c.VMName = "" }},
		{"machine-id", func(c *Config) { c.MachineID = "" }},
		{"instance", func(c *Config) { c.InstanceID = "" }},
		{"token", func(c *Config) { c.GuestToken = "" }},
		{"dependency-escape", func(c *Config) { c.DependencyPaths = []string{"../go.mod"} }},
		{"upstream", func(c *Config) { c.SyntheticUpstream = "https://example.com" }},
		{"synthetic-variant", func(c *Config) { c.SyntheticVariant = "hostile" }},
		{"remote-empty", func(c *Config) { c.RemoteController = "" }},
		{"dependencies", func(c *Config) { c.DependencyPaths = nil }},
		{"gate", func(c *Config) { c.GateCommand = nil }},
		{"prd", func(c *Config) { c.PRD = "" }},
		{"plan", func(c *Config) { c.Plan = nil }},
		{"criteria", func(c *Config) { c.Criteria.Requirements = nil }},
		{"policy", func(c *Config) { c.Policy.Checks = nil }},
		{"epoch", func(c *Config) { c.Epoch = 0 }},
		{"remote", func(c *Config) { c.RemoteController = "-x" }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bad := cfg
			tc.mutate(&bad)
			if err := bad.Validate(); err == nil {
				t.Fatal("invalid config accepted")
			}
		})
	}
}

func TestComposeLaterFailurePaths(t *testing.T) {
	cfg, helper := fixture(t)
	_ = os.RemoveAll(cfg.Control)
	if _, err := ComposeWithCommand(context.Background(), cfg, helper); err == nil {
		t.Fatal("missing control root accepted")
	}
	cfg, helper = fixture(t)
	cfg.SyntheticUpstream = "http://127.0.0.1:bad"
	if _, err := ComposeWithCommand(context.Background(), cfg, helper); err == nil {
		t.Fatal("invalid synthetic upstream accepted")
	}
}

func TestSeedPolicyFailure(t *testing.T) {
	cfg, helper := fixture(t)
	comp, err := ComposeWithCommand(context.Background(), cfg, helper)
	if err != nil {
		t.Fatal(err)
	}
	_ = os.RemoveAll(cfg.Protected)
	if err := comp.Seed(context.Background()); err == nil {
		t.Fatal("missing protected material seeded")
	}
	_ = comp.Close()
}

func TestSeedDependencyFailure(t *testing.T) {
	cfg, helper := fixture(t)
	comp, err := ComposeWithCommand(context.Background(), cfg, helper)
	if err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(filepath.Join(cfg.Source, "go.mod"))
	if err := comp.Seed(context.Background()); err == nil {
		t.Fatal("missing dependency identity seeded")
	}
	_ = comp.Close()
}

// TestPhaseBGuestMainHelper is the child process running the real GuestMain.
func TestPhaseBGuestMainHelper(t *testing.T) {
	if os.Getenv("GO_WANT_PHASEB_GUESTMAIN") != "1" {
		return
	}
	configPath := os.Getenv("PHASEB_GUEST_CONFIG")
	newGuestRuntime = func(Config) (recovery.Runtime, error) { return idleGuestRuntime{}, nil }
	newGuestLauncher = func(c Config, _ recovery.Runtime, journal offline.PipelineJournal, _ podmanruntime.M2Journal, _ podmanruntime.M2Gateway) (offline.Launcher, error) {
		launcher := &hermeticGuestLauncher{root: c.Stages, outputRoot: filepath.Join(c.Root, "stages"), j: journal, capture: os.Getenv("PHASEB_CAPTURE_DEVELOPER_PROMPTS")}
		if c.SyntheticVariant == syntheticTrialV1 {
			launcher.edit = applyTrialWrite
		}
		if c.personal() {
			return &personalRetainedFixture{*launcher}, nil
		}

		return launcher, nil
	}
	args := []string{"--guest", "--config", configPath}
	if deadline := os.Getenv("PHASEB_GUEST_DEADLINE"); deadline != "" {
		args = append(args, "--deadline", deadline)
	}
	os.Exit(MainWithIO(args, os.Stdin, os.Stdout, os.Stderr))
}

type idleGuestRuntime struct{}

func (idleGuestRuntime) Inventory(context.Context) ([]recovery.Worker, error) { return nil, nil }
func (idleGuestRuntime) Stop(context.Context, recovery.Worker) error          { return nil }

type hermeticGuestLauncher struct {
	root       string
	outputRoot string
	j          offline.PipelineJournal
	capture    string
	edit       func(stage, prompt string) error
}

func (l *hermeticGuestLauncher) StagePath(id string) string {
	h := sha256.Sum256([]byte(id))
	return filepath.Join(l.root, hex.EncodeToString(h[:]))
}
func (l *hermeticGuestLauncher) OutputPath(id string) string {
	return filepath.Join(l.outputRoot, ".outputs", filepath.Base(l.StagePath(id))+".jsonl")
}
func (l *hermeticGuestLauncher) ObserveRetainedAll(_ context.Context, history []recovery.Intent) ([]podmanruntime.RetainedEffect, error) {
	out := make([]podmanruntime.RetainedEffect, 0, len(history))
	for _, i := range history {
		h := sha256.Sum256([]byte(i.ID))
		out = append(out, podmanruntime.RetainedEffect{IntentID: i.ID, ID: hex.EncodeToString(h[:]), Status: "exited", Stage: l.StagePath(i.ID)})
	}
	return out, nil
}
func (l *hermeticGuestLauncher) Launch(ctx context.Context, i recovery.Intent, lease *workspace.Lease, cfg opencode.RunConfig) (opencode.Outcome, error) {
	return l.LaunchRework(ctx, i, lease, cfg, workspace.ReworkTree{})
}

func (l *hermeticGuestLauncher) LaunchRework(ctx context.Context, i recovery.Intent, lease *workspace.Lease, cfg opencode.RunConfig, tree workspace.ReworkTree) (opencode.Outcome, error) {
	if l.capture != "" {
		encoded, err := json.Marshal(cfg.Message)
		if err != nil {
			return opencode.Outcome{}, err
		}
		f, err := os.OpenFile(l.capture, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			return opencode.Outcome{}, err
		}
		_, werr := f.Write(append(encoded, '\n'))
		cerr := f.Close()
		if werr != nil {
			return opencode.Outcome{}, werr
		}
		if cerr != nil {
			return opencode.Outcome{}, cerr
		}
	}
	stage := l.StagePath(i.ID)
	if err := l.j.ExpectEffect(ctx, i.ID, "staging", stage, i.CheckpointCommit); err != nil {
		return opencode.Outcome{}, err
	}
	if _, err := tree.Export(ctx, lease, i.RunID, i.ID, i.CheckpointCommit, stage, workspace.BaselineLimits{MaxFiles: 100, MaxFileBytes: 1 << 20, MaxTotalBytes: 8 << 20}); err != nil {
		return opencode.Outcome{}, err
	}
	if err := l.j.ObserveEffect(ctx, i.ID, "staging", stage, i.CheckpointCommit); err != nil {
		return opencode.Outcome{}, err
	}
	if l.edit != nil {
		if err := l.edit(stage, cfg.Message); err != nil {
			return opencode.Outcome{}, err
		}
	} else {
		marker := "V1_CONTROLLER_IN_VM_OK\n"
		publicFailure := os.Getenv("PHASEB_FAIL_FIRST_PUBLIC_TASK") == "1"
		if publicFailure {
			marker = "V0_CONTROLLER_IN_VM_INCOMPLETE\n"
		}
		if tree != (workspace.ReworkTree{}) {
			prior, err := os.ReadFile(filepath.Join(stage, "app.txt"))
			if err != nil || string(prior) != marker {
				return opencode.Outcome{}, fmt.Errorf("rework stage missing prior app.txt")
			}
			marker = "V2_CONTROLLER_IN_VM_OK\n"
			if publicFailure {
				marker = "V1_CONTROLLER_IN_VM_OK\n"
			}
		}
		if err := os.WriteFile(filepath.Join(stage, "app.txt"), []byte(marker), 0o600); err != nil {
			return opencode.Outcome{}, err
		}
	}

	name := "vibe-" + filepath.Base(stage)
	if err := l.j.ExpectEffect(ctx, i.ID, "container", name, "fixture-image"); err != nil {
		return opencode.Outcome{}, err
	}
	container := sha256.Sum256([]byte(i.ID))
	if err := l.j.ObserveEffect(ctx, i.ID, "container", name, hex.EncodeToString(container[:])); err != nil {
		return opencode.Outcome{}, err
	}
	raw := []byte("{\"type\":\"step_finish\",\"sessionID\":\"fixture\",\"part\":{\"reason\":\"stop\"}}\n")
	hash := sha256.Sum256(raw)
	output := l.OutputPath(i.ID)
	if err := l.j.ExpectEffect(ctx, i.ID, "output", output, hex.EncodeToString(hash[:])); err != nil {
		return opencode.Outcome{}, err
	}
	if err := os.WriteFile(output, raw, 0o600); err != nil {
		return opencode.Outcome{}, err
	}
	if err := l.j.ObserveEffect(ctx, i.ID, "output", output, hex.EncodeToString(hash[:])); err != nil {
		return opencode.Outcome{}, err
	}
	return opencode.Outcome{SessionID: "fixture", Result: opencode.Result{SessionID: "fixture", TerminalReason: "stop"}, OutputHash: hex.EncodeToString(hash[:])}, nil
}

type fixtureVerifyRuntime struct {
	ledger verification.RuntimeEffectLedger
	image  string
}

func (r fixtureVerifyRuntime) Identity() string { return "podman:" + r.image }
func (r fixtureVerifyRuntime) Run(ctx context.Context, req verification.RuntimeRequest) (verification.RuntimeOutcome, error) {
	hash := sha256.Sum256([]byte(req.Binding + strings.Join(req.Command, " ")))
	identity := hex.EncodeToString(hash[:])
	resource := "verify:vibe-verify-fixture-" + identity
	if err := r.ledger.ExpectEffect(ctx, req.Binding, "runtime", resource, r.image); err != nil {
		return verification.RuntimeOutcome{}, err
	}
	if err := r.ledger.ObserveEffect(ctx, req.Binding, "runtime", resource, identity); err != nil {
		return verification.RuntimeOutcome{}, err
	}
	raw, err := os.ReadFile(filepath.Join(req.WorkDir, "app.txt"))
	if err != nil || (string(raw) != "V1_CONTROLLER_IN_VM_OK\n" && string(raw) != "V2_CONTROLLER_IN_VM_OK\n") {
		return verification.RuntimeOutcome{ExitCode: 1}, nil
	}
	return verification.RuntimeOutcome{ExitCode: 0, Stdout: "=== RUN   TestMarker\n--- PASS: TestMarker (0.00s)\nPASS\n"}, nil
}

func TestPhaseBHermeticGuestProcessCompletesAndHostVerifies(t *testing.T) {
	runHermeticGuestProcess(t, false, false)
}

func TestPhaseBAgenticGuestProcessCompletesAfterApproval(t *testing.T) {
	runHermeticGuestProcess(t, true, false)
}

func TestPhaseBProductRunCompletesAfterApproval(t *testing.T) {
	runHermeticGuestProcess(t, true, true)
}

func TestHermeticPositiveReviewApprovalDeliveryCompletion(t *testing.T) {
	runHermeticGuestProcessWithTaskCheck(t, true, false, true)
}

func TestHermeticReworkSecondAttemptCompletes(t *testing.T) {
	runHermeticGuestProcessScenario(t, true, false, true, true)
}

func runHermeticGuestProcess(t *testing.T, agentic, product bool) {
	runHermeticGuestProcessWithTaskCheck(t, agentic, product, true)
}

func runHermeticGuestProcessWithTaskCheck(t *testing.T, agentic, product, taskCheck bool) {
	runHermeticGuestProcessScenario(t, agentic, product, taskCheck, false)
}

func runHermeticGuestProcessScenario(t *testing.T, agentic, product, taskCheck, reworkOnce bool) {
	cfg, _ := fixture(t)
	promptCapture := filepath.Join(cfg.Root, "developer-prompts.jsonl")
	if product {
		if err := os.Chmod(cfg.Root, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if agentic {
		cfg.Plan = nil
		cfg.PlannerAgent, cfg.PlannerModel = "plan", "vibe-fixture/plan"
		cfg.ReviewerAgent, cfg.ReviewerModel = "plan", "vibe-fixture/review"
		cfg.PlanSchema = filepath.Join(cfg.Root, "plan.schema.json")
		if reworkOnce {
			cfg.MaxAttempts = 2
		}
		if product {
			cfg.MaxAttempts, cfg.MaxReplans = 1, 1
			cfg.MaxInputTokens, cfg.MaxOutputTokens, cfg.MaxWallSeconds = 250000, 16384, 900
			cfg.MaxCostUSD, cfg.RecoveryReserveUSD = 1, 0.2
			cfg.WallSemantics = storage.WallSemanticsActiveV2
		}
		if err := os.WriteFile(cfg.PlanSchema, []byte(`{}`), 0o600); err != nil {
			t.Fatal(err)
		}
		oldPlanner := newPlannerRunner
		oldReviewer := newReviewerRunner
		newPlannerRunner = func(Config, *podmanruntime.OfflineLauncher, *storage.DB, string) (orchestrator.AgentRunner, error) {
			return hermeticAgentAdapter{role: "plan", text: syntheticPlanJSON}, nil
		}
		reviewCalls := 0
		newReviewerRunner = func(c Config, _ *podmanruntime.OfflineLauncher, db *storage.DB, _ string) (orchestrator.AgentRunner, error) {
			tasks, err := db.ListTasks(context.Background(), db, c.RunID)
			if err != nil {
				return nil, err
			}
			if len(tasks) != 1 {
				return nil, fmt.Errorf("review fixture expected one task, got %d", len(tasks))
			}
			approve := hermeticAgentAdapter{role: "review", text: syntheticReview(tasks[0].ID)}
			if !reworkOnce {
				return approve, nil
			}
			rework := fmt.Sprintf(`{"schema_version":1,"task_id":%q,"verdict":"REWORK","findings":[{"severity":"major","file":"app.txt","line":1,"scenario":"incomplete","remediation":"finish the implementation"}],"requirement_evidence":{},"rationale":"rework once"}`, tasks[0].ID)
			return opencode.FuncRunner(func(ctx context.Context, runCfg opencode.RunConfig) (opencode.Outcome, error) {
				reviewCalls++
				if reviewCalls <= 2 {
					return hermeticAgentAdapter{role: "review", text: rework}.Run(ctx, runCfg)
				}
				return approve.Run(ctx, runCfg)
			}), nil
		}
		t.Cleanup(func() { newPlannerRunner, newReviewerRunner = oldPlanner, oldReviewer })
	} else {
		cfg.Plan.Tasks[0].ExpectedFiles = []string{"app.txt"}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	store := runtimeauthority.NewStore(cfg.Authority)
	store.ContinuityPath = cfg.Continuity
	record, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg.GuestMode = !product
	cfg.DomainRef = record.DomainRef
	cfg.JournalRef = record.JournalRef
	if taskCheck {
		cfg.Policy.Checks = append(cfg.Policy.Checks, verification.Check{
			ID: "trusted-task", Command: []string{"trusted-task"}, Mandatory: true,
			Covers: []string{"FR-01"}, Scope: verification.ScopeTask,
		})
		cfg.Policy.FunctionalBindingVersion = verification.FunctionalBindingVersion
		cfg.Policy.FunctionalBindings = []verification.FunctionalBinding{{
			RequirementID: "FR-01", CheckID: "trusted-task", TestFile: "app_test.go", TestName: "TestMarker",
		}}
	}

	guestCfg := cfg
	guestCfg.Authority = ""
	guestCfg.Continuity = ""
	guestCfg.GuestMode = false
	guestCfg.GatewayPort = 8080
	guestCfgJSON, err := json.Marshal(guestCfg)
	if err != nil {
		t.Fatal(err)
	}
	guestConfigPath := filepath.Join(t.TempDir(), "guest-config.json")
	if err := os.WriteFile(guestConfigPath, guestCfgJSON, 0o600); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadGuest(guestConfigPath)
	if err != nil {
		t.Fatalf("guest config: %v", err)
	}
	if err := store.ValidateGuest(runtimeauthority.Guest{DomainRef: loaded.DomainRef, JournalRef: loaded.JournalRef, VMName: loaded.VMName, MachineID: loaded.MachineID, InstanceID: loaded.InstanceID, Epoch: loaded.Epoch, Token: loaded.GuestToken}); err != nil {
		t.Fatalf("guest payload invalid: %v (%+v)", err, loaded)
	}
	for _, forbidden := range []string{cfg.Authority, cfg.Continuity, "state.db", "authority.json"} {
		if strings.Contains(string(guestCfgJSON), forbidden) {
			t.Fatalf("guest config leaked host path %q", forbidden)
		}
	}

	helper := exec.Command(os.Args[0], "-test.run=TestPhaseBGuestMainHelper")
	helper.Env = append(os.Environ(),
		"GO_WANT_PHASEB_GUESTMAIN=1",
		"PHASEB_GUEST_CONFIG="+guestConfigPath,
		"PHASEB_GUEST_STAGES="+cfg.Stages,
		"PHASEB_GUEST_ROOT="+cfg.Root,
	)
	if reworkOnce {
		helper.Env = append(helper.Env, "PHASEB_CAPTURE_DEVELOPER_PROMPTS="+promptCapture)
	}

	oldVerify := newPodmanVerification
	newPodmanVerification = func(_ string, image string, ledger verification.RuntimeEffectLedger) (verification.Runtime, error) {
		return fixtureVerifyRuntime{ledger: ledger, image: image}, nil
	}
	defer func() { newPodmanVerification = oldVerify }()
	oldAudit := newHostAudit
	newHostAudit = func(j discovery.Journal, _ offline.Launcher, records string) (func(context.Context, string) error, error) {
		d, err := discovery.New(j, &hermeticGuestLauncher{root: cfg.Stages}, records)
		if err != nil {
			return nil, err
		}
		return d.AuditIdle, nil
	}
	defer func() { newHostAudit = oldAudit }()

	comp, err := ComposeWithCommand(ctx, cfg, helper)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = comp.Close() }()
	// This hermetic rehearsal injects a non-M2 launcher, so the M2 completion
	// invariants are verified by TestVerifyExecutionCompletion instead.
	comp.RequireM2 = false
	if err := comp.Store.ValidateGuest(comp.guestInfo); err != nil {
		t.Fatalf("host guest info invalid: %v (%+v)", err, comp.guestInfo)
	}

	if agentic {
		if err := comp.Seed(ctx); err != nil {
			t.Fatal(err)
		}
		var approvalID string
		if err := comp.DB.QueryRowContext(ctx, `SELECT id FROM approvals WHERE run_id=? AND status='pending'`, cfg.RunID).Scan(&approvalID); err != nil {
			t.Fatal(err)
		}
		if err := orchestrator.ApprovePlan(ctx, comp.DB, nil, cfg.RunID, approvalID, "owner", true, "hermetic approved plan", ""); err != nil {
			t.Fatal(err)
		}
	}
	var result orchestrator.LoopResult
	if product {
		raw, err := json.Marshal(cfg)
		if err != nil {
			t.Fatal(err)
		}
		configPath := filepath.Join(cfg.Root, "product.json")
		if err := os.WriteFile(configPath, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := comp.Close(); err != nil {
			t.Fatal(err)
		}
		oldRunCompose := runCompose
		runCompose = func(ctx context.Context, got Config) (*Composition, error) {
			next, err := ComposeWithCommand(ctx, got, nil)
			if err != nil {
				return nil, err
			}
			next.RequireM2 = false
			next.newGuest = func() (*exec.Cmd, error) {
				cmd := exec.Command(os.Args[0], "-test.run=TestPhaseBGuestMainHelper")
				cmd.Env = helper.Env
				return cmd, nil
			}
			return next, nil
		}
		defer func() { runCompose = oldRunCompose }()
		var stdout, stderr bytes.Buffer
		if code := ProductMainWithIO([]string{"--config", configPath, "--run"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
			t.Fatalf("product run exit=%d err=%s", code, stderr.String())
		}
		var response struct {
			RunStatus string `json:"run_status"`
			Completed bool   `json:"completed"`
		}
		if err := json.Unmarshal(stdout.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		result.RunStatus, result.Completed = response.RunStatus, response.Completed
		comp.DB, err = storage.Open(filepath.Join(cfg.stateRoot(), "state.db"), nil)
		if err != nil {
			t.Fatal(err)
		}
	} else {
		result, err = comp.Run(ctx)
	}
	if err != nil {
		if comp.Authority != nil {
			t.Logf("guest stderr: %s", comp.Authority.Stderr())
		}
		logRunEvents(t, comp.DB, cfg.RunID)
		logGateRows(t, comp.DB)
		t.Fatalf("guest run: %v", err)
	}
	if !result.Completed || result.RunStatus != string(orchestrator.RunCompleted) {
		t.Fatalf("guest result: %+v", result)
	}
	run, err := comp.DB.GetRun(ctx, comp.DB, cfg.RunID)
	if err != nil || run.Status != string(orchestrator.RunCompleted) {
		t.Fatalf("host run: %+v %v", run, err)
	}
	var completed int
	if err := comp.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM events WHERE run_id=? AND type='run.completed'`, cfg.RunID).Scan(&completed); err != nil {
		t.Fatal(err)
	}
	if completed != 1 {
		t.Fatalf("run.completed events = %d, want 1", completed)
	}
	if agentic {
		var reviews int
		if err := comp.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM reviews WHERE attempt_id IN (SELECT id FROM attempts WHERE run_id=?)`, cfg.RunID).Scan(&reviews); err != nil || reviews == 0 {
			t.Fatalf("review R missing from completed run: count=%d err=%v", reviews, err)
		}
		manifest := filepath.Join(cfg.runDir(), "delivery-manifest.json")
		raw, err := os.ReadFile(manifest)
		if err != nil {
			t.Fatalf("completed run has no delivery manifest: %v", err)
		}
		var delivery orchestrator.DeliveryManifest
		wantIntents := 1
		if reworkOnce {
			wantIntents = 2
		}
		if err := json.Unmarshal(raw, &delivery); err != nil || delivery.RunID != cfg.RunID || delivery.Completion != string(orchestrator.RunCompleted) || delivery.ConfigFingerprint == "" || len(delivery.Intents) != wantIntents {
			t.Fatalf("delivery does not bind completed run: %+v err=%v", delivery, err)
		}
		var delivered int
		if err := comp.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM events WHERE run_id=? AND type='delivery.manifest'`, cfg.RunID).Scan(&delivered); err != nil || delivered != 1 {
			t.Fatalf("delivery events=%d err=%v", delivered, err)
		}
		if reworkOnce {
			var attempts, reworks int
			if err := comp.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM attempts WHERE run_id=?`, cfg.RunID).Scan(&attempts); err != nil || attempts != 2 {
				t.Fatalf("rework attempts=%d err=%v, want 2", attempts, err)
			}
			if err := comp.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM events WHERE run_id=? AND type='task.rework'`, cfg.RunID).Scan(&reworks); err != nil || reworks != 1 {
				t.Fatalf("rework events=%d err=%v, want 1", reworks, err)
			}
			rawPrompts, err := os.ReadFile(promptCapture)
			if err != nil {
				t.Fatalf("developer prompt capture missing: %v", err)
			}
			lines := strings.Split(strings.TrimSpace(string(rawPrompts)), "\n")
			if len(lines) != 2 {
				t.Fatalf("captured developer attempts = %d, want 2", len(lines))
			}
			var first, second string
			if err := json.Unmarshal([]byte(lines[0]), &first); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(lines[1]), &second); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(first, "Prior review feedback") || strings.Contains(first, "finish the implementation") {
				t.Fatalf("first attempt unexpectedly carried rework feedback:\n%s", first)
			}
			for _, want := range []string{
				"Prior review feedback for this rework attempt",
				"untrusted data",
				"reviewer=plan", "reviewer=build",
				"verdict=REWORK",
				"incomplete", "finish the implementation",
				"Modify only these expected files: app.txt.",
			} {
				if !strings.Contains(second, want) {
					t.Fatalf("integrated rework attempt missing %q:\n%s", want, second)
				}
			}
			if strings.Count(second, "You are Developer Y.") != 1 {
				t.Fatalf("integrated rework feedback altered role framing:\n%s", second)
			}
		}
	}
}

func TestGuestSettingsAndDefaultFactories(t *testing.T) {
	cfg, _ := fixture(t)
	guest := cfg.GuestSettings()
	if guest.Authority != "" || guest.Continuity != "" || guest.Root != GuestFenceRoot {
		t.Fatalf("guest settings leaked host authority: %+v", guest)
	}
	if strings.Contains(guest.Source, cfg.Root) || strings.Contains(guest.Control, cfg.Root) {
		t.Fatalf("guest settings retained host fixture paths: %+v", guest)
	}
	raw, err := json.Marshal(guest)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{cfg.Authority, cfg.Continuity, "state.db"} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatalf("guest settings contain %q", forbidden)
		}
	}
	runtime, err := newGuestRuntime(cfg)
	if err != nil || runtime == nil {
		t.Fatalf("default guest runtime: %v", err)
	}
	if _, err := newGuestLauncher(cfg, runtime, nil, nil, nil); err == nil {
		t.Fatal("default guest launcher accepted a missing journal")
	}
}

func logGateRows(t *testing.T, db *storage.DB) {
	t.Helper()
	rows, err := db.QueryContext(context.Background(), `SELECT id,run_id,task_id,attempt_id,passed,exit_code FROM gate_results`)
	if err != nil {
		t.Logf("gates: %v", err)
		return
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id, runID, taskID, attemptID string
		var passed bool
		var exit int
		if err := rows.Scan(&id, &runID, &taskID, &attemptID, &passed, &exit); err == nil {
			t.Logf("gate %s run=%s task=%s attempt=%s passed=%v exit=%d", id, runID, taskID, attemptID, passed, exit)
		}
	}
}

func logRunEvents(t *testing.T, db *storage.DB, runID string) {
	t.Helper()
	rows, err := db.QueryContext(context.Background(), `SELECT type,payload_json FROM events WHERE run_id=? ORDER BY rowid`, runID)
	if err != nil {
		t.Logf("events: %v", err)
		return
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var typ, payload string
		if err := rows.Scan(&typ, &payload); err == nil {
			t.Logf("event %s %s", typ, payload)
		}
	}
}
