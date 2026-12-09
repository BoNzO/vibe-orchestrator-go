// Package freehand is the FreeHand adapter for the harness contract. It
// is not wired into the orchestrator: the PoC proves the contract on two
// implementations, and a production switch is a separate owner decision.
package freehand

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/harness"
)

// Name is the engine name in the harness contract.
const Name = "freehand"

// Request is everything one FreeHand invocation needs.
type Request struct {
	Binary    string
	Task      string
	Provider  string
	APIBase   string
	APIKeyEnv string
	Model     string
	WorkDir   string
	Timeout   time.Duration
	Env       []string
}

// Argv builds the headless invocation. Credentials are passed by env
// name only: a token never appears in argv.
func (r Request) Argv() ([]string, error) {
	if r.Binary == "" || r.Task == "" {
		return nil, fmt.Errorf("freehand: binary and task are required")
	}
	if r.APIKeyEnv == "" && r.Provider != "" {
		return nil, fmt.Errorf("freehand: provider requires an api-key env name")
	}
	args := []string{"-p", r.Task, "--json"}
	if r.Provider != "" {
		args = append(args, "--provider", r.Provider)
	}
	if r.APIBase != "" {
		args = append(args, "--api-base", r.APIBase)
	}
	if r.APIKeyEnv != "" {
		args = append(args, "--api-key-env", r.APIKeyEnv)
	}
	if r.Model != "" {
		args = append(args, "--model", r.Model)
	}
	return args, nil
}

// Run executes one attempt and normalises the stream. The harness never
// claims termination: only the launcher can verify the process group.
func Run(ctx context.Context, r Request) (harness.Outcome, error) {
	args, err := r.Argv()
	if err != nil {
		return harness.Outcome{}, err
	}
	timeout := r.Timeout
	if timeout <= 0 {
		timeout = 45 * time.Minute
	}
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(cctx, r.Binary, args...)
	cmd.Dir = r.WorkDir
	cmd.Env = r.Env
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	runErr := cmd.Run()
	stream, parseErr := harness.ParseStream(harness.SourceFreeHand, bytes.NewReader(out.Bytes()))
	outcome := harness.Outcome{
		SessionID:      stream.SessionID,
		TerminalReason: stream.TerminalReason,
		OutputHash:     harness.HashOutput(out.Bytes()),
		Usage:          harness.Usage{Unknown: true},
	}
	if stream.UniqueSessions() > 1 {
		return outcome, fmt.Errorf("freehand: multiple sessions in one attempt")
	}
	exit := 0
	if runErr != nil {
		if ee, ok := runErr.(*exec.ExitError); ok {
			exit = ee.ExitCode()
		} else {
			return outcome, fmt.Errorf("freehand: run: %w", runErr)
		}
	}
	outcome.ExitClass = harness.ClassifyExit(exit)
	if parseErr != nil && outcome.ExitClass == harness.ExitOK {
		return outcome, parseErr
	}
	if outcome.ExitClass != harness.ExitOK {
		return outcome, fmt.Errorf("freehand: exit %d", exit)
	}
	if stream.ResultStatus != "" && stream.ResultStatus != "ok" {
		outcome.TerminalReason = stream.ResultStatus
	}
	return outcome, nil
}
