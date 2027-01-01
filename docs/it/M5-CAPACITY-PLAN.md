# Piano capacità, monitoraggio e conservazione fixture M5 per 45 slot

Date: 2026-12-17. Status: verified plan for a prospective complete 45-slot
campaign; no new campaign is started or authorized by this document.

## Capacity check (current host)

Observed host free space at review: **~84 GiB** on `/System/Volumes/Data`
(after owner-approved cleanup of 15 historical stopped VMs; the default
rootless machine was stopped again after recovery evidence). R3 retained
`3.0 GiB` total for 6 terminal + 1 partial slot: `2.1 GiB` module cache
(P1–P3), `883 MiB` all slot fixtures, `13 MiB` binaries, `3.2 MiB` logs,
`568 KiB` SQLite, `144 KiB` evaluation.

Budget for 45 slots while preserving **every** slot fixture, cache, log, DB and
evaluation output for the whole campaign:

| Component | 45-slot budget | Basis |
|---|---:|---|
| Retained slot fixtures | <= `25 GiB` | Worst observed: C ~0.75 GiB x15, A/B ~0.4 GiB x30; hardlinked caches counted once |
| P1–P5 module caches + logs/DB/evaluation | <= `6 GiB` | R3 P1–P3 cache 2.1 GiB; add P4/P5 and logs/DB margin |
| **Total retained evidence budget** | **<= `31 GiB`** | No deletion during campaign |
| Transient active C-slot VM | <= `20 GiB` | One dedicated `--disk-size 20` VM, removed only as that slot's normal teardown |
| SQLite/system reserve | >= `10 GiB` | Atomic rollback test I155 preserves expected/reservation if a write ever fails |
| **Peak campaign footprint** | **<= `51 GiB`** (+10 GiB reserve) | Retained + transient |

## Thresholds and controls

- **Preflight minimum free: `80 GiB`** (`48 GiB` slot floor + `31 GiB`
  retained budget, rounded up). Current ~84 GiB passes with ~4 GiB margin; if
  free space is below 80 GiB the campaign must not start. Any preflight
  cleanup of stopped historical machines happens once before the campaign, is
  owner-approved and never touches DB/logs/evidence.
- **Hard slot floor: `48 GiB` free before VM preparation and before every slot
  admission.** With a 20 GiB transient VM this leaves >=28 GiB during the slot,
  above the 10 GiB SQLite reserve, so a new slot cannot be admitted into a
  state where SQLite writes are at risk. `vibe m5 init --min-free-bytes
  51539607552` persists the floor; `AdmitRun` checks it before updating the
  slot and leaves it `pending` on failure.
- **Monitoring between slots**: `scripts/m5/disk_guard.py` checks
  `--preflight` (`80 GiB`) before the campaign and `require_slot_start`
  (`48 GiB` + retained <= `31 GiB`) before VM preparation and before each slot.
  Record free bytes, retained bytes and slot status after every slot.
- **Controlled stop**: if free bytes fall below 48 GiB, retained bytes exceed
  31 GiB, VM teardown fails, or SQLite reports a write failure, the loop stops
  before admitting the next slot, leaves that slot `pending`, writes the
  report and preserves all evidence. No improvised cleanup or deletion happens
  during a running campaign; only the just-finished slot's own VM is removed
  during its normal teardown before the next guard check.
- **Preservation**: all slot roots, stages, proofs, logs, state DB, closure and
  evaluation outputs remain intact for the entire campaign; cleanup of
  historical machines is a preflight step only.

## Preflight checklist before any GO

1. Free space >= `80 GiB`; no unrelated/stale Podman machines or containers
   active; only the owner-approved default machine exists and is stopped.
2. No campaign root/DB from `m5-measured`, `m5-measured-r2`, `m5-measured-r3`,
   `m5-recovery-r1` reused.
3. Exact new commit, binaries, protocol/freeze, configs and runner digests
   frozen; clean-checkout `GOTOOLCHAIN=go1.27.5 make check` green.
4. New explicit owner GO referencing the new commit (previous GO does not
   cover `7e63bbf`–`e76805e`).
