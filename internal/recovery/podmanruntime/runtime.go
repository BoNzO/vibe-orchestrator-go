// Package podmanruntime inventories a dedicated, trusted Podman connection.
package podmanruntime

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
)

// Runtime requires an exclusive rootless Podman domain with all launchers and
// external restart mechanisms disabled. It never removes containers or volumes.
type Runtime struct {
	effects            EffectLedger
	binary, connection string
	machine            string
	storage            StorageConfig
	timeout            time.Duration
}

var _ recovery.Runtime = (*Runtime)(nil)
var fullID = regexp.MustCompile(`^[0-9a-f]{64}$`)

// StorageConfig pins a dedicated local Podman graphroot and runroot. Both are
// empty for the machine/default domain; a guest that must not share the
// operational domain sets both to private, non-overlapping directories.
type StorageConfig struct {
	Root    string
	RunRoot string
}

// Empty reports whether no custom storage domain is configured.
func (s StorageConfig) Empty() bool { return s.Root == "" && s.RunRoot == "" }

// Validate enforces the dedicated-storage contract: both paths or neither,
// absolute canonical private directories, non-overlapping, and only for a
// local connection. The directories must already exist: the runtime never
// creates Podman storage roots.
func (s StorageConfig) Validate(connection string) error {
	if s.Empty() {
		return nil
	}
	if s.Root == "" || s.RunRoot == "" {
		return errors.New("podman recovery: storage root and runroot must both be set")
	}
	if connection != "" {
		return errors.New("podman recovery: custom storage requires a local connection")
	}
	for _, dir := range []string{s.Root, s.RunRoot} {
		if !filepath.IsAbs(dir) || filepath.Clean(dir) != dir {
			return errors.New("podman recovery: storage path must be absolute and canonical")
		}
		resolved, err := filepath.EvalSymlinks(dir)
		if err != nil || resolved != dir {
			return errors.New("podman recovery: storage path must be canonical")
		}
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
			return errors.New("podman recovery: storage path must be a private directory")
		}
	}
	if within(s.Root, s.RunRoot) || within(s.RunRoot, s.Root) {
		return errors.New("podman recovery: storage root and runroot overlap")
	}
	return nil
}

// within reports whether child is parent or lives below it.
func within(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

// New pins an absolute trusted CLI and a named connection (empty for local Linux).
func New(binary, connection string, timeout time.Duration) (*Runtime, error) {
	return NewWithStorage(binary, connection, StorageConfig{}, timeout)
}

// NewWithStorage pins a trusted CLI plus an optional dedicated local storage
// domain. The storage flags are applied to every Podman command, including the
// launcher's `start --attach`, so no operation can fall back to the default
// operational graphroot.
func NewWithStorage(binary, connection string, storage StorageConfig, timeout time.Duration) (*Runtime, error) {
	if !filepath.IsAbs(binary) || filepath.Clean(binary) != binary || strings.HasPrefix(connection, "-") || strings.TrimSpace(connection) != connection || timeout < 3*time.Second || timeout > 5*time.Minute {
		return nil, errors.New("podman recovery: invalid configuration")
	}
	if err := storage.Validate(connection); err != nil {
		return nil, err
	}
	return &Runtime{binary: binary, connection: connection, storage: storage, timeout: timeout}, nil
}

// commandPrefix is the single source of truth for the global Podman flags.
// Every command, including the attached launcher start, must go through it.
func (r *Runtime) commandPrefix() []string {
	prefix := []string{"--remote=false"}
	if r.connection != "" {
		prefix = []string{"--connection", r.connection}
	}
	if r.storage.Root != "" {
		prefix = append(prefix, "--root", r.storage.Root, "--runroot", r.storage.RunRoot)
	}
	return prefix
}

// execCommand builds an invocation with the global prefix already applied.
func (r *Runtime) execCommand(ctx context.Context, args ...string) *exec.Cmd {
	argv := append(r.commandPrefix(), args...)
	if r.machine != "" {
		remote := append([]string{"/usr/bin/podman"}, argv...)
		for i, arg := range remote {
			remote[i] = "'" + strings.ReplaceAll(arg, "'", "'\"'\"'") + "'"
		}
		argv = []string{"machine", "ssh", r.machine, "--", strings.Join(remote, " ")}
	}
	cmd := exec.CommandContext(ctx, r.binary, argv...)
	cmd.WaitDelay = time.Second
	return cmd
}

// limitedBuffer bounds command output without exposing inspect data or stderr.
type limitedBuffer struct{ buf bytes.Buffer }

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if len(p) > (8<<20)-b.buf.Len() {
		return 0, errors.New("podman recovery: output limit")
	}
	return b.buf.Write(p)
}

func (r *Runtime) command(ctx context.Context, args ...string) ([]byte, error) {
	return r.runCommand(ctx, nil, args...)
}

// commandWithEnvFile passes the temporary worker token through an inherited
// descriptor. The token never appears in Podman arguments or an on-disk file.
func (r *Runtime) commandWithEnvFile(ctx context.Context, content string, args ...string) ([]byte, error) {
	if len(content) > 8192 || strings.Count(content, "\n") != 1 || !strings.HasSuffix(content, "\n") || strings.ContainsAny(content, "\r\x00") {
		return nil, errors.New("podman recovery: invalid ephemeral configuration")
	}
	switch {
	case strings.HasPrefix(content, "OPENCODE_CONFIG_CONTENT="):
	case strings.HasPrefix(content, "VIBE_RELAY_TOKEN="):
		// The FreeHand worker takes the relay token by env name; the value
		// must stay a single safe token, never a multi-line blob.
		token := strings.TrimSuffix(strings.TrimPrefix(content, "VIBE_RELAY_TOKEN="), "\n")
		if token == "" || strings.ContainsAny(token, " \t\"'") {
			return nil, errors.New("podman recovery: invalid ephemeral configuration")
		}
	default:
		return nil, errors.New("podman recovery: invalid ephemeral configuration")
	}
	// The podman CLI in machine mode runs inside the VM, so --env-file must
	// name a guest path. The file is created privately in the guest, used for
	// the single create, and removed immediately; a local runtime uses a 0600
	// host temp file.
	path, cleanup, err := r.ephemeralConfig(content)
	if err != nil {
		return nil, err
	}
	defer cleanup()
	replaced := make([]string, len(args))
	for i, a := range args {
		if strings.HasPrefix(a, "--env-file=") {
			replaced[i] = "--env-file=" + path
			continue
		}
		replaced[i] = a
	}
	return r.runCommand(ctx, nil, replaced...)
}

// ephemeralConfig stores one config file readable by the podman that will
// consume it and returns its path plus a cleanup function.
func (r *Runtime) ephemeralConfig(content string) (string, func(), error) {
	if r.machine == "" {
		file, err := os.CreateTemp("", "vibe-env-*")
		if err != nil {
			return "", nil, errors.New("podman recovery: ephemeral configuration unavailable")
		}
		path := file.Name()
		cleanup := func() { _ = os.Remove(path) }
		if _, err := file.WriteString(content); err != nil {
			_ = file.Close()
			cleanup()
			return "", nil, errors.New("podman recovery: anonymous configuration write failed")
		}
		if err := file.Close(); err != nil {
			cleanup()
			return "", nil, errors.New("podman recovery: anonymous configuration close failed")
		}
		return path, cleanup, nil
	}
	path := "/tmp/vibe-env-" + strconv.FormatInt(time.Now().UnixNano(), 36)
	script := "umask 077; cat > '" + path + "'"
	cmd := exec.CommandContext(context.Background(), r.binary, "machine", "ssh", r.machine, "--", "sh", "-c", script)
	cmd.Stdin = strings.NewReader(content)
	cmd.WaitDelay = time.Second
	if err := cmd.Run(); err != nil {
		return "", nil, errors.New("podman recovery: ephemeral configuration unavailable")
	}
	cleanup := func() {
		rm := exec.Command(r.binary, "machine", "ssh", r.machine, "--", "rm", "-f", path)
		_ = rm.Run()
	}
	return path, cleanup, nil
}

func (r *Runtime) runCommand(ctx context.Context, files []*os.File, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	cmd := r.execCommand(ctx, args...)
	cmd.ExtraFiles = files
	var out, stderr limitedBuffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		// A command killed by the caller's deadline is a cancellation, not an
		// opaque process failure: report the context timeout it actually hit.
		if cerr := ctx.Err(); cerr != nil {
			return nil, cerr
		}
		return nil, fmt.Errorf("podman recovery: %s command failed%s: %w", args[0], diagnostic(stderr.buf.String()), err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(stderr.buf.String()) != "" {
		return nil, errors.New("podman recovery: unexpected diagnostic output")
	}
	return out.buf.Bytes(), nil
}

type inspection struct {
	ID    string `json:"Id"`
	Pod   *string
	State *struct {
		Status                      string
		Running, Paused, Restarting *bool
		Pid                         *int
	}
	Config *struct {
		Labels     map[string]string
		Entrypoint []string
		Cmd        []string
	}
	HostConfig *struct {
		RestartPolicy   *struct{ Name *string }
		CapAdd          []string
		CapDrop         []string
		SecurityOpt     []string
		PidsLimit       int64
		Memory          int64
		MemorySwap      int64
		NanoCpus        int64
		Privileged      *bool
		ReadonlyRootfs  *bool
		PublishAllPorts *bool
		PortBindings    map[string]json.RawMessage
		NetworkMode     *string
		PidMode         *string
		IpcMode         *string
		UtsMode         *string
	}
	NetworkSettings *struct {
		Networks map[string]json.RawMessage
	}
}

func (r *Runtime) inspect(ctx context.Context, id string) (inspection, error) {
	var c inspection
	if !fullID.MatchString(id) {
		return c, errors.New("podman recovery: invalid container ID")
	}
	raw, err := r.command(ctx, "container", "inspect", id)
	if err != nil {
		return c, err
	}
	var list []inspection
	if err := json.Unmarshal(raw, &list); err != nil || len(list) != 1 {
		return c, errors.New("podman recovery: invalid inspect response")
	}
	c = list[0]
	if c.ID != id || c.Pod == nil || *c.Pod != "" || c.State == nil || c.State.Running == nil || c.State.Paused == nil || c.State.Restarting == nil || c.State.Pid == nil || c.Config == nil || c.HostConfig == nil || c.HostConfig.RestartPolicy == nil || c.HostConfig.RestartPolicy.Name == nil {
		return c, errors.New("podman recovery: incomplete identity or unsupported pod")
	}
	return c, nil
}

func (c inspection) worker() (recovery.Worker, error) {
	l := c.Config.Labels
	w := recovery.Worker{ID: c.ID, IntentID: l["io.vibe.intent"], RunID: l["io.vibe.run"], Workspace: l["io.vibe.workspace"]}
	if l["io.vibe.managed"] != "1" || strings.TrimSpace(w.IntentID) == "" || strings.TrimSpace(w.RunID) == "" || !filepath.IsAbs(w.Workspace) || filepath.Clean(w.Workspace) != w.Workspace {
		return w, errors.New("podman recovery: unknown container in dedicated domain")
	}
	return w, nil
}

func (c inspection) active() (bool, error) {
	s := c.State
	policy := *c.HostConfig.RestartPolicy.Name
	switch policy {
	case "no", "", "always", "unless-stopped", "on-failure":
	default:
		return false, errors.New("podman recovery: unknown restart policy")
	}
	switch s.Status {
	case "running":
		if !*s.Running || *s.Paused || *s.Restarting || *s.Pid <= 0 {
			break
		}
		return true, nil
	case "paused":
		if !*s.Paused || *s.Restarting || *s.Pid <= 0 {
			break
		}
		return true, nil
	case "created", "configured", "exited", "stopped":
		if *s.Running || *s.Paused || *s.Restarting || *s.Pid != 0 {
			break
		}
		return policy != "no" && policy != "", nil
	}
	return false, errors.New("podman recovery: uncertain container state")
}

func (r *Runtime) requireRootless(ctx context.Context) error {
	raw, err := r.command(ctx, "info", "--format", "{{.Host.Security.Rootless}}")
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(raw)) != "true" {
		return errors.New("podman recovery: rootless runtime not confirmed")
	}
	return nil
}

// requireStorage proves the runtime is rootless and, when a dedicated storage
// domain is pinned, that Podman actually uses the requested graphroot/runroot.
// A mismatch (or a rootful daemon) fails closed instead of silently acting on
// the operational domain.
func (r *Runtime) requireStorage(ctx context.Context) error {
	if r.storage.Root == "" {
		return r.requireRootless(ctx)
	}
	raw, err := r.command(ctx, "info", "--format", "{{.Store.GraphRoot}}|{{.Store.RunRoot}}|{{.Host.Security.Rootless}}")
	if err != nil {
		return err
	}
	parts := strings.Split(strings.TrimSpace(string(raw)), "|")
	if len(parts) != 3 {
		return errors.New("podman recovery: storage attestation invalid")
	}
	graph, run, rootless := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), strings.TrimSpace(parts[2])
	if filepath.Clean(graph) != r.storage.Root || filepath.Clean(run) != r.storage.RunRoot || rootless != "true" {
		return errors.New("podman recovery: storage attestation mismatch")
	}
	return nil
}

// Inventory lists all containers, not just running or labeled ones. Unknown
// containers block recovery rather than being ignored in this dedicated domain.
func (r *Runtime) Inventory(ctx context.Context) ([]recovery.Worker, error) {
	if err := r.requireStorage(ctx); err != nil {
		return nil, err
	}
	raw, err := r.command(ctx, "ps", "--all", "--quiet", "--no-trunc", "--sync")
	if err != nil {
		return nil, err
	}
	ids := strings.Fields(string(raw))
	seen := make(map[string]bool, len(ids))
	workers := make([]recovery.Worker, 0, len(ids))
	for _, id := range ids {
		if seen[id] {
			return nil, errors.New("podman recovery: duplicate container")
		}
		seen[id] = true
		c, err := r.inspect(ctx, id)
		if err != nil {
			return nil, err
		}
		w, err := c.worker()
		if err != nil {
			return nil, err
		}
		active, err := c.active()
		if err != nil {
			return nil, err
		}
		if active {
			workers = append(workers, w)
		}
	}
	return workers, nil
}

// Stop rechecks immutable identity, disables automatic restart, and stops a
// live container. Stop's grace timeout is followed by Podman's forced kill.
// A fresh inspect must confirm inactivity; callers must inventory again.
func (r *Runtime) Stop(ctx context.Context, w recovery.Worker) error {
	if err := r.requireStorage(ctx); err != nil {
		return err
	}
	c, err := r.inspect(ctx, w.ID)
	if err != nil {
		return err
	}
	actual, err := c.worker()
	if err != nil {
		return err
	}
	if actual != w {
		return errors.New("podman recovery: worker identity mismatch")
	}
	if _, err := c.active(); err != nil {
		return err
	}
	if p := *c.HostConfig.RestartPolicy.Name; p != "no" && p != "" {
		if _, err := r.mutate(ctx, w, "update", "update", "--restart=no", w.ID); err != nil {
			return err
		}
	}
	if c.State.Status == "paused" {
		if _, err := r.mutate(ctx, w, "unpause", "unpause", w.ID); err != nil {
			return err
		}
	}
	if c.State.Status == "running" || c.State.Status == "paused" {
		if _, err := r.mutate(ctx, w, "stop", "stop", "--time", "2", w.ID); err != nil {
			return err
		}
	}
	c, err = r.inspect(ctx, w.ID)
	if err != nil {
		return err
	}
	actual, err = c.worker()
	if err != nil {
		return err
	}
	if actual != w {
		return errors.New("podman recovery: worker identity changed")
	}
	active, err := c.active()
	if err != nil {
		return err
	}
	if active {
		return errors.New("podman recovery: writer still active or restartable")
	}
	return nil
}

// WithLedger binds mutating runtime operations to a durable execution journal.
// Unbound runtimes remain usable for inspection, but cannot mutate containers.
func (r *Runtime) WithLedger(e EffectLedger) *Runtime {
	bound := *r
	bound.effects = e
	return &bound
}

func (r *Runtime) mutate(ctx context.Context, w recovery.Worker, operation string, args ...string) (out []byte, err error) {
	if r.effects == nil {
		return nil, errors.New("podman: mutating operation requires durable ledger")
	}
	resource := operation + ":" + w.ID
	if err := r.effects.ExpectEffect(ctx, w.IntentID, "runtime", resource, w.ID); err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			qctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			err = errors.Join(err, r.effects.QuarantineEffect(qctx, w.IntentID, "runtime_uncertain"))
		}
	}()
	recovery.Transition(ctx, "before.runtime."+operation)
	out, err = r.command(ctx, args...)
	if err != nil {
		return nil, err
	}
	recovery.Transition(ctx, "after.runtime."+operation)
	identity, identityErr := mutationIdentity(ctx, operation, w.ID, out, r.networkIdentity)
	if identityErr != nil {
		return nil, identityErr
	}
	if err = r.effects.ObserveEffect(ctx, w.IntentID, "runtime", resource, identity); err != nil {
		return nil, err
	}
	return out, nil
}

// diagnostic returns a bounded, secret-free tail of a failed command's stderr.
// Ephemeral provider configuration is truncated before it can reach the error.
func diagnostic(stderr string) string {
	if i := strings.Index(stderr, "OPENCODE_CONFIG_CONTENT="); i >= 0 {
		stderr = stderr[:i]
	}
	stderr = strings.Join(strings.Fields(stderr), " ")
	if len(stderr) > 200 {
		stderr = stderr[:200]
	}
	if stderr == "" {
		return ""
	}
	return ": " + stderr
}
