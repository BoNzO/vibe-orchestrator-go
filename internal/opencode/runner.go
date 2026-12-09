package opencode

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

// StderrCap bounds the captured stderr tail used for diagnostics.
const StderrCap = 32 * 1024

// drainGracePeriod bounds the stdout drain after the child has exited: a
// grandchild holding the pipe open must delay the verdict, never hang it.
const drainGracePeriod = 2 * time.Second

// RunConfig bounds one non-interactive agent invocation.
type RunConfig struct {
	Executable string
	Agent      string
	Model      string
	WorkDir    string
	// SessionID resumes an OpenCode session; empty starts a new one.
	SessionID string
	// Message is the short argv message, usually pointing at a prompt file.
	Message string
	Timeout time.Duration
	// MaxOutputBytes caps stdout; 0 means DefaultMaxOutputBytes.
	MaxOutputBytes int64
	// Env is the allowlisted child environment (see FilterEnv).
	Env []string
	// CLIVersion is recorded on the attempt for drift detection.
	CLIVersion string
	// OnStart observes the child PID in tests.
	OnStart func(pid int)
	// OnActivity receives every decoded tool call, text chunk, step
	// boundary and session error as the stream arrives, for live
	// dashboards. It runs on the parser goroutine: implementations
	// must be non-blocking and thread-safe, and redact before storing.
	OnActivity func(Activity)
}

// Outcome is the audited result of one CLI invocation.
type Outcome struct {
	PID        int
	SessionID  string
	ExitCode   int
	TimedOut   bool
	Cancelled  bool
	Result     Result
	CLIVersion string
	OutputHash string
	StderrTail string
	// TerminationVerified proves the whole process group is gone after the
	// kill seams; callers must not claim a durable outcome without it.
	TerminationVerified bool
}

// buildArgs renders the exact CLI contract: fixed flags first, then the
// prompt message last. Any drift here breaks every agent call, so the
// shape is pinned by TestBuildArgsContract.
func buildArgs(cfg RunConfig) []string {
	args := []string{"run", "--format", "json", "--agent", cfg.Agent}
	if cfg.Model != "" {
		args = append(args, "--model", cfg.Model)
	}
	if cfg.WorkDir != "" {
		args = append(args, "--dir", cfg.WorkDir)
	}
	if cfg.SessionID != "" {
		args = append(args, "--session", cfg.SessionID)
	}
	return append(args, cfg.Message)
}

// Run spawns the CLI with argv (never a shell), streams stdout through
// the tolerant parser, and kills the whole process group on timeout or
// cancellation. A nonzero exit, an output-cap breach or a stream without
// a terminal step_finish("stop") is an error, never a result.
func Run(ctx context.Context, cfg RunConfig) (Outcome, error) {
	var out Outcome
	if err := cfg.validate(); err != nil {
		return out, err
	}
	maxBytes := cfg.MaxOutputBytes
	if maxBytes <= 0 {
		maxBytes = DefaultMaxOutputBytes
	}
	deadlineCtx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()

	args := buildArgs(cfg)

	cmd := exec.CommandContext(deadlineCtx, cfg.Executable, args...)
	setGroupAttr(cmd)
	// On cancellation the whole process group goes down, not just the
	// direct child: tool grandchildren must not outlive the run.
	cmd.Cancel = func() error { return killTree(cmd) }
	// Bound the internal stderr copy: a grandchild holding stderr open
	// must not block Wait forever. Stdout is drained explicitly below.
	cmd.WaitDelay = drainGracePeriod
	cmd.Env = cfg.Env
	if cfg.WorkDir != "" {
		cmd.Dir = cfg.WorkDir
	}
	// An explicit os.Pipe (not StdoutPipe): Wait must not close the read
	// side while the parser goroutine is still draining it.
	pr, pw, err := os.Pipe()
	if err != nil {
		return out, fmt.Errorf("opencode: pipe: %w", err)
	}
	cmd.Stdout = pw
	var stderr limitedBuffer
	stderr.max = StderrCap
	cmd.Stderr = &stderr

	hasher := sha256.New()
	if err := cmd.Start(); err != nil {
		_ = pr.Close()
		_ = pw.Close()
		return out, fmt.Errorf("opencode: start: %w", err)
	}
	out.PID = cmd.Process.Pid
	// The child keeps its own copy; closing ours delivers EOF on exit.
	_ = pw.Close()
	if cfg.OnStart != nil {
		cfg.OnStart(cmd.Process.Pid)
	}
	parseDone := make(chan parseResult, 1)
	go func() {
		defer func() { _ = pr.Close() }()
		res, perr := ParseStreamWith(io.TeeReader(pr, hasher), maxBytes, cfg.OnActivity)
		parseDone <- parseResult{res: res, err: perr}
	}()

	waitErr := cmd.Wait()
	out.ExitCode = exitCode(cmd)
	out.StderrTail = stderr.String()
	out.CLIVersion = cfg.CLIVersion
	// On timeout or cancellation close our read side immediately: an
	// escaped grandchild must not delay the verdict. Otherwise give the
	// drain a grace period and then fail closed: a stream that cannot be
	// fully captured is not a result.
	var parsed parseResult
	if deadlineCtx.Err() == context.DeadlineExceeded || ctx.Err() != nil {
		_ = killTree(cmd)
		_ = pr.Close()
		parsed = <-parseDone
	} else {
		_ = killTree(cmd)
		var drained bool
		parsed, drained = waitParseDone(pr, parseDone, drainGracePeriod)
		if !drained {
			return out, fmt.Errorf("opencode: incomplete output: grandchild holding pipe")
		}
	}
	out.OutputHash = hex.EncodeToString(hasher.Sum(nil))
	out.Result = parsed.res
	out.SessionID = parsed.res.SessionID
	// Verified termination: the process group must be gone, not just reaped.
	out.TerminationVerified = !groupAlive(out.PID)
	if deadlineCtx.Err() == context.DeadlineExceeded {
		out.TimedOut = true
		_ = killTree(cmd)
		// The group can outlive the direct child until the last member is
		// reaped; verify the escalation instead of trusting the first probe.
		out.TerminationVerified = awaitGroupGone(out.PID, 2*time.Second)
		return out, fmt.Errorf("opencode: timeout after %s (exit %d): %s",
			cfg.Timeout, out.ExitCode, truncate(out.StderrTail, 500))
	}
	if ctx.Err() == context.Canceled {
		out.Cancelled = true
		_ = killTree(cmd)
		out.TerminationVerified = awaitGroupGone(out.PID, 2*time.Second)
		return out, fmt.Errorf("opencode: cancelled: %s", truncate(out.StderrTail, 500))
	}
	if waitErr != nil {
		return out, fmt.Errorf("opencode: exit %d: %s", out.ExitCode, truncate(out.StderrTail, 500))
	}
	if parsed.err != nil {
		return out, parsed.err
	}
	if out.SessionID == "" {
		return out, fmt.Errorf("opencode: no session id captured")
	}
	return out, nil
}

type parseResult struct {
	res Result
	err error
}

// waitParseDone waits for the parser, closing our read side after a grace
// period so an escaped grandchild cannot hang the verdict. It reports
// whether the drain completed; the buffered channel guarantees the parser
// goroutine never leaks.
func waitParseDone(pr *os.File, parseDone <-chan parseResult, timeout time.Duration) (parseResult, bool) {
	select {
	case res := <-parseDone:
		return res, true
	case <-time.After(timeout):
		_ = pr.Close()
		<-parseDone
		return parseResult{}, false
	}
}

// FuncRunner adapts a Run-like function to interface callers, so the
// orchestrator depends on a narrow interface and tests inject stubs.
type FuncRunner func(ctx context.Context, cfg RunConfig) (Outcome, error)

// Run implements the caller interface.
func (f FuncRunner) Run(ctx context.Context, cfg RunConfig) (Outcome, error) {
	return f(ctx, cfg)
}

func (c RunConfig) validate() error {
	if c.Executable == "" {
		return fmt.Errorf("opencode: empty executable")
	}
	if c.Agent == "" {
		return fmt.Errorf("opencode: empty agent")
	}
	if c.Message == "" {
		return fmt.Errorf("opencode: empty message")
	}
	if c.Timeout <= 0 {
		return fmt.Errorf("opencode: non-positive timeout")
	}
	if c.MaxOutputBytes < 0 {
		return fmt.Errorf("opencode: negative output cap")
	}
	if c.WorkDir != "" {
		fi, err := os.Stat(c.WorkDir)
		if err != nil || !fi.IsDir() {
			return fmt.Errorf("opencode: bad work dir %q", c.WorkDir)
		}
	}
	// Fail closed on the child environment: nil inherits the whole parent
	// process environment (secrets included), so an explicit allowlist
	// composition is required. See FilterEnv and BuildEnv.
	if len(c.Env) == 0 {
		return fmt.Errorf("opencode: empty child environment; pass FilterEnv output")
	}
	return nil
}

func exitCode(cmd *exec.Cmd) int {
	if cmd.ProcessState == nil {
		return -1
	}
	return cmd.ProcessState.ExitCode()
}

// limitedBuffer keeps the last max bytes for diagnostics.
type limitedBuffer struct {
	max int
	buf bytes.Buffer
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if _, err := b.buf.Write(p); err != nil {
		return 0, err
	}
	if b.max > 0 && b.buf.Len() > b.max {
		tail := append([]byte(nil), b.buf.Bytes()[b.buf.Len()-b.max:]...)
		b.buf.Reset()
		b.buf.Write(tail)
	}
	return len(p), nil
}

func (b *limitedBuffer) String() string {
	return b.buf.String()
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "…"
}

// awaitGroupGone polls the process group after an escalation kill. A single
// probe right after SIGKILL is not evidence: on Linux the group lingers until
// the last member is reaped. The bound keeps the flag honest - if the group
// is still alive when it expires, termination is not verified.
func awaitGroupGone(pid int, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for {
		if !groupAlive(pid) {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(10 * time.Millisecond)
	}
}
