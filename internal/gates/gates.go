// Package gates runs independent quality gates and validates workspace
// diffs. Gates execute argv directly (never a shell) with timeouts and
// output caps; the developer's claimed files are checked against the real
// git worktree before any gate output can approve work.
package gates

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// DefaultStdoutCap bounds one gate's captured stdout.
const DefaultStdoutCap = 1 << 20

// DefaultStderrCap bounds one gate's captured stderr tail.
const DefaultStderrCap = 32 * 1024

// ExcerptCap bounds the redacted evidence tail stored per gate.
const ExcerptCap = 4 * 1024

// GateRequest bounds one gate invocation.
type GateRequest struct {
	Command []string
	WorkDir string
	Timeout time.Duration
	// MaxOutput caps captured stdout; 0 means DefaultStdoutCap.
	MaxOutput int64
	// Env is the filtered child environment. The runner rejects an empty
	// environment so gates never inherit secrets by accident; callers
	// compose it from an allowlist (see opencode.BuildEnv).
	Env []string
}

// GateOutcome is the audited result of one gate.
type GateOutcome struct {
	ExitCode     int
	Passed       bool
	TimedOut     bool
	OutputCapped bool
	OutputHash   string
	Excerpt      string
	StderrTail   string
}

// ValidateGateCommand rejects empty commands and empty arguments.
func ValidateGateCommand(cmd []string) error {
	if len(cmd) == 0 {
		return fmt.Errorf("gates: empty command")
	}
	for _, arg := range cmd {
		if arg == "" {
			return fmt.Errorf("gates: empty argument in %q", cmd)
		}
	}
	return nil
}

// ValidateMandatoryGateCommand requires the project check as the executable,
// matching the validated configuration contract.
func ValidateMandatoryGateCommand(cmd []string) error {
	if err := ValidateGateCommand(cmd); err != nil {
		return err
	}
	if len(cmd) != 1 || (cmd[0] != "./scripts/check" && cmd[0] != "scripts/check") {
		return fmt.Errorf("gates: mandatory gate must execute scripts/check without arguments")
	}
	return nil
}

var verificationOperand = regexp.MustCompile(`^(\.|\./\.\.\.|(\./)?[a-zA-Z0-9_][a-zA-Z0-9_.-]*(/[a-zA-Z0-9_][a-zA-Z0-9_.-]*)*(/\.\.\.)?)$`)
var testName = regexp.MustCompile(`^\^?[a-zA-Z_][a-zA-Z0-9_]*\$?$`)

// CheckVerificationAllowlist limits untrusted planner arguments. Tests and
// repository scripts execute project code, so runtime isolation remains
// mandatory even when the entire argument vector matches this grammar.
func CheckVerificationAllowlist(cmd []string) error {
	if err := ValidateGateCommand(cmd); err != nil {
		return err
	}
	if validVerification(cmd) {
		return nil
	}
	return fmt.Errorf("gates: command %q is not allowlisted for verification", cmd)
}

func validVerification(cmd []string) bool {
	tool, args := cmd[0], cmd[1:]
	switch tool {
	case "./scripts/check":
		return len(args) == 0
	case "gofmt":
	case "go":
		if len(args) == 0 {
			return false
		}
		tool, args = args[0], args[1:]
		switch tool {
		case "version":
			return len(args) == 0
		case "build", "list", "test", "vet":
		default:
			return false
		}
	default:
		return false
	}
	for len(args) > 0 {
		arg := args[0]
		args = args[1:]
		if verificationOperand.MatchString(arg) {
			continue
		}
		if tool == "gofmt" && (arg == "-l" || arg == "-d" || arg == "-s") {
			continue
		}
		if tool != "test" {
			return false
		}
		switch arg {
		case "-race", "-short", "-v", "-count=1":
		case "-count", "-run":
			if len(args) == 0 || (arg == "-count" && args[0] != "1") || (arg == "-run" && !testName.MatchString(args[0])) {
				return false
			}
			args = args[1:]
		default:
			return false
		}
	}
	return true
}

// shellMetacharacters are rejected in verification steps: splitting is
// whitespace-only and deterministic, never shell interpolation, so these
// would only ever reach the child as confusing literal arguments.
const shellMetacharacters = ";&|<>(){}!$`'\"\\*#?~="

// SplitVerification turns one verification string into argv with
// whitespace splitting only. Shell metacharacters and empty steps are
// rejected; the resulting argv must satisfy the allowlist separately.
func SplitVerification(step string) ([]string, error) {
	if strings.TrimSpace(step) == "" {
		return nil, fmt.Errorf("gates: empty verification step")
	}
	if strings.ContainsAny(step, "\r\n") {
		return nil, fmt.Errorf("gates: verification step contains a newline")
	}
	if strings.ContainsAny(step, shellMetacharacters) {
		for _, r := range step {
			if strings.ContainsRune(shellMetacharacters, r) {
				return nil, fmt.Errorf("gates: verification step contains shell metacharacter %q", r)
			}
		}
	}
	return strings.Fields(step), nil
}

// RunGate executes argv directly (never a shell) in WorkDir, streaming
// stdout through a bounded tail-hash sink. A nonzero exit is a gate
// failure, not an infrastructure error; only spawn and timeout handling
// problems return an error.
func RunGate(ctx context.Context, req GateRequest) (GateOutcome, error) {
	var out GateOutcome
	if err := ValidateGateCommand(req.Command); err != nil {
		return out, err
	}
	if req.WorkDir == "" {
		return out, fmt.Errorf("gates: empty work dir")
	}
	if fi, err := os.Stat(req.WorkDir); err != nil || !fi.IsDir() {
		return out, fmt.Errorf("gates: bad work dir %q", req.WorkDir)
	}
	if len(req.Env) == 0 {
		return out, fmt.Errorf("gates: empty child environment; pass a filtered allowlist, never inherit secrets")
	}
	timeout := req.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Minute
	}
	maxOut := req.MaxOutput
	if maxOut <= 0 {
		maxOut = DefaultStdoutCap
	}
	deadlineCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(deadlineCtx, req.Command[0], req.Command[1:]...)
	setGroupAttr(cmd)
	// On cancellation the whole process group goes down, not just the
	// direct child: tool grandchildren must not outlive the run.
	cmd.Cancel = func() error { return killTree(cmd) }
	// Bound the internal stderr copy: a grandchild holding stderr open
	// must not block Wait forever. Stdout is drained explicitly below.
	cmd.WaitDelay = drainGracePeriod
	cmd.Env = req.Env
	cmd.Dir = req.WorkDir
	pr, pw, err := os.Pipe()
	if err != nil {
		return out, fmt.Errorf("gates: pipe: %w", err)
	}
	cmd.Stdout = pw
	var stderr tailHash
	stderr.cap = DefaultStderrCap
	cmd.Stderr = &stderr

	sink := &tailHash{cap: int(minInt64(maxOut, 1<<24))}
	if err := cmd.Start(); err != nil {
		_ = pr.Close()
		_ = pw.Close()
		return out, fmt.Errorf("gates: start %q: %w", req.Command, err)
	}
	_ = pw.Close()
	parseDone := make(chan error, 1)
	go func() {
		defer func() { _ = pr.Close() }()
		_, err := writeBounded(pr, sink, maxOut)
		parseDone <- err
	}()

	waitErr := cmd.Wait()
	// Reap the whole process group once the direct child is gone: a tool
	// grandchild holding stdout open would otherwise keep the drain
	// goroutine (and us) blocked forever. Best effort; the group may
	// already be gone.
	_ = killTree(cmd)
	var drainErr error
	if deadlineCtx.Err() == context.DeadlineExceeded || ctx.Err() != nil {
		// Timeout or cancellation: close our read side immediately, as
		// an escaped grandchild must not delay the verdict.
		_ = pr.Close()
		drainErr = <-parseDone
	} else {
		// Grandchildren may escape to their own process group (POSIX
		// shells do this for background jobs), so the group kill above
		// is not sufficient. Give the drain a grace period, then close
		// our read side: whatever was captured stays as partial
		// evidence, and the gate never hangs.
		drainErr = drainWithGrace(pr, parseDone)
	}
	if errors.Is(drainErr, errDrainAbandoned) {
		out.OutputCapped = true
	}

	out.ExitCode = -1
	if cmd.ProcessState != nil {
		out.ExitCode = cmd.ProcessState.ExitCode()
	}
	out.TimedOut = deadlineCtx.Err() == context.DeadlineExceeded
	out.OutputHash = sink.digest()
	out.Excerpt = sink.tailString(ExcerptCap)
	out.StderrTail = stderr.tailString(ExcerptCap)
	if out.TimedOut {
		return out, nil
	}
	if waitErr != nil && out.ExitCode == -1 {
		return out, fmt.Errorf("gates: wait %q: %w", req.Command, waitErr)
	}
	if drainErr != nil {
		// An output cap is a gate failure with partial evidence, not an
		// infrastructure error: the command ran, but its output cannot
		// be audited in full.
		out.OutputCapped = true
		return out, nil
	}
	out.Passed = out.ExitCode == 0
	return out, nil
}

// drainGracePeriod bounds how long the parent waits for the stdout drain
// after the child exited before abandoning the pipe to an escaped
// grandchild.
const drainGracePeriod = 2 * time.Second

var errDrainAbandoned = errors.New("gates: drain abandoned")

func drainWithGrace(pr *os.File, parseDone <-chan error) error {
	select {
	case err := <-parseDone:
		return err
	case <-time.After(drainGracePeriod):
		_ = pr.Close()
		// The abandoned drain's final error is irrelevant: the
		// timeout verdict wins.
		<-parseDone //nolint:errcheck // timeout verdict supersedes the drain error
		return errDrainAbandoned
	}
}

func minInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}
