# M5 T20 diagnostic owner GO (DRAFT — NOT APPROVED)

Status: **DRAFT — separate explicit owner GO required. Not authorized.**

The owner must issue a new explicit GO message before any live T20 probe,
campaign initialization or slot execution. Suggested record contents:

- Approve campaign `m5-t20-diagnostic`, protocol `M5-T20-DIAGNOSTIC`, package
  manifest digest `9f8583388afb7bb59e45f576b8e7ebb62db28b1b8c999dc05dc21dbc51ec5e71`,
  candidate commit `93ceb4b0007e9bf4149cb98e129a3ff62c05272c` (full).
- Approve 5 C-only slots P1–P5 once, 5.00 USD global / 1.00 USD per-run caps,
  5-hour deadline, mandatory provider quota policy (TTL 15m, min-free 10%),
  ADR 0050 replica policy, R69 preservation/governance ADR 0051.
- Authorize only the live execution/probes necessary for T20; no A/B, no
  historical mutation, no T21/T22/release authorization.
- Record the live preflight/quota result and owner identity/date.

Runner `run_t20_diagnostic.py` implements the live path with `LiveDependencies`
and refuses live execution without an APPROVED owner GO record bound to the
actual digests; no GO is approved and no live action was taken in this work.

## Structured GO format (DRAFT values not approved)

The live runner accepts only a strict JSON object with exactly these fields
(no duplicate keys, no unknown fields, strict types; all digests computed from
actual frozen files): `schema_version`, `status` (`"APPROVED"`), `campaign_id`
(`"m5-t20-diagnostic"`), `candidate_commit` (full `93ceb4b...`), `protocol_version`
(`"M5-T20-DIAGNOSTIC"`), `package_manifest_sha256`, `protocol_sha256`,
`runner_sha256`, `policy_sha256`, `run_order_sha256`,
`configs_manifest_sha256`, `slots` (5 objects), `global_cap_usd` (5.0),
`per_run_cap_usd` (1.0), `deadline_hours` (5), `quota_policy`
(`require_provider_quota`:true, `ttl_seconds`:900, `min_free_percent`:10),
`owner`, `decision_date` (`YYYY-MM-DD`).

Example structure (digests/slots must come from the final freeze, NOT copied
from this draft; this file is NOT a GO):
```json
{"schema_version":1,"status":"DRAFT","campaign_id":"m5-t20-diagnostic"}
```
The owner must issue a separate approved JSON record referencing the final
package manifest/runner/policy/protocol/order/configs digests. No real GO was
created or approved in this work.
