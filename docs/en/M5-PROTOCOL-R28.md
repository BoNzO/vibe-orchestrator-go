# M5 R28 targeted C-only P1/P2 quality and reliable completion protocol

Status: prospective R28 protocol prepared for owner review on 2026-12-21.
**No R28 owner GO is recorded by this body alone; no measured slot or provider
probe is authorized until a new explicit owner GO references this exact
package.** R27 was frozen but closed **NO-GO by the owner and never run**
(`M5-OWNER-DECISION-R27.md`); R26 is closed FAIL and preserved (DB `open`,
never resumed; both slots failed); R25/R24/R23 are closed FAIL and preserved
(DB `open`, never resumed); R22 remains closed and preserved; R21/R20/R19
remain stopped/untouched; R18 and all historical evidence remain unchanged.
Release remains **NO-GO / withheld**.

## Purpose and scope

R28 is the first prospective live package that can verify both concrete
R26-driven changes under a single explicit owner GO:

1. **Canonical planner file scope for P1 (I178):** `BuildPlannerPrompt`
   requires `expected_files` entries to be exact repository-relative file
   paths using forward slashes, forbids directory paths or trailing slashes,
   globs, absolute paths, `.`/`..` segments and reserved version-control/
   orchestrator metadata directories, and asks the planner to inspect the
   repository and list each generated artifact file explicitly. Plan
   acceptance continues to reject a non-canonical path such as `schemas/`
   before any worker starts.
2. **Mapped PRD constraints plus rework evidence for P2 (I179):** every
   developer attempt prompt, including hardened offline rework attempts, now
   includes the authoritative PRD requirement text and acceptance criteria
   for the requirement IDs mapped to the task (only those IDs), alongside the
   existing bounded latest-attempt review verdict/rationale/findings and
   failed-gate feedback (command, exit status and failure-focused excerpt such
   as the failed test). This directly addresses the R26 P2 task 2 attempt 2
   prompt, which carried the review rework reason but not FR-01's constraint
   that different stylists in different rooms may share an interval. Hermetic
   tests pin the full combination.
3. **Inherited fixes:** typed `loop_checks_failed` remote protocol class for
   bounded run-scope repair (I177), run-only public test paths with
   task-scope repository tests (I177), failure-focused bounded/redacted
   excerpts (I175), and task-increment reviewer scope with minor-not-blocking
   policy (I148).
4. **Unchanged frozen protocol parameters:** campaign/per-run cost caps stay
   **1.00 USD**; token caps stay `max_input_tokens=16000000`,
   `max_output_tokens=393216`; deadline **2 hours**; `max_attempts=2` remains
   frozen per `M5-RATIFICATION`; unknown cost fails closed.

R28 is not a full functional campaign, not A/B and not release acceptance.
Even if R28 passes, the functional threshold requires a later separate C-only
15-slot qualification and owner release sign-off.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r28`; root `~/AIorchestrator/m5-measured-r28/20261221T090000Z`; run IDs `r28-s01-p1-r1-c`, `r28-s02-p2-r1-c`; R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 IDs/roots/fixtures/probes/results never reused. |
| Scope | Exactly **2 consecutive arm C slots** on fresh fixtures and fresh per-slot VMs: slot 1 `P1-R1-C`, slot 2 `P2-R1-C`. No A/B slot. |
| Run order | `tests/benchmark/m5/run-order-r28-c-only.csv` SHA-256 `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` (same immutable 2-slot C order). |
| Code candidate | Commit `bd7354882241e2488bc0ee1a5c9ce2bf661f3933` (`bd73548`): carries mapped PRD requirement text/acceptance criteria into developer attempt prompts alongside bounded review/failed-gate feedback (I179), inherits `4a79228` canonical planner file-path prompt guidance (I178), `79720b4` task-increment reviewer scope/minor-not-blocking policy (I148), `94a347a` remote checks-failed repair trigger (I177), `afe239f` run-only public test paths, failure-focused excerpts and bounded repair. Clean gate GREEN on commit, coverage `79.8%` (floor `79%`), 173 invariants. |
| Public controls | P1/P2 control patches under `tests/benchmark/m5/public/controls/`; public tests `p1/m5_public_test.go.txt` SHA-256 `e6059cdd…87295`, `p2/m5_public_test.go.txt` SHA-256 `d9a6b213…a02a`. |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170; `/private/tmp` refused). |
| Configs / relay | New `measured-configs-r28` rendered from frozen R22 base with campaign `m5-measured-r28`, protocol `M5-R28`, persistent baseline root, actual relay hash `70f399249dedcadc8ccba16cadae51d12e80fc386adc6503bd43edae8c1a9bf6`; manifest `3ea3a2fde249c108c333808b9631f743008b623fc5650bacf04e38e2e9dd6ed3`. P1/P2 bind public test target in `protected_paths` and `run_only_protected_paths`, run `go test ./...` at run scope only, run `go build ./...` + `go vet ./...` + repository `go test ./...` at task scope, keep `max_attempts=2`, and expose the public test source in the message. |
| Caps / deadline | Campaign ceiling **1.00 USD**, per-run ceiling **1.00 USD**; static arm C budget `100` requests / `3.21 USD` unchanged; run token caps `max_input_tokens=16000000`, `max_output_tokens=393216`; deadline **2 hours**; unknown cost fails closed. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; canonical Y deepseek-v4.1-flash (API `deepseek-v4.1-flash`), X/R claude-haiku-5-5 (API `claude-haiku-5-5`); pinned reservations `0.557056` / `0.1081344 USD`. |
| Capacity | [M5-CAPACITY-PLAN-R28](M5-CAPACITY-PLAN-R28.md): preflight >= 80 GiB, floor >= 48 GiB, retained <= 31 GiB, transient VM 20 GiB, SQLite reserve >= 10 GiB, VMs `vibe-m5r28-s<NN>`. |

## Live pass criteria (all mandatory)

For both P1 `r28-s01-p1-r1-c` and P2 `r28-s02-p2-r1-c` in fresh domains/VMs:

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
  `DUPLICATE_INPUT` and P2 second-cancel refusal plus room/stylist/idempotency
  behavior; the independent protected evaluator remains separate and signed.

A pass freezes that candidate, then a separate 15-slot C-only qualification
campaign (P1–P5 × three repetitions) with independent signed evaluation may be
prepared under a new owner GO. A failure leaves R28 preserved and does not
start A/B or another full campaign as a debugger.

## Post-GO gates and preparation checks

After a new explicit owner GO referencing this protocol body digest, freeze,
candidate commit, binaries, helper, configs, order, policy, probe v3,
evaluator, token caps and capacity plan: run exactly one fresh R28 non-counted
probe per model through `scripts/m5/usd_probe_v3.py` (sanitized diagnostic
JSON for each outcome; no retry); then live capacity >= 80 GiB + Podman policy
(only stopped default/R12) + config/baseline/order/cap/policy/binary/helper/
evaluator verification must pass before slot 1. Any probe or preflight failure
blocks both slots and is recorded without retry. R27/R26/R25/R24/R23/R22/R21/
R20/R19 are not retried or reused.

Preparation on 2026-12-21 (local, no provider call): clean clone/build of
`bd73548` hashed; R28 configs rendered/preflight PASS; runner local digest
preflight PASS; public controls PASS; full gate GREEN on `bd73548` (coverage
`79.8%`, 173 invariants). No R28 campaign DB/root exists.

## Historical A/B declaration (frozen before any R28 run)

Historical A and B arms (R6 and later historical campaigns) were measured on
older code candidates, baselines/settings snapshots and campaign identities.
They are **not rerun** for R28/debugging and **must not be numerically compared**
to a new R28/final candidate as if they were matched paired trials. Historical
A/B data may be referenced only as immutable historical context. No new A/B
campaign is planned for debugging; the qualification threshold is computed
from the independent signed C-only 15-slot evaluation.

## Release boundary

Production GO still requires the independent signed C result **>=135/150**
criteria on the frozen final candidate, all applicable security/recovery gates
green, and a separate owner release sign-off. R28 pass alone is not release
acceptance; the release remains **NO-GO**.

Protocol digest (SHA-256, digest line omitted): 67185fc124a74166cfbcb69a4830641dd07a00befb0acfa64bca0dbe814eb2b7
