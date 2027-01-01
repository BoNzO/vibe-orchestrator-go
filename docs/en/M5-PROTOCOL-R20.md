# M5 R20 targeted C-only two-domain settlement verification protocol

Status: prospective R20 protocol prepared for owner review on 2026-12-20.
**No R20 owner GO is recorded by this body alone and no measured slot or
provider probe is authorized until a new explicit owner GO references this
exact package.** R19 remains stopped before slot 1 after its failed probe,
untouched (zero slots, zero campaign spend, no state.db); R18 and all
historical evidence remain unchanged. Release remains **NO-GO / withheld**.

## Purpose and scope

R20 is one targeted arm C verification of the cross-domain settlement fix in
the `f8bb299` candidate (inherits I172/I173 from `2b3a2fc` plus the corrected
curl USD probe client and hermetic request/diagnostic test). It is not a full
functional campaign, not A/B and not release acceptance. The R18 criteria
analysis ([M5-R18-CRITERIA-ANALYSIS](M5-R18-CRITERIA-ANALYSIS.md)) remains
valid: P1's five failures are one product diagnostic-code defect; P2's six
failures are dominated by the incomplete failed run. Even if R20 passes, the
functional threshold requires a later full measurement.

## Probe client correction (post-R19 analysis)

[M5-R19-PROBE-COMPARISON](M5-R19-PROBE-COMPARISON.md) records the read-only
comparison: R19's Python-urllib client (implicit `Python-urllib/3.14`, only
`Content-Type` + bearer auth) received Cloudflare HTTP 403 `error code: 1010`
with `CF-RAY`; R18's successful client/User-Agent/headers/proxy were not
preserved in evidence, so the exact trigger is not proven, only the observed
client/header difference. R19's sanitized failure diagnostic is preserved at
`docs/en/evidence/M5-R19-PROBE-FAILED.json`.

The mandatory R20 probe uses `scripts/m5/usd_probe.py` (pinned below):
system curl with explicit `User-Agent: curl/8.7.1`, `Accept: application/json`,
`Content-Type: application/json`, private key through a private curl config,
sanitized JSON diagnostic written for every outcome (including `http_status`,
`error_code`, `cloudflare_ray` when present, non-secret request headers and
proxy environment, body excerpt/raw hash), no credentials in argv/stdout/
stderr/diagnostics, and **single attempt, no retry**. Hermetic test
`TestUSDProbeCurlRequestAndSanitizedDiagnostics` pins the request and failure
diagnostic without external network.

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r20`; root `~/AIorchestrator/m5-measured-r20/20261220T170000Z`; run IDs `r20-s01-p1-r1-c`, `r20-s02-p2-r1-c`; R19/R18/R17/R16/R15/R12 IDs, roots, fixtures, probes/results never reused. |
| Scope | Exactly **2 consecutive arm C slots** on fresh fixtures and fresh per-slot VMs: slot 1 `P1-R1-C`, slot 2 `P2-R1-C`. No A/B slot. |
| Run order | `tests/benchmark/m5/run-order-r20-c-only.csv` SHA-256 `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` (same exact two C-only rows). |
| Code candidate | Commit `f8bb299217fc1c3c7b1733454f83e6bdc58107a9` (`f8bb299`): corrected curl USD probe client/sanitized diagnostics/hermetic test plus inherited `2b3a2fc` I172/I173 settlement/policy fixes; clean gate GREEN on commit, coverage `79.8%` (floor `79%`). |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe script `37caf4ca87a76529559dcdfa494941288a15967f1f40f0ad6ca0574b055791c3`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170; `/private/tmp` refused). |
| Configs / relay | New `measured-configs-r20` rendered with campaign `m5-measured-r20`, protocol version `M5-R20`, persistent baseline root, actual relay hash `be031bd7db32c176fc7e8349a46fd36203d00babf53422cc7bf10c30970fe5fb`; manifest `e1c72e1a…1652c`. |
| Caps / deadline | Campaign ceiling **1.00 USD**, per-run ceiling **1.00 USD**; static arm C budget `100` requests / `3.21 USD` unchanged; deadline **2 hours**; unknown cost fails closed. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; Y deepseek-v4.1-flash, X/R claude-haiku-5-5; pinned reservations `0.557056` / `0.1081344 USD`. |
| Capacity | [M5-CAPACITY-PLAN-R20](M5-CAPACITY-PLAN-R20.md): preflight >= 80 GiB, floor >= 48 GiB, retained <= 31 GiB, transient VM 20 GiB, SQLite reserve >= 10 GiB, VMs `vibe-m5r20-s<NN>`. |

## Verification success boundary

1. Cross-domain settlement (I172): slot 1 domain A produces durable results;
   slot 2 fresh domain B shares the journal without A's mounted artifacts and
   must settle a `/run/execution-repo` lifecycle worker/candidate, binding a
   durable result through authorized-root host `VerifyHistorical`, with no
   `settlement_unverified`, `result not bound to candidate and output effects`
   or cross-domain `discovery:` failure.
2. Policy v3 (I173): `policy-slot2.json` records `admission_passed` and
   settlement counters from the durable journal; I169 verdict uses recorded
   admission passage, not a later generic recovery word; true historical audit
   failures still stop before admission.
3. Runner records `settled_lifecycle_intents` and `bound_lifecycle_results`.
   Slot-2 product failure after a settled lifecycle result is distinct and
   does not trigger A/B. Success is targeted settlement/admission verification
   only, not release acceptance or a functional score.

## Post-GO gates and preparation checks

After a new explicit owner GO referencing this protocol body digest, freeze,
candidate commit, binaries, helper, configs, order, policy, probe script,
evaluator and capacity plan: run exactly one fresh R20 non-counted USD probe
per model through `scripts/m5/usd_probe.py`, preserving the sanitized
diagnostic JSON for each outcome (success or failure; no retry); then live
capacity >= 80 GiB + Podman policy (only stopped default/R12) + config/
baseline/order/cap/policy/binary/helper/evaluator verification must pass
before slot 1. Any probe or preflight failure blocks both slots and is
recorded; R19's probe/diagnostic is not reused.

Preparation on 2026-12-20 (local, no provider call): `f8bb299` clean clone/
build, binaries hashed, R20 configs rendered/preflight PASS, runner local
digest preflight PASS, probe hermetic test PASS, full gate GREEN on `f8bb299`
(coverage `79.8%`), R19 failure/comparison recorded. No R20 campaign DB/root
exists.

Protocol digest (SHA-256, digest line omitted): bfd34be21f88837c9493e84e0bfde7b07df9dcfbe1441c226cfc2ab5215048bc
