package verification

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// RuntimeEffectLedger is the durable effect boundary used by the real Podman
// verification runtime. The ledger must record the expected runtime before the
// container is created and must quarantine an uncertain outcome.
type RuntimeEffectLedger interface {
	ExpectEffect(ctx context.Context, intentID, kind, resource, expected string) error
	ObserveEffect(ctx context.Context, intentID, kind, resource, identity string) error
	QuarantineEffect(ctx context.Context, intentID, code string) error
}

// PodmanCommand executes one bounded Podman command. Production uses the real
// exec adapter; tests inject a deterministic command boundary.
type PodmanCommand func(ctx context.Context, env []string, args ...string) (stdout, stderr []byte, exit int, err error)

var pinnedImage = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
var containerID = regexp.MustCompile(`^[0-9a-f]{64}$`)
var telemetryMu sync.Mutex

type runtimeTelemetry struct {
	AdmissionID          string         `json:"admission_id"`
	CheckID              string         `json:"check_id"`
	Phase                string         `json:"phase"`
	StartedUTC           string         `json:"started_utc,omitempty"`
	DeadlineUnix         int64          `json:"deadline_unix,omitempty"`
	TimeoutSeconds       float64        `json:"timeout_seconds,omitempty"`
	EffectiveDeadlineUTC string         `json:"effective_deadline_utc,omitempty"`
	IdentityPresent      bool           `json:"identity_present,omitempty"`
	DiagnosticStatus     string         `json:"diagnostic_status,omitempty"`
	FinishedUTC          string         `json:"finished_utc,omitempty"`
	DurationMS           int64          `json:"duration_ms"`
	ExitCode             int            `json:"exit_code"`
	Classification       string         `json:"classification"`
	ContainerStatus      string         `json:"container_status,omitempty"`
	Cleanup              string         `json:"cleanup,omitempty"`
	Resources            map[string]any `json:"resources,omitempty"`
	ErrorClass           string         `json:"error_class,omitempty"`
}

func (r *PodmanRuntime) recordTelemetry(doc runtimeTelemetry) {
	if r == nil || r.scratchRoot == "" {
		return
	}
	path := filepath.Join(r.scratchRoot, "verification-telemetry.jsonl")
	data, err := json.Marshal(doc)
	if err != nil {
		return
	}
	telemetryMu.Lock()
	defer telemetryMu.Unlock()
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	_, _ = f.Write(append(data, '\n'))
	_ = f.Close()
}

// PodmanRuntime executes verification checks in a disposable rootless container.
// It never runs a check on the host.
type PodmanRuntime struct {
	podman      string
	image       string
	ledger      RuntimeEffectLedger
	run         PodmanCommand
	scratchRoot string
	runtimePath func(string) (string, error)
	modules     string
}

// NewPodmanRuntime constructs the executable adapter. The image must be a
// locally pinned OCI identity; --pull=never prevents network resolution.
func NewPodmanRuntime(podman, image string, ledger RuntimeEffectLedger) (*PodmanRuntime, error) {
	if !filepath.IsAbs(podman) || filepath.Clean(podman) != podman || !pinnedImage.MatchString(image) || ledger == nil {
		return nil, fmt.Errorf("verification: invalid Podman runtime configuration")
	}
	run := func(ctx context.Context, env []string, args ...string) ([]byte, []byte, int, error) {
		return realPodmanCommand(ctx, podman, env, args...)
	}
	return &PodmanRuntime{podman: podman, image: image, ledger: ledger, run: run}, nil
}

// SetCommand injects the command boundary in internal tests only.
func (r *PodmanRuntime) setCommand(fn PodmanCommand) { r.run = fn }

// SetReadOnlyModules mounts a trusted dependency cache read-only into the
// verifier container. The directory must already exist on the host or guest.
func (r *PodmanRuntime) SetReadOnlyModules(dir string) error {
	if !filepath.IsAbs(dir) || filepath.Clean(dir) != dir {
		return fmt.Errorf("verification: invalid module cache path")
	}
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("verification: module cache unavailable")
	}
	r.modules = dir
	return nil
}

func (r *PodmanRuntime) Identity() string { return "podman:" + r.image }

func randomSuffix() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func (r *PodmanRuntime) Run(ctx context.Context, req RuntimeRequest) (RuntimeOutcome, error) {
	if r != nil && r.scratchRoot != "" {
		return r.runSnapshot(ctx, req)
	}
	return r.runCheck(ctx, req)
}

func (r *PodmanRuntime) runCheck(ctx context.Context, req RuntimeRequest) (RuntimeOutcome, error) {
	if r == nil || r.run == nil || r.ledger == nil || r.image == "" {
		return RuntimeOutcome{}, fmt.Errorf("verification: Podman runtime unavailable")
	}
	if req.Binding == "" {
		return RuntimeOutcome{}, fmt.Errorf("verification: verification binding is required")
	}
	if len(req.Command) == 0 || !filepath.IsAbs(req.WorkDir) || req.WorkDir == "" {
		return RuntimeOutcome{}, fmt.Errorf("verification: invalid verification request")
	}
	timeout := req.Timeout
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	maxOut := req.MaxOutputBytes
	if maxOut <= 0 {
		maxOut = 1 << 20
	}
	checkID := req.CheckID
	if checkID == "" {
		checkID = "verification"
	}
	started := time.Now()
	startedUTC := started.UTC().Format(time.RFC3339Nano)
	deadline := started.Add(timeout)
	if parent, ok := ctx.Deadline(); ok && parent.Before(deadline) {
		deadline = parent
	}
	deadlineUnix := deadline.Unix()
	deadlineUTC := deadline.UTC().Format(time.RFC3339Nano)
	resources := map[string]any{"cpus": 2, "memory": "3072m", "gomaxprocs": 2, "goflags": "-p=2", "go_cache": "tmpfs:1536m", "network": "none", "workdir": "read_only"}
	r.recordTelemetry(runtimeTelemetry{AdmissionID: req.Binding, CheckID: checkID, Phase: "started", StartedUTC: startedUTC, DeadlineUnix: deadlineUnix, TimeoutSeconds: timeout.Seconds(), EffectiveDeadlineUTC: deadlineUTC, ExitCode: -1, Classification: "started", Resources: resources})
	final := runtimeTelemetry{AdmissionID: req.Binding, CheckID: checkID, Phase: "completed", StartedUTC: startedUTC, DeadlineUnix: deadlineUnix, TimeoutSeconds: timeout.Seconds(), EffectiveDeadlineUTC: deadlineUTC, ExitCode: -1, Classification: "runtime_error", Resources: resources}
	defer func() {
		final.FinishedUTC = time.Now().UTC().Format(time.RFC3339Nano)
		final.DurationMS = time.Since(started).Milliseconds()
		r.recordTelemetry(final)
	}()
	suffix, err := randomSuffix()
	if err != nil {
		return RuntimeOutcome{}, err
	}
	name := "vibe-verify-" + suffix
	cidDir, err := os.MkdirTemp(r.scratchRoot, "vibe-verify-cid-*")
	if err != nil {
		return RuntimeOutcome{}, err
	}
	completed := false
	defer func() {
		if r.scratchRoot == "" || completed {
			_ = os.RemoveAll(cidDir)
		}
	}()
	cidPath := filepath.Join(cidDir, "cid")
	runtimeCID, runtimeWork, runtimeModules := cidPath, req.WorkDir, r.modules
	if r.runtimePath != nil {
		runtimeCID, err = r.runtimePath(cidPath)
		if err != nil {
			return RuntimeOutcome{}, err
		}
		runtimeWork, err = r.runtimePath(req.WorkDir)
		if err != nil {
			return RuntimeOutcome{}, err
		}
		if runtimeModules != "" {
			runtimeModules, err = r.runtimePath(runtimeModules)
			if err != nil {
				return RuntimeOutcome{}, err
			}
		}
	}
	resource := "verify:" + name
	if err := r.ledger.ExpectEffect(ctx, req.Binding, "runtime", resource, r.image); err != nil {
		return RuntimeOutcome{}, err
	}
	args := []string{
		"run", "--pull=never", "--entrypoint=", "--http-proxy=false", "--name", name, "--cidfile", runtimeCID,
		"--network=none", "--read-only", "--cap-drop=ALL", "--security-opt=no-new-privileges",
		"--pids-limit=256", "--memory=3072m", "--cpus=2",
		// Repository test suites may build and execute helper binaries under
		// /tmp (for example gote e2e); the sandbox remains networkless,
		// read-only, privilege-dropped and nosuid/nodev. 3072m accommodates
		// heavy pure-Go builds (modernc sqlite) plus the executable cache
		// tmpfs without cgroup OOM kills.
		"--tmpfs=/tmp:rw,size=256m,exec,nosuid,nodev",
		"--tmpfs=/go-cache:rw,size=1536m,exec,nosuid,nodev",
		"--env=HOME=/go-cache", "--env=TMPDIR=/go-cache",
		"--env=GOCACHE=/go-cache/go-build", "--env=GOPATH=/go-cache/go",
		"--env=GOMODCACHE=/go/pkg/mod", "--env=GOTOOLCHAIN=local",
		"--env=GOPROXY=off", "--env=GOSUMDB=off",
		"--env=GOMAXPROCS=2", "--env=GOFLAGS=-p=2",
		"-v", runtimeWork + ":/work:ro", "-w", "/work",
	}
	if runtimeModules != "" {
		args = append(args, "-v", runtimeModules+":/go/pkg/mod:ro")
	}
	args = append(args, r.image)
	args = append(args, req.Command...)
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	stdout, stderr, _, runErr := r.run(callCtx, req.Env, args...)
	timedOut := callCtx.Err() == context.DeadlineExceeded
	if runErr != nil || timedOut {
		if timedOut {
			final.Classification = "runtime_timeout"
			final.ErrorClass = "context_deadline_exceeded"
		} else {
			final.Classification = "runtime_error"
			final.ErrorClass = "podman_runtime_error"
		}
		if qerr := r.ledger.QuarantineEffect(context.WithoutCancel(ctx), req.Binding, "verification_runtime_uncertain"); qerr != nil {
			final.Classification = "quarantine_failed"
			return RuntimeOutcome{}, fmt.Errorf("verification: runtime uncertain and quarantine failed: %v: %w", runErr, qerr)
		}
		// A separate bounded read-only inspect records what can still be
		// established after the deadline. It never settles the timed-out check.
		final.IdentityPresent, final.DiagnosticStatus = r.diagnoseTimedOutContainer(ctx, cidPath)
		if runErr != nil {
			return RuntimeOutcome{}, fmt.Errorf("verification: Podman runtime: %w", runErr)
		}
		return RuntimeOutcome{}, fmt.Errorf("verification: runtime timed out")
	}
	if int64(len(stdout)) > maxOut {
		stdout = stdout[:maxOut]
	}
	if int64(len(stderr)) > maxOut {
		stderr = stderr[:maxOut]
	}
	identity, err := os.ReadFile(cidPath)
	if err != nil || !containerID.MatchString(strings.TrimSpace(string(identity))) {
		_ = r.ledger.QuarantineEffect(context.WithoutCancel(ctx), req.Binding, "verification_runtime_uncertain")
		return RuntimeOutcome{}, fmt.Errorf("verification: container identity unavailable")
	}
	id := strings.TrimSpace(string(identity))
	c, err := r.inspect(callCtx, id)
	if err != nil {
		_ = r.ledger.QuarantineEffect(context.WithoutCancel(ctx), req.Binding, "verification_runtime_uncertain")
		return RuntimeOutcome{}, err
	}
	final.ContainerStatus = c.State.Status
	final.ExitCode = c.State.ExitCode
	if (c.Image != r.image && c.Image != strings.TrimPrefix(r.image, "sha256:")) || c.State.Status != "exited" || c.HostConfig.NetworkMode != "none" || c.HostConfig.ReadonlyRootfs == nil || !*c.HostConfig.ReadonlyRootfs || c.HostConfig.Privileged == nil || *c.HostConfig.Privileged || c.HostConfig.RestartPolicy.Name == nil || *c.HostConfig.RestartPolicy.Name != "no" || !contains(c.HostConfig.SecurityOpt, "no-new-privileges") {
		_ = r.ledger.QuarantineEffect(context.WithoutCancel(ctx), req.Binding, "verification_runtime_uncertain")
		return RuntimeOutcome{}, fmt.Errorf("verification: container configuration did not match policy")
	}
	bound := false
	for _, m := range c.Mounts {
		if m.Destination == "/work" && m.Source == runtimeWork && !m.RW && m.Type == "bind" {
			bound = true
		}
	}
	if !bound {
		_ = r.ledger.QuarantineEffect(context.WithoutCancel(ctx), req.Binding, "verification_runtime_uncertain")
		return RuntimeOutcome{}, fmt.Errorf("verification: protected input mount missing")
	}
	if err := r.ledger.ObserveEffect(ctx, req.Binding, "runtime", resource, id); err != nil {
		final.Classification = "observe_failed"
		return RuntimeOutcome{}, err
	}
	// The verification container is disposable: once its immutable identity is
	// observed, remove it so a persistent campaign runtime domain retains only
	// journaled worker containers and stays auditable across slots. A failed
	// removal leaves the domain uncertain and fails closed.
	rmCtx, rmCancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer rmCancel()
	_, _, exit, rmErr := r.run(rmCtx, nil, "rm", "--force", id)
	if rmErr != nil || exit != 0 {
		final.Cleanup = "removal_failed"
		final.Classification = "cleanup_failed"
		_ = r.ledger.QuarantineEffect(context.WithoutCancel(ctx), req.Binding, "verification_runtime_uncertain")
		return RuntimeOutcome{}, fmt.Errorf("verification: disposable container removal failed")
	}
	final.Cleanup = "removed"
	if c.State.ExitCode == 0 {
		final.Classification = "passed"
	} else {
		final.Classification = "check_failed"
	}
	completed = true
	return RuntimeOutcome{ExitCode: c.State.ExitCode, Stdout: string(stdout), Stderr: string(stderr), TimedOut: false, OutputCapped: int64(len(stdout)) >= maxOut || int64(len(stderr)) >= maxOut}, nil
}

type containerInspect struct {
	ID    string `json:"Id"`
	Image string `json:"Image"`
	State struct {
		Status    string `json:"Status"`
		ExitCode  int    `json:"ExitCode"`
		OOMKilled bool   `json:"OOMKilled"`
	} `json:"State"`
	HostConfig struct {
		NetworkMode    string   `json:"NetworkMode"`
		ReadonlyRootfs *bool    `json:"ReadonlyRootfs"`
		Privileged     *bool    `json:"Privileged"`
		SecurityOpt    []string `json:"SecurityOpt"`
		RestartPolicy  struct {
			Name *string `json:"Name"`
		} `json:"RestartPolicy"`
	} `json:"HostConfig"`
	Mounts []struct {
		Type        string `json:"Type"`
		Source      string `json:"Source"`
		Destination string `json:"Destination"`
		RW          bool   `json:"RW"`
	} `json:"Mounts"`
}

func (r *PodmanRuntime) inspect(ctx context.Context, id string) (containerInspect, error) {
	var c containerInspect
	raw, _, _, err := r.run(ctx, nil, "container", "inspect", id)
	if err != nil {
		return c, fmt.Errorf("verification: container inspect: %w", err)
	}
	var list []containerInspect
	if err := json.Unmarshal(raw, &list); err != nil || len(list) != 1 || list[0].ID != id {
		return c, fmt.Errorf("verification: invalid container inspect")
	}
	return list[0], nil
}

// diagnoseTimedOutContainer is advisory evidence only. A written CID proves
// creation, while inspection after timeout cannot prove the check result.
func (r *PodmanRuntime) diagnoseTimedOutContainer(ctx context.Context, cidPath string) (bool, string) {
	raw, err := os.ReadFile(cidPath)
	if err != nil || !containerID.MatchString(strings.TrimSpace(string(raw))) {
		return false, "identity_unavailable"
	}
	id := strings.TrimSpace(string(raw))
	inspectCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	c, err := r.inspect(inspectCtx, id)
	if err != nil {
		return true, "inspect_unavailable"
	}
	if c.State.OOMKilled {
		return true, "oom_killed"
	}
	switch c.State.Status {
	case "running", "exited", "paused", "dead":
		return true, c.State.Status
	default:
		return true, "status_unknown"
	}
}

func contains(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

func realPodmanCommand(ctx context.Context, binary string, env []string, args ...string) ([]byte, []byte, int, error) {
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Env = env
	var out, errBuf cappedBuffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	err := cmd.Run()
	if ctx.Err() != nil {
		return out.Bytes(), errBuf.Bytes(), -1, ctx.Err()
	}
	if err != nil {
		var exitErr *exec.ExitError
		if ok := asExitError(err, &exitErr); ok {
			return out.Bytes(), errBuf.Bytes(), exitErr.ExitCode(), nil
		}
		return out.Bytes(), errBuf.Bytes(), -1, err
	}
	return out.Bytes(), errBuf.Bytes(), 0, nil
}

func asExitError(err error, target **exec.ExitError) bool {
	if e, ok := err.(*exec.ExitError); ok {
		*target = e
		return true
	}
	return false
}

type cappedBuffer struct {
	buf strings.Builder
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	const capBytes = 1 << 20
	remaining := capBytes - b.buf.Len()
	if remaining <= 0 {
		return len(p), nil
	}
	if len(p) > remaining {
		p = p[:remaining]
	}
	_, _ = b.buf.Write(p)
	return len(p), nil
}
func (b *cappedBuffer) Bytes() []byte { return []byte(b.buf.String()) }
