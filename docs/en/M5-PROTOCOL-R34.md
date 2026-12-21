# M5 R34 targeted C-only P1/P2 quality and reliable completion protocol

Status: prospective R34 protocol prepared for owner review on 2026-12-21.
**No R34 owner GO is recorded by this body alone; no measured slot or provider
probe is authorized until a new explicit owner GO references this exact
package.** R32 is closed FAIL and preserved (DB `open`, never resumed; slot 1
completed, slot 2 failed during initial planning with no unknown/incidents/
pending intents); R31/R30/R29/R28/R27/R26/R25/R24/R23 are closed and preserved
(R27 unrun after NO-GO; R29 DB `open` preserved, never resumed); R22 remains
closed and preserved; R21/R20/R19 remain stopped/untouched; R18 and all
historical evidence remain unchanged. Release remains **NO-GO / withheld**.

## Purpose and scope

R34 repeats the targeted two-slot C-only P1/P2 trial after the R32
deterministic planner prompt regression was corrected in code candidate
`29f70a2`:

1. **Contained read-only failure removes the relay (I183):** when a
   read-only agent container is confirmed exited/inactive and the launch still
   fails deterministically (invalid event stream or non-zero exit), the relay
   container is stopped and removed before returning (like the worker
   launcher), so a leftover `managed=relay` container cannot poison the next
   execution preflight inventory in the same slot. The R33 fix removes only
   the relay on contained failure; planner/reviewer behavior is unchanged.
2. **Retained bounded planner retry (I182) and reverted planner prompt (I180):**
   initial planning retries exactly once on contained `read-only launcher:
   invalid event stream`, returning the run from created to planning without
   partial plan or intent replay and failing closed after two consecutive
   failures; the R32-reverted planner prompt keeps canonical expected-file
   scope, expected-files completeness/no cross-task placeholders, reviewer
   REPLAN boundary (I148) and clean guest REPLAN stop (I181). R33 proved this
   live: first planner attempt failed contained, retry succeeded and produced
   an approved plan.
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

R34 is not a full functional campaign, not A/B and not release acceptance.
Even if R34 passes, the functional threshold requires a later separate C-only
15-slot qualification and owner release sign-off.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r34`; root `~/AIorchestrator/m5-measured-r34/20261221T190000Z`; run IDs `r34-s01-p1-r1-c`, `r34-s02-p2-r1-c`; R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 IDs/roots/fixtures/probes/results never reused. |
| Scope | Exactly **2 consecutive arm C slots** on fresh fixtures and fresh per-slot VMs: slot 1 `P1-R1-C`, slot 2 `P2-R1-C`. No A/B slot. |
| Run order | `tests/benchmark/m5/run-order-r34-c-only.csv` SHA-256 `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` (same immutable 2-slot C order). |
| Code candidate | Commit `29f70a24b85999f5bbceea0dd27f294032523880` (`29f70a2`): stops and removes the per-intent relay when a read-only launcher fails deterministically after its agent container is confirmed exited/inactive, so a leftover `managed=relay` container cannot poison the next preflight inventory (I183); includes `0c8395e` reverted over-constrained planner paragraph that caused R31/R32 deterministic 8192-token planner failures, bounded one-time planner retry (I182), clean guest REPLAN stop (I181), reviewer REPLAN boundary (I148), per-model response ceiling (I162), run-namespaced repair tasks/absent-protected-test semantics (I148/I177), mapped PRD constraints (I179), remote repair trigger (I177), run-only public test paths (I177), failure-focused excerpts (I175), task-increment reviewer scope (I148). Clean gate GREEN on commit, coverage `79.9%` (floor `79%`), 177 invariants. |
| Public controls | P1/P2 control patches under `tests/benchmark/m5/public/controls/`; public tests `p1/m5_public_test.go.txt` SHA-256 `e6059cdd…87295`, `p2/m5_public_test.go.txt` SHA-256 `d9a6b213…a02a`. |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170; `/private/tmp` refused). |
| Configs / relay | New `measured-configs-r34` rendered from frozen R22 base with campaign `m5-measured-r34`, protocol `M5-R34`, persistent baseline root, actual relay hash `70f399249dedcadc8ccba16cadae51d12e80fc386adc6503bd43edae8c1a9bf6`; manifest `cf91349bd626bdf8b880e169d4c9f408af249fd1fdb4505518bc286db84ac53a`. P1/P2 bind public test target in `protected_paths` and `run_only_protected_paths`, run `go test ./...` at run scope only, run `go build ./...` + `go vet ./...` + repository `go test ./...` at task scope, keep `max_attempts=2`, and expose the public test source in the message. |
| Caps / deadline | Campaign ceiling **1.00 USD**, per-run ceiling **1.00 USD**; static arm C budget `100` requests / `3.21 USD` unchanged; run token caps `max_input_tokens=16000000`, `max_output_tokens=393216`; deadline **2 hours**; unknown cost fails closed. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; canonical Y deepseek-v4.1-flash (API `deepseek-v4.1-flash`), X/R claude-haiku-5-5 (API `claude-haiku-5-5`); per-request worst cases: DeepSeek `0.1081344 USD`, Claude `0.557056 USD`; per-model normalized response caps 2 MiB / 1 MiB. |
| Capacity | [M5-CAPACITY-PLAN-R34](M5-CAPACITY-PLAN-R34.md): preflight >= 80 GiB, floor >= 48 GiB, retained <= 31 GiB, transient VM 20 GiB, SQLite reserve >= 10 GiB, VMs `vibe-m5r34-s<NN>`. |

## Live pass criteria (all mandatory)

For both P1 `r34-s01-p1-r1-c` and P2 `r34-s02-p2-r1-c` in fresh domains/VMs:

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
  `DUPLICATE_INPUT` (proven in R29/R30/R31/R32/R33) and P2 missing-room rejection,
  second-cancel refusal plus room/stylist/idempotency behavior; the
  independent protected evaluator remains separate and signed.

A pass freezes that candidate, then a separate 15-slot C-only qualification
campaign (P1–P5 × three repetitions) with independent signed evaluation may be
prepared under a new owner GO. A failure leaves R34 preserved and does not
start A/B or another full campaign as a debugger.

## Post-GO gates and preparation checks

After a new explicit owner GO referencing this protocol body digest, freeze,
candidate commit, binaries, helper, configs, order, policy, probe v3,
evaluator, token caps and capacity plan: run exactly one fresh R34 non-counted
probe per model through `scripts/m5/usd_probe_v3.py` (sanitized diagnostic
JSON for each outcome; no retry); then live capacity >= 80 GiB + Podman policy
(only stopped default/R12) + config/baseline/order/cap/policy/binary/helper/
evaluator verification must pass before slot 1. Any probe or preflight failure
blocks both slots and is recorded without retry. R32/R31/R30/R29/R28/R27/R26/
R25/R24/R23/R22/R21/R20/R19 are not retried or reused.

Preparation on 2026-12-21 (local, no provider call): clean clone/build of
`29f70a2` hashed; R34 configs rendered/preflight PASS; runner local digest
preflight PASS; public controls PASS; full gate GREEN on `29f70a2` (coverage
`79.8%`, 176 invariants). No R34 campaign DB/root exists.

## Historical A/B declaration (frozen before any R34 run)

Historical A and B arms (R6 and later historical campaigns) were measured on
older code candidates, baselines/settings snapshots and campaign identities.
They are **not rerun** for R34/debugging and **must not be numerically compared**
to a new R34/final candidate as if they were matched paired trials. Historical
A/B data may be referenced only as immutable historical context. No new A/B
campaign is planned for debugging; the qualification threshold is computed
from the independent signed C-only 15-slot evaluation.

## Release boundary

Production GO still requires the independent signed C result **>=135/150**
criteria on the frozen final candidate, all applicable security/recovery gates
green, and a separate owner release sign-off. R34 pass alone is not release
acceptance; the release remains **NO-GO**.

Protocol digest (SHA-256, digest line omitted): ca6577a3029bfbfeebfa0034131e8aec80a85208536597b3f4e3dc233d09ed34
