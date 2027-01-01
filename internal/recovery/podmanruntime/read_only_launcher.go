package podmanruntime

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
)

// ReadOnlyRole identifies the isolated agent that owns a read-only container.
// The container is labeled with the role so audit can prove X and R were not
// writer sessions.
type ReadOnlyRole string

const (
	ReadOnlyPlanner  ReadOnlyRole = "plan"
	ReadOnlyReviewer ReadOnlyRole = "review"
)

// readOnlyAgents is the closed set of OpenCode agents admitted for X/R. Both
// use OpenCode's read-only "plan" agent; the role label distinguishes them.
var readOnlyAgents = map[string]bool{"plan": true}

// readOnlyCreateArgs builds the `podman create` arguments for an isolated
// read-only agent. The workspace bind is read-only and the role is labeled;
// everything else derives from workerPolicy and matches verifySandboxMode.
func readOnlyCreateArgs(image, name, stage, canonical, network, role string, timeout time.Duration, intentID, runID, workspace string, cfg opencode.RunConfig) []string {
	args := []string{"create", "--name=" + name, "--pull=never", "--restart=" + workerPolicy.Restart, "--network=" + network, "--cap-drop=" + strings.Join(workerPolicy.CapDrop, ","), "--security-opt=" + workerPolicy.NoNewPriv, "--read-only", "--http-proxy=false", "--no-healthcheck", "--systemd=false", "--pid=" + workerPolicy.PidMode, "--ipc=" + workerPolicy.IpcMode, "--uts=" + workerPolicy.UtsMode, "--log-driver=k8s-file", "--log-opt=max-size=10mb", "--memory=1g", "--memory-swap=1g", "--cpus=1", "--pids-limit=128", "--timeout=" + strconv.FormatInt(int64((timeout+time.Second-1)/time.Second), 10), "--tmpfs=/tmp:rw,nosuid,nodev,size=128m", "--workdir=/workspace", "--env=HOME=/tmp", "--env=XDG_CONFIG_HOME=/tmp/config", "--env=XDG_DATA_HOME=/tmp/data", "--env=XDG_CACHE_HOME=/tmp/cache", "--env=OPENCODE_DISABLE_MODELS_FETCH=true", "--env=OPENCODE_DISABLE_PROJECT_CONFIG=true", "--env-file=/dev/fd/3", "--label=io.vibe.managed=1", "--label=io.vibe.role=" + role, "--label=io.vibe.intent=" + intentID, "--label=io.vibe.run=" + runID, "--label=io.vibe.workspace=" + workspace, "--label=io.vibe.stage=" + canonical, "--volume=" + stage + ":/workspace:ro", image, "--pure", "--print-logs", "run", "--format", "json", "--agent", cfg.Agent, "--model", cfg.Model}
	if m2LowReasoningVariant(cfg.Model) {
		args = append(args, "--variant", "low")
	}
	return append(args, "--dir", "/workspace", "--title", "vibe", "--", cfg.Message)
}

// LaunchReadOnly runs one isolated read-only agent (X or R) with provider
// access through the M2 relay. It never takes a lease or checkpoint: the stage
// is a pre-exported read-only snapshot. The grant is revoked and the relay
// removed on every path; the internal network is retained as evidence exactly
// like the worker profile.
func (l *OfflineLauncher) LaunchReadOnly(ctx context.Context, i recovery.Intent, role ReadOnlyRole, stage string, cfg opencode.RunConfig) (out opencode.Outcome, err error) {
	contained := false
	if l.m2 == nil || !safeLabel.MatchString(i.ID) || !safeLabel.MatchString(i.RunID) || i.Workspace == "" {
		return out, errors.New("read-only launcher: unsupported intent")
	}
	if role != ReadOnlyPlanner && role != ReadOnlyReviewer {
		return out, errors.New("read-only launcher: unsupported role")
	}
	if !readOnlyAgents[cfg.Agent] || cfg.Model == "" || cfg.Message == "" || len(cfg.Message) > 32768 || strings.ContainsRune(cfg.Message, 0) || cfg.Timeout < time.Second || cfg.Timeout > 30*time.Minute || cfg.SessionID != "" || len(cfg.Env) != 0 || cfg.Executable != "" || cfg.WorkDir != "" || cfg.OnStart != nil || cfg.OnActivity != nil {
		return out, errors.New("read-only launcher: unsupported invocation")
	}
	if !filepath.IsAbs(stage) || filepath.Clean(stage) != stage {
		return out, errors.New("read-only launcher: noncanonical stage")
	}
	resolved, err := filepath.EvalSymlinks(stage)
	if err != nil || resolved != stage {
		return out, errors.New("read-only launcher: stage unavailable")
	}
	max := cfg.MaxOutputBytes
	if max == 0 {
		max = 8 << 20
	}
	if max < 1 || max > 8<<20 {
		return out, errors.New("read-only launcher: invalid output limit")
	}
	token, err := l.authorizeM2Role(i, cfg, cfg.Agent)
	if err != nil {
		return out, err
	}
	network, relayID, envFile, err := l.prepareM2For(ctx, i, cfg, token, "deny")
	if err != nil {
		return out, err
	}
	defer func() {
		if contained && err != nil {
			if cleanupErr := l.completeContainedM2(ctx, i, network, relayID); cleanupErr != nil {
				contained = false
				err = errors.Join(err, cleanupErr)
			}
		} else {
			err = errors.Join(err, l.completeM2(ctx, i, network, relayID, err))
		}
		if err != nil {
			out = opencode.Outcome{}
		}
	}()
	// The canonical container identity is derived from the stage only; the role
	// travels in the label so the journaled container effect matches discovery.
	name := "vibe-" + filepath.Base(stage)
	if err := l.effects.ExpectEffect(ctx, i.ID, "container", name, l.image); err != nil {
		return out, err
	}
	_, relayName := m2Names(i.ID)
	if err := l.probeGateway(ctx, network, relayName); err != nil {
		return out, err
	}
	canonical := l.StagePath(i.ID)
	log.Printf("launch: profile=readonly role=%s intent=%s stage=%s canonical=%s agent=%s", role, i.ID, stage, canonical, cfg.Agent)
	args, err := l.translateVolumes(readOnlyCreateArgs(l.image, name, stage, canonical, network, string(role), cfg.Timeout, i.ID, i.RunID, i.Workspace, cfg))
	if err != nil {
		return out, err
	}
	recovery.Transition(ctx, "before.readonly.create")
	raw, err := l.runtime.commandWithEnvFile(ctx, envFile, args...)
	if err != nil {
		return out, err
	}
	recovery.Transition(ctx, "after.readonly.create")
	cid := strings.TrimSpace(string(raw))
	if !fullID.MatchString(cid) {
		return out, errors.New("read-only launcher: invalid create identity")
	}
	if err := l.effects.ObserveEffect(ctx, i.ID, "container", name, cid); err != nil {
		return out, err
	}
	if err := l.verifySandboxMode(ctx, cid, stage, canonical, network, false, string(role)); err != nil {
		err = fmt.Errorf("readonly verify: %w", err)
		return out, err
	}
	l.attest(string(role), i.ID, cid)
	runCtx, cancel := context.WithTimeout(ctx, cfg.Timeout+5*time.Second)
	defer cancel()
	cmd := l.runtime.execCommand(runCtx, "start", "--attach", cid)
	stdout := boundedCapture{limit: int(max)}
	stderr := boundedCapture{limit: opencode.StderrCap}
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return out, fmt.Errorf("read-only launcher: attach failed%s%s%s%s: %w", diagnostic(stderr.buf.String()), stdoutTail(stdout.buf.String()), l.relayDiagnostic(ctx, relayID), l.configEnvState(ctx, cid), err)
	}
	if err := runCtx.Err(); err != nil {
		return out, err
	}
	if stdout.overflow || stderr.overflow {
		return out, errors.New("read-only launcher: output limit")
	}
	c, err := l.runtime.inspect(ctx, cid)
	wantStage, labelErr := l.guestPath(canonical)
	if labelErr != nil {
		return out, labelErr
	}
	if err != nil || c.State.Status != "exited" || c.Config.Labels["io.vibe.role"] != string(role) || !l.labelMatches(wantStage, c.Config.Labels["io.vibe.stage"]) {
		return out, errors.New("read-only launcher: terminal identity uncertain")
	}
	if active, aerr := c.active(); aerr != nil || active {
		return out, errors.New("read-only launcher: agent remains active")
	}
	// The agent container is confirmed exited/inactive. Like the worker
	// launcher, a deterministic post-termination failure is contained: the
	// relay must be stopped and removed so its managed=relay container cannot
	// poison the dedicated-domain inventory for a later retry in this slot.
	contained = true
	exit, err := l.runtime.command(ctx, "inspect", "--format", "{{.State.ExitCode}}", cid)
	if err != nil || strings.TrimSpace(string(exit)) != "0" {
		return out, errors.New("read-only launcher: exit not confirmed successful")
	}
	result, err := opencode.ParseStream(bytes.NewReader(stdout.buf.Bytes()), max)
	if cause := readOnlyStreamCause(stdout.buf.Bytes(), result, err); cause != "" {
		return out, fmt.Errorf("read-only launcher: %w: %s", opencode.ErrInvalidStream, cause)
	}
	digest := sha256.Sum256(stdout.buf.Bytes())
	hash := hex.EncodeToString(digest[:])
	if err := l.effects.ExpectEffect(ctx, i.ID, "output", l.OutputPath(i.ID), hash); err != nil {
		return out, err
	}
	if err := persistOutput(l.OutputPath(i.ID), stdout.buf.Bytes()); err != nil {
		return out, err
	}
	if err := l.effects.ObserveEffect(ctx, i.ID, "output", l.OutputPath(i.ID), hash); err != nil {
		return out, err
	}
	return opencode.Outcome{SessionID: result.SessionID, Result: result, OutputHash: hash}, nil
}

// stdoutTail exposes at most 200 bytes of a failed agent's stdout so the
// cause is diagnosable. It never includes configuration: the provider key and
// config content travel in the anonymous env file, not on stdout.
func stdoutTail(out string) string {
	out = strings.TrimSpace(out)
	if out == "" {
		return ""
	}
	if len(out) > 200 {
		out = out[:200]
	}
	return " stdout=" + out
}

// probeGateway runs the pinned relay in probe mode on the workload network. It
// proves the agent will reach the host gateway before any agent starts, and
// fails closed with the transport error when it cannot.
func (l *OfflineLauncher) probeGateway(ctx context.Context, network, relayName string) error {
	relay, err := l.guestPath(l.m2.relayBinary)
	if err != nil {
		return err
	}
	// Same tuple and ordering as the relay: primary egress network first, the
	// internal workload network second. The probe therefore attests the route
	// the relay will actually use.
	args := []string{"run", "--rm", "--network=podman," + network, "--entrypoint=/relay",
		"--env=VIBE_GATEWAY_PORT=" + strconv.Itoa(l.m2.port), "--env=VIBE_RELAY_PROBE=1",
		"--env=VIBE_PROBE_RELAY=" + relayName,
		"--volume=" + relay + ":/relay:ro", l.image}
	if _, err := l.runtime.command(ctx, args...); err != nil {
		return fmt.Errorf("read-only launcher: gateway unreachable from the guest: %w", err)
	}
	return nil
}

// relayDiagnostic returns a bounded relay log tail so a failed agent attach
// names its transport cause. The relay holds no secrets: it carries only the
// caller's headers and the upstream error.
func (l *OfflineLauncher) relayDiagnostic(ctx context.Context, relayID string) string {
	if relayID == "" {
		return ""
	}
	raw, err := l.runtime.command(ctx, "logs", "--tail", "20", relayID)
	if err != nil || len(raw) == 0 {
		return ""
	}
	out := strings.TrimSpace(string(raw))
	if i := strings.Index(out, "OPENCODE_CONFIG_CONTENT="); i >= 0 {
		out = out[:i]
	}
	if len(out) > 300 {
		out = out[:300]
	}
	return " relay=" + strings.Join(strings.Fields(out), " ")
}

// configEnvState reports whether the ephemeral provider config reached the
// container. It never prints the value.
func (l *OfflineLauncher) configEnvState(ctx context.Context, cid string) string {
	raw, err := l.runtime.command(ctx, "container", "inspect", cid)
	if err != nil {
		return ""
	}
	if strings.Contains(string(raw), `"OPENCODE_CONFIG_CONTENT=`) {
		return " config_env=present"
	}
	return " config_env=absent"
}

// Only fixed labels may leave the launcher. Never infer length from token usage.
func readOnlyStreamCause(raw []byte, result opencode.Result, err error) string {
	var failure *opencode.RunFailure
	switch {
	case result.MalformedLines != 0 || result.SessionID == "" || !oneSession(raw, result.SessionID):
		return "invalid framing or session"
	case len(result.Errors) > 0:
		return "agent error"
	case err == nil:
		return ""
	case errors.As(err, &failure) && failure.TerminalReason == "length":
		return "length"
	default:
		return "incomplete"
	}
}
