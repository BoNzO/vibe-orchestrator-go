# M5 R21 preflight failed — provider rejected prefixed model id before slots

Date: 2026-12-20. Status: R21 **stopped before slot 1** under the frozen R21
protocol after the mandatory fresh non-counted probe failed. No R21 measured
slot ran, no campaign `state.db` was created, no provider `list_cost` was
observed and no campaign spend occurred. R20/R19 remain untouched; R18 and
all historical evidence remain unchanged. Release remains **NO-GO**.

## Sequence and sanitized diagnostic

- Owner GO recorded in [M5-OWNER-DECISION-R21](M5-OWNER-DECISION-R21.md)
  (`32fc54e`) for `m5-measured-r21` on `b93edac`.
- Probe for `opencode-go/deepseek-v4.1-flash` through
  `scripts/m5/usd_probe_v2.py` used system curl, private key config, the
  gateway-derived `x-opencode-session` header
  `60f25474a7bbc3f1f9af794bd5660f90` from its own probe identity
  `probe:m5-measured-r21:opencode-go/deepseek-v4.1-flash`, one attempt, no
  retry.
- Cloudflare accepted the request; the provider returned HTTP **400** with
  `CF-RAY: a6cfeb38db4b7578-MXP` and sanitized body:

  ```json
  {"error":{"type":"server_error","message":"Model opencode-go/deepseek-v4.1-flash isn't included in OpenCode Go. See the models it includes at https://opencode.ai/console/go."}}
  ```

- Raw response SHA-256:
  `056d4c63594850cedc7f80a7046c054afc56c0a90f71ef707108d1d8617ab4c3`.
  Sanitized diagnostic (client/request metadata, session value, status,
  Cloudflare ray, body excerpt, no credentials):
  `~/AIorchestrator/m5-measured-r21/20261220T180000Z/probe/usd-probe-deepseek-v4.1-flash.json`.
- The second model was not called after the first failure; the R21 root
  contains only `probe/` and `logs/`, with no `state.db`, order copy, slots or
  VM `vibe-m5r21-*`.

## Mandatory-gate consequence and next correction

The frozen R21 protocol says any probe/preflight failure blocks both slots.
Both R21 slots remain unexecuted and no automatic retry/resume is performed.
The diagnostic shows the next prospective probe must send the provider API
model id without the `opencode-go/` client prefix (`deepseek-v4.1-flash`,
`claude-haiku-5-5`) in the request body while retaining the own probe
identity/session derivation; this must be pinned in its hermetic request test.

A future attempt requires a new explicit owner decision/package, new campaign
identity/root, corrected probe client with hermetic request test, fresh probe
and live preflight. R20/R19 stay failed/untouched; release remains NO-GO.
