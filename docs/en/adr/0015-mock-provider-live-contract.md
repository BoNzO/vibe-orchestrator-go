# ADR 0015 — Live contract without a model: mock OpenAI-compatible provider (feasibility: PROVEN)

**Status:** accepted · **Date:** 2026-11-21

## Context

The hermetic suite uses a fake CLI and ignores prompts (I11 pins the
prompt paths, but not the wire protocol). The "real contract" —
`opencode run` flags, streaming event shapes, tool-call round trips —
was untested, and a live model was considered the only way to test it.

## Decision

A mock OpenAI-compatible provider is sufficient to exercise the full
stack: **the real `opencode` binary, the real prompts, the real parser,
the real executor** — with a scripted brain. Verified end-to-end
against opencode v1.18.34:

- Provider wiring: `opencode.json` → `"provider": {"<name>": {"npm":
  "@ai-sdk/openai-compatible", "options": {"baseURL":
  "http://127.0.0.1:<port>/v1"}, "models": {...}}}`; auth via
  `<NAME>_API_KEY` env (dummy value accepted).
- Protocol: **streaming SSE is mandatory**. A Chat Completions
  non-streaming reply makes the agent loop forever (`step_finish`
  with `reason: "unknown"`); with `text/event-stream` chunks plus
  `finish_reason: "stop"`, the run completes in one turn.
- Tool-call round trip: a chunk with
  `choices[0].delta.tool_calls[{index, id, type:"function",
  function:{name, arguments}}]` plus a final chunk with
  `finish_reason: "tool_calls"` makes opencode execute the tool
  locally and follow up with `role:"tool"` messages. Verified:
  marker file created in the workdir by the agent itself, then
  `step_finish` with `reason: "stop"` and the session closed.
- Environment must be hermetic too: run from an isolated workdir with
  an isolated `HOME` (stale opencode config would leak real
  providers/credentials into the test).
- `--auto` (or an allowlisting agent) is needed where the tool call
  would otherwise ask for confirmation.

## Consequences

- The L2 live tier needs **no model, no API key, no network**
  (beyond npm's one-time provider download): `make check-live` can
  run a hermetic-but-real harness — real binary, real prompts, real
  parser, scripted brain.
- What remains model-only: verdict quality (approve/rework/evidence),
  which stays an eval (I4 covers redaction of whatever comes back,
  not judgment quality).
- Streaming is a hard requirement of the mock: any future provider
  shim must implement SSE `data:` chunks plus `[DONE]`.
