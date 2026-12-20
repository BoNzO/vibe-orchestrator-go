# M5 R20 preflight failed — provider missing-session error before slots

Date: 2026-12-20. Status: R20 **stopped before slot 1** under the frozen R20
protocol after the mandatory fresh non-counted provider USD probe failed.
No R20 measured slot ran, no campaign `state.db` was created, no provider
`list_cost` was observed and no campaign spend occurred. R19 remains untouched;
R18 and all historical evidence remain unchanged. Release remains **NO-GO**.

## Sequence and sanitized diagnostic

- Owner GO recorded in [M5-OWNER-DECISION-R20](M5-OWNER-DECISION-R20.md)
  (`fd7aee7`) for `m5-measured-r20` on `f8bb299`.
- Probe for `opencode-go/deepseek-v4.1-flash` through
  `scripts/m5/usd_probe.py` used system curl (`User-Agent: curl/8.7.1`,
  `Accept: application/json`, `Content-Type: application/json`, bearer key via
  private config) and a single attempt, no retry.
- Cloudflare accepted the curl client, and the provider returned HTTP **400**
  with `CF-RAY: a6cfc3841a814bde-MXP` and sanitized body:

  ```json
  {"type":"error","error":{"type":"MissingSessionID","message":"Request is missing x-opencode-session and cannot be routed efficiently. Please see https://opencode.ai/docs/console/go/#where-can-i-use-it"}}
  ```

- Raw response SHA-256:
  `c0e95c0d4e2e16cc581451bf476ec8c5f2d664309b029ac3230995e90905f75d`.
  The sanitized diagnostic with client/request metadata, status, Cloudflare
  ray, body excerpt and no credentials is preserved at
  `~/AIorchestrator/m5-measured-r20/20261220T170000Z/probe/usd-probe-deepseek-v4.1-flash.json`.
- The second model was not called after the first failure; the R20 root
  contains only `probe/` and `logs/`, with no `state.db`, order copy, slots or
  VM `vibe-m5r20-*`.

## Mandatory-gate consequence

The frozen R20 protocol says any probe/preflight failure blocks both slots.
Both R20 slots remain unexecuted and no automatic retry/resume is performed.
The diagnostic shows the next prospective probe client must send the
non-secret `x-opencode-session` header (and pin it in its hermetic request
test); no R20 retry or edit of R19/R20 frozen artifacts is performed here.

A future attempt requires a new explicit owner decision/package, new campaign
identity/root, corrected probe client with hermetic request test, fresh probe
and live preflight. R19 stays failed/untouched; release remains NO-GO.
