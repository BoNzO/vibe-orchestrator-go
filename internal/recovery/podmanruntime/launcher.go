package podmanruntime

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

// OfflineLauncher is an M1 execution primitive, not a provider-enabled runner.
// The trusted image must have an OpenCode-compatible entrypoint. The caller
// must exclude all other launchers, keep the admitted intent pending on error,
// and reconcile retained directories and containers before another launch.
type OfflineLauncher struct {
	runtime         *Runtime
	effects         EffectLedger
	journal         M2Journal
	root, image     string
	limits          workspace.BaselineLimits
	m2              *m2Profile
	observationPath func(string) (string, error)
	launchPath      func(string) (string, error)
	workspaceView   func(string) (string, error)
	attestPath      string
}

// EffectLedger persists expectations before external effects and records
// immutable identities only after observation.
type EffectLedger interface {
	ExpectEffect(context.Context, string, string, string, string) error
	ObserveEffect(context.Context, string, string, string, string) error
	QuarantineEffect(context.Context, string, string) error
}

var safeLabel = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

// ErrWorkerLength identifies a single-session terminal length stop. It never
// authorizes recovery or admission by itself.
var ErrWorkerLength = errors.New("offline launcher: worker output token limit")

// ContainedExecutionError reports a deterministic failure after the worker
// container was confirmed terminated and inactive, so no external runtime
// uncertainty remains. Its captured stdout is still preserved as an observed
// output effect for diagnostics; callers may settle the intent aborted instead
// of opening a domain-wide launch_uncertain quarantine.
type ContainedExecutionError struct{ Err error }

func (e *ContainedExecutionError) Error() string { return e.Err.Error() }
func (e *ContainedExecutionError) Unwrap() error { return e.Err }

// ContainedFailure wraps a deterministic post-termination failure.
func ContainedFailure(cause error) error { return &ContainedExecutionError{Err: cause} }

// IsContainedFailure reports whether err is a contained post-termination error.
func IsContainedFailure(err error) bool {
	var target *ContainedExecutionError
	return errors.As(err, &target)
}

var imageID = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

// WithGuestPaths translates bind sources from host paths to the paths the
// runtime observes inside the VM. It never touches durable journal identities,
// labels or files the host reads; only `--volume` sources and the sandbox
// attestation use it. Identity is the default for local runtimes.
func (l *OfflineLauncher) WithGuestPaths(mapper func(string) (string, error)) *OfflineLauncher {
	l.launchPath = mapper
	return l
}

// WithWorkspaceView translates host workspaces to the paths visible to this
// process (guest /fence view). Discovery uses it before touching Git.
func (l *OfflineLauncher) WithWorkspaceView(mapper func(string) (string, error)) *OfflineLauncher {
	l.workspaceView = mapper
	return l
}

// labelMatches accepts a label in either view: the local one, or the twin the
// configured map produces. This keeps attestation possible when a host-side
// container is inspected by the guest (and vice versa).
func (l *OfflineLauncher) labelMatches(expected, label string) bool {
	if label == expected {
		return true
	}
	if l.workspaceView != nil {
		if mapped, err := l.workspaceView(expected); err == nil && mapped == label {
			return true
		}
		if mapped, err := l.workspaceView(label); err == nil && mapped == expected {
			return true
		}
	}
	if l.launchPath == nil || label == "" {
		return false
	}
	if mapped, err := l.launchPath(label); err == nil && mapped == expected {
		return true
	}
	if mapped, err := l.launchPath(expected); err == nil && mapped == label {
		return true
	}
	return false
}

// WithAttestationSink appends one line per verified sandbox to a shared file.
// Host and guest point at the same mounted path, so the trusted launch-time
// attestation survives VM teardown.
func (l *OfflineLauncher) WithAttestationSink(path string) *OfflineLauncher {
	l.attestPath = path
	return l
}

func (l *OfflineLauncher) attest(role, intent, cid string) {
	if l.attestPath == "" {
		return
	}
	f, err := os.OpenFile(l.attestPath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return
	}
	_, _ = f.WriteString("sandbox: role=" + role + " intent=" + intent + " bind=" + map[bool]string{true: "rw", false: "ro"}[role == "worker"] + " container=" + cid + "\n")
	_ = f.Close()
}

// WorkspacePath exposes the translated workspace for auditors.
func (l *OfflineLauncher) WorkspacePath(p string) (string, error) {
	if l.workspaceView == nil {
		return p, nil
	}
	return l.workspaceView(p)
}

// fenceRoot is the guest-visible mount of the fixture (phaseb.GuestFenceRoot).
const fenceRoot = "/fence"

func (l *OfflineLauncher) guestPath(p string) (string, error) {
	if l.launchPath == nil {
		return p, nil
	}
	if p == fenceRoot || strings.HasPrefix(p, fenceRoot+"/") {
		// Already a guest path: mapping must be idempotent across layers.
		return p, nil
	}
	return l.launchPath(p)
}

// translateVolumes rewrites the source of each --volume argument and the
// workspace/stage label values through the guest map. Bind sources and the
// inventory labels must agree on the same guest paths; everything else is
// preserved byte for byte.
func (l *OfflineLauncher) translateVolumes(args []string) ([]string, error) {
	if l.launchPath == nil {
		return args, nil
	}
	out := make([]string, 0, len(args))
	for _, a := range args {
		for _, prefix := range []string{"--label=io.vibe.workspace=", "--label=io.vibe.stage="} {
			if rest, ok := strings.CutPrefix(a, prefix); ok {
				v, err := l.guestPath(rest)
				if err != nil {
					return nil, err
				}
				a = prefix + v
				break
			}
		}
		if rest, ok := strings.CutPrefix(a, "--volume="); ok {
			parts := strings.SplitN(rest, ":", 3)
			if len(parts) < 2 {
				return nil, errors.New("offline launcher: malformed volume")
			}
			src, err := l.guestPath(parts[0])
			if err != nil {
				return nil, err
			}
			parts[0] = src
			a = "--volume=" + strings.Join(parts, ":")
		}
		out = append(out, a)
	}
	return out, nil
}

// OpenCodeM2ImageID is the locally verified 1.18.34 ARM64 image identity.
// The M2 runtime may only use this exact image until a new approved baseline.
const OpenCodeM2ImageID = "sha256:9e2522432255ffa17f11c6f414fa0ab896e7fcf4a4a99664d7c5ffb426aab3d8"

// workerPolicy is the single source of truth for worker isolation (P0.3a).
// Launch derives the `podman create` flags from it; verifySandbox attests
// the same values from `container inspect`. The worker create never passes
// --entrypoint, so the image default entrypoint is pinned by the image
// digest itself: the relay entrypoint must never appear on a worker, the
// worker command must start with CmdPrefix, and a missing Config/Cmd
// refuses execution instead of passing permissively.
// Namespace defaults are pinned to live libkrun behavior (2026-11-30):
// pid stays private, ipc reports the per-container "shareable" default
// (proved non-shared by the cross-container /dev/shm probe), uts is
// requested private but the daemon drops the flag from inspect, so an
// absent UTS is accepted while a shared one is refused (see below).
type workerPolicyT struct {
	CapDrop   []string
	NoNewPriv string
	Restart   string
	NetNone   string
	PidMode   string
	IpcMode   string
	UtsMode   string
	CmdPrefix string
}

var workerPolicy = workerPolicyT{
	CapDrop:   []string{"ALL"},
	NoNewPriv: "no-new-privileges",
	Restart:   "no",
	NetNone:   "none",
	PidMode:   "private",
	IpcMode:   "shareable",
	UtsMode:   "private",
	CmdPrefix: "--pure",
}

// NewOfflineLauncher requires a private canonical staging root and a pinned
// local image ID. Neither the root nor the image may be controlled by an agent.
func NewOfflineLauncher(r *Runtime, effects EffectLedger, root, image string, limits workspace.BaselineLimits) (*OfflineLauncher, error) {
	if r == nil || effects == nil || !imageID.MatchString(image) || !filepath.IsAbs(root) || filepath.Clean(root) != root || strings.ContainsAny(root, ":\n\r,") {
		return nil, errors.New("offline launcher: invalid configuration")
	}
	actual, err := filepath.EvalSymlinks(root)
	if err != nil || actual != root {
		return nil, errors.New("offline launcher: noncanonical root")
	}
	st, err := os.Stat(root)
	if err != nil || !st.IsDir() || st.Mode().Perm()&0077 != 0 {
		return nil, errors.New("offline launcher: root must be private")
	}
	outputRoot := filepath.Join(root, ".outputs")
	resolved, err := filepath.EvalSymlinks(outputRoot)
	if err != nil || resolved != outputRoot {
		return nil, errors.New("offline launcher: output root not canonical")
	}
	st, err = os.Stat(outputRoot)
	if err != nil || !st.IsDir() || st.Mode().Perm()&0077 != 0 {
		return nil, errors.New("offline launcher: output root must be private")
	}
	return &OfflineLauncher{runtime: r.WithLedger(effects), effects: effects, root: root, image: image, limits: limits}, nil
}

// StagePath deterministically identifies the retained output for discovery.
func (l *OfflineLauncher) StagePath(intentID string) string {
	digest := sha256.Sum256([]byte(intentID))
	return filepath.Join(l.root, hex.EncodeToString(digest[:]))
}

// OutputPath is outside the agent-mounted stage and identifies the captured
// stdout for one intent. The trusted controller must verify its hash on read.
func (l *OfflineLauncher) OutputPath(intentID string) string {
	digest := sha256.Sum256([]byte(intentID))
	return filepath.Join(l.root, ".outputs", hex.EncodeToString(digest[:])+".jsonl")
}

// Launch matches enginebridge.Launcher. It deliberately rejects session reuse,
// host environment and callbacks; the message is literal, not a host prompt
// file reference. Output is bounded and never returned as success on ambiguity.
func (l *OfflineLauncher) Launch(ctx context.Context, i recovery.Intent, lease *workspace.Lease, cfg opencode.RunConfig) (out opencode.Outcome, err error) {
	return l.LaunchRework(ctx, i, lease, cfg, workspace.ReworkTree{})
}

// LaunchRework exports the independently verified start tree into a fresh stage.
func (l *OfflineLauncher) LaunchRework(ctx context.Context, i recovery.Intent, lease *workspace.Lease, cfg opencode.RunConfig, startTree workspace.ReworkTree) (out opencode.Outcome, err error) {
	contained := false
	if i.Phase != "authorized" || i.Revision < 1 || !safeLabel.MatchString(i.ID) || !safeLabel.MatchString(i.RunID) || lease == nil || lease.Root() != i.Workspace || strings.ContainsAny(i.Workspace, "\r\n") || cfg.SessionID != "" || len(cfg.Env) != 0 || cfg.OnStart != nil || cfg.OnActivity != nil || cfg.Executable != "" || cfg.WorkDir != "" || cfg.Timeout < time.Second || cfg.Timeout > 30*time.Minute || cfg.Message == "" || len(cfg.Message) > 32768 || strings.ContainsRune(cfg.Message, 0) || !safeLabel.MatchString(cfg.Agent) || cfg.Model == "" || strings.HasPrefix(cfg.Model, "-") || strings.ContainsAny(cfg.Model, "\x00\r\n") || len(cfg.Model) > 256 {
		return out, errors.New("offline launcher: unsupported invocation")
	}
	max := cfg.MaxOutputBytes
	if max == 0 {
		max = 8 << 20
	}
	if max < 1 || max > 8<<20 {
		return out, errors.New("offline launcher: invalid output limit")
	}
	cp, err := workspace.VerifyCheckpoint(ctx, lease, i.RunID, i.ID, i.CheckpointCommit)
	if err != nil || cp.Ref != i.CheckpointRef {
		return out, errors.New("offline launcher: checkpoint not verified")
	}
	workers, err := l.runtime.Inventory(ctx)
	if err != nil || len(workers) != 0 {
		return out, errors.New("offline launcher: runtime not confirmed idle")
	}
	stage := l.StagePath(i.ID)
	log.Printf("launch: profile=worker intent=%s stage=%s agent=%s", i.ID, stage, cfg.Agent)
	if err := l.rejectReadOnlyOwnedStage(ctx, stage, i.ID); err != nil {
		return out, err
	}
	if err := l.effects.ExpectEffect(ctx, i.ID, "staging", stage, i.CheckpointCommit); err != nil {
		return out, err
	}
	// A failed or timed-out external operation may have completed remotely.
	// Keep the incident durable even when the invocation context is canceled.
	// Deterministic failures after a confirmed exited/inactive worker are
	// contained: their diagnostic output is preserved and the pipeline settles
	// the intent aborted instead of blocking later slots in the shared DB.
	defer func() {
		if err == nil || contained {
			return
		}
		qctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err = errors.Join(err, l.effects.QuarantineEffect(qctx, i.ID, "launch_uncertain"))
	}()
	recovery.Transition(ctx, "before.export")
	if _, err := startTree.Export(ctx, lease, i.RunID, i.ID, i.CheckpointCommit, stage, l.limits); err != nil {
		return out, err
	}
	recovery.Transition(ctx, "after.export")
	if err := l.effects.ObserveEffect(ctx, i.ID, "staging", stage, i.CheckpointCommit); err != nil {
		return out, err
	}
	if l.image == OpenCodeM2ImageID {
		if err := VerifyOpenCodeStage(stage); err != nil {
			return out, err
		}
	}
	var m2Network, m2Relay, m2Env string
	if l.m2 != nil {
		token, authorizeErr := l.authorizeM2(i, cfg)
		if authorizeErr != nil {
			return out, authorizeErr
		}
		defer func() {
			if contained && err != nil {
				if cleanupErr := l.completeContainedM2(ctx, i, m2Network, m2Relay); cleanupErr != nil {
					contained = false
					err = errors.Join(err, cleanupErr)
				}
			} else {
				err = errors.Join(err, l.completeM2(ctx, i, m2Network, m2Relay, err))
			}
			if err != nil {
				out = opencode.Outcome{}
			}
		}()
		m2Network, m2Relay, m2Env, err = l.prepareM2(ctx, i, cfg, token)
		if err != nil {
			return out, err
		}
	}
	// No --rm: the container identity and stage survive until reconciliation.
	name := "vibe-" + filepath.Base(stage)
	if err := l.effects.ExpectEffect(ctx, i.ID, "container", name, l.image); err != nil {
		return out, err
	}
	// Every isolation flag derives from workerPolicy; verifySandbox attests
	// the same policy from inspect. Keep them linked when changing either.
	// The worker never overrides the image entrypoint (no --entrypoint flag):
	// the command after the image becomes Config.Cmd, attested by CmdPrefix.
	harnessKind := HarnessOpenCode
	if l.m2 != nil {
		harnessKind = l.m2.workerHarness()
	}
	// The worker reaches the relay by its DNS name on the internal network;
	// the returned relayID is a container identity, never a hostname.
	relayHost := ""
	if l.m2 != nil {
		_, relayHost = m2Names(i.ID)
	}
	tail, err := WorkerTail(harnessKind, cfg, relayHost, "VIBE_RELAY_TOKEN")
	if err != nil {
		return out, err
	}
	head := []string{"create", "--name=vibe-" + filepath.Base(stage), "--pull=never", "--restart=" + workerPolicy.Restart, "--network=" + workerPolicy.NetNone, "--cap-drop=" + strings.Join(workerPolicy.CapDrop, ","), "--security-opt=" + workerPolicy.NoNewPriv, "--read-only", "--image-volume=ignore", "--http-proxy=false", "--no-healthcheck", "--systemd=false", "--pid=" + workerPolicy.PidMode, "--ipc=" + workerPolicy.IpcMode, "--uts=" + workerPolicy.UtsMode, "--log-driver=k8s-file", "--log-opt=max-size=10mb", "--memory=1g", "--memory-swap=1g", "--cpus=1", "--pids-limit=128", "--timeout=" + strconv.FormatInt(int64((cfg.Timeout+time.Second-1)/time.Second), 10), "--tmpfs=/tmp:rw,nosuid,nodev,size=128m", "--workdir=/workspace", "--env=HOME=/tmp", "--env=XDG_CONFIG_HOME=/tmp/config", "--env=XDG_DATA_HOME=/tmp/data", "--env=XDG_CACHE_HOME=/tmp/cache", "--env=OPENCODE_DISABLE_MODELS_FETCH=true", "--label=io.vibe.managed=1", "--label=io.vibe.intent=" + i.ID, "--label=io.vibe.run=" + i.RunID, "--label=io.vibe.workspace=" + i.Workspace, "--label=io.vibe.stage=" + stage, "--volume=" + stage + ":/workspace:rw", l.image}
	args, err := l.translateVolumes(append(head, tail...))
	if err != nil {
		return out, err
	}
	if l.m2 != nil {
		args[slices.Index(args, "--network="+workerPolicy.NetNone)] = "--network=" + m2Network
		at := slices.Index(args, l.image)
		insert := []string{"--env-file=/dev/fd/3"}
		if harnessKind == HarnessOpenCode {
			insert = append([]string{"--env=OPENCODE_DISABLE_PROJECT_CONFIG=true"}, insert...)
		}
		args = slices.Insert(args, at, insert...)
	}
	if err := l.effects.ExpectEffect(ctx, i.ID, "runtime", "create:"+name, l.image); err != nil {
		return out, err
	}
	recovery.Transition(ctx, "before.create")
	var raw []byte
	if l.m2 != nil {
		raw, err = l.runtime.commandWithEnvFile(ctx, m2Env, args...)
	} else {
		raw, err = l.runtime.command(ctx, args...)
	}
	if err != nil {
		return out, err
	}
	recovery.Transition(ctx, "after.create")
	cid := strings.TrimSpace(string(raw))
	if !fullID.MatchString(cid) {
		return out, errors.New("offline launcher: invalid create identity")
	}
	if err := l.effects.ObserveEffect(ctx, i.ID, "runtime", "create:"+name, cid); err != nil {
		return out, err
	}
	if err := l.effects.ObserveEffect(ctx, i.ID, "container", name, cid); err != nil {
		return out, err
	}
	w := recovery.Worker{ID: cid, IntentID: i.ID, RunID: i.RunID, Workspace: i.Workspace}
	c, err := l.runtime.inspect(ctx, cid)
	if err != nil {
		return out, err
	}
	actual, err := c.worker()
	wantStage, labelErr := l.guestPath(stage)
	if labelErr != nil {
		return out, labelErr
	}
	if err != nil || actual != w || !l.labelMatches(wantStage, c.Config.Labels["io.vibe.stage"]) || (c.State.Status != "created" && c.State.Status != "configured") {
		return out, errors.New("offline launcher: unexpected created container")
	}
	active, err := c.active()
	if err != nil || active {
		return out, errors.New("offline launcher: created container active")
	}
	if err := l.verifySandbox(ctx, cid, stage, m2Network); err != nil {
		return out, err
	}
	l.attest("worker", i.ID, cid)
	// Best effort stop even if the attach context expired. Failure never clears
	// the intent. A remote request may still be in flight; discovery must handle it.
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		if stopErr := l.runtime.Stop(cleanup, w); stopErr != nil {
			err = errors.Join(err, stopErr)
		}
		if err != nil {
			out = opencode.Outcome{}
		}
	}()
	runCtx, cancel := context.WithTimeout(ctx, cfg.Timeout+5*time.Second)
	defer cancel()
	// The attached start uses the same global prefix as every other command,
	// so a dedicated graphroot/runroot cannot be bypassed at launch time.
	cmd := l.runtime.execCommand(runCtx, "start", "--attach", cid)
	stdout := boundedCapture{limit: int(max)}
	stderr := boundedCapture{limit: opencode.StderrCap}
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := l.effects.ExpectEffect(ctx, i.ID, "runtime", "start:"+cid, cid); err != nil {
		return out, err
	}
	if l.m2 != nil {
		recovery.Transition(ctx, "before.m2.worker.start")
	}
	recovery.Transition(ctx, "before.start")
	if err := cmd.Run(); err != nil {
		attachErr := fmt.Errorf("offline launcher: attach failed%s%s%s%s: %w", diagnostic(stderr.buf.String()), stdoutTail(stdout.buf.String()), l.relayDiagnostic(ctx, m2Relay), l.configEnvState(ctx, cid), err)
		// A non-zero attach exit can be a deterministic worker failure (for
		// example a policy/budget denial) rather than an uncertain runtime.
		// Contain it only after independently proving the same worker
		// container is exited and inactive; otherwise preserve uncertainty.
		if l.confirmedTerminatedWorker(ctx, cid, w, wantStage) && !stdout.overflow && !stderr.overflow {
			// The worker container did start and is now confirmed terminated;
			// record the start effect observation so recovery has no leftover
			// expected runtime effect blocking contained abort settlement.
			if obsErr := l.effects.ObserveEffect(ctx, i.ID, "runtime", "start:"+cid, cid); obsErr != nil {
				return out, errors.Join(attachErr, obsErr)
			}
			if outErr := l.preserveContainedOutput(ctx, i, stdout.buf.Bytes()); outErr != nil {
				return out, errors.Join(attachErr, outErr)
			}
			contained = true
			return out, ContainedFailure(attachErr)
		}
		return out, attachErr
	}
	recovery.Transition(ctx, "after.start")
	if l.m2 != nil {
		recovery.Transition(ctx, "after.m2.worker.start")
	}
	if err := l.effects.ObserveEffect(ctx, i.ID, "runtime", "start:"+cid, cid); err != nil {
		return out, err
	}
	if err := runCtx.Err(); err != nil {
		return out, err
	}
	if stdout.overflow || stderr.overflow {
		return out, errors.New("offline launcher: output limit")
	}
	recovery.Transition(ctx, "before.termination")
	c, err = l.runtime.inspect(ctx, cid)
	if err != nil {
		return out, err
	}
	actual, err = c.worker()
	if err != nil || actual != w || c.State.Status != "exited" || !l.labelMatches(wantStage, c.Config.Labels["io.vibe.stage"]) {
		return out, errors.New("offline launcher: terminal identity uncertain")
	}
	active, err = c.active()
	if err != nil || active {
		return out, errors.New("offline launcher: writer remains active")
	}
	exit, err := l.runtime.command(ctx, "inspect", "--format", "{{.State.ExitCode}}", cid)
	if err != nil || strings.TrimSpace(string(exit)) != "0" {
		return out, errors.New("offline launcher: exit not confirmed successful")
	}
	recovery.Transition(ctx, "after.termination")
	// From here the worker is confirmed exited, inactive and exit 0. Any
	// validation failure is contained rather than remote uncertainty.
	contained = true
	result, parseErr := ParseWorkerStream(harnessKind, stdout.buf.Bytes(), max)
	validStream := parseErr == nil && result.MalformedLines == 0 && result.SessionID != "" && oneWorkerSession(harnessKind, stdout.buf.Bytes(), result.SessionID)
	if !validStream {
		if err := l.preserveContainedOutput(ctx, i, stdout.buf.Bytes()); err != nil {
			contained = false
			return out, err
		}
		failure := invalidStreamFailure(result, parseErr, stderr.buf.String())
		var incomplete *opencode.RunFailure
		if errors.As(parseErr, &incomplete) && incomplete.TerminalReason == "length" &&
			result.MalformedLines == 0 && len(result.Errors) == 0 && result.SessionID != "" &&
			oneWorkerSession(harnessKind, stdout.buf.Bytes(), result.SessionID) {
			failure = errors.Join(ErrWorkerLength, failure)
		}
		return out, ContainedFailure(failure)
	}
	digest := sha256.Sum256(stdout.buf.Bytes())
	hash := hex.EncodeToString(digest[:])
	path := l.OutputPath(i.ID)
	if err := l.effects.ExpectEffect(ctx, i.ID, "output", path, hash); err != nil {
		contained = false
		return out, err
	}
	recovery.Transition(ctx, "before.output")
	if err := persistOutput(path, stdout.buf.Bytes()); err != nil {
		contained = false
		return out, err
	}
	recovery.Transition(ctx, "after.output")
	if err := l.effects.ObserveEffect(ctx, i.ID, "output", path, hash); err != nil {
		contained = false
		return out, err
	}
	return opencode.Outcome{SessionID: result.SessionID, Result: result, OutputHash: hash}, nil
}

// invalidStreamFailure names the precise confirmed exit-0 stream outcome and
// keeps the bounded, secret-free stderr diagnostic so callers and policy logs
// do not have to classify a generic "invalid event stream" wrapper.
func invalidStreamFailure(result opencode.Result, parseErr error, stderr string) error {
	last := result.TerminalReason
	if last == "" {
		last = "none"
	}
	msg := fmt.Sprintf("offline launcher: invalid event stream: exit 0 with last step %s", last)
	if parseErr != nil {
		msg += ": " + parseErr.Error()
	} else if result.SessionID == "" {
		msg += ": missing session id"
	} else if result.MalformedLines != 0 {
		msg += fmt.Sprintf(": malformed=%d", result.MalformedLines)
	} else {
		msg += ": multiple or unknown session"
	}
	msg += diagnostic(stderr)
	return errors.New(msg)
}

// confirmedTerminatedWorker proves the exact container exited and is inactive.
// It is used only to contain failures whose external runtime effects are settled.
func (l *OfflineLauncher) confirmedTerminatedWorker(ctx context.Context, cid string, w recovery.Worker, wantStage string) bool {
	checkCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()
	c, err := l.runtime.inspect(checkCtx, cid)
	if err != nil {
		return false
	}
	actual, err := c.worker()
	if err != nil || actual != w || c.State.Status != "exited" || !l.labelMatches(wantStage, c.Config.Labels["io.vibe.stage"]) {
		return false
	}
	active, err := c.active()
	return err == nil && !active
}

// preserveContainedOutput persists raw worker stdout as an observed output
// effect for diagnostics before a deterministic failure is settled aborted.
func (l *OfflineLauncher) preserveContainedOutput(ctx context.Context, i recovery.Intent, raw []byte) error {
	digest := sha256.Sum256(raw)
	hash := hex.EncodeToString(digest[:])
	path := l.OutputPath(i.ID)
	if err := l.effects.ExpectEffect(ctx, i.ID, "output", path, hash); err != nil {
		return err
	}
	recovery.Transition(ctx, "before.output")
	if err := persistOutput(path, raw); err != nil {
		return err
	}
	recovery.Transition(ctx, "after.output")
	return l.effects.ObserveEffect(ctx, i.ID, "output", path, hash)
}

// The deterministic path is expected in SQLite before creation. A crash can
// leave a partial file there; recovery must inspect it, never overwrite it.
func persistOutput(path string, raw []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	n, writeErr := f.Write(raw)
	if n != len(raw) && writeErr == nil {
		writeErr = io.ErrShortWrite
	}
	if writeErr == nil {
		writeErr = f.Sync()
	}
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return err
	}
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	return errors.Join(dir.Sync(), dir.Close())
}

// Capture drains excess bytes without retaining them; runtime duration bounds
// the drain. No untrusted stderr is copied into the trusted error log.
type boundedCapture struct {
	buf      bytes.Buffer
	limit    int
	overflow bool
}

func (b *boundedCapture) Write(p []byte) (int, error) {
	n := len(p)
	remaining := b.limit - b.buf.Len()
	if n > remaining {
		b.overflow = true
		p = p[:remaining]
	}
	_, err := b.buf.Write(p)
	return n, err
}

// Verify the explicit bind and basic isolation before starting. Runtime and
// image configuration remain trusted; this is not an independent OCI audit.
func (l *OfflineLauncher) verifySandbox(ctx context.Context, cid, stage, network string) error {
	if err := l.verifySandboxMode(ctx, cid, stage, stage, network, true, ""); err != nil {
		return fmt.Errorf("worker verify: %w", err)
	}
	return nil
}

// verifySandboxMode attests the sandbox with an explicit workspace bind mode.
// bindRW=true is the writer profile; bindRW=false with a role label is the
// isolated read-only X/R profile.
func (l *OfflineLauncher) verifySandboxMode(ctx context.Context, cid, stage, canonical, network string, bindRW bool, role string) error {
	if !fullID.MatchString(cid) {
		return errors.New("offline launcher: sandbox identity missing")
	}
	raw, err := l.runtime.command(ctx, "container", "inspect", cid)
	if err != nil {
		return err
	}
	var records []struct {
		ID     string `json:"Id"`
		Image  string
		Config *struct {
			Entrypoint []string
			Cmd        []string
			Labels     map[string]string
			Env        []string
		}
		Mounts []struct {
			Type, Source, Destination string
			RW                        *bool
		}
		HostConfig *struct {
			NetworkMode                string
			CapAdd                     []string
			CapDrop                    []string
			SecurityOpt                []string
			RestartPolicy              *struct{ Name string }
			PidMode                    string
			IpcMode                    string
			UtsMode                    string
			PublishAllPorts            *bool
			PortBindings               map[string]json.RawMessage
			ReadonlyRootfs, Privileged *bool
		}
		NetworkSettings struct {
			Networks map[string]json.RawMessage
		}
	}
	if err := json.Unmarshal(raw, &records); err != nil || len(records) != 1 {
		return errors.New("offline launcher: sandbox inspect invalid")
	}
	c := records[0]
	if network == "" {
		network = workerPolicy.NetNone
	}
	// Identity: full ID match and exactly the pinned image (normalized).
	wantImage := normalizeImageID(l.image)
	gotImage := normalizeImageID(c.Image)
	// M2 profile: exactly the single named internal network (libkrun
	// Podman reports bridge as the mode even then — verified live).
	// Non-M2 profile: exactly the isolated "none" network.
	networkValid := (network == workerPolicy.NetNone && c.HostConfig != nil && c.HostConfig.NetworkMode == workerPolicy.NetNone && len(c.NetworkSettings.Networks) == 1 && c.NetworkSettings.Networks[workerPolicy.NetNone] != nil) || (network != workerPolicy.NetNone && len(c.NetworkSettings.Networks) == 1 && c.NetworkSettings.Networks[network] != nil)
	if c.ID != cid || gotImage != wantImage || !fullID.MatchString(gotImage) || c.HostConfig == nil || !networkValid {
		return errors.New("offline launcher: sandbox configuration mismatch")
	}
	// Privilege confinement, explicitly present.
	if c.HostConfig.ReadonlyRootfs == nil || !*c.HostConfig.ReadonlyRootfs || c.HostConfig.Privileged == nil || *c.HostConfig.Privileged {
		return errors.New("offline launcher: sandbox privilege mismatch")
	}
	// Capabilities and security options, from workerPolicy. As with the
	// relay, Podman expands --cap-drop=ALL to the explicit post-drain
	// default list at inspect time, so attestation asserts the drained
	// outcome (no additions, full default set dropped).
	if len(c.HostConfig.CapAdd) != 0 || !drainedCapsEqual(c.HostConfig.CapDrop) {
		return errors.New("offline launcher: sandbox capabilities mismatch")
	}
	if !slices.Contains(c.HostConfig.SecurityOpt, workerPolicy.NoNewPriv) {
		return errors.New("offline launcher: sandbox security options mismatch")
	}
	// Restart policy, from workerPolicy.
	if c.HostConfig.RestartPolicy == nil || c.HostConfig.RestartPolicy.Name != workerPolicy.Restart {
		return errors.New("offline launcher: sandbox restart policy mismatch")
	}

	// Private namespaces: pid must equal the pinned policy; ipc must equal
	// the pinned policy ("shareable" on libkrun, proved per-container-private
	// by the cross-container /dev/shm probe — "host"/"container:*"/"ns:*"
	// are still refused). UTS is requested as "private" but libkrun Podman
	// demonstrably drops the explicit flag from recorded HostConfig (both
	// relay and worker inspect as UtsMode-absent on 2026-11-30), while a
	// shared UTS would be reported and is refused here.
	if c.HostConfig.PidMode != workerPolicy.PidMode || (c.HostConfig.IpcMode != workerPolicy.IpcMode && c.HostConfig.IpcMode != "shareable") || (c.HostConfig.UtsMode != "" && c.HostConfig.UtsMode != workerPolicy.UtsMode) {
		return errors.New("offline launcher: sandbox namespaces mismatch")
	}
	// No published ports, explicitly.
	if c.HostConfig.PublishAllPorts == nil || *c.HostConfig.PublishAllPorts || len(c.HostConfig.PortBindings) != 0 {
		return errors.New("offline launcher: sandbox ports mismatch")
	}
	// M2 profile: pin the environment that isolates OpenCode from global and
	// project configuration. The worker HOME and XDG roots are the empty
	// tmpfs, project config is disabled, and no alternate config source is
	// injected. A missing or replaced value refuses execution.
	if l.m2 != nil {
		if err := attestWorkerEnv(c.Config.Env, l.m2.workerHarness()); err != nil {
			return err
		}
	}
	// Image default entrypoint: the worker create never passes --entrypoint,
	// so the relay entrypoint must never appear here. Podman inspect does not
	// distinguish an image default from an override, so the exact image
	// default is pinned by the image digest above; a missing Config or Cmd
	// refuses execution instead of passing permissively.
	if c.Config == nil || slices.Equal(c.Config.Entrypoint, m2RelayPolicy.Entrypoint) {
		return errors.New("offline launcher: sandbox entrypoint mismatch")
	}
	wantCmd := workerPolicy.CmdPrefix
	if l.m2 != nil && l.m2.workerHarness() == HarnessFreeHand {
		wantCmd = freeHandCmdPrefix
	}
	if len(c.Config.Cmd) == 0 || c.Config.Cmd[0] != wantCmd {
		return errors.New("offline launcher: sandbox command mismatch")
	}
	// Exactly one bind: stage->/workspace (rw). Extra mounts, including a
	// second bind, are refused: the agent must see only the staged
	// workspace. Tmpfs mounts are deliberately NOT attested here: libkrun
	// Podman does not report them in inspect Mounts, so requiring one would
	// refuse every live worker. The /tmp tmpfs remains a create-time flag.
	bind := 0
	for _, m := range c.Mounts {
		if m.Type != "bind" {
			continue
		}
		wantSource, err := l.guestPath(stage)
		if err != nil {
			return err
		}
		if m.Source != wantSource || m.Destination != "/workspace" || m.RW == nil || *m.RW != bindRW {
			return fmt.Errorf("offline launcher: unexpected mount %s: source=%s want=%s rw=%v wantRW=%v role=%q cmd=%v", cid, m.Source, wantSource, m.RW != nil && *m.RW, bindRW, c.Config.Labels["io.vibe.role"], c.Config.Cmd)
		}
		bind++
	}
	if bind != 1 {
		return errors.New("offline launcher: expected workspace mount missing or duplicated")
	}
	if role != "" && (c.Config == nil || c.Config.Labels["io.vibe.role"] != role) {
		return errors.New("offline launcher: sandbox role mismatch")
	}
	return nil
}

// workerEnvRequired is the environment that keeps OpenCode away from host and
// project configuration sources in the M2 worker.
var workerEnvCommon = []string{
	"HOME=/tmp",
	"XDG_CONFIG_HOME=/tmp/config",
	"XDG_DATA_HOME=/tmp/data",
	"XDG_CACHE_HOME=/tmp/cache",
}

var workerEnvOpenCode = []string{
	"OPENCODE_DISABLE_MODELS_FETCH=true",
	"OPENCODE_DISABLE_PROJECT_CONFIG=true",
}

// freeHandCmdPrefix is the first container argument of the FreeHand worker
// (the image entrypoint is freehand); OpenCode's is workerPolicy.CmdPrefix.
const freeHandCmdPrefix = "-p"

// workerEnvForbidden are alternate configuration entry points that must never
// be present in an admitted worker.
var workerEnvForbidden = []string{
	"OPENCODE_CONFIG=",
	"OPENCODE_CONFIG_DIR=",
	"OPENCODE_PERMISSION=",
}

// attestWorkerEnv proves the worker environment pins the empty HOME/XDG and
// disables project configuration, and that no alternate config source exists.
func attestWorkerEnv(env []string, kind WorkerHarness) error {
	present := make(map[string]bool, len(env))
	for _, entry := range env {
		present[entry] = true
		for _, forbidden := range workerEnvForbidden {
			if strings.HasPrefix(entry, forbidden) {
				return errors.New("offline launcher: worker configuration source injected")
			}
		}
	}
	required := workerEnvCommon
	if kind == HarnessFreeHand {
		hasToken := false
		for entry := range present {
			if strings.HasPrefix(entry, "VIBE_RELAY_TOKEN=") {
				hasToken = true
			}
		}
		if !hasToken {
			return errors.New("offline launcher: worker environment mismatch")
		}
	} else {
		required = append(append([]string{}, workerEnvCommon...), workerEnvOpenCode...)
	}
	for _, want := range required {
		if !present[want] {
			return errors.New("offline launcher: worker environment mismatch")
		}
	}
	return nil
}

// The shared parser tolerates some malformed or unrelated records. For this
// launcher require all nonempty records to belong to the same invocation.
func oneSession(data []byte, session string) bool {
	for _, line := range bytes.Split(data, []byte{'\n'}) {
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) == 0 {
			continue
		}
		if trimmed[0] != '{' {
			// OpenCode writes colored diagnostics (for example an auto-rejected
			// permission notice) before or between JSON events. Only ANSI
			// diagnostic lines are noise; arbitrary plain output is malformed.
			if bytes.ContainsRune(trimmed, '\x1b') {
				continue
			}
			return false
		}
		var ev opencode.RunEvent
		if err := json.Unmarshal(trimmed, &ev); err != nil || ev.SessionID != session || ev.Type == "" {
			return false
		}
	}
	return true
}

// rejectReadOnlyOwnedStage refuses a worker launch whose stage is already
// attested by an isolated read-only profile. One stage belongs to one profile;
// a silent mount mismatch would otherwise hide an intent-ownership collision.
func (l *OfflineLauncher) rejectReadOnlyOwnedStage(ctx context.Context, stage, intentID string) error {
	want, err := l.guestPath(stage)
	if err != nil {
		return err
	}
	raw, err := l.runtime.command(ctx, "container", "inspect", "vibe-"+filepath.Base(stage))
	if err != nil {
		return nil
	}
	var records []struct {
		Config *struct{ Labels map[string]string }
	}
	if json.Unmarshal(raw, &records) != nil || len(records) != 1 || records[0].Config == nil {
		return nil
	}
	role := records[0].Config.Labels["io.vibe.role"]
	if role != "plan" && role != "review" {
		return nil
	}
	return fmt.Errorf("offline launcher: intent already used by a read-only profile (role=%s stage=%s intent=%s want_intent=%s)", role, want, records[0].Config.Labels["io.vibe.intent"], intentID)
}

// oneWorkerSession enforces one engine session per attempt for both stream
// shapes: OpenCode repeats sessionID on every line, FreeHand emits a single
// typed session object whose id is the identity.
func oneWorkerSession(kind WorkerHarness, raw []byte, session string) bool {
	if kind != HarnessFreeHand {
		return oneSession(raw, session)
	}
	count := 0
	seen := map[string]bool{}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "{") {
			continue
		}
		var ev struct {
			Type string `json:"type"`
			ID   string `json:"id"`
		}
		if json.Unmarshal([]byte(line), &ev) != nil || ev.Type != "session" || ev.ID == "" {
			continue
		}
		count++
		seen[ev.ID] = true
	}
	return count == 1 && seen[session]
}
