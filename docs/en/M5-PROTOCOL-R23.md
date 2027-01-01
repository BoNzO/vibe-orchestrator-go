# M5 R23 targeted C-only P1/P2 quality and reliable completion protocol

Status: prospective R23 protocol prepared for owner review on 2026-12-20.
**No R23 owner GO is recorded by this body alone; no measured slot or provider
probe is authorized until a new explicit owner GO references this exact
package.** R22 remains closed and preserved (DB `open`, no resume); R21, R20
and R19 remain stopped before slot 1, untouched (zero slots, zero campaign
spend, no state.db); R18 and all historical evidence remain unchanged.
Release remains **NO-GO / withheld**.

## Purpose and scope

R23 is one targeted C-only live trial on P1 and P2 after the remaining R22
blockers were addressed and verified hermetically:

1. **C result quality:** public PRD-derived checks are wired into the hardened
   C candidate cycle without exposing the sealed protected rubric. P1/P2 green
   control candidates pass the public checks
   (`scripts/m5/verify_public_controls.py`); trusted public-check findings are
   bounded/redacted in the manifest, included in reviewer gate evidence and in
   the next developer rework prompt, force rework/refusal on a failed task
   check, and block run completion when the run-scope check fails
   (`TestHermeticPublicPRDCheckFeedsAgentAndBlocksRunCompletion`). R23 policy
   checks run the public tests in both task and run scope from trusted copies.
2. **Reliable completion:** gateway terminal-stream recovery and active-worker
   attach quarantine remain pinned by `TestGatewayDeadlineAfterTerminalChatUsageIsAccounted`,
   `TestGatewayDeadlineBeforeTerminalUsageStaysUnknownNoReplay` and
   `TestOfflineLauncherAttachFailureWithActiveWorkerQuarantines`.
   `TestHermeticTwoDomainSettlementAndUpstreamTimeoutFailsClosed` drives two
   consecutive domains over one shared campaign journal: domain A settles,
   domain B's real gateway upstream times out before usage, the call stays
   unknown with its reservation, no observed usage/result/completion is
   fabricated, and replay is refused.

R23 is not a full functional campaign, not A/B and not release acceptance.
Even if R23 passes, the functional threshold requires a later separate C-only
15-slot qualification and owner release sign-off.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r23`; root `~/AIorchestrator/m5-measured-r23/20261220T200000Z`; run IDs `r23-s01-p1-r1-c`, `r23-s02-p2-r1-c`; R22/R21/R20/R19/R18/R17/R16/R15/R12 IDs/roots/fixtures/probes/results never reused. |
| Scope | Exactly **2 consecutive arm C slots** on fresh fixtures and fresh per-slot VMs: slot 1 `P1-R1-C`, slot 2 `P2-R1-C`. No A/B slot. |
| Run order | `tests/benchmark/m5/run-order-r23-c-only.csv` SHA-256 `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407`. |
| Code candidate | Commit `e0c863ab1e35d23906a1d51e6984b2d64a4d27b3` (`e0c863a`): wires public PRD check findings into the hardened C cycle and adds the two-domain settlement/upstream-timeout hermetic proof; inherits I172/I173/I174. Clean gate GREEN on commit, coverage `79.8%` (floor `79%`). |
| Public controls | P1/P2 control patches under `tests/benchmark/m5/public/controls/`; public tests `p1/m5_public_test.go.txt` SHA-256 `e6059cdd…87295`, `p2/m5_public_test.go.txt` SHA-256 `d9a6b213…a02a`; `scripts/m5/verify_public_controls.py` verifies both green on disposable baseline copies. |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`; v1/v2 clients unchanged. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170; `/private/tmp` refused). |
| Configs / relay | New `measured-configs-r23` rendered from frozen R22 base with campaign `m5-measured-r23`, protocol `M5-R23`, persistent baseline root, actual relay hash `eb56514bd90878fb5872672b725c9caf00ca69da2aff5f09e0bb732c8d1c6a53`; manifest `ec55f2c3734a21b925ad41ddfe9c2d8f556cd300cc6c13432edc6d9a8c02427a`. P1/P2 `protected_paths` bind their public test target, the go-test check covers task+run scope, and the public test source is visible in the message. |
| Caps / deadline | Campaign ceiling **1.00 USD**, per-run ceiling **1.00 USD**; static arm C budget `100` requests / `3.21 USD` unchanged; deadline **2 hours**; unknown cost fails closed. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; canonical Y deepseek-v4.1-flash (API `deepseek-v4.1-flash`), X/R claude-haiku-5-5 (API `claude-haiku-5-5`); pinned reservations `0.557056` / `0.1081344 USD`. |
| Capacity | [M5-CAPACITY-PLAN-R23](M5-CAPACITY-PLAN-R23.md): preflight >= 80 GiB, floor >= 48 GiB, retained <= 31 GiB, transient VM 20 GiB, SQLite reserve >= 10 GiB, VMs `vibe-m5r23-s<NN>`. |

## Live pass criteria (all mandatory)

For both P1 `r23-s01-p1-r1-c` and P2 `r23-s02-p2-r1-c` in fresh domains/VMs:

- both runs finish **`completed`** (not merely failed with a candidate);
- mandatory public PRD checks are green in task and run scope, recorded as
  `public_checks_passed: true` in each slot policy snapshot (no red or missing
  public manifest); a failed public finding is shown to the agent and blocks
  approval/completion;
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
prepared under a new owner GO. A failure leaves R23 preserved and does not
start A/B or another full campaign as a debugger.

## Post-GO gates and preparation checks

After a new explicit owner GO referencing this protocol body digest, freeze,
candidate commit, binaries, helper, configs, order, policy, probe v3,
evaluator and capacity plan: run exactly one fresh R23 non-counted probe per
model through `scripts/m5/usd_probe_v3.py` (sanitized diagnostic JSON for each
outcome; no retry); then live capacity >= 80 GiB + Podman policy (only stopped
default/R12) + config/baseline/order/cap/policy/binary/helper/evaluator
verification must pass before slot 1. Any probe or preflight failure blocks
both slots and is recorded without retry. R22/R21/R20/R19 are not retried or
reused.

Preparation on 2026-12-20 (local, no provider call): clean clone/build of
`e0c863a` hashed; R23 configs rendered/preflight PASS; runner local digest
preflight PASS; public control candidates PASS; full gate GREEN on `e0c863a`
(coverage `79.8%`). No R23 campaign DB/root exists. Live capacity is checked
again after GO; preparation observed host free space slightly below the 80 GiB
preflight threshold, so cleanup must restore capacity before slot 1 or the
preflight will block both slots.

## Historical A/B declaration (frozen before any R23 run)

Historical A and B arms (R6 and later historical campaigns) were measured on
older code candidates, baselines/settings snapshots and campaign identities.
They are **not rerun** for R23/debugging and **must not be numerically compared**
to a new R23/final candidate as if they were matched paired trials. Historical
A/B data may be referenced only as immutable historical context. No new A/B
campaign is planned for debugging; the qualification threshold is computed
from the independent signed C-only 15-slot evaluation.

## Release boundary

Production GO still requires the independent signed C result **>=135/150**
criteria on the frozen final candidate, all applicable security/recovery gates
green, and a separate owner release sign-off. R23 pass alone is not release
acceptance; the release remains **NO-GO**.

Protocol digest (SHA-256, digest line omitted): 6114532e514dff9bd51d34dbf6aa87ce0869339eaf5bde3dccb045adccb813cc
