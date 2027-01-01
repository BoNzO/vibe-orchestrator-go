# M5 R23 draft protocol — live C-only P1/P2 quality and reliable completion

Status: **DRAFT / NO GO**. Superseded for the prospective freeze package by
[M5-PROTOCOL-R23](M5-PROTOCOL-R23.md), [M5-FREEZE-R23](M5-FREEZE-R23.md) and
[M5-CAPACITY-PLAN-R23](M5-CAPACITY-PLAN-R23.md); no R23 owner GO exists and no
probe, campaign, slot or provider call is authorized. R22, R21 and all
historical campaigns/results remain unchanged; release remains **NO-GO**.

## Purpose and entry conditions

R23 is a single targeted C-only live trial on P1 and P2 after the remaining
blockers were addressed prospectively and verified hermetically:

1. **C result quality:** public PRD-derived checks are wired into the hardened
   C candidate cycle without exposing the sealed protected rubric
   (`tests/benchmark/m5/public/`, [M5-PUBLIC-PRD-CHECKS](M5-PUBLIC-PRD-CHECKS.md)).
   Green control candidates for P1/P2 pass the public checks
   (`scripts/m5/verify_public_controls.py`); trusted public-check findings are
   bounded/redacted in the manifest, shown in reviewer gate evidence and in the
   next developer rework prompt, force rework/refusal on a failed task check,
   and block run completion when the run-scope check fails
   (`TestHermeticPublicPRDCheckFeedsAgentAndBlocksRunCompletion`). P1 strict
   duplicate refusal must expose observable `DUPLICATE_INPUT`; P2 must reject
   second cancellation while keeping room/stylist/idempotency contracts. P3–P5
   remain verified through public PRD gap checks and are not part of this short
   live trial.
2. **Reliable completion:** hermetic reproductions of the R22 upstream stream
   timeout and attach failure pass with governed recovery only where the
   outcome is ascertainable and fail-closed unknown call, reservation and
   no-blind-replay preserved. `TestHermeticTwoDomainSettlementAndUpstreamTimeoutFailsClosed`
   drives two consecutive domains over one shared campaign journal: domain A
   settles, domain B's real gateway upstream times out before usage, the call
   stays unknown with its reservation, no observed usage/result/completion is
   fabricated, and replay is refused. Gateway terminal-stream recovery and
   attach-quarantine checks remain in `internal/gateway` and
   `internal/recovery/podmanruntime`. Any remaining gap must be closed before
   R23 freeze; the draft itself is still NO GO until the freeze and explicit
   owner GO exist.

No live slot starts until a new explicit owner GO references an exact new
freeze/commit/config/order/probe package.

## Live pass criteria (all mandatory)

For both P1 `r23-s01-p1-r1-c` and P2 `r23-s02-p2-r1-c` in fresh domains/VMs:

- both runs finish **`completed`** (not merely failed with a candidate);
- mandatory public PRD checks are green in task and run scope (failed public
  finding is shown to the agent and blocks approval/completion; no red or
  missing public manifest);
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

## Historical A/B declaration (must be frozen before any R23 run)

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
