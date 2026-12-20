# M5 R18 short C-only two-slot validation result

Status: executed and stopped/closed on 2026-12-20 under the frozen R18 policy.
The owner GO in [M5-OWNER-DECISION-R18](M5-OWNER-DECISION-R18.md) (`84e2709`)
authorized only the short two-slot C-only trial. Both slots ran (slot 1
completed, slot 2 failed after reaching lifecycle); no A/B was run.
**I169 cross-domain historical admission was live-verified** and the I171
worker permission/stream fix was live-exercised; a distinct post-admission
recovery/settlement defect and a policy-marker false-negative are recorded
below. Release remains **NO-GO**; R17 remains preserved (slot 2 pending);
R16 remains preflight failure.

## Post-GO gates (passed before slot 1)

- Campaign `m5-measured-r18`, candidate `9bf0656...`, protocol body
  `775b2b0d...`, caps `1.00 USD` global / `1.00 USD` per run, deadline 2h.
- Fresh R18 non-counted provider USD probe: **PASS** for both models
  (`deepseek-v4.1-flash`: `cost=0`, `list_cost=1.005e-05`,
  `billing_source=go`; `claude-haiku-5-5`: `cost=0`, `list_cost=3.6e-06`,
  `billing_source=go`); evidence under
  `~/AIorchestrator/m5-measured-r18/20261220T120000Z/probe/`.
- Live preflight: **PASS** (candidate, persistent baselines, manifest/config
  pins, policy/order/caps, binaries, evaluator seal, free space
  `92940615680` bytes, Podman only stopped default + exact stopped R12).
  Record: `~/AIorchestrator/m5-measured-r18/20261220T120000Z/logs/preflight-after-probe.txt`.

## Campaign accounting

- Calls: 154 observed, 0 expected, 0 unknown, 0 reserved; observed cost
  `0.175889 USD` under the `1.00 USD` cap (slot 1 `0.159615`, slot 2
  `0.016274`).
- Slot 1 `r18-s01-p1-r1-c`: **completed** (139 calls, 4 verification manifests
  passed; final candidate commit `557e8fe66eb44489b22dda5be3554b5cdca8d34e`).
  Policy v2: `continue` (product outcome with observed slot-1 domain
  containers; no stop marker).
- Slot 2 `r18-s02-p2-r1-c`: **failed** after reaching lifecycle (15 calls, 0
  manifests); fresh VM `vibe-m5r18-s02` removed; no auto-resume.
- Campaign `state.db` remains preserved with status `open`; runner not active;
  deadline `2026-12-20T14:41:49Z`.

## I171 fix and I169 live verification evidence

Slot 2's worker stream (output effect
`6df035f09d8ec812791748a30c28a5d4dd219626185df039820e39449f948b05.jsonl`,
SHA-256 `73992d066a8c024012efe939e91da71c110a95a2f336e18b24cbf623b2cf1a82`)
contains 10 `step_finish` events ending with reason `stop` and no permission
auto-reject/exits-0-tool-calls mid-loop: the explicit
`external_directory/doom_loop` deny config made the rejected read a normal
tool error and the loop terminated properly. The slot-2 intent
`intent_t30gh4fk7f34tqbphmfg` (workspace `/fence/run/execution-repo`) was
prepared/authorized and the worker launched after the historical admission
audit, with observed container/output/candidate effects (candidate commit
`1c8330710d53a4f485cd328f0f8c5ebbfd294808`).

Under the R18 protocol criterion, **I169 is live-verified**: slot 2 passed
historical admission in the fresh domain and reached the execution-repository
lifecycle. After that, settlement/recovery failed with:
`recovery evidence: discovery: result not bound to candidate and output
effects`, opening `execution_incidents` `settlement_unverified` on
`intent_t30gh4fk7f34tqbphmfg` (phase authorized, pending). This is a distinct
post-admission recovery/settlement defect, not a historical-audit failure.

`policy-slot2.json` records `{"action":"end","i169_verified":false,
"reason":"I169 not verified: slot2 failed historical admission audit:
discovery:"}` because the frozen policy's broad `"discovery:"` audit marker
matched that later recovery error text; this is a classifier false-negative
while the protocol evidence above shows the historical-admission/lifecycle
criterion passed. The policy was not overridden during the run.

## Signed evaluation

Sealed protected evaluator results were produced for both executed slots
(candidate artifacts extracted from the recorded candidate refs; run status
preserved):
- `r18-s01-p1-r1-c` (`completed`, P1 candidate `557e8fe...`): `5 fulfilled /
  5 failed`; artifact SHA `5b71dfab9b16...`, raw SHA `5c7ac8a8913c...`.
- `r18-s02-p2-r1-c` (`failed`, P2 candidate `1c8330...`): `4 fulfilled /
  6 failed`; artifact SHA `c7f6a313f1d7...`, raw SHA `6979b50a43bd...`.
Signed files: `~/AIorchestrator/m5-protected/results/r18-s01-p1-r1-c.json(.sig)`
and `r18-s02-p2-r1-c.json(.sig)`, copies under
`~/AIorchestrator/m5-measured-r18/20261220T120000Z/evaluation/results/`.
These are targeted trial records, not a production release evaluation.

## Preservation and next boundary

R18 is not resumed automatically; no A/B campaign is started for these
defects. R17/R16/R15/R12 and all historical evidence remain untouched. A
future attempt would require a new explicit owner decision and package after
investigating (a) the post-admission `settlement_unverified` /
`discovery: result not bound to candidate and output effects` recovery defect,
and (b) refining the policy audit marker so later discovery/recovery text is
not mistaken for historical admission failure. Release remains NO-GO; a
sufficient independent C evaluation is still required for production.
