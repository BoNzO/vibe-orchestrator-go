# ADR 0049 — Allow the bounded low reasoning effort variant in the real gateway

Status: accepted (2026-12-22) — implementation with I191

## Context

DeepSeek V4.1 Flash is the frozen developer model for M5 P5. On complex
repository tasks it repeatedly spent the whole 8192-token per-response budget
in hidden reasoning before the first tool call (R46 task 3 and R48 task 2:
three consecutive `finish reason length` attempts with zero visible output).
OpenCode 1.18.34 exposes model variants via `--variant low`; the OpenAI
compatible request body then carries `reasoning_effort: "low"`. The real
gateway strict allowlist conservatively rejected every reasoning control,
including `low`, so the variant could not reach the provider (R49 failed with
gateway invalid request before worker execution).

## Decision

- The real gateway permits only the exact JSON string
  `"reasoning_effort":"low"`; any other value (`medium`, `high`, object,
  number, lowercase variants other than exact `low`, etc.) remains refused.
- The allowlist stays closed: `reasoning`, `thinking`, `enable_thinking`,
  `n`, `best_of`, `num_choices` and all other fields outside the documented
  allowlist remain refused.
- Per-request output token bound (`max_tokens <= 8192`), cost reservoir,
  campaign/run caps and response ceilings are unchanged; reasoning tokens are
  already counted inside the bounded output tokens, so `low` cannot increase
  the worst-case reservation or multiply generations.
- OpenCode config declares the low variant only for `deepseek-v4.1-flash` and
  launchers pass `--variant low` only for that model; Claude and mock models
  are unchanged.

## Tests and invariant

- `TestStrictAllowlistAllowsOnlyLowReasoningEffort`,
  `TestStrictAllowlistAcceptsObservedShapeAndRejectsUnknown`,
  `TestStrictRequestRejectsCostMultiplyingFields` (gateway).
- `TestM2DeepSeekUsesLowReasoningVariant`,
  `TestWorkerTailKeepsOpenCodeAndConstrainsFreeHand` (config/argv). Pinned by
  I191.

## Consequences

- DeepSeek bounded turns reach a tool action instead of exhausting the output
  cap in hidden reasoning; the model remains the frozen DeepSeek developer.
- The gateway allowlist remains stricter than the mock/FreeHand profile and
  still fails closed on any unknown or cost-multiplying field.
