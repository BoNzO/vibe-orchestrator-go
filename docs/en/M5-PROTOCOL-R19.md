# M5 R19 targeted C-only two-domain settlement verification protocol

Status: prospective R19 protocol prepared for owner review on 2026-12-20.
**No R19 owner GO is recorded and no measured slot, provider probe or live
call is authorized by this file.** R18 remains a closed targeted trial with
its signed verdicts unchanged; R17/R16/R15/R12 and all historical evidence
remain untouched. Release remains **NO-GO / withheld**.

## Purpose and scope

R19 is **one targeted arm C verification** of the cross-domain settlement
fix committed in `2b3a2fc` and of policy v3's recorded-admission I169 verdict.
It is not a full functional campaign, not an A/B comparison and not a release
acceptance run. The R18 criteria analysis ([M5-R18-CRITERIA-ANALYSIS](M5-R18-CRITERIA-ANALYSIS.md))
shows P1's five failures are one product diagnostic-code defect and P2's six
failures are dominated by the failed run's incomplete tasks; even if R19
passes, the functional threshold still requires a later full measurement.

| Field | Frozen value |
|---|---|
| Campaign identity | New campaign `m5-measured-r19`; root `~/AIorchestrator/m5-measured-r19/20261220T160000Z`; run IDs `r19-s01-p1-r1-c`, `r19-s02-p2-r1-c`; R18/R17/R16/R15/R12 IDs, roots, fixtures, probes and results are never reused. |
| Scope | Exactly **2 consecutive arm C slots** on fresh fixtures and fresh per-slot VMs: slot 1 `P1-R1` P1 repetition 1 position 1 C; slot 2 `P2-R1` P2 repetition 1 position 1 C. No A/B slot exists. |
| Run order | New file `tests/benchmark/m5/run-order-r19-c-only.csv` SHA-256 `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` (same two frozen rows; runner validates exact C-only order). |
| Code candidate | Commit `2b3a2fc53e6f148ab3ccfec87bec1b72721401a4` (`2b3a2fc`): I172 cross-domain historical-result verification through authorized roots + explicit `outputFor` errors + host `VerifyHistorical`, and I173 prospective policy v3 recorded-admission I169 verdict; inherited I171/I169/I170 and gate GREEN coverage `79.8%` (floor `79%`). |
| Policy | `scripts/m5/c_only_policy_v3.py` SHA-256 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; frozen R18 v2 remains unchanged. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170; exact pinned P1–P5 commits/trees/locked files clean; `/private/tmp` refused). |
| Configs / relay | New `measured-configs-r19` rendered with campaign `m5-measured-r19`, protocol version `M5-R19`, persistent baseline root and actual relay binary hash `be031bd7db32c176fc7e8349a46fd36203d00babf53422cc7bf10c30970fe5fb`; manifest `41c6c56d…d24c8`. |
| Campaign / per-run ceilings | **1.00 USD** global shared by both slots; **1.00 USD** per-run; static arm C budget `100` requests / `3.21 USD` remains unchanged and never increases the effective cap. |
| Deadline | **2 hours** measured by the campaign coordinator. |
| Models / CLI | Frozen OpenCode CLI `1.18.34`, Podman `6.2.0`, Go `1.27.5`; Y `opencode-go/deepseek-v4.1-flash`, X/R `opencode-go/claude-haiku-5-5`; same pinned reservations (`0.557056` / `0.1081344 USD`). |
| Capacity | [M5-CAPACITY-PLAN-R19](M5-CAPACITY-PLAN-R19.md): preflight >= 80 GiB, slot floor >= 48 GiB, retained <= 31 GiB, one transient 20 GiB VM at a time, SQLite/system reserve >= 10 GiB, per-slot VMs `vibe-m5r19-s<NN>`. |

## What R19 verifies live

1. **Cross-domain settlement fix (I172):** slot 1 runs in fresh domain A and
   produces durable results. Slot 2 runs in fresh domain B with the same
   campaign journal but without domain A's mounted artifacts. A slot-2 worker
   lifecycle intent in `/run/execution-repo` must reach settlement and bind a
   durable execution result through the authorized-root historical verification
   (host `VerifyHistorical`), with no `settlement_unverified` incident,
   `result not bound to candidate and output effects`, or cross-domain
   `discovery:` failure.
2. **Policy v3 recorded admission (I173):** the slot-2 `policy-slot2.json`
   snapshot records `admission_passed` and lifecycle/settlement counters from
   the durable journal; the policy verdict uses `admission_passed`, not a
   generic later recovery word. A truthful historical audit failure still stops
   before admission.
3. The runner records `settled_lifecycle_intents` and
   `bound_lifecycle_results` in its policy snapshot so settlement evidence is
   inspectable in the preserved campaign artifacts.

A slot-2 product-level failure after a durable settled lifecycle result is
recorded as a distinct later product defect (no A/B and no automatic resume).
R19 success is the targeted settlement/admission verification, not P1/P2
functional completion or release acceptance.

## Stop/continue policy v3

Policy `scripts/m5/c_only_policy_v3.py` is the frozen R19 decision rule:
slot 1 continues to slot 2 only after a product-level outcome or contained
stream failure with at least one observed slot-1 domain container, teardown
success, terminal status, no unknown cost, no open incident, no unsettled
intent, and no specific historical-audit/infrastructure/budget stop cause.
Historical audit failure, unknown cost, incident/quarantine, unsettled intent,
gateway/relay/attach/budget/infrastructure failure, capacity/preflight/SQLite
failure or unrecognized failure stops before slot 2 and leaves it pending.
Slot 2 ends the trial regardless; I169 is verified only from the recorded
`admission_passed` lifecycle admission passage.

## Post-GO gates and preparation checks

Local no-provider checks must pass before a new owner GO; no provider probe or
slot is run during preparation. After a new explicit owner GO referencing this
protocol body digest, the freeze record, candidate commit, binaries, helper,
configs, order, policy, evaluator and capacity plan, a **fresh R19
non-counted provider USD probe** for both models and live capacity/Podman/
config/baseline/order/cap/preflight checks must pass before slot 1; any
failure blocks both slots. R18's probe is never reused.

Preparation checks on 2026-12-20 (local, no provider call):
`2b3a2fc` clean clone/build, binaries hashed (`vibe` `ef079efb…0038b`,
`vibe-phaseb-linux-arm64` `34cbd634…2fb5b`, relay unchanged
`be031bd7…5fb`), R19 configs rendered/preflight PASS, policy v3 tests and R18
settlement regression pass, full gate GREEN on `2b3a2fc` (coverage `79.8%`),
and R18 signed criteria analysis recorded. No R19 campaign DB/root exists.

Protocol digest (SHA-256, digest line omitted): 5a7851c5e8d0bbb6d8e138af140bda2250f6c9c474ff1cede80ed378f5ff5d9d
