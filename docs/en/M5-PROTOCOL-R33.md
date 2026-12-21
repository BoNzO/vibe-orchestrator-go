# M5 R33 targeted C-only P1/P2 quality and reliable completion protocol

Status: prospective R33 protocol prepared for owner review on 2026-12-21.
**No R33 owner GO is recorded by this body alone; no measured slot or provider
probe is authorized until a new explicit owner GO references this exact
package.** R32 is closed FAIL and preserved (DB `open`, never resumed; slot 1
completed, slot 2 failed during initial planning with no unknown/incidents/
pending intents); R31/R30/R29/R28/R27/R26/R25/R24/R23 are closed and preserved
(R27 unrun after NO-GO; R29 DB `open` preserved, never resumed); R22 remains
closed and preserved; R21/R20/R19 remain stopped/untouched; R18 and all
historical evidence remain unchanged. Release remains **NO-GO / withheld**.

## Purpose and scope

R33 repeats the targeted two-slot C-only P1/P2 trial after the R32
deterministic planner prompt regression was corrected in code candidate
`0c8395e`:

1. **Reverted over-constrained planner prompt (I180):** Planner X prompt keeps
   canonical expected-file paths, complete interface/declaration file coverage
   and no cross-task placeholder methods, but removes the R31-added
   consistency paragraph that made P2 planning deterministically hit 8192
   output tokens and fail the read-only stream check on both attempts. The
   companion reviewer REPLAN boundary (I148) requests REWORK with a concrete
   in-scope compatible fix (e.g., absent JSON field vs empty value) instead of
   REPLAN when possible, and guest REPLAN stops blocked cleanly (I181).
2. **Retained bounded planner retry (I182):** initial planning retries exactly
   once on contained `read-only launcher: invalid event stream`, returning the
   run from created to planning without partial plan or intent replay and
   failing closed after two consecutive failures; other planner errors are not
   retried.
3. **Inherited fixes live-revalidated together:** per-model explicit normalized
   response ceiling 2 MiB token-priced / 1 MiB character-priced (I162),
   run-namespaced repair task IDs and absent-protected-test reviewer semantics
   (I148/I177), mapped PRD constraints plus bounded review/failed-gate feedback
   in developer prompts (I179), typed `loop_checks_failed` remote repair
   trigger (I177), run-only public test paths with task-scope repository tests
   (I177), failure-focused excerpts (I175), task-increment reviewer scope with
   minor-not-blocking policy (I148), and the P1 completed end-to-end flow
   proven in R29/R30/R31/R32.
4. **Unchanged frozen protocol parameters:** campaign/per-run cost caps stay
   **1.00 USD**; token caps stay `max_input_tokens=16000000`,
   `max_output_tokens=393216`; deadline **2 hours**; `max_attempts=2` remains
   frozen per `M5-RATIFICATION`; unknown cost fails closed.

R33 is not a full functional campaign, not A/B and not release acceptance.
Even if R33 passes, the functional threshold requires a later separate C-only
15-slot qualification and owner release sign-off.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r33`; root `~/AIorchestrator/m5-measured-r33/20261221T180000Z`; run IDs `r33-s01-p1-r1-c`, `r33-s02-p2-r1-c`; R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 IDs/roots/fixtures/probes/results never reused. |
| Scope | Exactly **2 consecutive arm C slots** on fresh fixtures and fresh per-slot VMs: slot 1 `P1-R1-C`, slot 2 `P2-R1-C`. No A/B slot. |
| Run order | `tests/benchmark/m5/run-order-r33-c-only.csv` SHA-256 `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` (same immutable 2-slot C order). |
| Code candidate | Commit `0c8395e59239ff91a85d4b14d951344687ed40dd` (`0c8395e`): removes the over-constrained planner consistency paragraph that caused deterministic 8192-token P2 planner failures; keeps canonical expected-files/completeness/no-cross-task-placeholder rules, reviewer REPLAN boundary (I148), clean guest REPLAN stop (I181), bounded planner retry (I182), per-model response ceiling (I162), run-namespaced repair tasks/absent-protected-test semantics, mapped PRD constraints, remote repair trigger, run-only public test paths and failure-focused excerpts. Clean gate GREEN on commit, coverage `79.9%` (floor `79%`), 176 invariants. |
| Public controls | P1/P2 control patches under `tests/benchmark/m5/public/controls/`; public tests `p1/m5_public_test.go.txt` SHA-256 `e6059cdd…87295`, `p2/m5_public_test.go.txt` SHA-256 `d9a6b213…a02a`. |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170; `/private/tmp` refused). |
| Configs / relay | New `measured-configs-r33` rendered from frozen R22 base with campaign `m5-measured-r33`, protocol `M5-R33`, persistent baseline root, actual relay hash `70f399249dedcadc8ccba16cadae51d12e80fc386adc6503bd43edae8c1a9bf6`; manifest `6e6457d6ed1b7177bccc085473c992d1de379acfd166518f14e5b2c9ec9f772e`. P1/P2 bind public test target in `protected_paths` and `run_only_protected_paths`, run `go test ./...` at run scope only, run `go build ./...` + `go vet ./...` + repository `go test ./...` at task scope, keep `max_attempts=2`, and expose the public test source in the message. |
| Caps / deadline | Campaign ceiling **1.00 USD**, per-run ceiling **1.00 USD**; static arm C budget `100` requests / `3.21 USD` unchanged; run token caps `max_input_tokens=16000000`, `max_output_tokens=393216`; deadline **2 hours**; unknown cost fails closed. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; canonical Y deepseek-v4.1-flash (API `deepseek-v4.1-flash`), X/R claude-haiku-5-5 (API `claude-haiku-5-5`); per-request worst cases: DeepSeek `0.1081344 USD`, Claude `0.557056 USD`; per-model normalized response caps 2 MiB / 1 MiB. |
| Capacity | [M5-CAPACITY-PLAN-R33](M5-CAPACITY-PLAN-R33.md): preflight >= 80 GiB, floor >= 48 GiB, retained <= 31 GiB, transient VM 20 GiB, SQLite reserve >= 10 GiB, VMs `vibe-m5r33-s<NN>`. |

## Live pass criteria (all mandatory)

For both P1 `r33-s01-p1-r1-c` and P2 `r33-s02-p2-r1-c` in fresh domains/VMs:

- both runs finish **`completed`** (not merely failed with a candidate);
- mandatory public PRD checks are green at run scope, recorded as
  `public_checks_passed: true` in each slot policy snapshot (no red or missing
  public run manifest); repair findings are shown to the agent and completion
  is impossible while any run manifest is failed;
- verification and review conclude successfully (no blocked/rework failure);
- **no open execution/domain incident**, no `launch_uncertain`/`settlement_unverified`,
  no pending intent at end;
- **zero unknown calls**, no unresolved reservation, observed cost within the
  frozen caps;
- P1/P2 public PRD contracts satisfied, including P1 observable
  `DUPLICATE_INPUT` (proven in R29/R30/R31/R32) and P2 missing-room rejection,
  second-cancel refusal plus room/stylist/idempotency behavior; the
  independent protected evaluator remains separate and signed.

A pass freezes that candidate, then a separate 15-slot C-only qualification
campaign (P1–P5 × three repetitions) with independent signed evaluation may be
prepared under a new owner GO. A failure leaves R33 preserved and does not
start A/B or another full campaign as a debugger.

## Post-GO gates and preparation checks

After a new explicit owner GO referencing this protocol body digest, freeze,
candidate commit, binaries, helper, configs, order, policy, probe v3,
evaluator, token caps and capacity plan: run exactly one fresh R33 non-counted
probe per model through `scripts/m5/usd_probe_v3.py` (sanitized diagnostic
JSON for each outcome; no retry); then live capacity >= 80 GiB + Podman policy
(only stopped default/R12) + config/baseline/order/cap/policy/binary/helper/
evaluator verification must pass before slot 1. Any probe or preflight failure
blocks both slots and is recorded without retry. R32/R31/R30/R29/R28/R27/R26/
R25/R24/R23/R22/R21/R20/R19 are not retried or reused.

Preparation on 2026-12-21 (local, no provider call): clean clone/build of
`0c8395e` hashed; R33 configs rendered/preflight PASS; runner local digest
preflight PASS; public controls PASS; full gate GREEN on `0c8395e` (coverage
`79.8%`, 176 invariants). No R33 campaign DB/root exists.

## Historical A/B declaration (frozen before any R33 run)

Historical A and B arms (R6 and later historical campaigns) were measured on
older code candidates, baselines/settings snapshots and campaign identities.
They are **not rerun** for R33/debugging and **must not be numerically compared**
to a new R33/final candidate as if they were matched paired trials. Historical
A/B data may be referenced only as immutable historical context. No new A/B
campaign is planned for debugging; the qualification threshold is computed
from the independent signed C-only 15-slot evaluation.

## Release boundary

Production GO still requires the independent signed C result **>=135/150**
criteria on the frozen final candidate, all applicable security/recovery gates
green, and a separate owner release sign-off. R33 pass alone is not release
acceptance; the release remains **NO-GO**.

Protocol digest (SHA-256, digest line omitted): 4b6d1dfed68c4cfd127f386daf56a9fabd821d5d9e45aac3f61d7799e176be4a
