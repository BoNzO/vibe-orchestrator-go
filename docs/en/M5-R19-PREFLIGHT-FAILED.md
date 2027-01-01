# M5 R19 preflight failed — provider probe blocked before both slots

Date: 2026-12-20. Status: R19 **stopped before slot 1** under the frozen R19
protocol after the mandatory fresh non-counted provider USD probe failed.
No R19 measured slot ran, no campaign `state.db` was created, no provider
`list_cost` was observed and no campaign spend occurred. R18 and historical
evidence remain untouched; release remains **NO-GO**.

## Sequence

- Owner GO recorded in [M5-OWNER-DECISION-R19](M5-OWNER-DECISION-R19.md)
  (`b1e6f7f`) for `m5-measured-r19` on `2b3a2fc`.
- The mandatory fresh R19 provider probe was attempted before any slot for
  `opencode-go/deepseek-v4.1-flash` against
  `https://opencode.ai/inference/go/openai/v1/chat/completions`.
- The request was rejected with HTTP **403 Forbidden**; response body was
  `error code: 1010` with `Server: cloudflare`. No model response or
  `usage.opencode.list_cost` was returned. The evidence directory
  `~/AIorchestrator/m5-measured-r19/20261220T160000Z/probe/` is empty and no
  sanitized probe result was recorded. The failure was a transport/client
  rejection before provider metering, not a metering result.

## Mandatory-gate consequence

The frozen R19 protocol says any probe/preflight failure blocks both slots.
Both R19 slots (`r19-s01-p1-r1-c`, `r19-s02-p2-r1-c`) remain unexecuted and
no automatic retry/resume is performed. The R19 root contains only empty
`probe/` and `logs/` directories; there is no `state.db`, order copy, campaign
initialization or VM named `vibe-m5r19-*`.

A future attempt requires a new explicit owner decision/package (new campaign
identity/root and fresh probe plus live preflight) after the probe client
block is understood and corrected prospectively. Release remains NO-GO.
