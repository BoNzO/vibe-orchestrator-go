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
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/campaign"

	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/controller"
	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/discovery"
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

// GuestFenceRoot is the guest-visible fixture root. The host maps it to its own
// private fixture root before reading or verifying any artifact.
const GuestFenceRoot = "/fence"

// Config is a private experimental fixture configuration.
type Config struct {
	Project           string   `json:"project,omitempty"`
	JournalRef        string   `json:"journal_ref,omitempty"`
	DomainRef         string   `json:"domain_ref,omitempty"`
	GuestMode         bool     `json:"guest_mode,omitempty"`
	GuestConfig       string   `json:"guest_config,omitempty"`
	Root              string   `json:"root"`
	StateRoot         string   `json:"state_root,omitempty"`
	RunDir            string   `json:"run_dir,omitempty"`
	RunID             string   `json:"run_id"`
	Source            string   `json:"source"`
	Control           string   `json:"control"`
	Stages            string   `json:"stages"`
	Records           string   `json:"records"`
	Proofs            string   `json:"proofs"`
	Protected         string   `json:"protected"`
	DependencyPaths   []string `json:"dependency_paths"`
	Podman            string   `json:"podman"`
	Connection        string   `json:"connection,omitempty"`
	PodmanStorageRoot string   `json:"podman_storage_root,omitempty"`
	PodmanRunRoot     string   `json:"podman_run_root,omitempty"`
	Machine           string   `json:"machine"`
	RemoteController  string   `json:"remote_controller"`
	DeveloperImage    string   `json:"developer_image"`
	VerifierImage     string   `json:"verifier_image"`
	RelayBinary       string   `json:"relay_binary"`
	RelayHash         string   `json:"relay_hash"`
	GatewayPort       int      `json:"gateway_port,omitempty"`
	SyntheticUpstream string   `json:"synthetic_upstream"`
	SyntheticVariant  string   `json:"synthetic_variant,omitempty"`
	Authority         string   `json:"authority"`
	Continuity        string   `json:"continuity"`
	VMName            string   `json:"vm_name"`
	MachineID         string   `json:"machine_id"`
	InstanceID        string   `json:"instance_id"`
	Epoch             uint64   `json:"epoch"`
	GuestToken        string   `json:"guest_token"`
	ReviewSchema      string   `json:"review_schema"`
	// HostRoot is the fixture root as seen by the host, handed to the guest so
	// auditors can translate journaled host workspaces to their /fence view.
	HostRoot    string          `json:"host_root,omitempty"`
	GateCommand []string        `json:"gate_command"`
	Baseline    string          `json:"baseline"`
	PRD         string          `json:"prd"`
	Plan        *contracts.Plan `json:"plan,omitempty"`
	// FixturePreAuthorized lets a synthetic fixture approve its own agentic
	// plan. It is explicit, recorded in the approval reason, and rejected for
	// deterministic plans: a product run never sets it, so an X plan waits
	// for the owner.
	FixturePreAuthorized bool                  `json:"fixture_pre_authorized,omitempty"`
	PlannerAgent         string                `json:"planner_agent,omitempty"`
	PlannerModel         string                `json:"planner_model,omitempty"`
	PlanSchema           string                `json:"plan_schema,omitempty"`
	ReviewerAgent        string                `json:"reviewer_agent,omitempty"`
	ReviewerModel        string                `json:"reviewer_model,omitempty"`
	MaxAttempts          int                   `json:"max_attempts,omitempty"`
	MaxReplans           int                   `json:"max_replans,omitempty"`
	MaxWallSeconds       int64                 `json:"max_wall_seconds,omitempty"`
	MaxInputTokens       int64                 `json:"max_input_tokens,omitempty"`
	MaxOutputTokens      int64                 `json:"max_output_tokens,omitempty"`
	MaxCostUSD           float64               `json:"max_cost_usd,omitempty"`
	RecoveryReserveUSD   float64               `json:"recovery_reserve_usd,omitempty"`
	WallSemantics        string                `json:"wall_semantics,omitempty"`
	PromptVariant        string                `json:"prompt_variant,omitempty"`
	CampaignID           string                `json:"campaign_id,omitempty"`
	ExecutionMode        string                `json:"execution_mode,omitempty"`
	ProviderMode         string                `json:"provider_mode,omitempty"`
	ProviderKeyFile      string                `json:"provider_key_file,omitempty"`
	ProviderMaxRequests  int                   `json:"provider_max_requests,omitempty"`
	ProviderMaxCostUSD   float64               `json:"provider_max_cost_usd,omitempty"`
	Criteria             verification.Criteria `json:"criteria"`
	Policy               verification.Policy   `json:"policy"`
	Agent                string                `json:"agent"`
	Model                string                `json:"model"`
	Message              string                `json:"message"`
}

func (c Config) projectName() string {
	if c.Project != "" {
		return c.Project
	}
	return os.Getenv("VIBE_PROJECT")
}

func (c Config) architectModel() string {
	if c.PlannerModel != "" {
		return c.PlannerModel
	}
	return c.Model
}

func (c Config) realProvider() bool {
	return c.ProviderMode == "real"
}

func (c Config) providerRequests() int {
	if c.ProviderMaxRequests == 0 {
		return podmanruntime.M2RealMaxRequests
	}
	return c.ProviderMaxRequests
}

func (c Config) providerCost() float64 {
	if c.ProviderMaxCostUSD == 0 {
		return podmanruntime.M2RealMaxCostUSD
	}
	return c.ProviderMaxCostUSD
}

func (c Config) providerExplicitBudget() bool {
	return c.ProviderMaxRequests != 0 || c.ProviderMaxCostUSD != 0
}

func (c Config) attemptTimeout() time.Duration {
	if c.MaxWallSeconds <= 0 {
		return time.Minute
	}
	d := time.Duration(c.MaxWallSeconds) * time.Second
	if d > 30*time.Minute {
		return 30 * time.Minute
	}
	return d
}

// Composition is the constructed real runtime. No guest process is started
// until Run, after Seed has created the host-side run.
type Composition struct {
	Config    Config
	DB        *storage.DB
	Runtime   *podmanruntime.Runtime
	Pipeline  *offline.Pipeline
	Verify    verification.Runtime
	Session   *runtimeauthority.HostSession
	Authority *runtimeauthority.HostAuthoritySession
	Store     *runtimeauthority.Store
	Journal   *runtimeauthority.StorageJournal
	Loop      orchestrator.LoopConfig
	// RequireM2 enforces the M2 completion invariants. The real phase-B
	// composition always sets it; hermetic tests that inject a non-M2 launcher
	// may disable it explicitly.
	RequireM2        bool
	launcher         *podmanruntime.OfflineLauncher
	server           *http.Server
	guestInfo        runtimeauthority.Guest
	guestCmd         *exec.Cmd
	newGuest         func() (*exec.Cmd, error)
	recoveryObserver runtimeauthority.HostObserver
}

// prevalidatedAuthority is used only inside the host authority dispatcher,
// which has already validated the guest binding before invoking a loop command.
type prevalidatedAuthority struct{}

func (prevalidatedAuthority) ValidateGuest(runtimeauthority.Guest) error { return nil }

// newPodmanVerification is a test seam for the host-side verification runtime.
var newPodmanVerification = func(podman, image string, ledger verification.RuntimeEffectLedger) (verification.Runtime, error) {
	return verification.NewPodmanRuntime(podman, image, ledger)
}

// newHostAudit is the host-side historical effect audit used before a new
// execution. Production uses real discovery; tests may inject a deterministic
// no-op when no external runtime exists.
// newPlannerRunner builds the isolated read-only planner (X). Production uses
// the M2 launcher in the dedicated VM; tests inject a stub runner.
var newPlannerRunner = func(c Config, launcher *podmanruntime.OfflineLauncher, db *storage.DB, runDir string) (orchestrator.AgentRunner, error) {
	return newIsolatedPlanner(c, launcher, db, runDir)
}
var newWorkerLauncher = podmanruntime.NewMockOpenCodeLauncher

var newRealWorkerLauncher = func(rt *podmanruntime.Runtime, journal podmanruntime.EffectLedger, root, image string, limits workspace.BaselineLimits, db *storage.DB, g *gateway.Gateway, port int, relayBinary, relayHash string, maxRequests int, maxCostUSD float64) (*podmanruntime.OfflineLauncher, error) {
	return podmanruntime.NewRealProviderLauncherExplicit(rt, journal, root, image, limits, db, g, port, relayBinary, relayHash, maxRequests, maxCostUSD)
}

var providerPreflight = func(ctx context.Context, g *gateway.Gateway) error {
	status, err := g.ProbeUsage(ctx)
	if err != nil {
		return fmt.Errorf("phaseb: provider usage preflight refused the run: %w", err)
	}
	now := time.Now().UTC()
	decision := gateway.EvaluateQuota(status, nil, now, now, time.Minute, gateway.DefaultQuotaMinFreePercent)
	if decision.Status != gateway.QuotaAvailable || !status.HeadroomOK(gateway.DefaultQuotaMinFreePercent) {
		return fmt.Errorf("phaseb: provider usage preflight refused the run: status=%s reason=%s", decision.Status, decision.Reason)
	}
	return nil
}

var newProviderQuotaGateway = func(key []byte) (*gateway.UsageClient, error) {
	return gateway.NewUsageClient(gateway.ProductionUsageUpstream, key, nil)
}

// ProbeProviderQuota performs the free read-only provider usage probe and
// records the explicit decision in the campaign ledger before slot/replica
// admission. It never sends a prompt and is called only in real-provider mode.
func ProbeProviderQuota(ctx context.Context, cfg Config, ledger *campaign.Ledger, campaignID string) (gateway.QuotaDecision, error) {
	if !cfg.realProvider() {
		return gateway.QuotaDecision{}, errors.New("phaseb: provider quota probe requires real provider mode")
	}
	key, err := readProviderKeyFile(cfg.ProviderKeyFile)
	if err != nil {
		return gateway.QuotaDecision{}, fmt.Errorf("phaseb: provider credential: %w", err)
	}
	defer func() {
		for i := range key {
			key[i] = 0
		}
	}()
	gw, err := newProviderQuotaGateway(key)
	if err != nil {
		return gateway.QuotaDecision{}, err
	}
	defer gw.Close()
	status, probeErr := gw.ProbeUsage(ctx)
	return ledger.RecordProviderQuotaCheck(ctx, campaignID, status, probeErr, time.Now().UTC())
}

// newReviewerRunner builds the isolated read-only reviewer (R). It is only used
// when ReviewerAgent is configured; otherwise the fixture oracle stays.
var newReviewerRunner = func(c Config, launcher *podmanruntime.OfflineLauncher, db *storage.DB, runDir string) (orchestrator.AgentRunner, error) {
	return newIsolatedReviewer(c, launcher, db, runDir)
}

var newHostAudit = func(journal discovery.Journal, launcher offline.Launcher, records string) (func(context.Context, string) error, error) {
	d, err := discovery.New(journal, launcher, records)
	if err != nil {
		return nil, err
	}
	return d.AuditIdle, nil
}

// guestToHost maps a guest /fence path back to the fixture root. Host paths
// pass through unchanged; traversal or an empty relative part is refused.
func guestToHost(root, p string) (string, error) {
	if p != GuestFenceRoot && !strings.HasPrefix(p, GuestFenceRoot+"/") {
		return p, nil
	}
	rel := strings.TrimPrefix(strings.TrimPrefix(p, GuestFenceRoot), "/")
	if rel == "" || rel == ".." || strings.HasPrefix(rel, "../") || filepath.Clean(rel) != rel {
		return "", fmt.Errorf("phaseb: invalid guest path: %s", p)
	}
	return filepath.Join(root, rel), nil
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

func (c Config) stateRoot() string {
	if c.StateRoot != "" {
		return c.StateRoot
	}
	return c.Root
}

func (c Config) runDir() string {
	if c.RunDir != "" {
		return c.RunDir
	}
	return filepath.Join(c.Root, "run")
}

// Validate rejects unsafe or incomplete experimental prerequisites before any
// operational mutation or external command.
func (c Config) Validate() error {
	if err := validateLayoutPaths(c); err != nil {
		return err
	}
	if !filepath.IsAbs(c.Root) || filepath.Clean(c.Root) != c.Root || c.Root == "/" || c.Root == os.Getenv("HOME") || strings.Contains(c.Root, "/Library/") || strings.Contains(c.Root, "/.local/share/") {
		return errors.New("phaseb: unsafe fixture root")
	}
	for _, p := range []string{c.Source, c.Control, c.Stages, c.Records, c.Proofs, c.Protected, c.ReviewSchema, c.RelayBinary, c.Podman, c.runDir()} {
		if !underRoot(c.Root, p) && p != c.Podman {
			return fmt.Errorf("phaseb: path outside private fixture root: %s", p)
		}
	}
	for _, p := range []string{c.Authority, c.Continuity} {
		if p != "" && !underRoot(c.stateRoot(), p) {
			return fmt.Errorf("phaseb: host state outside state root: %s", p)
		}
	}
	if !filepath.IsAbs(c.Podman) || !digest.MatchString(c.DeveloperImage) || !digest.MatchString(c.VerifierImage) || !digest.MatchString("sha256:"+c.RelayHash) {
		return errors.New("phaseb: unpinned runtime artifacts")
	}
	if !safeID.MatchString(c.RunID) || !safeID.MatchString(c.Machine) || !safeID.MatchString(c.VMName) || c.MachineID == "" || c.InstanceID == "" || c.GuestToken == "" || c.Epoch == 0 {
		return errors.New("phaseb: incomplete authority or VM binding")
	}
	if len(c.DependencyPaths) == 0 || len(c.GateCommand) == 0 || c.Agent == "" || c.Model == "" || c.Message == "" || c.Baseline == "" || c.PRD == "" || len(c.Criteria.Requirements) == 0 || len(c.Policy.Checks) == 0 {
		return errors.New("phaseb: incomplete plan/developer configuration")
	}
	agentic := c.PlannerAgent != "" || c.PlannerModel != "" || c.PlanSchema != ""
	if c.Plan != nil {
		if len(c.Plan.Tasks) == 0 || agentic {
			return errors.New("phaseb: ambiguous or empty deterministic plan")
		}
	} else if c.PlannerAgent != "plan" || c.PlannerModel == "" || c.PlanSchema == "" {
		return errors.New("phaseb: incomplete planner configuration")
	}
	if c.FixturePreAuthorized && c.Plan != nil {
		return errors.New("phaseb: fixture pre-authorization applies only to agentic plans")
	}
	if c.CampaignID != "" && !campaign.ValidID(c.CampaignID) {
		return errors.New("phaseb: invalid campaign id")
	}
	if c.ReviewerAgent != "" && (c.ReviewerAgent != "plan" || c.ReviewerModel == "") {
		return errors.New("phaseb: incomplete reviewer configuration")
	}
	for _, p := range c.DependencyPaths {
		if p == "" || filepath.IsAbs(p) || strings.Contains(p, "..") {
			return errors.New("phaseb: unsafe dependency path")
		}
	}
	switch c.SyntheticVariant {
	case "", "baseline", syntheticTrialV1, "tamper", "escape", "egress", "hostile-paths", "hang", "big":
	default:
		return fmt.Errorf("phaseb: unknown synthetic_variant %q", c.SyntheticVariant)
	}
	if c.SyntheticVariant == syntheticTrialV1 {
		if err := validateTrialConfig(c); err != nil {
			return err
		}
	}

	switch c.ExecutionMode {
	case "":
	case personalMode:
		if err := validatePersonalConfig(c); err != nil {
			return err
		}
	default:
		return errors.New("phaseb: unknown execution_mode")
	}

	switch c.ProviderMode {
	case "", "synthetic":
		if !loopback(c.SyntheticUpstream) {
			return errors.New("phaseb: provider upstream must be loopback synthetic")
		}
		if c.ProviderKeyFile != "" {
			return errors.New("phaseb: provider key file requires real provider mode")
		}
	case "real":
		if c.SyntheticUpstream != "" {
			return errors.New("phaseb: synthetic upstream conflicts with real provider mode")
		}
		if c.CampaignID == "" && !c.personal() {
			return errors.New("phaseb: real provider requires campaign_id or personal-v1")
		}
		if err := validateProviderKeyPath(c.ProviderKeyFile, c); err != nil {
			return err
		}
		if err := validateProviderLimits(c); err != nil {
			return err
		}
	default:
		return fmt.Errorf("phaseb: unknown provider_mode %q", c.ProviderMode)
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

// LoadGuest reads a guest-only config. It deliberately does not require host
// authority, continuity, journal or verification paths: the guest proves the
// logical DomainRef/JournalRef binding and talks to the host over stdio.
func LoadGuest(path string) (Config, error) {
	var c Config
	raw, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(raw, &c); err != nil {
		return c, errors.New("phaseb: invalid guest config")
	}
	return c, c.validateGuest()
}

func (c Config) validateGuest() error {
	if c.DomainRef == "" || c.JournalRef == "" {
		return errors.New("phaseb guest: domain_ref and journal_ref are required")
	}
	if c.Root == "" || !filepath.IsAbs(c.Root) || filepath.Clean(c.Root) != c.Root || c.Root == "/" {
		return errors.New("phaseb guest: unsafe guest root")
	}
	if !underRoot(c.Root, c.runDir()) {
		return errors.New("phaseb guest: run directory outside fixture")
	}
	if c.Control == "" || c.Records == "" || c.Proofs == "" || c.Stages == "" || c.Source == "" {
		return errors.New("phaseb guest: incomplete pipeline configuration")
	}
	if !safeID.MatchString(c.RunID) || !safeID.MatchString(c.VMName) || c.MachineID == "" || c.InstanceID == "" || c.GuestToken == "" || c.Epoch == 0 {
		return errors.New("phaseb guest: incomplete authority or VM binding")
	}
	if c.Podman == "" || c.Agent == "" || c.Model == "" || c.Message == "" || len(c.GateCommand) == 0 {
		return errors.New("phaseb guest: incomplete developer configuration")
	}
	// Custom storage is a guest-only concern: the guest VM keeps its dedicated
	// graphroot/runroot instead of sharing the operational Podman domain. The
	// same validation the runtime applies is enforced before any command.
	if err := (podmanruntime.StorageConfig{Root: c.PodmanStorageRoot, RunRoot: c.PodmanRunRoot}).Validate(c.Connection); err != nil {
		return fmt.Errorf("phaseb guest: %w", err)
	}
	// The guest reaches the host gateway only through the pinned relay. The
	// relay path must be the remapped /fence artifact and its digest pinned.
	if c.RelayBinary == "" || !underRoot(c.Root, c.RelayBinary) || !digest.MatchString("sha256:"+c.RelayHash) {
		return errors.New("phaseb guest: relay path/hash are required")
	}
	if c.GatewayPort < 1 || c.GatewayPort > 65535 {
		return errors.New("phaseb guest: gateway port is required")
	}
	switch c.ProviderMode {
	case "", "synthetic":
	case "real":
		if c.ProviderKeyFile != "" {
			return errors.New("phaseb guest: provider key file forbidden")
		}
		if err := validateProviderLimits(c); err != nil {
			return err
		}
	default:
		return errors.New("phaseb guest: invalid provider mode")
	}
	if !loopbackGatewayPort(c.GatewayPort) {
		return errors.New("phaseb guest: gateway must be host loopback")
	}
	return nil
}

// loopbackGatewayPort documents the only gateway exposure the guest may use.
// The listener itself is bound to 127.0.0.1 on the host; the relay reaches it
// through the libkrun host.containers.internal alias. No public bind exists.
func loopbackGatewayPort(port int) bool { return port >= 1 && port <= 65535 }

// GuestSettings returns a copy safe to hand to the guest: it contains no host
// authority, continuity or journal path, and rewrites fixture-rooted paths to
// the guest-visible /fence mount.
func (c Config) GuestSettings() Config {
	g := c
	g.HostRoot = c.Root
	g.Authority = ""
	g.Continuity = ""
	g.StateRoot = ""
	g.ProviderKeyFile = ""
	// The guest talks to its own local rootless Podman. A host machine name
	// would make it try to reach a podman-machine that does not exist there.
	g.Connection = ""
	g.Podman = "/usr/bin/podman"
	remap := func(p string) string {
		if p == "" {
			return p
		}
		rel, err := filepath.Rel(c.Root, p)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return p
		}
		return filepath.Join(GuestFenceRoot, rel)
	}
	g.Root = GuestFenceRoot
	g.RunDir = remap(c.RunDir)
	g.Source = remap(c.Source)
	g.Control = remap(c.Control)
	g.Stages = remap(c.Stages)
	g.Records = remap(c.Records)
	g.Proofs = remap(c.Proofs)
	g.Protected = remap(c.Protected)
	g.ReviewSchema = remap(c.ReviewSchema)
	g.RelayBinary = remap(c.RelayBinary)
	return g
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
	// Validate the injected boundary without starting it: the guest must not
	// run before the host fixture has been seeded.
	if guestCmd != nil && guestCmd.Path != "" {
		if _, err := exec.LookPath(guestCmd.Path); err != nil {
			return nil, err
		}
	}
	db, err := storage.Open(filepath.Join(c.stateRoot(), "state.db"), nil)
	if err != nil {
		return nil, err
	}
	if err := db.Migrate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	journal := sqlitejournal.Journal{DB: db}
	rt, err := newHostRuntime(c)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	rt = rt.WithLedger(journal)
	if _, err := os.Stat(c.RelayBinary); err != nil {
		_ = db.Close()
		return nil, errors.New("phaseb: relay artifact missing")
	}
	var personalPolicy gateway.PersonalPolicy
	if c.personal() {
		personalPolicy, err = personalGatewayPolicy(ctx, db, c)
		if err != nil {
			_ = db.Close()
			return nil, err
		}
	}
	var gw *gateway.Gateway
	if c.realProvider() {
		key, err := readProviderKeyFile(c.ProviderKeyFile)
		if err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("phaseb: provider credential: %w", err)
		}
		defer func() {
			for i := range key {
				key[i] = 0
			}
		}()
		if c.personal() {
			gw, err = newPersonalProviderGateway("https://opencode.ai/inference/go", key, nil, db, personalPolicy)
		} else {
			gw, err = gateway.NewDurable("https://opencode.ai/inference/go", key, nil, db)
		}
		if err != nil {
			_ = db.Close()
			return nil, err
		}
	} else {
		var key [32]byte
		if _, err := rand.Read(key[:]); err != nil {
			_ = db.Close()
			return nil, err
		}
		gw, err = gateway.NewDurable(c.SyntheticUpstream, []byte(hex.EncodeToString(key[:])), newSyntheticUpstream(c.SyntheticVariant), db)
		if err != nil {
			_ = db.Close()
			return nil, err
		}
	}
	if c.CampaignID != "" {
		campaignLedger, err := campaign.New(db)
		if err != nil {
			_ = db.Close()
			return nil, err
		}
		guard, err := campaignLedger.GatewayGuard(c.CampaignID)
		if err != nil {
			_ = db.Close()
			return nil, err
		}
		gw.SetCampaignGuard(guard)
	}
	if c.realProvider() {
		if err := providerPreflight(ctx, gw); err != nil {
			gw.Close()
			_ = db.Close()
			return nil, err
		}
	}
	server, port, err := serveGateway(gw, ctx)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	baselineLimits := workspace.BaselineLimits{MaxFiles: 1000, MaxFileBytes: 8 << 20, MaxTotalBytes: 128 << 20}
	var launcher *podmanruntime.OfflineLauncher
	if c.realProvider() {
		launcher, err = newRealWorkerLauncher(rt, journal, c.Stages, c.DeveloperImage, baselineLimits, db, gw, port, c.RelayBinary, c.RelayHash, c.providerRequests(), c.providerCost())
	} else {
		launcher, err = newWorkerLauncher(rt, journal, c.Stages, c.DeveloperImage, baselineLimits, db, gw, port, c.RelayBinary, c.RelayHash)
	}
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	launcher.WithAttestationSink(filepath.Join(c.Root, "sandbox-attestations.log"))
	if c.PodmanStorageRoot != "" {
		// One translation for inventory and for launch arguments: podman runs
		// inside the VM, so binds must be guest paths while host files stay put.
		mapGuest := func(kind string) func(string) (string, error) {
			return func(path string) (string, error) {
				if !underRoot(c.Root, path) {
					return "", fmt.Errorf("phaseb: %s path outside fixture: %s", kind, path)
				}
				rel, err := filepath.Rel(c.Root, path)
				if err != nil {
					return "", err
				}
				return filepath.Join(GuestFenceRoot, rel), nil
			}
		}
		launcher.WithObservationPaths(mapGuest("observed")).WithGuestPaths(mapGuest("launch"))
	}
	pipe, err := offline.New(c.Control, c.Records, c.Proofs, db, rt, launcher, workspace.CandidateLimits{MaxChanges: 100, MaxFileBytes: 8 << 20, MaxTotalBytes: 128 << 20})
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	verify, err := hostVerification(c, rt, verification.RuntimeLedger{DB: db})
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	store := runtimeauthority.NewStore(c.Authority)
	store.ContinuityPath = c.Continuity
	record, err := store.Load()
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	journalPath := filepath.Join(c.stateRoot(), "state.db")
	guest := runtimeauthority.Guest{
		DomainRef: c.DomainRef, JournalRef: c.JournalRef,
		VMName: c.VMName, MachineID: c.MachineID, InstanceID: c.InstanceID,
		Epoch: c.Epoch, Token: c.GuestToken,
	}
	if guest.DomainRef == "" {
		guest.DomainRef = record.DomainRef
	}
	if guest.JournalRef == "" {
		guest.JournalRef = record.JournalRef
	}
	if guest.DomainRef == "" {
		guest.DomainRoot = c.Root
	}
	if guest.JournalRef == "" {
		guest.Journal = journalPath
	}
	if err := store.ValidateGuest(guest); err != nil {
		_ = db.Close()
		return nil, err
	}
	offlineExec, err := orchestrator.NewHardenedDeveloperExecution(pipe, opencode.RunConfig{Agent: c.Agent, Model: c.Model, Message: c.Message, Timeout: c.attemptTimeout(), MaxOutputBytes: 8 << 20}, verify, c.Protected, c.DependencyPaths, store, guest)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	loop := orchestrator.LoopConfig{Project: c.projectName(), RunID: c.RunID, RunDir: c.runDir(), WorkspaceRoot: c.Root, WorkDir: c.Source, Executable: c.Podman, CLIVersion: "phaseb", ArchitectAgent: c.Agent, ArchitectModel: c.architectModel(), DeveloperAgent: c.Agent, DeveloperModel: c.Model, ReviewerEnabled: c.ReviewerAgent != "", ReviewerAgent: c.ReviewerAgent, ReviewerModel: c.ReviewerModel, Env: []string{"PATH=/usr/bin:/bin"}, GateCommand: c.GateCommand, SchemaReview: c.ReviewSchema, TimeoutAttempt: c.attemptTimeout(), TimeoutGate: time.Minute, TimeoutReview: c.attemptTimeout(), TimeoutPlan: c.attemptTimeout(), MaxOutputBytes: 8 << 20, MaxAttempts: max(1, c.MaxAttempts), MaxReplans: c.MaxReplans, MaxWallSeconds: c.MaxWallSeconds, MaxInputTokens: c.MaxInputTokens, MaxOutputTokens: c.MaxOutputTokens, MaxCostUSD: c.MaxCostUSD, RecoveryReserveUSD: c.RecoveryReserveUSD, PromptVariant: c.PromptVariant, CorrelationID: "phaseb", Offline: offlineExec}

	verifier, err := offline.NewProductVerifier(db, c.Proofs, c.Stages, c.Root)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	verifier, err = verifier.WithGuestMapping(GuestFenceRoot, c.Root)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	if c.CampaignID != "" {
		if guest.DomainRef == "" {
			_ = db.Close()
			return nil, errors.New("phaseb: campaign fixture identity unavailable")
		}
		verifier, err = verifier.WithCampaignRoots(ctx, c.CampaignID, c.RunID, c.Root, guest.DomainRef)
		if err != nil {
			_ = db.Close()
			return nil, err
		}
	}
	storageJournal, err := runtimeauthority.NewStorageJournalWithVerifier(db, journalPath, verifier)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	storageJournal.WithResourcePath(verifier.MapResource)
	offlineExec.WorkspacePath = verifier.MapWorkspace
	auditJournal := hostAuditJournal{Journal: journal, mapPath: verifier.MapResource, domainRoot: c.Root}
	if c.CampaignID != "" {
		auditJournal.mapRunPath = verifier.MapRunResource
	}
	auditIdle, err := newHostAudit(auditJournal, launcher, c.Records)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	// The guest names its workspace and stages with the /fence view; the host
	// audit inspects real fixture paths, so incoming guest paths are mapped
	// back exactly once before use.
	storageJournal.NormalizeResource(func(p string) (string, error) {
		return guestToHost(c.Root, p)
	})
	storageJournal.WithAuditIdle(func(ctx context.Context, source string) error {
		mapped, err := guestToHost(c.Root, source)
		if err != nil {
			return err
		}
		return auditIdle(ctx, mapped)
	})
	services := controller.HostLoopServices{
		Review: func(ctx context.Context, req orchestrator.ReviewRequest) (orchestrator.ReviewOutcome, error) {
			// The guest names its view (/fence); this service runs on the host.
			for _, field := range []*string{&req.RunDir, &req.WorkspaceRoot, &req.WorkDir} {
				mapped, err := guestToHost(c.Root, *field)
				if err != nil {
					return orchestrator.ReviewOutcome{}, err
				}
				*field = mapped
			}
			if c.ReviewerAgent == "" {
				return orchestrator.RunTaskReviews(ctx, db, syntheticSupervisor{db: db, request: req, workspace: verifier.MapWorkspace}, req)
			}
			reviewer, err := newReviewerRunner(c, launcher, db, c.runDir())
			if err != nil {
				return orchestrator.ReviewOutcome{}, err
			}
			return orchestrator.RunTaskReviews(ctx, db, reviewer, req)
		},
		Clock: clock.System{},
		PlanRequest: func(runID string) (orchestrator.PlanRequest, bool) {
			return orchestrator.PlanRequest{
				Project: c.projectName(), OfflineMessage: c.Message, RunID: runID, PRDMarkdown: c.PRD, RunDir: c.runDir(),
				WorkspaceRoot: c.Root, DeterministicPlan: c.Plan, Hardened: true,
				OfflineScope: &orchestrator.OfflineScope{Workspace: c.Source, Baseline: c.Baseline},
				MaxAttempts:  1, CorrelationID: "phaseb", RequireApproval: true,
			}, true
		},
		LoopConfig: func(runID string) (orchestrator.LoopConfig, bool) {
			out := loop
			out.RunID = runID
			// The host loop command handler is already inside AuthorizeGuest.
			// Revalidating here would take the same host authority lock again.
			if out.Offline != nil {
				cloned := *out.Offline
				cloned.Authority = prevalidatedAuthority{}
				out.Offline = &cloned
			}
			return out, true
		},
	}
	storageJournal.WithLoopCommandHandler(controller.NewHostLoopCommandHandler(db, services))
	storageJournal.WithM2CommandHandler(controller.NewHostM2CommandHandler(db, gw))

	guestConfigPath := c.GuestConfig
	generatedConfig := false
	if guestConfigPath == "" {
		guestConfigPath = filepath.Join(c.Root, "guest-config.json")
		generatedConfig = true
	}
	var callDeadline time.Time
	if ctx != nil {
		callDeadline, _ = ctx.Deadline()
	}
	newGuest := func() (*exec.Cmd, error) {
		if guestCmd != nil {
			return guestCmd, nil
		}
		guestConfigArg := c.GuestConfig
		if generatedConfig {
			settings := c.GuestSettings()
			// The guest launcher authorizes against the host-only gateway
			// listener through the pinned relay. The port is not a secret and
			// never implies a public bind.
			settings.GatewayPort = port
			raw, err := json.Marshal(settings)
			if err != nil {
				return nil, err
			}
			if err := os.WriteFile(guestConfigPath, raw, 0o600); err != nil {
				return nil, err
			}
			guestConfigArg = filepath.Join(GuestFenceRoot, "guest-config.json")
		}
		if guestConfigArg == "" {
			guestConfigArg = filepath.Join(GuestFenceRoot, "guest-config.json")
		}
		args := []string{"--guest", "--config", guestConfigArg}
		if !callDeadline.IsZero() {
			args = append(args, "--deadline", callDeadline.UTC().Format(time.RFC3339Nano))
		}
		return runtimeauthority.SSHGuestCommand(c.Podman, c.Machine, c.RemoteController, args...)
	}

	return &Composition{Config: c, DB: db, Runtime: rt, Pipeline: pipe, Verify: verify, Store: store, Journal: storageJournal, Loop: loop, RequireM2: true, launcher: launcher, server: server, guestInfo: guest, guestCmd: guestCmd, newGuest: newGuest}, nil
}

// ServeAuthority serves the trusted host authority over transport for a guest
// controller. The guest receives typed journal commands only; it never receives
// the SQLite handle or the host authority store.
func (c *Composition) ServeAuthority(ctx context.Context, transport io.ReadWriteCloser) error {
	if c == nil || c.Store == nil || c.Journal == nil {
		return errors.New("phaseb: authority host not ready")
	}
	return runtimeauthority.ServeHostAuthorityWithJournal(ctx, transport, c.Store, c.Journal)
}

// Seed creates the fixture run, deterministic plan, owner approval, criteria
// and policy through the normal application APIs. It never fabricates a
// verified result, manifest or integrated head.
func (c *Composition) Seed(ctx context.Context) error {
	if err := validateLayoutPaths(c.Config); err != nil {
		return err
	}
	if c == nil || c.DB == nil {
		return errors.New("phaseb: composition not ready")
	}
	if run, err := c.DB.GetRun(ctx, c.DB, c.Config.RunID); err == nil {
		if err := verifyPlanMaterial(ctx, c.DB, c.Config, run.PlanVersionID); err != nil {
			return err
		}
		return orchestrator.EnsureRunConfig(ctx, c.DB, c.Config.RunID, orchestrator.ConfigFingerprint(c.Loop), orchestrator.ActorOrchestrator, "phaseb")
	}
	runDir := c.Config.runDir()
	if err := os.Mkdir(runDir, 0o700); err != nil && !os.IsExist(err) {
		return err
	}
	req := orchestrator.PlanRequest{Project: c.Config.projectName(), OfflineMessage: c.Config.Message, RunID: c.Config.RunID, PRDMarkdown: c.Config.PRD, RunDir: runDir, WorkspaceRoot: c.Config.Root, Hardened: true, OfflineScope: &orchestrator.OfflineScope{Workspace: c.Config.Source, Baseline: c.Config.Baseline}, MaxAttempts: 1, CorrelationID: "phaseb", RequireApproval: true, ConfigFingerprint: orchestrator.ConfigFingerprint(c.Loop)}
	if c.Config.MaxInputTokens > 0 && c.Config.MaxOutputTokens > 0 && c.Config.MaxWallSeconds > 0 && c.Config.MaxCostUSD > 0 {
		limits := orchestrator.Limits{MaxAttempts: c.Config.MaxAttempts, MaxReplans: c.Config.MaxReplans, MaxWallSeconds: c.Config.MaxWallSeconds, MaxInputTokens: c.Config.MaxInputTokens, MaxOutputTokens: c.Config.MaxOutputTokens, MaxCostUSD: c.Config.MaxCostUSD, RecoveryReserveUSD: c.Config.RecoveryReserveUSD, WallSemantics: c.Config.WallSemantics}
		req.BudgetLimits = &limits
	}
	var planner orchestrator.AgentRunner
	if c.Config.Plan != nil {
		req.DeterministicPlan = c.Config.Plan
	} else {
		var err error
		planner, err = newPlannerRunner(c.Config, c.launcher, c.DB, runDir)
		if err != nil {
			return err
		}
		req.Agent, req.Model, req.SchemaRef, req.Executable = c.Config.PlannerAgent, c.Config.PlannerModel, c.Config.PlanSchema, c.Config.Podman
		req.Timeout, req.MaxOutputBytes, req.Env = c.Config.attemptTimeout(), 8<<20, []string{"PATH=/usr/bin:/bin"}
	}
	if c.Config.personal() {
		if action, _ := ctx.Value(personalActionKey{}).(personalAction); action != personalPlan {
			return errors.New("phaseb: personal planning consent missing")
		}
		isolated := planner
		var recorded bool
		planner = opencode.FuncRunner(func(ctx context.Context, cfg opencode.RunConfig) (opencode.Outcome, error) {
			if !recorded {
				if err := recordPersonalConsent(ctx, c.DB, c.Config); err != nil {
					return opencode.Outcome{}, err
				}
				recorded = true
			}
			return isolated.Run(ctx, cfg)
		})
	}

	planned, err := orchestrator.PlanRun(ctx, c.DB, planner, req)
	if err != nil {
		return err
	}
	if err := orchestrator.EnsureRunConfig(ctx, c.DB, c.Config.RunID, orchestrator.ConfigFingerprint(c.Loop), orchestrator.ActorOrchestrator, "phaseb"); err != nil {
		return err
	}
	if _, err := recordPlanMaterial(ctx, c.DB, c.Config, planned); err != nil {
		return err
	}
	if approve, approver, reason := seededPlanApproval(c.Config.Plan != nil, c.Config.FixturePreAuthorized); approve {
		if err := orchestrator.ApprovePlan(ctx, c.DB, nil, c.Config.RunID, planned.ApprovalID, approver, true, reason, ""); err != nil {
			return err
		}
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

// Run seeds the host run before starting any guest. In guest mode it serves the
// trusted authority over the process transport, waits for the guest scheduler,
// and then proves the host database completed exactly once. The host never runs
// the scheduler loop in guest mode.
func (c *Composition) Run(ctx context.Context) (orchestrator.LoopResult, error) {
	var out orchestrator.LoopResult
	if c == nil || c.DB == nil || c.Store == nil || c.Journal == nil {
		return out, errors.New("phaseb: composition not ready")
	}
	if err := c.Seed(ctx); err != nil {
		return out, err
	}
	// Bind the effective configuration on the host: the guest loop has no
	// database, and the manifest must cite the config that ran.
	if err := orchestrator.EnsureRunConfig(ctx, c.DB, c.Config.RunID, orchestrator.ConfigFingerprint(c.Loop), orchestrator.ActorOrchestrator, "phaseb"); err != nil {
		return out, err
	}
	if c.Config.GuestMode || c.guestCmd == nil {
		return c.runGuest(ctx)
	}
	return c.runHostLoop(ctx)
}

func (c *Composition) runGuest(ctx context.Context) (orchestrator.LoopResult, error) {
	var out orchestrator.LoopResult
	if c.newGuest == nil {
		return out, errors.New("phaseb: guest command is not configured")
	}
	cmd, err := c.newGuest()
	if err != nil {
		return out, err
	}
	session, err := runtimeauthority.StartHostAuthoritySession(ctx, cmd, c.Store, c.Journal)
	if err != nil {
		return out, err
	}
	c.Authority = session
	if err := session.Wait(); err != nil {
		return out, fmt.Errorf("phaseb: guest authority session wrapper failed; inner cause: %w: %s", err, strings.TrimSpace(session.Stderr()))
	}
	var guestResult struct {
		RunStatus  string `json:"run_status"`
		Reason     string `json:"reason"`
		Iterations int    `json:"iterations"`
	}
	validGuestResult := false
	for _, line := range strings.Split(strings.TrimSpace(session.Stderr()), "\n") {
		var candidate struct {
			RunID      string `json:"run_id"`
			RunStatus  string `json:"run_status"`
			Reason     string `json:"reason"`
			Iterations int    `json:"iterations"`
		}
		if json.Unmarshal([]byte(strings.TrimSpace(line)), &candidate) == nil && candidate.RunID == c.Config.RunID {
			guestResult.RunStatus, guestResult.Reason, guestResult.Iterations = candidate.RunStatus, candidate.Reason, candidate.Iterations
			validGuestResult = true
		}
	}
	if !validGuestResult {
		return out, fmt.Errorf("phaseb: guest result missing or mismatched (diagnostic bytes: %d)", len(session.Stderr()))
	}
	if guestResult.RunStatus != string(orchestrator.RunCompleted) {
		return out, fmt.Errorf("phaseb: guest run %s stopped at %s after %d iterations: %s", c.Config.RunID, guestResult.RunStatus, guestResult.Iterations, guestResult.Reason)
	}
	return c.verifyGuestCompletion(ctx)
}

func (c *Composition) runHostLoop(ctx context.Context) (orchestrator.LoopResult, error) {
	var out orchestrator.LoopResult
	cmd, err := c.newGuest()
	if err != nil {
		return out, err
	}
	session, err := runtimeauthority.StartHostSession(cmd, c.Store)
	if err != nil {
		return out, err
	}
	c.Session = session
	if err := session.Check(ctx, c.guestInfo); err != nil {
		return out, err
	}
	return orchestrator.Loop(ctx, c.DB, nil, c.Loop)
}

func (c *Composition) verifyGuestCompletion(ctx context.Context) (orchestrator.LoopResult, error) {
	var out orchestrator.LoopResult
	run, err := c.DB.GetRun(ctx, c.DB, c.Config.RunID)
	if err != nil {
		return out, err
	}
	if orchestrator.RunStatus(run.Status) != orchestrator.RunCompleted {
		return out, fmt.Errorf("phaseb: guest run %s is %s, want completed", c.Config.RunID, run.Status)
	}
	var completed int
	if err := c.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM events WHERE run_id=? AND type=?`, c.Config.RunID, "run.completed").Scan(&completed); err != nil {
		return out, err
	}
	if completed != 1 {
		return out, fmt.Errorf("phaseb: guest run %s has %d run.completed events, want exactly 1", c.Config.RunID, completed)
	}
	if err := verifyExecutionCompletion(ctx, c.DB, c.Config.RunID, c.RequireM2); err != nil {
		return out, err
	}
	if _, err := orchestrator.WriteDeliveryManifest(ctx, c.DB, orchestrator.NewLocalLoopJournal(c.DB), c.Loop); err != nil {
		return out, fmt.Errorf("phaseb: delivery manifest: %w", err)
	}
	return orchestrator.LoopResult{RunStatus: run.Status, Completed: true, Reason: "guest scheduler completed"}, nil
}

// Close releases the isolated database, host loop session and guest authority
// session only; it never removes containers or evidence.
func (c *Composition) Close() error {
	if c == nil {
		return nil
	}
	var errs []error
	if c.Authority != nil {
		errs = append(errs, c.Authority.Close())
	}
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

// seededPlanApproval decides whether Seed records the plan decision and with
// which reason. A deterministic plan is owner-supplied and approved; an
// agentic (X) plan is approved only inside an explicitly pre-authorized
// fixture. Otherwise the run stays awaiting the owner through the normal
// approval lifecycle.
func seededPlanApproval(deterministic, fixturePreAuthorized bool) (bool, string, string) {
	if deterministic {
		return true, "owner", "owner-supplied deterministic plan"
	}
	if fixturePreAuthorized {
		// A fixture decision is recorded under its own actor: an automatic
		// approval can never be attributed to the owner, so it cannot be
		// mistaken for product acceptance downstream.
		return true, "fixture-preauthorized", "fixture-preauthorized agentic plan"
	}
	return false, "", ""
}
