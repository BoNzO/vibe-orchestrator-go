# M5 R26 targeted C-only P1/P2 quality and reliable completion protocol

Status: prospective R26 protocol prepared for owner review on 2026-12-20.
**No R26 owner GO is recorded by this body alone; no measured slot or provider
probe is authorized until a new explicit owner GO references this exact
package.** R25 is closed FAIL and preserved (DB `open`, never resumed; both
slots failed); R24 is closed FAIL and preserved (DB `open`, never resumed;
slot 2 remaining pending); R23 remains closed FAIL and preserved; R22 remains
closed and preserved; R21/R20/R19 remain stopped/untouched; R18 and all
historical evidence remain unchanged. Release remains **NO-GO / withheld**.

## Purpose and scope

R26 repeats the targeted two-slot C-only P1/P2 trial after the two R25
findings were fixed in code candidate `79720b4`:

1. **Remote checks-failed repair trigger (I177):** host `loop_verify_run`
   carries a typed `loop_checks_failed` wire code and the guest restores
   `verification.ErrChecksFailed`, so a failed run-scope public check creates
   bounded durable repair tasks over the union of plan-authorized expected
   files, shows the concrete finding in the developer prompt, and keeps
   completion unreachable until fresh run-scope verification is green or
   repair budget is exhausted. The earlier web of task-local build/vet/test
   checks and run-only public test paths (I175/I148) remains.
2. **Task-increment review scope (I148):** reviewer R and supervisor X judge
   only the listed task files against the task acceptance criteria at the
   interfaces they implement; unchanged callers and later-task wiring outside
   the task file list are out of scope, a concern whose fix requires files
   outside the list is not blocking and must not choose REWORK, and REWORK is
   reserved for critical or major in-scope findings while minor notes never
   block APPROVE.
3. **Unchanged cost and prospective token caps:** campaign/per-run cost caps
   stay **1.00 USD**; run token caps stay `max_input_tokens=16000000`,
   `max_output_tokens=393216` (observed R25 usage was 151092 output tokens);
   deadline **2 hours**; unknown cost fails closed.

R26 is not a full functional campaign, not A/B and not release acceptance.
Even if R26 passes, the functional threshold requires a later separate C-only
15-slot qualification and owner release sign-off.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r26`; root `~/AIorchestrator/m5-measured-r26/20261220T230000Z`; run IDs `r26-s01-p1-r1-c`, `r26-s02-p2-r1-c`; R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 IDs/roots/fixtures/probes/results never reused. |
| Scope | Exactly **2 consecutive arm C slots** on fresh fixtures and fresh per-slot VMs: slot 1 `P1-R1-C`, slot 2 `P2-R1-C`. No A/B slot. |
| Run order | `tests/benchmark/m5/run-order-r26-c-only.csv` SHA-256 `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` (same immutable 2-slot C order). |
| Code candidate | Commit `79720b48d1895a709fa80d4762fa62b0a37d7b50` (`79720b4`): preserves checks-failed over remote loop protocol so bounded repair triggers; confines task reviews to the task increment and reserves REWORK for critical/major in-scope findings; inherits `afe239f` run-only public test paths, failure-focused excerpts and bounded repair. Clean gate GREEN on commit, coverage `79.8%` (floor `79%`). |
| Public controls | P1/P2 control patches under `tests/benchmark/m5/public/controls/`; public tests `p1/m5_public_test.go.txt` SHA-256 `e6059cdd…87295`, `p2/m5_public_test.go.txt` SHA-256 `d9a6b213…a02a`. |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170; `/private/tmp` refused). |
| Configs / relay | New `measured-configs-r26` rendered from frozen R22 base with campaign `m5-measured-r26`, protocol `M5-R26`, persistent baseline root, actual relay hash `70f399249dedcadc8ccba16cadae51d12e80fc386adc6503bd43edae8c1a9bf6`; manifest `5f17a3652a003a734697ac302e62cc7dcefb769497be4a07ed9f0aca2bafb96e`. P1/P2 bind public test target in `protected_paths` and `run_only_protected_paths`, run `go test ./...` at run scope only, run `go build ./...` + `go vet ./...` + repository `go test ./...` at task scope, and expose the public test source in the message. |
| Caps / deadline | Campaign ceiling **1.00 USD**, per-run ceiling **1.00 USD**; static arm C budget `100` requests / `3.21 USD` unchanged; run token caps `max_input_tokens=16000000`, `max_output_tokens=393216`; deadline **2 hours**; unknown cost fails closed. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; canonical Y deepseek-v4.1-flash (API `deepseek-v4.1-flash`), X/R claude-haiku-5-5 (API `claude-haiku-5-5`); pinned reservations `0.557056` / `0.1081344 USD`. |
| Capacity | [M5-CAPACITY-PLAN-R26](M5-CAPACITY-PLAN-R26.md): preflight >= 80 GiB, floor >= 48 GiB, retained <= 31 GiB, transient VM 20 GiB, SQLite reserve >= 10 GiB, VMs `vibe-m5r26-s<NN>`. |

## Live pass criteria (all mandatory)

For both P1 `r26-s01-p1-r1-c` and P2 `r26-s02-p2-r1-c` in fresh domains/VMs:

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
prepared under a new owner GO. A failure leaves R26 preserved and does not
start A/B or another full campaign as a debugger.

## Post-GO gates and preparation checks

After a new explicit owner GO referencing this protocol body digest, freeze,
candidate commit, binaries, helper, configs, order, policy, probe v3,
evaluator, token caps and capacity plan: run exactly one fresh R26 non-counted
probe per model through `scripts/m5/usd_probe_v3.py` (sanitized diagnostic
JSON for each outcome; no retry); then live capacity >= 80 GiB + Podman policy
(only stopped default/R12) + config/baseline/order/cap/policy/binary/helper/
evaluator verification must pass before slot 1. Any probe or preflight failure
blocks both slots and is recorded without retry. R25/R24/R23/R22/R21/R20/R19
are not retried or reused.

Preparation on 2026-12-20 (local, no provider call): clean clone/build of
`79720b4` hashed; R26 configs rendered/preflight PASS; runner local digest
preflight PASS; public controls PASS; full gate GREEN on `79720b4` (coverage
`79.8%`). No R26 campaign DB/root exists.

## Historical A/B declaration (frozen before any R26 run)

Historical A and B arms (R6 and later historical campaigns) were measured on
older code candidates, baselines/settings snapshots and campaign identities.
They are **not rerun** for R26/debugging and **must not be numerically compared**
to a new R26/final candidate as if they were matched paired trials. Historical
A/B data may be referenced only as immutable historical context. No new A/B
campaign is planned for debugging; the qualification threshold is computed
from the independent signed C-only 15-slot evaluation.

## Release boundary

Production GO still requires the independent signed C result **>=135/150**
criteria on the frozen final candidate, all applicable security/recovery gates
green, and a separate owner release sign-off. R26 pass alone is not release
acceptance; the release remains **NO-GO**.

Protocol digest (SHA-256, digest line omitted): e06f83d69a6cc98e7c3bfd0c145fc297531dc6657810674523c32f85df899cc4
