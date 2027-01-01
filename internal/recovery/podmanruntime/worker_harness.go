package podmanruntime

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/harness"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
)

// WorkerHarness selects the in-container agent engine. OpenCode is the
// only default; FreeHand is opt-in and requires a pinned worker image.
type WorkerHarness string

const (
	// HarnessOpenCode is the current engine.
	HarnessOpenCode WorkerHarness = "opencode"
	// HarnessFreeHand is the PoC engine, relay-only.
	HarnessFreeHand WorkerHarness = "freehand"
)

// WorkerHarnessFrom validates the configured value; "" means OpenCode.
func WorkerHarnessFrom(v string) (WorkerHarness, error) {
	switch v {
	case "", string(HarnessOpenCode):
		return HarnessOpenCode, nil
	case string(HarnessFreeHand):
		return HarnessFreeHand, nil
	default:
		return "", fmt.Errorf("podmanruntime: unknown worker harness %q", v)
	}
}

// FreeHandWorkerImageID is the pinned FreeHand worker image. It is set from
// the locally built image (python 3.12 + freehand-ai 0.1.5) and never pulled
// during a run.
const FreeHandWorkerImageID = "sha256:ccb8fe0cc607dbc707843723f84499da665184d6b51f607b481adb0da0d73aaf"

// FreeHandRelayBase is the only provider base a FreeHand worker may use:
// the governed relay, which injects the provider session header.
func FreeHandRelayBase(relayName string) string {
	return "http://" + relayName + ":8080/openai/v1"
}

// WorkerTail renders the container command after the image. The OpenCode
// tail is byte-identical to the historical argv; FreeHand speaks only to
// the relay and takes the token from an env name, never argv.
func WorkerTail(h WorkerHarness, cfg opencode.RunConfig, relayName, tokenEnv string) ([]string, error) {
	switch h {
	case HarnessFreeHand:
		if relayName == "" || tokenEnv == "" {
			return nil, errors.New("podmanruntime: freehand requires relay and token env")
		}
		model := strings.TrimPrefix(cfg.Model, M2RealProviderID+"/")
		model = strings.TrimPrefix(model, m2MockProviderID+"/")
		if model == "" {
			return nil, errors.New("podmanruntime: freehand requires a model")
		}
		if _, err := url.Parse(FreeHandRelayBase(relayName)); err != nil {
			return nil, fmt.Errorf("podmanruntime: freehand relay: %w", err)
		}
		return []string{"-p", cfg.Message, "--json", "--provider", "openai-chat",
			"--api-base", FreeHandRelayBase(relayName), "--api-key-env", tokenEnv,
			"--model", model}, nil
	default:
		args := []string{"--pure", "run", "--format", "json", "--agent", cfg.Agent, "--model", cfg.Model}
		if m2LowReasoningVariant(cfg.Model) {
			args = append(args, "--variant", "low")
		}
		return append(args, "--dir", "/workspace", "--title", "vibe", "--", cfg.Message), nil
	}
}

// WorkerEnvFile renders the env-file passed to the worker. OpenCode keeps
// its config content; FreeHand gets the relay token under an env name only.
func WorkerEnvFile(h WorkerHarness, intentID, model, relayName, token, editPermission string) (string, error) {
	if h != HarnessFreeHand {
		return m2ConfigFor(intentID, model, relayName, token, editPermission)
	}
	if token == "" {
		return "", errors.New("podmanruntime: freehand token is required")
	}
	return "VIBE_RELAY_TOKEN=" + token + "\n", nil
}

// ParseWorkerStream decodes the worker stream for the selected engine. The
// controller still owns every transition: this only normalises evidence.
func ParseWorkerStream(h WorkerHarness, raw []byte, max int64) (opencode.Result, error) {
	if h != HarnessFreeHand {
		return opencode.ParseStream(bytes.NewReader(raw), max)
	}
	stream, err := harness.ParseStream(harness.SourceFreeHand, bytes.NewReader(raw))
	if err != nil {
		return opencode.Result{}, err
	}
	res := opencode.Result{SessionID: stream.SessionID, TerminalReason: stream.TerminalReason}
	for _, e := range stream.Events {
		if e.Kind == harness.KindText {
			res.Texts = append(res.Texts, e.Text)
		}
	}
	// FreeHand reports a successful result as "done" (or "ok"); the pipeline
	// contract names that terminal state "stop". Any other status is kept.
	if res.TerminalReason == "done" || res.TerminalReason == "ok" {
		res.TerminalReason = "stop"
	}
	return res, nil
}
