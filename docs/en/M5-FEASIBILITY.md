# M5 campaign feasibility note

Status: prepared from non-counted R2–R9 dry-run timestamps, 2026-12-17.
**Owner decision pending. No measured run is authorized.** This note does not
amend the frozen protocol, freeze or ratification digests.

## Question

Before preparing the 45 measured slots, can the frozen protocol's sequential
15-block, 45-slot campaign finish inside its one-hour campaign deadline? This
note measures observed duration, checks the extrapolation limits and records
the decision required from the owner.

## Method

Source: coordinator `campaign_runs` timestamps (`started_at` to `stopped_at`)
from the non-counted `m5-dryrun` state databases for R2–R9. Each block is one
P1-R1 repetition with the fixed sequential order A, B, C. Durations include
coordinator slot overhead; they are not pure model latency. R2–R9 are dry runs
and are not 45-slot measured results.

| Dry run | Arm A | Arm B | Arm C | Block A+B+C |
|---|---|---|---|---:|
| R2 | 12.71m completed | 8.58m completed | 3.46m failed | **24.76m (1485.4s)** |
| R3 | 4.36m completed | 4.38m failed | pending | incomplete |
| R4 | 3.31m completed | 5.19m completed | 4.40m failed | **12.90m (773.9s)** |
| R5 | 3.06m failed | pending | pending | incomplete |
| R6 | 12.07m completed | 6.29m completed | 4.95m failed | **23.32m (1399.1s)** |
| R7 | 7.21m completed | 5.33m completed | 6.08m failed | **18.62m (1117.3s)** |
| R8 | 8.04m completed | 7.93m completed | 15.92m failed/timeout | **31.89m (1913.6s)** |
| R9 | 10.56m completed | 9.34m completed | 13.29m failed/blocked | **33.18m (1991.1s)** |

R3 and R5 are retained as evidence but excluded from block extrapolation because
A/B stopped before all three arms were started. The six complete A/B/C-started
blocks are R2, R4, R6, R7, R8 and R9. Arm C never completed: its durations are
therefore censored lower bounds (early failure, blocked rework or the R8
15-minute guest context timeout), not a full C completion estimate.

## Calculation against the 45-slot schedule

The frozen protocol has 5 projects × 3 repetitions × 3 arms = 45 slots in 15
blocks, in fixed order, with a one-hour campaign deadline.

For the six A/B/C-started blocks (n = 6):

- total block time: 1446.70s;
- mean: **24.11 min/block** (`1446.70s / 6`);
- median: **24.04 min/block**;
- observed range: **12.90–33.18 min/block**.

Sequential extrapolation to 15 fixed-order blocks:

| Basis | Per block | 15 blocks | Result vs one-hour deadline |
|---|---:|---:|---|
| Observed minimum | 12.90m | 3h13m | exceeds by 3.2× |
| Observed mean | 24.11m | 6h02m | exceeds by 6.0× |
| Observed median | 24.04m | 6h01m | exceeds by 6.0× |
| Observed maximum | 33.18m | 8h18m | exceeds by 8.3× |

To fit 15 blocks in 60 minutes, the average block would need to be **≤4.00
min**, and each arm about 80 seconds. The fastest observed block is 12.90
minutes. At the observed median, one hour accommodates about 2.5 blocks (~7–8
slots started), not 45; at the fastest observed block it accommodates about 4.65
blocks (~13–14 slots started). Even this ignores the fact that C did not
complete and would only add time.

**Finding:** the available data does not support that 45 slots can finish
within the frozen one-hour campaign deadline. The coordinator can stop
correctly at the deadline, but that stop would not demonstrate the benchmark
thresholds.

## Limits of the extrapolation

- The sample is descriptive (n = 6 complete-started blocks), not a statistical
  guarantee; no claim is made about future provider latency distributions.
- Only P1-R1 was exercised; P2–P5 were not measured and may differ in duration.
- C durations are right-censored lower bounds: no C arm completed, and a full
  completion could take longer than its failed/blocked/timeout duration.
- The timestamps include coordinator/slot overhead and the dry-run exact setup;
  a measured setup could differ in technical overhead. That does not account
  for a 3.2× gap even at the most optimistic observed block.
- The fixed order is sequential in the current protocol and driver. Running
  slots concurrently would be a material protocol/design change and is not
  assumed here.
- R2–R9 evidence is preserved unchanged; no retrospective modification to their
  results or criteria is permitted.

## Decision required from the owner

This note requires an explicit owner decision before preparing the measured
campaign or changing a material protocol input:

1. **Keep the frozen one-hour campaign deadline.** The 45-slot measured campaign
   cannot complete within it; the coordinator would stop at the deadline and
   uncompleted slots would remain explicit failures/timeouts. Under this option
   the benchmark thresholds cannot be demonstrated by launching the current
   campaign, so the existing NO-GO should be confirmed and no budget spent to
   observe the stop.
2. **Approve a new protocol version prospectively.** Specify a new campaign
   deadline (and any other material change) before any measured run. The
   protocol, freeze and ratification digests must be updated together in Phase 7;
   R2–R9 remain historical dry-run evidence and are never revised retroactively.
   The remaining prerequisites must then be closed under the new version.

**Owner decision (2026-12-17):** option 2, a prospective new protocol version,
with a **12-hour campaign deadline**. The old one-hour value is superseded
prospectively; R2–R9 remain unchanged historical dry-run evidence. Protocol,
freeze and ratification digests must be updated together before any measured
campaign, and the remaining prerequisites must close. No measured slot is
admitted until a final owner GO is recorded against the new version.
