# M5 D65 45-slot capacity and fixture-preservation plan

Date: 2026-12-19. Status: prospective capacity plan for the owner-reviewable
R13 full A/B/C campaign (`m5-measured-r13`); **no campaign is started or
authorized by this document. Release remains NO-GO regardless of campaign
authorization.** Historical campaigns and their retained evidence stay
untouched.

## Capacity check (current host)

Observed host free space at freeze preparation on `/System/Volumes/Data`:
**27 GiB** (`df -h` rounded; 94% used). The 45-slot plan requires
**>= 80 GiB free** before initialization. The current host therefore **fails
the preflight by about 53 GiB**; even a later owner GO cannot start the
campaign until the owner makes sufficient capacity available without deleting
or altering historical evidence. No historical fixture, R1–R12 result,
protected input or baseline is deleted or moved by this plan.

The campaign schedules 45 slots (P1–P5 × three repetitions × arms A/B/C),
with one dedicated **transient** `--disk-size 20` Podman VM per C slot, removed
only after that slot's fixture and evidence teardown is complete. A and B slots
use sandboxed host workspaces and no Podman VM.

| Component | 45-slot budget | Basis |
|---|---:|---|
| Retained slot fixtures + caches + logs/DB/evaluation | <= `31 GiB` | 30 A/B workspaces + 15 C retained fixtures (worst C fixture ~0.9 GiB each), P1–P5 verifier module caches, evaluation and SQLite logs; all preserved for the entire campaign |
| One transient C-slot Podman VM | <= `20 GiB` | One dedicated `--disk-size 20` VM at a time, removed only after that C slot ends; no duplicate concurrent VMs |
| SQLite/system reserve | >= `10 GiB` | Atomic rollback I155 preserves expected/reservation if a write fails; reserve kept free |
| **Hard slot floor (free)** | **>= `48 GiB`** | 20 GiB transient C VM + 31 GiB retained worst case would overrun a lower floor, so 48 GiB is checked before VM preparation and before every slot admission (`--min-free-bytes 51539607552`) |
| **Preflight minimum (free)** | **>= `80 GiB`** | 48 GiB slot floor + 20 GiB VM/staging headroom + 12 GiB preflight margin; checked before initialization and before slot 1 |

## Thresholds and controls

- **Preflight minimum free: `80 GiB`**; current observed free `27 GiB` does not
  pass. If free space is below 80 GiB the campaign must not initialize.
- **Hard slot floor: `48 GiB` free before every slot preparation and before
  admission**, persisted via `vibe m5 init --min-free-bytes 51539607552`.
- **Retained evidence budget: `<= 31 GiB`**, preserving every slot fixture,
  module cache, log, SQLite state DB, closure and evaluation output for the
  entire campaign.
- **Monitoring between slots:** `scripts/m5/disk_guard_d65.py` enforces
  preflight `80 GiB`, slot floor `48 GiB` and retained evidence `<= 31 GiB`,
  and records free/retained bytes before and after every slot. No improvised
  cleanup or deletion occurs during the campaign.
- **Controlled stop:** if free bytes fall below `48 GiB`, retained bytes exceed
  `31 GiB`, runner preparation fails, C VM teardown fails, or SQLite reports a
  write failure, the loop stops before admitting the next slot, leaves it
  `pending`, writes the report and preserves all evidence.
- **No provider traffic in preparation:** freeze preparation made no real
  provider call. A non-counted provider USD probe remains a separate mandatory
  pre-run check after a future owner GO and sufficient capacity.

## Preflight checklist before any GO execution

1. Free space >= `80 GiB`; only the owner-approved default Podman machine
   exists and is stopped; no stale unrelated machines/containers.
2. New campaign DB/root `m5-measured-r13` does not reuse any historical
   campaign DB/root.
3. Exact new commit, clean-built binaries, protocol/freeze, configs, runner and
   capacity guard digests match [M5-FREEZE-R13](M5-FREEZE-R13.md).
4. Clean-checkout `GOTOOLCHAIN=go1.27.5 make check`, pinned-OpenCode
   mock-provider `make check-live` and `make dist` remain green on the frozen
   candidate; protected evaluator signature/manifest and baseline P1–P5
   commits/trees verify unchanged.
5. New explicit owner GO referencing this exact package (previous GOs do not
   cover `7df7bb1` or this campaign). Release designation remains separate,
   NO-GO until complete independent D65 results are evaluated and signed off.
