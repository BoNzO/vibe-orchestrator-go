# M5 T20 diagnostic capacity plan

Date: 2026-12-26. Offline plan only; no live execution.

| Item | Value / check |
|---|---|
| Slots | 5 logical C-only: P1..P5 once |
| Global cap | 5.00 USD |
| Per-run cap | 1.00 USD |
| Deadline | 5 hours (`max_wall_seconds=18000`) |
| Attempts | max_attempts=2, max_replans=0 unchanged |
| Token caps | input 16,000,000; output 393,216 unchanged |
| Models | developer deepseek-v4.1-flash; planner/reviewer claude-haiku-5-5 |
| Worst-case per-request reservation | deepseek 0.1081344 USD; haiku 0.557056 USD |
| Fit | each bound <= per-run 1.00 and global 5.00 |
| 5-slot nominal worst case | ledger reservations capped at 1.00 per run and 5.00 global; cannot overshoot |
| Replicas | max 1/slot, 2/campaign (ADR 0050); no budget increase; physical replica costs included in global 5.00; automatic off |
| Historical R69 exposure | 0.557056 USD reservation preserved separately; not part of T20 budget, not zeroed, not inherited |
| Disk | preflight requires at least 2 GiB free before package/live checks; live root must be persistent/new |
| Deadline/replica | replica never resets deadline or budget |
| Stop near cap | if remaining global budget cannot cover worst-case next reservation, admission fails closed (`ErrBudgetExhausted`) |
| Evidence | state.db, configs/manifest, logs, status output, delivery manifests, sealed evaluator |

If a replica is authorized, its physical costs count in the same 5.00 global cap
and its own run reservations respect the 1.00 per-run cap; no cap/retry/deadline
increase without new owner decision.
