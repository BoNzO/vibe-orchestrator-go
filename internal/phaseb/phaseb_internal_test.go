package phaseb

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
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
	if err := os.MkdirAll(filepath.Join(root, "source", "scripts"), 0o700); err != nil {
		t.Fatal(err)
	}
	for path, body := range map[string]string{filepath.Join(root, "source", "go.mod"): "module fixture\n\ngo 1.23\n", filepath.Join(root, "source", "scripts", "check"): "weak\n"} {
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
	cfg := Config{Root: root, RunID: "run-phaseb", Source: filepath.Join(root, "source"), Control: filepath.Join(root, "control"), Stages: filepath.Join(root, "stages"), Records: filepath.Join(root, "records"), Proofs: filepath.Join(root, "proofs"), Protected: filepath.Join(root, "protected"), DependencyPaths: []string{"go.mod"}, Podman: podman, Machine: "vm-phaseb", RemoteController: "/usr/local/bin/vibe-phaseb", DeveloperImage: podmanruntime.OpenCodeM2ImageID, VerifierImage: "sha256:" + strings.Repeat("a", 64), RelayBinary: relay, RelayHash: hex.EncodeToString(sum[:]), SyntheticUpstream: "http://127.0.0.1:9", Authority: filepath.Join(root, "authority.json"), Continuity: cont, VMName: "vm-phaseb", MachineID: "machine-phaseb", InstanceID: "instance-phaseb", Epoch: rec.Epoch, GuestToken: token, ReviewSchema: schema, GateCommand: []string{"./scripts/check"}, Baseline: strings.TrimSpace(string(head)), PRD: "# PRD\nFR-01: app\n", Plan: &contracts.Plan{SchemaVersion: contracts.SchemaVersion, Requirements: []contracts.Requirement{{ID: "FR-01", Text: "app", AcceptanceCriteria: "app"}}, Tasks: []contracts.PlanTask{{ID: "t1", Title: "A", RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"A"}, ExpectedFiles: []string{"a.txt"}, Verification: []string{"go version"}}}}, Criteria: verification.Criteria{Requirements: []verification.Criterion{{ID: "C1", Text: "trusted", Mandatory: true}}}, Policy: verification.Policy{Checks: []verification.Check{{ID: "trusted", Command: []string{"trusted"}, Mandatory: true, Covers: []string{"C1"}, Scope: verification.ScopeRun}}, ProtectedPaths: []string{"scripts/check"}}, Agent: "build", Model: "vibe-fixture/synthetic", Message: "implement"}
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
	if comp.Pipeline == nil || comp.Runtime == nil || comp.Verify == nil || comp.Session == nil || comp.Loop.Offline == nil {
		t.Fatalf("incomplete composition: %#v", comp)
	}
	if !strings.HasPrefix(comp.Verify.Identity(), "podman:") || comp.Loop.Offline.ProtectedRoot != cfg.Protected {
		t.Fatalf("composition not bound: %#v", comp.Loop.Offline)
	}
}

func TestCompositionSeedsAndFailsClosedWhenSessionLost(t *testing.T) {
	cfg, helper := fixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	comp, err := ComposeWithCommand(ctx, cfg, helper)
	if err != nil {
		t.Fatal(err)
	}
	if err := comp.Seed(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := comp.DB.GetRun(ctx, comp.DB, cfg.RunID); err != nil {
		t.Fatal(err)
	}
	_ = comp.Session.Close()
	if _, err := comp.Run(ctx); err == nil {
		t.Fatal("run proceeded without host session")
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
