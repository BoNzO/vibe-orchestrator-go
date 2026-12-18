# M5 C-only persistent-domain capacity, monitoring and fixture-preservation plan

Date: 2026-12-18. Status: verified plan for the prospective C-only
`m5-measured-r7` campaign; no campaign is started or authorized by this
document alone. It supersedes the 45-slot transient-VM capacity plan only
prospectively for this C-only persistent runtime domain. Historical campaigns
and their retained evidence stay untouched.

## Capacity check (current host)

Observed host free space at review: **~48 GiB** on `/System/Volumes/Data`.
`m5-measured-r6` is closed and its 30 signed A/B evaluation results are
retained; its C slots remain failed/not scored. No historical campaign
evidence is deleted or reused.

The C-only campaign schedules 15 slots (P1–P5 × 3 repetitions, arm C only),
using one **persistent** `--disk-size 20` Podman VM for the whole campaign,
with the host campaign fixture root mounted once at `/fence` for all slots.
Each slot keeps isolated fixture subdirectories; the `stages` tree is shared
and retained so historical containers and stages remain auditable across
slots.

| Component | C-only budget | Basis |
|---|---:|---|
| Retained slot fixtures + shared verifier module cache | <= `18 GiB` | Worst observed C fixture ~0.9 GiB × 15 + shared P1–P5 hardlinked module cache + logs/DB/evaluation |
| Persistent C-domain Podman VM | <= `20 GiB` | One dedicated `--disk-size 20` VM kept for the entire campaign; not deleted between slots |
| SQLite/system reserve | >= `10 GiB` | Atomic rollback test I155 preserves expected/reservation if a write fails |
| **Hard slot floor (free)** | **>= `15 GiB`** | 10 GiB reserve + 5 GiB margin, checked before every slot |
| **Preflight minimum (free)** | **>= `45 GiB`** | 20 GiB persistent VM worst case + 15 GiB slot floor + 10 GiB preflight margin; retained is separately capped at 18 GiB and the per-slot floor stops before reserve risk |

## Thresholds and controls

- **Preflight minimum free: `45 GiB`**; current ~48 GiB passes with ~3 GiB
  margin. If free space is below 45 GiB the campaign must not start.
- **Hard slot floor: `15 GiB` free before every slot preparation and before
  admission**, persisted via `vibe m5 init --min-free-bytes 16106127360`.
  With the persistent 20 GiB VM and <=18 GiB retained evidence this leaves
  the 10 GiB SQLite reserve protected; if the floor or retained budget is
  exceeded the guard stops before admitting the next slot and leaves it
  `pending`.
- **Persistent domain:** the VM is initialized once before slot 1 and reused
  for all 15 C slots; containers from earlier slots are intentionally retained
  and the VM is never stopped/removed as per-slot teardown. At campaign end
  the VM is preserved for audit/evaluation and is not deleted automatically.
- **Monitoring between slots:** `scripts/m5/disk_guard.py` enforces preflight
  `45 GiB`, slot floor `15 GiB` and retained evidence `<=18 GiB`, and records
  free/retained bytes before and after every slot. No improvised cleanup or
  deletion occurs during the campaign.
- **Controlled stop:** if free bytes fall below 15 GiB, retained bytes exceed
  18 GiB, runner preparation fails, or SQLite reports a write failure, the
  loop stops before admitting the next slot, leaves it `pending`, writes the
  report and preserves all evidence.
- **Preservation:** all slot fixtures, shared stages, logs, state DB, closure
  and evaluation outputs remain intact for the entire campaign.

## Preflight checklist before any GO

1. Free space >= `45 GiB`; only the owner-approved default Podman machine
   exists and is stopped; no stale unrelated machines/containers.
2. New campaign DB/root `m5-measured-r7` does not reuse any historical
   campaign DB/root.
3. Exact new commit, clean-built binaries, protocol/freeze, configs and runner
   digests frozen; clean-checkout `GOTOOLCHAIN=go1.27.5 make check` green.
4. New explicit owner GO referencing the new commit (previous GO does not
   cover `e128a1a`/`9f840d7` or this campaign).
