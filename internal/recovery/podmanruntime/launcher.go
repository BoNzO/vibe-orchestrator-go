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
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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
	runtime     *Runtime
	effects     EffectLedger
	root, image string
	limits      workspace.BaselineLimits
}

// EffectLedger persists expectations before external effects and records
// immutable identities only after observation.
type EffectLedger interface {
	ExpectEffect(context.Context, string, string, string, string) error
	ObserveEffect(context.Context, string, string, string, string) error
	QuarantineEffect(context.Context, string, string) error
}

var safeLabel = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)
var imageID = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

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
	if err := l.effects.ExpectEffect(ctx, i.ID, "staging", stage, i.CheckpointCommit); err != nil {
		return out, err
	}
	// A failed or timed-out external operation may have completed remotely.
	// Keep the incident durable even when the invocation context is canceled.
	defer func() {
		if err == nil {
			return
		}
		qctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err = errors.Join(err, l.effects.QuarantineEffect(qctx, i.ID, "launch_uncertain"))
	}()
	recovery.Transition(ctx, "before.export")
	if _, err := workspace.ExportBaseline(ctx, lease, i.CheckpointCommit, stage, l.limits); err != nil {
		return out, err
	}
	recovery.Transition(ctx, "after.export")
	if err := l.effects.ObserveEffect(ctx, i.ID, "staging", stage, i.CheckpointCommit); err != nil {
		return out, err
	}
	// No --rm: the container identity and stage survive until reconciliation.
	name := "vibe-" + filepath.Base(stage)
	if err := l.effects.ExpectEffect(ctx, i.ID, "container", name, l.image); err != nil {
		return out, err
	}
	args := []string{"create", "--name=vibe-" + filepath.Base(stage), "--pull=never", "--restart=no", "--network=none", "--cap-drop=ALL", "--security-opt=no-new-privileges", "--read-only", "--image-volume=ignore", "--http-proxy=false", "--no-healthcheck", "--systemd=false", "--pid=private", "--ipc=private", "--uts=private", "--log-driver=k8s-file", "--log-opt=max-size=10mb", "--memory=512m", "--memory-swap=512m", "--cpus=1", "--pids-limit=128", "--timeout=" + strconv.FormatInt(int64((cfg.Timeout+time.Second-1)/time.Second), 10), "--tmpfs=/tmp:rw,nosuid,nodev,size=128m", "--workdir=/workspace", "--env=HOME=/tmp", "--env=XDG_CONFIG_HOME=/tmp/config", "--env=XDG_DATA_HOME=/tmp/data", "--env=XDG_CACHE_HOME=/tmp/cache", "--env=OPENCODE_DISABLE_MODELS_FETCH=true", "--label=io.vibe.managed=1", "--label=io.vibe.intent=" + i.ID, "--label=io.vibe.run=" + i.RunID, "--label=io.vibe.workspace=" + i.Workspace, "--label=io.vibe.stage=" + stage, "--volume=" + stage + ":/workspace:rw", l.image, "--pure", "run", "--format", "json", "--agent", cfg.Agent, "--model", cfg.Model, "--dir", "/workspace", "--", cfg.Message}
	if err := l.effects.ExpectEffect(ctx, i.ID, "runtime", "create:"+name, l.image); err != nil {
		return out, err
	}
	recovery.Transition(ctx, "before.create")
	raw, err := l.runtime.command(ctx, args...)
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
	if err != nil || actual != w || c.Config.Labels["io.vibe.stage"] != stage || (c.State.Status != "created" && c.State.Status != "configured") {
		return out, errors.New("offline launcher: unexpected created container")
	}
	active, err := c.active()
	if err != nil || active {
		return out, errors.New("offline launcher: created container active")
	}
	if err := l.verifySandbox(ctx, cid, stage); err != nil {
		return out, err
	}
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
	prefix := []string{"--remote=false"}
	if l.runtime.connection != "" {
		prefix = []string{"--connection", l.runtime.connection}
	}
	cmd := exec.CommandContext(runCtx, l.runtime.binary, append(prefix, "start", "--attach", cid)...)
	cmd.WaitDelay = time.Second
	stdout := boundedCapture{limit: int(max)}
	stderr := boundedCapture{limit: opencode.StderrCap}
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := l.effects.ExpectEffect(ctx, i.ID, "runtime", "start:"+cid, cid); err != nil {
		return out, err
	}
	recovery.Transition(ctx, "before.start")
	if err := cmd.Run(); err != nil {
		return out, fmt.Errorf("offline launcher: attach failed: %w", err)
	}
	recovery.Transition(ctx, "after.start")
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
	if err != nil || actual != w || c.State.Status != "exited" || c.Config.Labels["io.vibe.stage"] != stage {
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
	result, err := opencode.ParseStream(bytes.NewReader(stdout.buf.Bytes()), max)
	if err != nil || result.MalformedLines != 0 || result.SessionID == "" || !oneSession(stdout.buf.Bytes(), result.SessionID) {
		return out, errors.New("offline launcher: invalid event stream")
	}
	digest := sha256.Sum256(stdout.buf.Bytes())
	hash := hex.EncodeToString(digest[:])
	path := l.OutputPath(i.ID)
	if err := l.effects.ExpectEffect(ctx, i.ID, "output", path, hash); err != nil {
		return out, err
	}
	recovery.Transition(ctx, "before.output")
	if err := persistOutput(path, stdout.buf.Bytes()); err != nil {
		return out, err
	}
	recovery.Transition(ctx, "after.output")
	if err := l.effects.ObserveEffect(ctx, i.ID, "output", path, hash); err != nil {
		return out, err
	}
	return opencode.Outcome{SessionID: result.SessionID, Result: result, OutputHash: hash}, nil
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
func (l *OfflineLauncher) verifySandbox(ctx context.Context, cid, stage string) error {
	raw, err := l.runtime.command(ctx, "container", "inspect", cid)
	if err != nil {
		return err
	}
	var records []struct {
		ID     string `json:"Id"`
		Image  string
		Mounts []struct {
			Type, Source, Destination string
			RW                        *bool
		}
		HostConfig *struct {
			NetworkMode                string
			ReadonlyRootfs, Privileged *bool
		}
	}
	if err := json.Unmarshal(raw, &records); err != nil || len(records) != 1 {
		return errors.New("offline launcher: sandbox inspect invalid")
	}
	c := records[0]
	if c.ID != cid || strings.TrimPrefix(c.Image, "sha256:") != strings.TrimPrefix(l.image, "sha256:") || c.HostConfig == nil || c.HostConfig.NetworkMode != "none" || c.HostConfig.ReadonlyRootfs == nil || !*c.HostConfig.ReadonlyRootfs || c.HostConfig.Privileged == nil || *c.HostConfig.Privileged {
		return errors.New("offline launcher: sandbox configuration mismatch")
	}
	count := 0
	for _, m := range c.Mounts {
		if m.Type == "tmpfs" && m.Destination == "/tmp" {
			continue
		}
		if m.Type != "bind" || m.Source != stage || m.Destination != "/workspace" || m.RW == nil || !*m.RW {
			return errors.New("offline launcher: unexpected mount")
		}
		count++
	}
	if count != 1 {
		return errors.New("offline launcher: expected workspace mount missing or duplicated")
	}
	return nil
}

// The shared parser tolerates some malformed or unrelated records. For this
// launcher require all nonempty records to belong to the same invocation.
func oneSession(data []byte, session string) bool {
	for _, line := range bytes.Split(data, []byte{'\n'}) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var ev opencode.RunEvent
		if err := json.Unmarshal(line, &ev); err != nil || ev.SessionID != session || ev.Type == "" {
			return false
		}
	}
	return true
}
