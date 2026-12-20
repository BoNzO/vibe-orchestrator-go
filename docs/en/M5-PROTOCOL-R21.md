# M5 R21 targeted C-only two-domain settlement verification protocol

Status: prospective R21 protocol prepared for owner review on 2026-12-20.
**No R21 owner GO is recorded by this body alone; no measured slot or provider
probe is authorized until a new explicit owner GO references this exact
package.** R20 remains stopped before slot 1 after its HTTP 400
`MissingSessionID` probe and untouched (zero slots, zero campaign spend, no
state.db); R19 remains failed/untouched; R18 and all historical evidence remain
unchanged. Release remains **NO-GO / withheld**.

## Purpose and scope

R21 is one targeted arm C verification of the cross-domain settlement fix in
candidate `b93edac` (inherits `2b3a2fc` I172/I173 and `f8bb299` curl probe
diagnostics, and adds the gateway-derived probe session identity). It is not a
full functional campaign, not A/B and not release acceptance. R18 criteria
analysis ([M5-R18-CRITERIA-ANALYSIS](M5-R18-CRITERIA-ANALYSIS.md)) remains
valid; even if R21 passes, the functional threshold requires a later full
measurement.

## Probe session identity correction (post-R20 diagnosis)

R20's curl request passed Cloudflare but the provider returned HTTP 400
`MissingSessionID` asking for `x-opencode-session`
([M5-R20-PREFLIGHT-FAILED](M5-R20-PREFLIGHT-FAILED.md)). The production
gateway derives `x-opencode-session` from a trusted intent identity as
`sha256("vibe-provider-session:" + intent)[0:16]` hex. R21's probe client
`scripts/m5/usd_probe_v2.py` uses its own identity
`probe:<campaign>:<model>` (unique per campaign and model, never a measured
slot ID and never R20) and the same derivation. The value is pinned by
hermetic test `TestUSDProbeV2SessionDerivationAndDiagnostics`, along with the
curl request headers and sanitized success/failure diagnostics. The frozen R20
client `scripts/m5/usd_probe.py` stays unchanged.

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r21`; root `~/AIorchestrator/m5-measured-r21/20261220T180000Z`; run IDs `r21-s01-p1-r1-c`, `r21-s02-p2-r1-c`; R20/R19/R18/R17/R16/R15/R12 IDs/roots/fixtures/probes/results never reused. |
| Scope | Exactly **2 consecutive arm C slots** on fresh fixtures and fresh per-slot VMs: slot 1 `P1-R1-C`, slot 2 `P2-R1-C`. No A/B slot. |
| Run order | `tests/benchmark/m5/run-order-r21-c-only.csv` SHA-256 `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407`. |
| Code candidate | Commit `b93edacebee5a1541562bad249d8f135c24d35f0` (`b93edac`): probe v2 own identity/gateway session derivation + hermetic test; inherited `f8bb299` curl diagnostics and `2b3a2fc` I172/I173 settlement/policy fixes. Clean gate GREEN on commit, coverage `79.8%` (floor `79%`). |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v2 `53c4f3cbd2f22b521b113c2d49e245b17be7027ebce18ff66f729f2d54dab36d`; frozen R20 probe v1 unchanged `37caf4ca…91c3`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170; `/private/tmp` refused). |
| Configs / relay | New `measured-configs-r21` rendered with campaign `m5-measured-r21`, protocol `M5-R21`, persistent baseline root, actual relay hash `be031bd7db32c176fc7e8349a46fd36203d00babf53422cc7bf10c30970fe5fb`; manifest `ad95e158…0392b`. |
| Caps / deadline | Campaign ceiling **1.00 USD**, per-run ceiling **1.00 USD**; static arm C budget `100` requests / `3.21 USD` unchanged; deadline **2 hours**; unknown cost fails closed. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; Y deepseek-v4.1-flash, X/R claude-haiku-5-5; pinned reservations `0.557056` / `0.1081344 USD`. |
| Capacity | [M5-CAPACITY-PLAN-R21](M5-CAPACITY-PLAN-R21.md): preflight >= 80 GiB, floor >= 48 GiB, retained <= 31 GiB, transient VM 20 GiB, SQLite reserve >= 10 GiB, VMs `vibe-m5r21-s<NN>`. |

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
candidate commit, binaries, helper, configs, order, policy, probe v2,
evaluator and capacity plan: run exactly one fresh R21 non-counted probe per
model through `scripts/m5/usd_probe_v2.py` (sanitized diagnostic JSON for each
outcome; no retry); then live capacity >= 80 GiB + Podman policy (only stopped
default/R12) + config/baseline/order/cap/policy/binary/helper/evaluator
verification must pass before slot 1. Any probe or preflight failure blocks
both slots and is recorded; R20/R19 are not retried or reused.

Preparation on 2026-12-20 (local, no provider call): `b93edac` clean clone/
build, binaries hashed, R21 configs rendered/preflight PASS, runner local
digest preflight PASS, probe v2 hermetic test PASS, full gate GREEN on
`b93edac` (coverage `79.8%`). No R21 campaign DB/root exists.

Protocol digest (SHA-256, digest line omitted): d71a67f50d148fd75d85a84b500508a19acbf285925a654a9343103fac6d7d12
