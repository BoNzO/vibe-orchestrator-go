# M5 R32 targeted C-only P1/P2 quality and reliable completion protocol

Status: prospective R32 protocol prepared for owner review on 2026-12-21.
**No R32 owner GO is recorded by this body alone; no measured slot or provider
probe is authorized until a new explicit owner GO references this exact
package.** R31 is closed FAIL and preserved (DB `open`, never resumed; slot 1
completed, slot 2 failed during initial planning with no unknown/incidents/
pending intents); R30/R29/R28/R27/R26/R25/R24/R23 are closed and preserved
(R27 unrun after NO-GO; R29 DB `open` preserved, never resumed); R22 remains
closed and preserved; R21/R20/R19 remain stopped/untouched; R18 and all
historical evidence remain unchanged. Release remains **NO-GO / withheld**.

## Purpose and scope

R32 repeats the targeted two-slot C-only P1/P2 trial after the R31 planner
flakiness was addressed in code candidate `9db54fe`:

1. **Bounded initial planner retry (I182):** initial planning retries exactly
   once when the read-only planner fails with the contained
   `read-only launcher: invalid event stream`, returning the run from
   `created` to `planning` without persisting a partial plan or replaying a
   settled intent; a successful second attempt is accepted, two consecutive
   such failures fail closed after two total attempts, and other planner
   errors are not retried.
2. **Inherited R30/R31 fixes live-revalidated together:** guest REPLAN stops
   blocked cleanly without infrastructure error (I181), planner resolves
   contradictions/open questions into concrete internally consistent
   acceptance criteria and compatibility rules (I180), reviewer reserves
   REPLAN for plans unsatisfiable in task scope and requests REWORK for
   in-scope compatible fixes (I148), per-model explicit normalized response
   ceiling 2 MiB token-priced / 1 MiB character-priced (I162), planner
   expected-files completeness including interface implementations and no
   cross-task placeholders (I180), run-namespaced repair task IDs and
   absent-protected-test reviewer semantics (I148/I177), mapped PRD
   constraints plus bounded review/failed-gate feedback in developer prompts
   (I179), typed `loop_checks_failed` remote repair trigger (I177), run-only
   public test paths with task-scope repository tests (I177), failure-focused
   excerpts (I175), and task-increment reviewer scope/minor-not-blocking
   policy (I148).
3. **Unchanged frozen protocol parameters:** campaign/per-run cost caps stay
   **1.00 USD**; token caps stay `max_input_tokens=16000000`,
   `max_output_tokens=393216`; deadline **2 hours**; `max_attempts=2` remains
   frozen per `M5-RATIFICATION`; unknown cost fails closed.

R32 is not a full functional campaign, not A/B and not release acceptance.
Even if R32 passes, the functional threshold requires a later separate C-only
15-slot qualification and owner release sign-off.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r32`; root `~/AIorchestrator/m5-measured-r32/20261221T170000Z`; run IDs `r32-s01-p1-r1-c`, `r32-s02-p2-r1-c`; R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 IDs/roots/fixtures/probes/results never reused. |
| Scope | Exactly **2 consecutive arm C slots** on fresh fixtures and fresh per-slot VMs: slot 1 `P1-R1-C`, slot 2 `P2-R1-C`. No A/B slot. |
| Run order | `tests/benchmark/m5/run-order-r32-c-only.csv` SHA-256 `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` (same immutable 2-slot C order). |
| Code candidate | Commit `9db54fe7a869f3bc31c3db7c00dc01a8c9befb32` (`9db54fe`): bounded one-time initial planner retry on contained read-only invalid event stream (I182); includes `17242bc`/`df292e3` guest REPLAN clean stop, planner consistency rules, reviewer REPLAN boundary; inherits `91438f9` per-model response ceiling and planner expected-files completeness, `42c4c2f` run-namespaced repair tasks and absent-protected-test semantics, `bd73548` mapped PRD constraints, `4a79228` canonical planner paths, `79720b4` task-increment reviewer scope, `94a347a` remote repair trigger, `afe239f` run-only public test paths and failure-focused excerpts. Clean gate GREEN on commit, coverage `79.9%` (floor `79%`), 176 invariants. |
| Public controls | P1/P2 control patches under `tests/benchmark/m5/public/controls/`; public tests `p1/m5_public_test.go.txt` SHA-256 `e6059cdd…87295`, `p2/m5_public_test.go.txt` SHA-256 `d9a6b213…a02a`. |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170; `/private/tmp` refused). |
| Configs / relay | New `measured-configs-r32` rendered from frozen R22 base with campaign `m5-measured-r32`, protocol `M5-R32`, persistent baseline root, actual relay hash `70f399249dedcadc8ccba16cadae51d12e80fc386adc6503bd43edae8c1a9bf6`; manifest `3db082a0da55646cc4d78d4999acba0925fde00b21dca408af3100ccae9ceff8`. P1/P2 bind public test target in `protected_paths` and `run_only_protected_paths`, run `go test ./...` at run scope only, run `go build ./...` + `go vet ./...` + repository `go test ./...` at task scope, keep `max_attempts=2`, and expose the public test source in the message. |
| Caps / deadline | Campaign ceiling **1.00 USD**, per-run ceiling **1.00 USD**; static arm C budget `100` requests / `3.21 USD` unchanged; run token caps `max_input_tokens=16000000`, `max_output_tokens=393216`; deadline **2 hours**; unknown cost fails closed. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; canonical Y deepseek-v4.1-flash (API `deepseek-v4.1-flash`), X/R claude-haiku-5-5 (API `claude-haiku-5-5`); per-request worst cases: DeepSeek `0.1081344 USD`, Claude `0.557056 USD`; per-model normalized response caps 2 MiB / 1 MiB. |
| Capacity | [M5-CAPACITY-PLAN-R32](M5-CAPACITY-PLAN-R32.md): preflight >= 80 GiB, floor >= 48 GiB, retained <= 31 GiB, transient VM 20 GiB, SQLite reserve >= 10 GiB, VMs `vibe-m5r32-s<NN>`. |

## Live pass criteria (all mandatory)

For both P1 `r32-s01-p1-r1-c` and P2 `r32-s02-p2-r1-c` in fresh domains/VMs:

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
  `DUPLICATE_INPUT` (proven in R29/R30/R31) and P2 missing-room rejection,
  second-cancel refusal plus room/stylist/idempotency behavior; the
  independent protected evaluator remains separate and signed.

A pass freezes that candidate, then a separate 15-slot C-only qualification
campaign (P1–P5 × three repetitions) with independent signed evaluation may be
prepared under a new owner GO. A failure leaves R32 preserved and does not
start A/B or another full campaign as a debugger.

## Post-GO gates and preparation checks

After a new explicit owner GO referencing this protocol body digest, freeze,
candidate commit, binaries, helper, configs, order, policy, probe v3,
evaluator, token caps and capacity plan: run exactly one fresh R32 non-counted
probe per model through `scripts/m5/usd_probe_v3.py` (sanitized diagnostic
JSON for each outcome; no retry); then live capacity >= 80 GiB + Podman policy
(only stopped default/R12) + config/baseline/order/cap/policy/binary/helper/
evaluator verification must pass before slot 1. Any probe or preflight failure
blocks both slots and is recorded without retry. R31/R30/R29/R28/R27/R26/R25/
R24/R23/R22/R21/R20/R19 are not retried or reused.

Preparation on 2026-12-21 (local, no provider call): clean clone/build of
`9db54fe` hashed; R32 configs rendered/preflight PASS; runner local digest
preflight PASS; public controls PASS; full gate GREEN on `9db54fe` (coverage
`79.9%`, 176 invariants). No R32 campaign DB/root exists.

## Historical A/B declaration (frozen before any R32 run)

Historical A and B arms (R6 and later historical campaigns) were measured on
older code candidates, baselines/settings snapshots and campaign identities.
They are **not rerun** for R32/debugging and **must not be numerically compared**
to a new R32/final candidate as if they were matched paired trials. Historical
A/B data may be referenced only as immutable historical context. No new A/B
campaign is planned for debugging; the qualification threshold is computed
from the independent signed C-only 15-slot evaluation.

## Release boundary

Production GO still requires the independent signed C result **>=135/150**
criteria on the frozen final candidate, all applicable security/recovery gates
green, and a separate owner release sign-off. R32 pass alone is not release
acceptance; the release remains **NO-GO**.

Protocol digest (SHA-256, digest line omitted): 0a072f32746fe6ec85669cfa5d56f18395cd59f8ac3cb1f969248fcd034844d2
