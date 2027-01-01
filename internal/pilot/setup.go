package pilot

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/phaseb"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

var runIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)

// EnvironmentIdentity is the VM identity observed before authority creation.
type EnvironmentIdentity struct {
	MachineID  string
	InstanceID string
}

// EnvironmentProbe verifies that the dedicated VM is running, has the expected
// identity and has /fence mounted to this run's share root before authority is
// initialized.
type EnvironmentProbe interface {
	Probe(ctx context.Context, cfg phaseb.Config, setupMarker string) (EnvironmentIdentity, error)
}

// PodmanEnvironmentProbe is the production probe backed by podman and the
// runtimeauthority process observer.
type PodmanEnvironmentProbe struct {
	Podman   string
	Observer runtimeauthority.PodmanObserver
	SSH      func(ctx context.Context, args ...string) ([]byte, error)
}

// Probe observes the VM identity on the host and reads the setup marker from
// /fence inside the guest.
func (p PodmanEnvironmentProbe) Probe(ctx context.Context, cfg phaseb.Config, setupMarker string) (EnvironmentIdentity, error) {
	obs := p.Observer
	if obs.Run == nil {
		obs = runtimeauthority.NewRealPodmanObserver(p.Podman)
	}
	observation, err := obs.Observe(ctx, cfg.VMName)
	if err != nil {
		return EnvironmentIdentity{}, fmt.Errorf("pilot: VM identity probe: %w", err)
	}
	ssh := p.SSH
	if ssh == nil {
		ssh = func(ctx context.Context, args ...string) ([]byte, error) {
			return exec.CommandContext(ctx, p.Podman, append([]string{"machine", "ssh", cfg.VMName, "--"}, args...)...).Output()
		}
	}
	raw, err := ssh(ctx, "cat", "/fence/.vibe-setup.json")
	if err != nil {
		return EnvironmentIdentity{}, fmt.Errorf("pilot: stale or missing /fence mount: %w", err)
	}
	var marker struct {
		Marker string `json:"marker"`
		RunID  string `json:"run_id"`
	}
	if err := json.Unmarshal(raw, &marker); err != nil || marker.Marker != setupMarker || marker.RunID != cfg.RunID {
		return EnvironmentIdentity{}, errors.New("pilot: stale /fence mount: setup marker does not match this run")
	}
	return EnvironmentIdentity{MachineID: observation.MachineID, InstanceID: observation.InstanceID}, nil
}

// SetupOptions describes one new run prepared from a Git commit, PRD, criteria,
// policy, protected tests and a chosen profile.
type SetupOptions struct {
	DestRoot     string
	RunID        string
	Config       phaseb.Config
	SourceRepo   string
	Baseline     string
	PRDFile      string
	CriteriaFile string
	PolicyFile   string
	ProtectedDir string
	BundleDir    string
	TrustedKey   ed25519.PublicKey
}

// SetupResult identifies the new run and its host/shared split.
type SetupResult struct {
	RunID       string `json:"run_id"`
	Root        string `json:"root"`
	StateRoot   string `json:"state_root"`
	Lifecycle   string `json:"lifecycle"`
	VibeConfig  string `json:"vibe_yaml"`
	MachineID   string `json:"machine_id"`
	InstanceID  string `json:"instance_id"`
	Epoch       uint64 `json:"epoch"`
	SetupMarker string `json:"-"`
}

const preparedConfig = "prepared.json"

// PrepareRun creates a private fixture without credentials, VM probes or authority.
func PrepareRun(ctx context.Context, opts SetupOptions) (SetupResult, error) {
	if !runIDPattern.MatchString(opts.RunID) || opts.DestRoot == "" {
		return SetupResult{}, errors.New("pilot: run ID and destination are required")
	}
	dest, err := ResolvePath(opts.DestRoot)
	if err != nil {
		return SetupResult{}, err
	}
	if _, err := os.Lstat(dest); err == nil {
		return SetupResult{}, fmt.Errorf("pilot: destination already exists: %s", dest)
	} else if !os.IsNotExist(err) {
		return SetupResult{}, err
	}
	if opts.Baseline == "" || opts.SourceRepo == "" {
		return SetupResult{}, errors.New("pilot: baseline and source repository are required")
	}
	if opts.BundleDir == "" {
		return SetupResult{}, errors.New("pilot: installed bundle directory is required")
	}
	bundle, err := VerifyBundle(opts.BundleDir, opts.TrustedKey)
	if err != nil {
		return SetupResult{}, err
	}
	if !verification.ValidCommit(opts.Baseline) {
		return SetupResult{}, errors.New("pilot: baseline must be a full Git commit")
	}
	host := filepath.Join(dest, "host")
	share := filepath.Join(dest, "share")
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		return SetupResult{}, err
	}
	if err := os.Mkdir(dest, 0o700); err != nil {
		return SetupResult{}, err
	}
	for _, d := range []string{host, share} {
		if err := os.Mkdir(d, 0o700); err != nil {
			return SetupResult{}, err
		}
	}

	cfg := opts.Config
	syntheticTrial := cfg.ProviderMode == "synthetic" && cfg.SyntheticVariant == "trial-v1"
	if cfg.CampaignID != "" || cfg.GuestMode || cfg.FixturePreAuthorized || cfg.Plan != nil ||
		(cfg.ExecutionMode != "personal-v1" && !syntheticTrial) {
		return SetupResult{}, errors.New("pilot: setup requires personal-v1 or synthetic trial-v1")
	}
	if cfg.DeveloperImage != bundle.ImageIDs["developer"] || cfg.VerifierImage != bundle.ImageIDs["verifier"] {
		return SetupResult{}, errors.New("pilot: lifecycle image IDs must match the signed bundle")
	}
	cfg.MachineID, cfg.InstanceID, cfg.GuestToken, cfg.DomainRef, cfg.JournalRef, cfg.Epoch = "", "", "", "", "", 0
	cfg.RunID = opts.RunID
	cfg.Root, cfg.StateRoot = share, host
	cfg.RunDir = filepath.Join(share, "run")
	cfg.Source = filepath.Join(share, "source")
	cfg.Control = filepath.Join(share, "control")
	cfg.Stages = filepath.Join(share, "stages")
	cfg.Records = filepath.Join(share, "records")
	cfg.Proofs = filepath.Join(share, "proofs")
	cfg.Protected = filepath.Join(share, "protected")
	cfg.Authority = filepath.Join(host, "authority.json")
	cfg.Continuity = filepath.Join(host, "continuity.json")
	cfg.HostRoot = share
	cfg.Baseline = opts.Baseline
	if len(cfg.DependencyPaths) == 0 {
		cfg.DependencyPaths = []string{"go.mod"}
	}
	if len(cfg.GateCommand) == 0 {
		cfg.GateCommand = []string{"./scripts/check"}
	}
	if opts.PRDFile != "" {
		raw, err := os.ReadFile(opts.PRDFile)
		if err != nil {
			return SetupResult{}, err
		}
		cfg.PRD = string(raw)
	}
	if opts.CriteriaFile != "" {
		raw, err := os.ReadFile(opts.CriteriaFile)
		if err != nil {
			return SetupResult{}, err
		}
		if err := json.Unmarshal(raw, &cfg.Criteria); err != nil {
			return SetupResult{}, err
		}
	}
	if opts.PolicyFile != "" {
		raw, err := os.ReadFile(opts.PolicyFile)
		if err != nil {
			return SetupResult{}, err
		}
		if err := json.Unmarshal(raw, &cfg.Policy); err != nil {
			return SetupResult{}, err
		}
	}
	if len(cfg.Criteria.Requirements) == 0 || len(cfg.Policy.Checks) == 0 || cfg.PRD == "" {
		return SetupResult{}, errors.New("pilot: PRD, criteria and policy are required")
	}

	if err := cloneAtBaseline(ctx, opts.SourceRepo, cfg.Source, opts.Baseline); err != nil {
		return SetupResult{}, err
	}
	if opts.ProtectedDir != "" {
		if err := copyTree(opts.ProtectedDir, cfg.Protected); err != nil {
			return SetupResult{}, err
		}
	} else if err := os.MkdirAll(cfg.Protected, 0o700); err != nil {
		return SetupResult{}, err
	}
	if err := verification.ValidateCriteria(cfg.Criteria); err != nil {
		return SetupResult{}, err
	}
	cfg.Policy.ProtectedTestsHash, err = verification.ProtectedIdentity(cfg.Protected, cfg.Policy.ProtectedPaths)
	if err != nil {
		return SetupResult{}, err
	}
	cfg.Policy.DependencyIdentity, err = verification.DependencyIdentity(cfg.Source, cfg.DependencyPaths)
	if err != nil {
		return SetupResult{}, err
	}
	// The production verifier records its own attested runtime identity. This
	// precheck validates the shape and binding contract before planner spending.
	cfg.Policy.RuntimeIdentity = "podman:" + cfg.VerifierImage
	if err := verification.ValidatePolicy(cfg.Policy, &cfg.Criteria); err != nil {
		return SetupResult{}, err
	}
	for _, d := range []string{cfg.Control, cfg.Stages, filepath.Join(cfg.Stages, ".outputs"), cfg.Records, cfg.Proofs, cfg.RunDir} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return SetupResult{}, err
		}
	}
	schemaDir := filepath.Join(share, "schema")
	if err := os.MkdirAll(schemaDir, 0o700); err != nil {
		return SetupResult{}, err
	}
	if err := copyTree(filepath.Join(opts.BundleDir, "schema"), schemaDir); err != nil {
		return SetupResult{}, err
	}
	cfg.PlanSchema = filepath.Join(schemaDir, "plan.schema.json")
	cfg.ReviewSchema = filepath.Join(schemaDir, "review.schema.json")

	guestBin := filepath.Join(share, "bin")
	if err := os.MkdirAll(guestBin, 0o700); err != nil {
		return SetupResult{}, err
	}
	for _, name := range []string{"vibe-phaseb", "vibe-m2-relay"} {
		if err := copyPrivate(filepath.Join(opts.BundleDir, "bin", name), filepath.Join(guestBin, name), true); err != nil {
			return SetupResult{}, err
		}
	}

	relayHash, err := fileSHA256(filepath.Join(guestBin, "vibe-m2-relay"))
	if err != nil {
		return SetupResult{}, err
	}
	cfg.RelayBinary = filepath.Join(guestBin, "vibe-m2-relay")
	cfg.RelayHash = relayHash
	cfg.RemoteController = "/fence/bin/vibe-phaseb"
	podman, err := exec.LookPath(defaultString(cfg.Podman, "podman"))
	if err != nil && !filepath.IsAbs(cfg.Podman) {
		return SetupResult{}, err
	}
	if err == nil {
		cfg.Podman = podman
	}
	cfg.Machine = defaultString(cfg.Machine, cfg.VMName)
	if cfg.PodmanStorageRoot == "" {
		cfg.PodmanStorageRoot = "/var/tmp/vibe-pilot-store"
	}
	if cfg.PodmanRunRoot == "" {
		cfg.PodmanRunRoot = "/var/tmp/vibe-pilot-run"
	}

	nonceRaw := make([]byte, 16)
	if err := randomFill(nonceRaw); err != nil {
		return SetupResult{}, err
	}
	marker := fmt.Sprintf("%x", nonceRaw)
	markerRaw, _ := json.Marshal(map[string]string{"run_id": cfg.RunID, "marker": marker})
	if err := os.WriteFile(filepath.Join(share, ".vibe-setup.json"), markerRaw, 0o600); err != nil {
		return SetupResult{}, err
	}
	if err := copyPrivate(filepath.Join(opts.BundleDir, "templates", "vibe.yaml"), filepath.Join(host, "vibe.yaml"), false); err != nil {
		return SetupResult{}, err
	}
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return SetupResult{}, err
	}
	if err := os.WriteFile(filepath.Join(host, preparedConfig), raw, 0o600); err != nil {
		return SetupResult{}, err
	}
	return SetupResult{RunID: cfg.RunID, Root: share, StateRoot: host, SetupMarker: marker}, nil
}

// FinalizeRun verifies the live mount before publishing a lifecycle config.
func FinalizeRun(ctx context.Context, stateRoot string, probe EnvironmentProbe) (SetupResult, error) {
	lease, err := workspace.Acquire(stateRoot)
	if err != nil {
		return SetupResult{}, err
	}
	defer func() { _ = lease.Release() }()
	host := lease.Root()
	if err := workspace.CheckAdmissions(host); err != nil {
		return SetupResult{}, err
	}
	if probe == nil {
		return SetupResult{}, errors.New("pilot: environment probe is required")
	}
	raw, err := os.ReadFile(filepath.Join(host, preparedConfig))
	if err != nil {
		return SetupResult{}, err
	}
	var cfg phaseb.Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return SetupResult{}, err
	}
	share := filepath.Join(filepath.Dir(host), "share")
	if cfg.StateRoot != host || cfg.Root != share || cfg.Authority != filepath.Join(host, "authority.json") ||
		cfg.Continuity != filepath.Join(host, "continuity.json") {
		return SetupResult{}, errors.New("pilot: prepared configuration does not match this run root")
	}
	lifecyclePath := filepath.Join(host, "lifecycle.json")
	for _, path := range []string{lifecyclePath, cfg.Authority, cfg.Continuity, filepath.Join(host, "state.db")} {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			return SetupResult{}, errors.New("pilot: host already initialized or initialization incomplete")
		}
	}
	raw, err = os.ReadFile(filepath.Join(share, ".vibe-setup.json"))
	if err != nil {
		return SetupResult{}, err
	}
	var descriptor struct {
		RunID  string `json:"run_id"`
		Marker string `json:"marker"`
	}
	if err := json.Unmarshal(raw, &descriptor); err != nil || descriptor.RunID != cfg.RunID || descriptor.Marker == "" {
		return SetupResult{}, errors.New("pilot: invalid prepared mount marker")
	}
	marker := descriptor.Marker
	if runtimeProbe, ok := probe.(PodmanEnvironmentProbe); ok && runtimeProbe.Podman == "" {
		runtimeProbe.Podman = cfg.Podman
		probe = runtimeProbe
	}
	identity, err := probe.Probe(ctx, cfg, marker)
	if err != nil {
		return SetupResult{}, fmt.Errorf("pilot: setup stopped before authority initialization: %w", err)
	}
	if identity.MachineID == "" || identity.InstanceID == "" {
		return SetupResult{}, errors.New("pilot: environment probe returned an empty VM identity")
	}
	cfg.MachineID, cfg.InstanceID = identity.MachineID, identity.InstanceID
	// Check the product contract before writing authority. The real credentials
	// are generated below and published only in the private lifecycle config.
	cfg.GuestToken, cfg.Epoch = "pending", 1
	if err := cfg.Validate(); err != nil {
		return SetupResult{}, err
	}

	continuity := []byte(`{"version":1,"domains":[]}`)
	if err := os.WriteFile(cfg.Continuity, continuity, 0o600); err != nil {
		return SetupResult{}, err
	}
	if err := os.WriteFile(filepath.Join(host, "state.db"), nil, 0o600); err != nil {
		return SetupResult{}, err
	}
	store := runtimeauthority.NewStore(cfg.Authority)
	store.ContinuityPath = cfg.Continuity
	record, token, err := store.Create(runtimeauthority.CreateRequest{
		DomainRoot: cfg.Root, Journal: filepath.Join(host, "state.db"), VMName: cfg.VMName,
		MachineID: cfg.MachineID, InstanceID: cfg.InstanceID,
	})
	if err != nil {
		return SetupResult{}, err
	}
	cfg.GuestToken, cfg.Epoch = token, record.Epoch
	cfg.DomainRef, cfg.JournalRef = record.DomainRef, record.JournalRef

	vibePath := filepath.Join(host, "vibe.yaml")
	raw, err = json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return SetupResult{}, err
	}
	if err := os.WriteFile(lifecyclePath, append(raw, '\n'), 0o600); err != nil {
		return SetupResult{}, err
	}
	return SetupResult{
		RunID: cfg.RunID, Root: cfg.Root, StateRoot: cfg.StateRoot,
		Lifecycle: lifecyclePath, VibeConfig: vibePath,
		MachineID: cfg.MachineID, InstanceID: cfg.InstanceID, Epoch: cfg.Epoch,
		SetupMarker: marker,
	}, nil
}

func cloneAtBaseline(ctx context.Context, repo, dest, baseline string) error {
	if !filepath.IsAbs(repo) {
		return errors.New("pilot: source must be an absolute local repository path")
	}
	if info, err := os.Stat(repo); err != nil || !info.IsDir() {
		return errors.New("pilot: source must be a local directory")
	}
	if err := exec.CommandContext(ctx, "git", "-c", "protocol.allow=never", "-c", "protocol.file.allow=always", "clone", "--quiet", "--no-hardlinks", "--no-checkout", "--", repo, dest).Run(); err != nil {
		return fmt.Errorf("pilot: clone source: %w", err)
	}
	if err := os.Chmod(dest, 0o700); err != nil {
		return err
	}
	if err := exec.CommandContext(ctx, "git", "-C", dest, "-c", "core.hooksPath=/dev/null", "checkout", "--quiet", "--detach", baseline).Run(); err != nil {
		return fmt.Errorf("pilot: checkout baseline: %w", err)
	}
	head, err := exec.CommandContext(ctx, "git", "-C", dest, "-c", "core.hooksPath=/dev/null", "rev-parse", "HEAD").Output()
	if err != nil || strings.TrimSpace(string(head)) != baseline {
		return errors.New("pilot: source HEAD does not match baseline")
	}
	status, err := exec.CommandContext(ctx, "git", "-C", dest, "-c", "core.hooksPath=/dev/null", "status", "--porcelain=v1", "--untracked-files=all").Output()
	if err != nil || strings.TrimSpace(string(status)) != "" {
		return errors.New("pilot: source is not clean at baseline")
	}
	return exec.CommandContext(ctx, "git", "-C", dest, "remote", "remove", "origin").Run()
}

func copyTree(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("pilot: not a directory: %s", src)
	}
	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o700)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		return copyPrivate(path, target, info.Mode().Perm()&0111 != 0)
	})
}

func defaultString(v, fallback string) string {
	if v != "" {
		return v
	}
	return fallback
}
