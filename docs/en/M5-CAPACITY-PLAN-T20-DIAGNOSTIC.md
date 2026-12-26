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
| Disk | Policy in `scripts/m5/t20_capacity.py`: offline prep floor 2 GiB; campaign preflight floor 24 GiB; per-slot operational floor 16 GiB; retained cap 10 GiB; transient VM growth headroom 12 GiB; SQLite/system margin 2 GiB. Hardlink-aware size counts each inode once; checks before init and every slot admission and `--min-free-bytes`=16 GiB; stop without deleting evidence. |
| Deadline/replica | replica never resets deadline or budget |
| Stop near cap | if remaining global budget cannot cover worst-case next reservation, admission fails closed (`ErrBudgetExhausted`) |
| Evidence | state.db, configs/manifest, logs, status output, delivery manifests, sealed evaluator |

If a replica is authorized, its physical costs count in the same 5.00 global cap
and its own run reservations respect the 1.00 per-run cap; no cap/retry/deadline
increase without new owner decision.

### Capacity calculation (read-only historical evidence)

- R69 retained tree: 1.5 GiB for 2 slots (modcache 1.4 GiB shared/hardlinked; slot fixture apparent 0.9+0.7 GiB with verifier-modcache hardlinked, unique retained 137 MiB).
- T20 package 56 MiB + baselines 25 MiB + images 1.0 GiB + expected unique modcache/fixtures for 5 slots ~5.5 GiB => retained cap 10 GiB.
- One transient VM with 20 GiB configured sparse disk: budget 12 GiB growth headroom before the slot floor stops; SQLite/WAL/system margin 2 GiB.
- Preflight floor 24 GiB = retained cap 10 + transient growth 12 + margin 2. Per-slot floor 16 GiB leaves 12 GiB transient + 2 GiB SQLite/system + 2 GiB operating margin; offline prep only 2 GiB. These values replace the historical 80 GiB A/B/C threshold for the smaller T20 5-slot diagnostic; not a blind restoration.
