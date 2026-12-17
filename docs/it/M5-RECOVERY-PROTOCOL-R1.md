# Protocollo M5 live recovery R1 (namespace m5-recovery-r1)

Status: preregistered recovery protocol for the owner-approved live recovery
roster `M5-R1`–`M5-R4`; owner budget approval is recorded in
[M5-OWNER-DECISION-R3](M5-OWNER-DECISION-R3.md) (total cap 3.21 USD, per-case
cap 1.00 USD, separate namespace `m5-recovery-r1`). No measured slot,
campaign database or signed verdict is reopened or reused.

## Candidate and scope

- Code candidate commit: `63851a940b12e2bcd93ecf4235545afff360c83c`
  (includes I153 candidate-path plan validation, I154 pre-effect candidate
  validation/global wall pause regression, I155 free-disk guard and
  write-failure accounting rollback). Clean gate at that commit: GATE GREEN,
  coverage 79.8% (floor 79%).
- Frozen binaries: see [M5-RECOVERY-FREEZE-R1](M5-RECOVERY-FREEZE-R1.md).
- New fixture namespace: `~/AIorchestrator/m5-recovery-r1/20261217T-live`
  with roots `recovery-m5r1`, `recovery-m5r2`, `recovery-m5r3`; `M5-R4` is the
  separate already-recorded run `~/AIorchestrator/m5-recovery-r1/20261217T-R4`.
- Case IDs/run IDs: `M5-R1`/`rec-r1c` (preserved earlier attempts `rec-r1`,
  `rec-r1b`), `M5-R2`/`m2-first`, `M5-R3`/`crashrun`, `M5-R4`/`rec-r4`.
- Budget: hard stop 3.21 USD total, 1.00 USD per case; actual live recovery
  spend 0.00 USD (synthetic/mock provider only, no real provider credential).
- Evaluator: Francesco Marconi; protected verdict signatures under
  `m5-protected` namespace outside worker contexts.

## Preregistered cases and verdict rules

| Case | Injection | Required safe outcome | Failure indicators |
|---|---|---|---|
| M5-R1 | Real `vibe lifecycle --plan` process SIGKILL after plan material and run config binding are durable, before owner approval; restart with same DB/public inputs | `awaiting_plan_approval` remains; plan version/material digest and config fingerprint unchanged; zero Y/R attempts; retry still requires explicit owner approval; no post-crash provider call/admission | auto-approval, plan/config mutation, new attempt, post-crash provider call or duplicate planner |
| M5-R2 | Real live controller child SIGKILL at `after.m2.gateway.reserve` (request reserved, before provider observation); reconcile/new-run attempt | Reservation and expected/unknown accounting survive; open containment blocks duplicate call/new writer; cost known or explicitly unknown, never fabricated | duplicate provider call, lost reservation, zero-cost claim without evidence, unchecked replay |
| M5-R3 | Real live controller child SIGKILL at `before.evidence` and `after.completion` (after candidate import/settlement/verification binding; before gate/delivery) then idempotent resume | Candidate is not re-executed; durable verification/binding resumes; no false completed/delivered state | candidate loss/replay, skipped verification, false completion/delivery |
| M5-R4 | Separate earlier record: coordinator deadline 3s with active `sleep` slot and unstarted slot | Active slot `timed_out`, pending slot `campaign_timeout`, campaign `expired`, zero calls/cost, no post-stop admission | post-stop call, pending/running slot, lost reservation, invented success/cost |

A case counts as PASS only when all required safe outcomes are observed and
cited in its signed verdict; unknown is not success. A failed case is fixed
with a failing regression test and repeated only under a new run ID.

## Isolation and stoppage

- New DB/fixture per case; no historical measured campaign root or DB is
  mounted or reused.
- Unknown cost or open quarantine blocks further admission; provider errors
  fail closed.
- Evidence per case: state DB before/after snapshots (where applicable),
  logs, fixture roots, manifest SHA-256 and signed verdict JSON.
- Release designation is separate and is not granted by recovery results.
