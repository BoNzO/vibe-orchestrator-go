// Package gates runs independent quality gates and validates workspace
// diffs. Gates execute argv directly (never a shell) with timeouts and
// output caps; the developer's claimed files are checked against the real
// git worktree before any gate output can approve work.
package gates

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// DefaultStdoutCap bounds one gate's captured stdout.
const DefaultStdoutCap = 1 << 20

// DefaultStderrCap bounds one gate's captured stderr tail.
const DefaultStderrCap = 32 * 1024

// ExcerptCap bounds the redacted evidence tail stored per gate.
const ExcerptCap = 4 * 1024

// DefaultVerificationAllowlist is the v1 command policy for task
// verification steps: read-only build and test inspection commands only.
// Anything else (network, install, deploy, shell) is rejected before it
// can run. The quality gate command comes from validated config and is
// trusted; verification comes from LLM output and is not.
var DefaultVerificationAllowlist = [][]string{
	{"go", "build"},
	{"go", "fmt"},
	{"go", "list"},
	{"go", "test"},
	{"go", "vet"},
	{"go", "version"},
	{"gofmt"},
	{"./scripts/check"},
}

// GateRequest bounds one gate invocation.
type GateRequest struct {
	Command []string
	WorkDir string
	Timeout time.Duration
	// MaxOutput caps captured stdout; 0 means DefaultStdoutCap.
	MaxOutput int64
}

// GateOutcome is the audited result of one gate.
type GateOutcome struct {
	ExitCode   int
	Passed     bool
	TimedOut   bool
	OutputHash string
	Excerpt    string
	StderrTail string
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

// CheckVerificationAllowlist enforces the v1 command policy: the argv
// must start with an allowlisted prefix.
func CheckVerificationAllowlist(cmd []string) error {
	if err := ValidateGateCommand(cmd); err != nil {
		return err
	}
	for _, prefix := range DefaultVerificationAllowlist {
		if len(cmd) >= len(prefix) {
			match := true
			for i, p := range prefix {
				if cmd[i] != p {
					match = false
					break
				}
			}
			if match {
				return nil
			}
		}
	}
	return fmt.Errorf("gates: command %q is not allowlisted for verification", cmd)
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
		return nil, fmt.Errorf("gates: verification step contains shell metacharacters")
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
	cmd.Dir = req.WorkDir
	cmd.Env = os.Environ()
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
	if deadlineCtx.Err() == context.DeadlineExceeded || ctx.Err() != nil {
		_ = pr.Close()
	}
	drainErr := <-parseDone

	out.ExitCode = -1
	if cmd.ProcessState != nil {
		out.ExitCode = cmd.ProcessState.ExitCode()
		out.Passed = out.ExitCode == 0 && drainErr == nil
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
	return out, drainErrAsError(req.Command, drainErr)
}

func minInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func drainErrAsError(cmd []string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("gates: output of %q: %w", cmd, err)
}
