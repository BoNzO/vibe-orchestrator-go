package phaseb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/controller"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/offline"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

// Guest component constructors are seams for the hermetic process rehearsal.
// Production always builds the real Podman-backed runtime and launcher.
var (
	newGuestRuntime = func(c Config) (recovery.Runtime, error) {
		return podmanruntime.NewWithStorage(c.Podman, c.Connection, podmanruntime.StorageConfig{Root: c.PodmanStorageRoot, RunRoot: c.PodmanRunRoot}, 45*time.Second)
	}
	newGuestLauncher = func(c Config, runtime recovery.Runtime, journal offline.PipelineJournal, m2journal podmanruntime.M2Journal, m2gateway podmanruntime.M2Gateway) (offline.Launcher, error) {
		real, ok := runtime.(*podmanruntime.Runtime)
		if !ok {
			return nil, errors.New("phaseb guest: launcher requires the Podman runtime")
		}
		if m2journal == nil || m2gateway == nil {
			return nil, errors.New("phaseb guest: launcher requires remote M2 adapters")
		}
		// The guest composes the M2 launcher entirely from typed remote
		// adapters: no local SQLite handle and no provider credential exist in
		// the VM. The relay path is the /fence artifact and the gateway port is
		// the host-only loopback listener reached through the pinned relay.
		mode, requests, cost := podmanruntime.M2ModeMock, 0, 0.0
		if c.realProvider() {
			mode, requests, cost = podmanruntime.M2ModeReal, c.providerRequests(), c.providerCost()
		}
		if c.realProvider() && c.providerExplicitBudget() {
			return podmanruntime.NewRemoteM2LauncherExplicit(real, m2journal, c.Stages, c.DeveloperImage,
				workspace.BaselineLimits{MaxFiles: 1000, MaxFileBytes: 8 << 20, MaxTotalBytes: 128 << 20},
				m2journal, m2gateway, c.GatewayPort, c.RelayBinary, c.RelayHash,
				mode, requests, cost)
		}
		return podmanruntime.NewRemoteM2Launcher(real, m2journal, c.Stages, c.DeveloperImage,
			workspace.BaselineLimits{MaxFiles: 1000, MaxFileBytes: 8 << 20, MaxTotalBytes: 128 << 20},
			m2journal, m2gateway, c.GatewayPort, c.RelayBinary, c.RelayHash,
			mode, requests, cost)
	}
)

// GuestPaths are the guest-local trusted directories used by the offline
// pipeline. They are never a SQLite path and never a host command.
type GuestPaths struct {
	Control string
	Records string
	Proofs  string
}

// GuestComponents are the guest-local execution primitives. The phaseb guest
// entry builds the real podman-backed ones; tests may inject hermetic fakes.
type GuestComponents struct {
	Runtime  recovery.Runtime
	Launcher offline.Launcher
	Limits   workspace.CandidateLimits
}

// GuestComposition is the guest-side controller. It owns no local SQLite
// handle: every journal read and mutation crosses the trusted session as a
// typed remote call.
type GuestComposition struct {
	Client      *runtimeauthority.GuestClient
	Journal     *offline.RemoteJournal
	LoopJournal *controller.RemoteLoopJournal
	Pipeline    *offline.Pipeline
	Loop        orchestrator.LoopConfig
}

// NewGuestComposition composes the real offline pipeline around RemoteJournal
// and RemoteLoopJournal. It never opens SQLite and never calls offline.New.
func NewGuestComposition(client *runtimeauthority.GuestClient, guest runtimeauthority.Guest, runID string, paths GuestPaths, components GuestComponents, loop orchestrator.LoopConfig) (*GuestComposition, error) {
	if client == nil {
		return nil, errors.New("phaseb guest: missing authority client")
	}
	if paths.Control == "" || paths.Records == "" || paths.Proofs == "" {
		return nil, errors.New("phaseb guest: missing pipeline paths")
	}
	journal, err := offline.NewRemoteJournal(client, guest)
	if err != nil {
		return nil, err
	}
	loopJournal, err := controller.NewRemoteLoopJournal(client, guest)
	if err != nil {
		return nil, err
	}
	pipeline, err := offline.NewWithJournal(paths.Control, paths.Records, paths.Proofs, journal, components.Runtime, components.Launcher, components.Limits)
	if err != nil {
		return nil, err
	}
	if loop.Offline == nil {
		loop.Offline = &orchestrator.OfflineExecution{}
	}
	loop.Offline.Pipeline = pipeline
	loop.RunID = runID
	return &GuestComposition{
		Client: client, Journal: journal, LoopJournal: loopJournal,
		Pipeline: pipeline, Loop: loop,
	}, nil
}

// Run drives the scheduler without a local database. All scheduling state is
// read and mutated through the authenticated remote loop journal.
func (g *GuestComposition) Run(ctx context.Context) (orchestrator.LoopResult, error) {
	if g == nil || g.LoopJournal == nil {
		return orchestrator.LoopResult{}, errors.New("phaseb guest: composition not ready")
	}
	return orchestrator.LoopWithJournal(ctx, nil, g.LoopJournal, nil, g.Loop)
}

// stdioTransport turns the process stdin/stdout pair into the exclusive
// bidirectional transport the authority protocol requires.
// stdioTransport is the guest's stdio pipe to the host. Cancellation is
// effective through the deadlines the underlying files support (os.Pipe and
// pipes do); Close marks the transport closed for its own future operations
// but never claims to interrupt blocked I/O - the standard streams are owned
// by the process, and the controller exits on interrupt.
type stdioTransport struct {
	io.Reader
	io.Writer
	mu     *sync.Mutex
	closed *bool
}

func newStdioTransport(r io.Reader, w io.Writer) stdioTransport {
	t := stdioTransport{Reader: r, Writer: w, mu: &sync.Mutex{}, closed: new(bool)}
	return t
}

func (s stdioTransport) errClosed() error {
	if s.mu == nil || s.closed == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if *s.closed {
		return errors.New("phaseb: guest transport closed")
	}
	return nil
}

func (s stdioTransport) Read(p []byte) (int, error) {
	if err := s.errClosed(); err != nil {
		return 0, err
	}
	return s.Reader.Read(p)
}

func (s stdioTransport) Write(p []byte) (int, error) {
	if err := s.errClosed(); err != nil {
		return 0, err
	}
	return s.Writer.Write(p)
}

func (s stdioTransport) Close() error {
	if s.mu == nil || s.closed == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	*s.closed = true
	return nil
}

func (s stdioTransport) SetReadDeadline(t time.Time) error {
	if d, ok := s.Reader.(interface{ SetReadDeadline(time.Time) error }); ok {
		return d.SetReadDeadline(t)
	}
	return errors.New("phaseb: guest transport has no read deadline")
}

func (s stdioTransport) SetWriteDeadline(t time.Time) error {
	if d, ok := s.Writer.(interface{ SetWriteDeadline(time.Time) error }); ok {
		return d.SetWriteDeadline(t)
	}
	return errors.New("phaseb: guest transport has no write deadline")
}

// guestLoopConfig derives the guest loop from the private phase-B config. Only
// scheduler knobs are copied; authority, database and host commands stay host
// side.
func guestLoopConfig(c Config) orchestrator.LoopConfig {
	return orchestrator.LoopConfig{
		Project:            c.projectName(),
		RunID:              c.RunID,
		RunDir:             c.runDir(),
		WorkspaceRoot:      c.Root,
		WorkDir:            c.Source,
		Executable:         c.Podman,
		CLIVersion:         "phaseb-guest",
		ArchitectAgent:     c.Agent,
		ArchitectModel:     c.architectModel(),
		DeveloperAgent:     c.Agent,
		DeveloperModel:     c.Model,
		ReviewerEnabled:    false,
		Env:                []string{"PATH=/usr/bin:/bin"},
		GateCommand:        c.GateCommand,
		SchemaReview:       c.ReviewSchema,
		TimeoutAttempt:     c.attemptTimeout(),
		TimeoutGate:        time.Minute,
		TimeoutReview:      c.attemptTimeout(),
		TimeoutPlan:        c.attemptTimeout(),
		MaxOutputBytes:     8 << 20,
		MaxAttempts:        max(1, c.MaxAttempts),
		MaxReplans:         c.MaxReplans,
		MaxWallSeconds:     c.MaxWallSeconds,
		MaxInputTokens:     c.MaxInputTokens,
		MaxOutputTokens:    c.MaxOutputTokens,
		MaxCostUSD:         c.MaxCostUSD,
		RecoveryReserveUSD: c.RecoveryReserveUSD,
		CorrelationID:      "phaseb-guest",
		Offline: &orchestrator.OfflineExecution{
			Scope: &orchestrator.OfflineScope{Workspace: c.Source, Baseline: c.Baseline},
			Invocation: opencode.RunConfig{
				Agent: c.Agent, Model: c.Model, Message: c.Message,
				Timeout: c.attemptTimeout(), MaxOutputBytes: 8 << 20,
			},
		},
	}
}

// GuestMain is the guest entry (phaseb --guest). It reads the private config,
// binds to the host authority over stdin/stdout, composes the remote journal
// and pipeline, and runs the scheduler. The result is written to stderr so the
// NDJSON authority channel on stdout stays clean.
func GuestMain(configPath string, stdin io.Reader, stdout, stderr io.Writer) int {
	return guestMain(configPath, "", stdin, stdout, stderr)
}

func guestMain(configPath, deadlineArg string, stdin io.Reader, stdout, stderr io.Writer) int {
	cfg, err := LoadGuest(configPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	// An interrupt must end the controller even while it waits on a silent
	// host: the guest client bounds its reads on the context.
	stopCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel, err := guestDeadlineContext(stopCtx, deadlineArg)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	defer cancel()

	client, err := runtimeauthority.NewGuestClient(newStdioTransport(stdin, stdout))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	defer func() { _ = client.Close() }()
	guest := runtimeauthority.Guest{
		DomainRef: cfg.DomainRef, JournalRef: cfg.JournalRef,
		VMName: cfg.VMName, MachineID: cfg.MachineID, InstanceID: cfg.InstanceID,
		Epoch: cfg.Epoch, Token: cfg.GuestToken,
	}
	if err := client.ValidateSession(ctx, guest); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	runtime, err := newGuestRuntime(cfg)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	launcherJournal, err := newRemoteM2Journal(client, guest)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	m2gateway, err := newRemoteM2Gateway(client, guest)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	limits := workspace.CandidateLimits{MaxChanges: 100, MaxFileBytes: 8 << 20, MaxTotalBytes: 128 << 20}
	launcher, err := newGuestLauncher(cfg, runtime, launcherJournal, launcherJournal, m2gateway)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	// Journaled workspaces are host paths; this process only sees /fence.
	if concrete, ok := launcher.(*podmanruntime.OfflineLauncher); ok {
		concrete.WithAttestationSink(filepath.Join(cfg.Root, "sandbox-attestations.log"))
		concrete.WithWorkspaceView(func(p string) (string, error) {
			if cfg.HostRoot == "" || p == "" {
				return p, nil
			}
			if p == cfg.HostRoot || strings.HasPrefix(p, cfg.HostRoot+string(filepath.Separator)) {
				rel := strings.TrimPrefix(strings.TrimPrefix(p, cfg.HostRoot), string(filepath.Separator))
				if rel == "" {
					return GuestFenceRoot, nil
				}
				return filepath.Join(GuestFenceRoot, rel), nil
			}
			return p, nil
		})
	}
	comp, err := NewGuestComposition(client, guest, cfg.RunID, GuestPaths{Control: cfg.Control, Records: cfg.Records, Proofs: cfg.Proofs}, GuestComponents{Runtime: runtime, Launcher: launcher, Limits: limits}, guestLoopConfig(cfg))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	res, err := comp.Run(ctx)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	out, _ := json.Marshal(map[string]any{"run_status": res.RunStatus, "completed": res.Completed, "run_id": cfg.RunID, "reason": res.Reason, "iterations": res.Iterations})
	fmt.Fprintln(stderr, string(out))
	return 0
}
