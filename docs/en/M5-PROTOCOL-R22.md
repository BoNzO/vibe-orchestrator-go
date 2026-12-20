# M5 R22 targeted C-only two-domain settlement verification protocol

Status: prospective R22 protocol prepared for owner review on 2026-12-20.
**No R22 owner GO is recorded by this body alone; no measured slot or provider
probe is authorized until a new explicit owner GO references this exact
package.** R21 remains stopped before slot 1 after its HTTP 400 prefixed-model
probe and untouched (zero slots, zero campaign spend, no state.db); R20/R19
remain failed/untouched; R18 and all historical evidence remain unchanged.
Release remains **NO-GO / withheld**.

## Purpose and scope

R22 is one targeted arm C verification of the cross-domain settlement fix in
candidate `cebfc7a` (inherits `2b3a2fc` I172/I173, `f8bb299` curl diagnostics,
`b93edac` own probe identity/session derivation, and adds probe v3 bare API
model after the local full-request test for both models). It is not a full
functional campaign, not A/B and not release acceptance. R18 criteria analysis
remains valid; even if R22 passes, the functional threshold requires a later
full measurement.

## Probe v3 correction (post-R21 diagnosis)

R21's diagnostic ([M5-R21-PREFLIGHT-FAILED](M5-R21-PREFLIGHT-FAILED.md))
showed curl and gateway-derived `x-opencode-session` were accepted but the
provider rejected the prefixed body model id. Probe v3
`scripts/m5/usd_probe_v3.py` keeps the canonical configured model label for
its own identity `probe:<campaign>:<model>` and session, while sending the
bare API model id (`deepseek-v4.1-flash`, `claude-haiku-5-5`) in the body.
`TestUSDProbeV3EntireRequestBothModelsAndDiagnostics` exercises the complete
local loopback HTTP request for both models (endpoint path, method, body,
session derivation, headers, `usage.opencode.list_cost` parsing and sanitized
403 diagnostics) without external network. Frozen v1/v2 clients stay
unchanged.

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r22`; root `~/AIorchestrator/m5-measured-r22/20261220T190000Z`; run IDs `r22-s01-p1-r1-c`, `r22-s02-p2-r1-c`; R21/R20/R19/R18/R17/R16/R15/R12 IDs/roots/fixtures/probes/results never reused. |
| Scope | Exactly **2 consecutive arm C slots** on fresh fixtures and fresh per-slot VMs: slot 1 `P1-R1-C`, slot 2 `P2-R1-C`. No A/B slot. |
| Run order | `tests/benchmark/m5/run-order-r22-c-only.csv` SHA-256 `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407`. |
| Code candidate | Commit `cebfc7abd2041a8f253eaae11da2e9e3dbf0fffc` (`cebfc7a`): probe v3 bare API model + hermetic both-model full request test; inherited settlement/policy fixes. Clean gate GREEN on commit, coverage `79.8%` (floor `79%`). |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`; v1/v2 clients unchanged. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170; `/private/tmp` refused). |
| Configs / relay | New `measured-configs-r22` rendered with campaign `m5-measured-r22`, protocol `M5-R22`, persistent baseline root, actual relay hash `be031bd7db32c176fc7e8349a46fd36203d00babf53422cc7bf10c30970fe5fb`; manifest `9c2ca92c…68424`. |
| Caps / deadline | Campaign ceiling **1.00 USD**, per-run ceiling **1.00 USD**; static arm C budget `100` requests / `3.21 USD` unchanged; deadline **2 hours**; unknown cost fails closed. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; canonical Y deepseek-v4.1-flash (API `deepseek-v4.1-flash`), X/R claude-haiku-5-5 (API `claude-haiku-5-5`); pinned reservations `0.557056` / `0.1081344 USD`. |
| Capacity | [M5-CAPACITY-PLAN-R22](M5-CAPACITY-PLAN-R22.md): preflight >= 80 GiB, floor >= 48 GiB, retained <= 31 GiB, transient VM 20 GiB, SQLite reserve >= 10 GiB, VMs `vibe-m5r22-s<NN>`. |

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
   only, not release acceptance or functional score.

## Post-GO gates and preparation checks

After a new explicit owner GO referencing this protocol body digest, freeze,
candidate commit, binaries, helper, configs, order, policy, probe v3,
evaluator and capacity plan: run exactly one fresh R22 non-counted probe per
model through `scripts/m5/usd_probe_v3.py` (sanitized diagnostic JSON for each
outcome; no retry); then live capacity >= 80 GiB + Podman policy (only stopped
default/R12) + config/baseline/order/cap/policy/binary/helper/evaluator
verification must pass before slot 1. Any probe or preflight failure blocks
both slots and is recorded; R21/R20/R19 are not retried or reused.

Preparation on 2026-12-20 (local, no provider call): local full-request test
for both models passed; `cebfc7a` clean clone/build, binaries hashed, R22
configs rendered/preflight PASS, runner local digest preflight PASS, full gate
GREEN on `cebfc7a` (coverage `79.8%`). No R22 campaign DB/root exists.

Protocol digest (SHA-256, digest line omitted): d3f790f0fbd899df32e1231cccb5895342f0b4f8f91992ec126b0ae69a5a2dbb
