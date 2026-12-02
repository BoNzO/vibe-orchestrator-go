// Package phaseb is the isolated experimental composition root. It is not used
// by the production CLI and refuses operational/account paths.
package phaseb

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/offline"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

var digest = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
var safeID = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,128}$`)

// Config is a private experimental fixture configuration.
type Config struct {
	Root              string                `json:"root"`
	RunID             string                `json:"run_id"`
	Source            string                `json:"source"`
	Control           string                `json:"control"`
	Stages            string                `json:"stages"`
	Records           string                `json:"records"`
	Proofs            string                `json:"proofs"`
	Protected         string                `json:"protected"`
	DependencyPaths   []string              `json:"dependency_paths"`
	Podman            string                `json:"podman"`
	Connection        string                `json:"connection,omitempty"`
	Machine           string                `json:"machine"`
	RemoteController  string                `json:"remote_controller"`
	DeveloperImage    string                `json:"developer_image"`
	VerifierImage     string                `json:"verifier_image"`
	RelayBinary       string                `json:"relay_binary"`
	RelayHash         string                `json:"relay_hash"`
	SyntheticUpstream string                `json:"synthetic_upstream"`
	Authority         string                `json:"authority"`
	Continuity        string                `json:"continuity"`
	VMName            string                `json:"vm_name"`
	MachineID         string                `json:"machine_id"`
	InstanceID        string                `json:"instance_id"`
	Epoch             uint64                `json:"epoch"`
	GuestToken        string                `json:"guest_token"`
	ReviewSchema      string                `json:"review_schema"`
	GateCommand       []string              `json:"gate_command"`
	Baseline          string                `json:"baseline"`
	PRD               string                `json:"prd"`
	Plan              *contracts.Plan       `json:"plan"`
	Criteria          verification.Criteria `json:"criteria"`
	Policy            verification.Policy   `json:"policy"`
	Agent             string                `json:"agent"`
	Model             string                `json:"model"`
	Message           string                `json:"message"`
}

// Composition is the constructed real runtime. No live workload is started.
type Composition struct {
	Config   Config
	DB       *storage.DB
	Runtime  *podmanruntime.Runtime
	Pipeline *offline.Pipeline
	Verify   verification.Runtime
	Session  *runtimeauthority.HostSession
	Loop     orchestrator.LoopConfig
	server   *http.Server
}

func underRoot(root, p string) bool {
	if !filepath.IsAbs(p) || filepath.Clean(p) != p {
		return false
	}
	rel, err := filepath.Rel(root, p)
	return err == nil && rel != "." && !strings.HasPrefix(rel, "..")
}

func loopback(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return false
	}
	h := strings.ToLower(u.Hostname())
	return h == "127.0.0.1" || h == "::1" || h == "localhost"
}

// Validate rejects unsafe or incomplete experimental prerequisites before any
// operational mutation or external command.
func (c Config) Validate() error {
	if !filepath.IsAbs(c.Root) || filepath.Clean(c.Root) != c.Root || c.Root == "/" || c.Root == os.Getenv("HOME") || strings.Contains(c.Root, "/Library/") || strings.Contains(c.Root, "/.local/share/") {
		return errors.New("phaseb: unsafe fixture root")
	}
	for _, p := range []string{c.Source, c.Control, c.Stages, c.Records, c.Proofs, c.Protected, c.Authority, c.Continuity, c.ReviewSchema, c.RelayBinary, c.Podman} {
		if !underRoot(c.Root, p) && p != c.Podman {
			return fmt.Errorf("phaseb: path outside private fixture root: %s", p)
		}
	}
	if !filepath.IsAbs(c.Podman) || !digest.MatchString(c.DeveloperImage) || !digest.MatchString(c.VerifierImage) || !digest.MatchString("sha256:"+c.RelayHash) {
		return errors.New("phaseb: unpinned runtime artifacts")
	}
	if !safeID.MatchString(c.RunID) || !safeID.MatchString(c.Machine) || !safeID.MatchString(c.VMName) || c.MachineID == "" || c.InstanceID == "" || c.GuestToken == "" || c.Epoch == 0 {
		return errors.New("phaseb: incomplete authority or VM binding")
	}
	if len(c.DependencyPaths) == 0 || len(c.GateCommand) == 0 || c.Agent == "" || c.Model == "" || c.Message == "" || c.Baseline == "" || c.PRD == "" || c.Plan == nil || len(c.Plan.Tasks) == 0 || len(c.Criteria.Requirements) == 0 || len(c.Policy.Checks) == 0 {
		return errors.New("phaseb: incomplete plan/developer configuration")
	}
	for _, p := range c.DependencyPaths {
		if p == "" || filepath.IsAbs(p) || strings.Contains(p, "..") {
			return errors.New("phaseb: unsafe dependency path")
		}
	}
	if !loopback(c.SyntheticUpstream) {
		return errors.New("phaseb: provider upstream must be loopback synthetic")
	}
	for _, e := range os.Environ() {
		name, _, _ := strings.Cut(e, "=")
		if strings.HasPrefix(name, "OPENCODE_") && (strings.Contains(name, "KEY") || strings.Contains(name, "TOKEN")) {
			return errors.New("phaseb: real provider credential present")
		}
	}
	if c.RemoteController == "" || strings.HasPrefix(c.RemoteController, "-") {
		return errors.New("phaseb: remote controller unavailable")
	}
	return nil
}

// Load reads a private JSON config without logging its contents.
func Load(path string) (Config, error) {
	var c Config
	raw, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(raw, &c); err != nil {
		return c, errors.New("phaseb: invalid config")
	}
	return c, c.Validate()
}

// Compose constructs the actual B1/B2/B3 components. It opens only the
// isolated fixture database and never starts Podman or SSH.
func Compose(ctx context.Context, c Config) (*Composition, error) {
	return ComposeWithCommand(ctx, c, nil)
}

// ComposeWithCommand injects only the external guest transport boundary for
// hermetic rehearsal. Production passes nil and uses SSHGuestCommand.
func ComposeWithCommand(ctx context.Context, c Config, guestCmd *exec.Cmd) (*Composition, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	db, err := storage.Open(filepath.Join(c.Root, "state.db"), nil)
	if err != nil {
		return nil, err
	}
	if err := db.Migrate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	journal := sqlitejournal.Journal{DB: db}
	rt, err := podmanruntime.New(c.Podman, c.Connection, 45*time.Second)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	rt = rt.WithLedger(journal)
	if _, err := os.Stat(c.RelayBinary); err != nil {
		_ = db.Close()
		return nil, errors.New("phaseb: relay artifact missing")
	}
	var key [32]byte
	if _, err := rand.Read(key[:]); err != nil {
		_ = db.Close()
		return nil, err
	}
	gw, err := gateway.NewDurable(c.SyntheticUpstream, []byte(hex.EncodeToString(key[:])), &http.Transport{Proxy: nil}, db)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	server, port, err := serveGateway(gw, ctx)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	launcher, err := podmanruntime.NewMockOpenCodeLauncher(rt, journal, c.Stages, c.DeveloperImage, workspace.BaselineLimits{MaxFiles: 1000, MaxFileBytes: 8 << 20, MaxTotalBytes: 128 << 20}, db, gw, port, c.RelayBinary, c.RelayHash)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	pipe, err := offline.New(c.Control, c.Records, c.Proofs, db, rt, launcher, workspace.CandidateLimits{MaxChanges: 100, MaxFileBytes: 8 << 20, MaxTotalBytes: 128 << 20})
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	verify, err := verification.NewPodmanRuntime(c.Podman, c.VerifierImage, journal)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	store := runtimeauthority.NewStore(c.Authority)
	store.ContinuityPath = c.Continuity
	guest := runtimeauthority.Guest{DomainRoot: c.Root, Journal: filepath.Join(c.Root, "state.db"), VMName: c.VMName, MachineID: c.MachineID, InstanceID: c.InstanceID, Epoch: c.Epoch, Token: c.GuestToken}
	if err := store.ValidateGuest(guest); err != nil {
		_ = db.Close()
		return nil, err
	}
	cmd := guestCmd
	if cmd == nil {
		cmd, err = runtimeauthority.SSHGuestCommand(c.Podman, c.Machine, c.RemoteController)
		if err != nil {
			_ = db.Close()
			return nil, err
		}
	}
	session, err := runtimeauthority.StartHostSession(cmd, store)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	exec, err := orchestrator.NewHardenedDeveloperExecution(pipe, opencode.RunConfig{Agent: c.Agent, Model: c.Model, Message: c.Message, Timeout: time.Minute, MaxOutputBytes: 8 << 20}, verify, c.Protected, c.DependencyPaths, store, guest)
	if err != nil {
		_ = session.Close()
		_ = db.Close()
		return nil, err
	}
	loop := orchestrator.LoopConfig{RunID: c.RunID, RunDir: filepath.Join(c.Root, "run"), WorkspaceRoot: c.Root, WorkDir: c.Source, Executable: c.Podman, CLIVersion: "phaseb", ArchitectAgent: c.Agent, ArchitectModel: c.Model, DeveloperAgent: c.Agent, DeveloperModel: c.Model, ReviewerEnabled: false, Env: []string{"PATH=/usr/bin:/bin"}, GateCommand: c.GateCommand, SchemaReview: c.ReviewSchema, TimeoutAttempt: time.Minute, TimeoutGate: time.Minute, TimeoutReview: time.Minute, TimeoutPlan: time.Minute, MaxOutputBytes: 8 << 20, MaxAttempts: 1, MaxReplans: 1, CorrelationID: "phaseb", Offline: exec}
	return &Composition{Config: c, DB: db, Runtime: rt, Pipeline: pipe, Verify: verify, Session: session, Loop: loop, server: server}, nil
}

// Seed creates the fixture run, deterministic plan, owner approval, criteria
// and policy through the normal application APIs. It never fabricates a
// verified result, manifest or integrated head.
func (c *Composition) Seed(ctx context.Context) error {
	if c == nil || c.DB == nil {
		return errors.New("phaseb: composition not ready")
	}
	if _, err := c.DB.GetRun(ctx, c.DB, c.Config.RunID); err == nil {
		return nil
	}
	runDir := filepath.Join(c.Config.Root, "run")
	if err := os.Mkdir(runDir, 0o700); err != nil && !os.IsExist(err) {
		return err
	}
	planned, err := orchestrator.PlanRun(ctx, c.DB, nil, orchestrator.PlanRequest{RunID: c.Config.RunID, PRDMarkdown: c.Config.PRD, RunDir: runDir, WorkspaceRoot: c.Config.Root, DeterministicPlan: c.Config.Plan, Hardened: true, OfflineScope: &orchestrator.OfflineScope{Workspace: c.Config.Source, Baseline: c.Config.Baseline}, MaxAttempts: 1, CorrelationID: "phaseb", RequireApproval: true})
	if err != nil {
		return err
	}
	if err := orchestrator.ApprovePlan(ctx, c.DB, nil, c.Config.RunID, planned.ApprovalID, "owner", true, "phaseb", ""); err != nil {
		return err
	}
	criteria, err := verification.SaveCriteria(ctx, c.DB, c.Config.RunID, "", c.Config.Criteria)
	if err != nil {
		return err
	}
	policy := c.Config.Policy
	policy.CriteriaVersion = criteria.Criteria.Version
	policy.ProtectedTestsHash, err = verification.ProtectedIdentity(c.Config.Protected, policy.ProtectedPaths)
	if err != nil {
		return err
	}
	policy.DependencyIdentity, err = verification.DependencyIdentity(c.Config.Source, c.Config.DependencyPaths)
	if err != nil {
		return err
	}
	policy.RuntimeIdentity = c.Verify.Identity()
	if _, err := verification.SavePolicy(ctx, c.DB, c.Config.RunID, policy); err != nil {
		return err
	}
	return nil
}

// Run executes the existing hardened Loop once after seeding the fixture run.
func (c *Composition) Run(ctx context.Context) (orchestrator.LoopResult, error) {
	if c == nil || c.Session == nil {
		return orchestrator.LoopResult{}, errors.New("phaseb: composition not ready")
	}
	if err := c.Seed(ctx); err != nil {
		return orchestrator.LoopResult{}, err
	}
	guest := runtimeauthority.Guest{DomainRoot: c.Config.Root, Journal: filepath.Join(c.Config.Root, "state.db"), VMName: c.Config.VMName, MachineID: c.Config.MachineID, InstanceID: c.Config.InstanceID, Epoch: c.Config.Epoch, Token: c.Config.GuestToken}
	if err := c.Session.Check(ctx, guest); err != nil {
		return orchestrator.LoopResult{}, err
	}
	return orchestrator.Loop(ctx, c.DB, nil, c.Loop)
}

// Close releases the isolated database and session only; it never removes
// containers or evidence.
func (c *Composition) Close() error {
	if c == nil {
		return nil
	}
	var errs []error
	if c.Session != nil {
		errs = append(errs, c.Session.Close())
	}
	if c.server != nil {
		_ = c.server.Close()
	}
	if c.DB != nil {
		errs = append(errs, c.DB.Close())
	}
	return errors.Join(errs...)
}
