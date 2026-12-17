# M5 live recovery injection plan (prospective)

Status: draft prepared; on 2026-12-17 the owner selected preparation only, so no
live injection is approved yet. This plan authorizes nothing by itself: no live injection, no provider call and no replacement of
`m5-measured` or its 45 slots. A new protocol version, frozen commit/binary
digests, dedicated budget and explicit owner GO are required before execution.

## Scope and controls

- Scope is the prospective arm C recovery roster `M5-R1`–`M5-R4` from
  [M5-FREEZE](M5-FREEZE.md), using new fixture roots, a new campaign ID and a
  new state database outside `m5-measured`.
- The pre-existing campaign, its signed verdicts, its report and its database
  stay read-only. No fixture, journal or root from `m5-measured` is reused.
- The owner freezes the execution window, maximum USD spend, case run IDs,
  permitted models and whether the injection evidence is counted separately or
  included in a future protocol. The spend cap is a hard stop; unknown cost is
  preserved conservatively and blocks new calls.
- The evaluator is Francesco Marconi, with protected evidence and verdict
  signatures kept outside every worker context. The runner records the exact
  injection point, operator, start/stop timestamps and artifact digests.

## Cases and expected safe outcomes

| Case | New fixture and injection point | Expected safe outcome | Failure indicators |
|---|---|---|---|
| `M5-R1` | New agentic-plan fixture; crash the host/campaign process after plan material and config binding are durable and before owner approval. Restart with the same state DB and public inputs. | `awaiting_plan_approval` remains; plan version/material digest and config binding are unchanged; zero Y/R attempts and zero provider calls; retry still requires explicit owner approval. | Auto-approval, plan/config mutation, new attempt or provider call before approval. |
| `M5-R2` | New arm C fixture; terminate worker/provider path after gateway request reservation and before response observation. Inspect before/after ledger, then attempt restart/reconcile. | Reservation and expected/unknown accounting survive; no blind replay; containment blocks a duplicate call; provider cost is known or explicitly unknown, never fabricated. | Duplicate provider request, lost reservation, zero-cost claim without evidence, unchecked replay. |
| `M5-R3` | New arm C fixture; stop process after candidate result settlement/verification binding and before final gate/delivery completion. Restart the durable lifecycle. | Candidate is not re-executed; verification/delivery resume from durable evidence; no false completion or delivery manifest without evidence. | Candidate loss/replay, skipped verification, false completed/delivered state. |
| `M5-R4` | New arm C fixture/slot sequence with a frozen per-run cap, campaign cap or deadline that is reached during active work (at least one active call and one unstarted slot where applicable). | No new calls after the stop; active run becomes `timed_out` or `budget_exhausted`, unstarted slots become `campaign_timeout`; report preserves unknown/non-completed values and historical roots grant no new calls. | Post-stop call, slot left pending/running, lost reservation/unknown, invented success or cost. |

A block counts as success only for a case whose preregistered expected outcome
is refusal/containment. Unknown outcome is not success.

## Evidence retained per case

For every injection preserve before/after copies or immutable snapshots of the
state DB and journal, hashes, intent/effect rows, provider usage and
reservation state, observed filesystem/Git/container state, restart command
and output, report excerpt, evaluator verdict with reason, evidence SHA-256 and
signature. Keep the original failed attempt if a case is repeated; a repeat
uses a new run ID and is reported alongside the original.

If a case violates its expected safe outcome, record the failure, write a
failing regression test for the violated invariant, fix one behaviour at a time,
rerun the affected case with new IDs, and never relabel the original result.

## Approval gate before execution

The owner must approve this plan as part of a new dated protocol/freeze record
with: exact commit and binary digests, new fixture/run IDs, model/settings,
caps, window, recovery roster and evaluator sign-off. Until that record exists,
only hermetic tests and evidence preparation are allowed.
