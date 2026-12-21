# M5 R35 P2-only targeted C-only quality and reliable completion protocol

Status: prospective R35 P2-only protocol prepared on 2026-12-21 after the owner
recorded **NO-GO for R34** and directed a new P2-only package with new freeze
and GO, same limits and mandatory probe/preflight. **No R35 owner GO is
recorded by this body alone; no measured slot or provider probe is authorized
until a new explicit owner GO references this exact package.** R34 was never
run (NO-GO, frozen only); R33 is closed FAIL and preserved (DB `open`, never
resumed); R32/R31/R30/R29/R28/R27/R26/R25/R24/R23 are closed and preserved
(R27 unrun after NO-GO; R29 DB `open` preserved, never resumed); R22 remains
closed and preserved; R21/R20/R19 remain stopped/untouched; R18 and all
historical evidence remain unchanged. Release remains **NO-GO / withheld**.

## Purpose and scope

R35 runs **only P2-R1-C** on fresh fixtures and a fresh VM after the R33
contained read-only relay cleanup defect was fixed in code candidate
`29f70a2`:

1. **Contained read-only failure removes the relay (I183):** when a read-only
   agent container is confirmed exited/inactive and the launch still fails
   deterministically (invalid event stream or non-zero exit), the per-intent
   relay is stopped and removed before returning (as in the worker launcher),
   so a leftover `io.vibe.managed=relay` container cannot poison the next
   execution preflight inventory in the same slot.
2. **Retained bounded planner retry (I182) and R32-reverted planner prompt
   (I180):** initial planning retries exactly once on contained `read-only
   launcher: invalid event stream`, returning the run from created to planning
   without partial plan or intent replay and failing closed after two
   consecutive failures; the planner prompt keeps canonical expected-file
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
   minor-not-blocking policy (I148).
4. **Unchanged frozen protocol parameters:** campaign/per-run cost caps stay
   **1.00 USD**; token caps stay `max_input_tokens=16000000`,
   `max_output_tokens=393216`; deadline **2 hours**; `max_attempts=2` remains
   frozen per `M5-RATIFICATION`; unknown cost fails closed.

P1 live results from R29/R30/R31/R32/R33 remain diagnostic evidence only and
are **not transferable** to the final 15-slot C-only qualification of the
definitive candidate. R35 is not a full campaign, not A/B and not release
acceptance. If P2 passes, the owner direction is to proceed with P3–P5 under
new frozen packages/owner GO; P1 returns in the final C-only 15-slot
qualification.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r35`; root `~/AIorchestrator/m5-measured-r35/20261221T200000Z`; run ID `r35-s01-p2-r1-c`; R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 IDs/roots/fixtures/probes/results never reused. |
| Scope | Exactly **1 arm C slot** on fresh fixture and fresh VM: slot 1 `P2-R1-C` only. No P1 slot, no A/B slot. |
| Run order | `tests/benchmark/m5/run-order-r35-p2only-c.csv` SHA-256 `1b41e197874559f396aa46556fb143ecd0c018910d6e01d1e640348cb5c591e9` (single immutable P2-R1-C row). |
| Code candidate | Commit `29f70a24b85999f5bbceea0dd27f294032523880` (`29f70a2`): stops and removes the per-intent relay when a read-only launcher fails deterministically after its agent container is confirmed exited/inactive (I183); includes `0c8395e` reverted over-constrained planner paragraph that caused R31/R32 deterministic 8192-token planner failures, bounded one-time planner retry (I182), clean guest REPLAN stop (I181), reviewer REPLAN boundary (I148), per-model response ceiling (I162), run-namespaced repair tasks/absent-protected-test semantics (I148/I177), mapped PRD constraints (I179), remote repair trigger (I177), run-only public test paths (I177), failure-focused excerpts (I175), task-increment reviewer scope (I148). Clean gate GREEN on commit, coverage `79.9%` (floor `79%`), 177 invariants. |
| Public controls | P2 control patch under `tests/benchmark/m5/public/controls/`; P2 public test `p2/m5_public_test.go.txt` SHA-256 `d9a6b213521b85ba0b97f9dea632bb5bd81b590f465f9dc13f8ddf20dea0a02a`. |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170; `/private/tmp` refused). |
| Configs / relay | New `measured-configs-r35-p2only` rendered from frozen R22 base with campaign `m5-measured-r35`, protocol `M5-R35`, persistent baseline root, actual relay hash `70f399249dedcadc8ccba16cadae51d12e80fc386adc6503bd43edae8c1a9bf6`; manifest `14fe9c59899764af1dfad134faf9cc7ec7b6ebbd0656fa53a67f61330e59accf`. P2 binds public test target in `protected_paths` and `run_only_protected_paths`, runs `go test ./...` at run scope only, runs `go build ./...` + `go vet ./...` + repository `go test ./...` at task scope, keeps `max_attempts=2`, and exposes the public test source in the message. |
| Caps / deadline | Campaign ceiling **1.00 USD**, per-run ceiling **1.00 USD**; static arm C budget `100` requests / `3.21 USD` unchanged; run token caps `max_input_tokens=16000000`, `max_output_tokens=393216`; deadline **2 hours**; unknown cost fails closed. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; canonical Y deepseek-v4.1-flash (API `deepseek-v4.1-flash`), X/R claude-haiku-5-5 (API `claude-haiku-5-5`); per-request worst cases: DeepSeek `0.1081344 USD`, Claude `0.557056 USD`; per-model normalized response caps 2 MiB / 1 MiB. |
| Capacity | [M5-CAPACITY-PLAN-R35-P2ONLY](M5-CAPACITY-PLAN-R35-P2ONLY.md): preflight >= 80 GiB, floor >= 48 GiB, retained <= 31 GiB, transient VM 20 GiB, SQLite reserve >= 10 GiB, VM `vibe-m5r35-s01`. |

## Live pass criteria (all mandatory)

For P2 `r35-s01-p2-r1-c` in a fresh domain/VM:

- the run finishes **`completed`** (not merely failed with a candidate);
- mandatory public P2 PRD checks are green at run scope, recorded as
  `public_checks_passed: true` in the slot policy snapshot (no red or missing
  public run manifest); repair findings are shown to the agent and completion
  is impossible while any run manifest is failed;
- verification and review conclude successfully (no blocked/rework failure);
- **no open execution/domain incident**, no `launch_uncertain`/`settlement_unverified`,
  no pending intent at end;
- **zero unknown calls**, no unresolved reservation, observed cost within the
  frozen caps;
- P2 public PRD contract satisfied: missing-room rejection, second-cancel
  refusal plus room/stylist/idempotency behavior; the independent protected
  evaluator remains separate and signed.

A pass freezes that candidate. The owner direction is then to proceed with
P3–P5 under new frozen packages and explicit owner GO; P1 returns in the final
C-only 15-slot qualification (P1–P5 × three repetitions) with independent
signed evaluation on the definitive candidate. A failure leaves R35 preserved
and does not start A/B or another full campaign as a debugger.

## Post-GO gates and preparation checks

After a new explicit owner GO referencing this protocol body digest, freeze,
candidate commit, binaries, helper, configs, order, policy, probe v3,
evaluator, token caps and capacity plan: run exactly one fresh R35 non-counted
probe per model through `scripts/m5/usd_probe_v3.py` (sanitized diagnostic
JSON for each outcome; no retry); then live capacity >= 80 GiB + Podman policy
(only stopped default/R12) + config/baseline/order/cap/policy/binary/helper/
evaluator verification must pass before the slot. Any probe or preflight
failure blocks the slot and is recorded without retry. R34/R33/R32/R31/R30/
R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19 are not retried or reused.

Preparation on 2026-12-21 (local, no provider call): clean clone/build of
`29f70a2` hashed; R35 configs rendered/preflight PASS; runner local digest
preflight PASS; public controls PASS; full gate GREEN on `29f70a2` (coverage
`79.9%`, 177 invariants). No R35 campaign DB/root exists.

## Historical A/B declaration (frozen before any R35 run)

Historical A and B arms (R6 and later historical campaigns) were measured on
older code candidates, baselines/settings snapshots and campaign identities.
They are **not rerun** for R35/debugging and **must not be numerically compared**
to a new R35/final candidate as if they were matched paired trials. Historical
A/B data may be referenced only as immutable historical context. No new A/B
campaign is planned for debugging; the qualification threshold is computed
from the independent signed C-only 15-slot evaluation.

## Release boundary

Production GO still requires the independent signed C result **>=135/150**
criteria on the frozen final candidate, all applicable security/recovery gates
green, and a separate owner release sign-off. R35 P2 pass alone is not release
acceptance; the release remains **NO-GO**.

Protocol digest (SHA-256, digest line omitted): 0f4d2f26e1ca56311c84dbdc19c94d09b4276f2e6f964495d6e4ff71f8a5597a
