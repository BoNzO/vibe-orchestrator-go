# M5 R18 short C-only two-slot capacity and fixture-preservation plan

Date: 2026-12-20. Status: prospective capacity plan for the short R18 C-only
two-slot I169/I171 validation `m5-measured-r18`; no campaign starts without a
new owner GO. Release remains NO-GO.

## Current capacity observation

The R18 preparation preflight observes live free space on `/System/Volumes/Data`
against the frozen thresholds below (`>= 85899345920` bytes / 80 GiB
required). `scripts/m5/disk_guard_d65.py` reads live
`shutil.disk_usage(path).free`; the R18 runner re-checks immediately before
initialization and before/after every slot.

| Component | Budget |
|---|---:|
| Preflight minimum free | >= `80 GiB` (`85899345920` bytes) |
| Hard slot floor free | >= `48 GiB` (`51539607552` bytes persisted) |
| Retained campaign evidence | <= `31 GiB` |
| One transient C-slot Podman VM | <= `20 GiB` |
| SQLite/system reserve | >= `10 GiB` |
| Campaign deadline | `2 hours` (short trial; same 12h persistence minimum only as stored disk guard) |

Historical VM `vibe-m5r12-20261218T172000Z` remains stopped and preserved;
R18 policy permits only stopped `podman-machine-default` and that exact
stopped historical R12 machine, refuses unknown/running machines and active
R12 processes. Pinned baselines remain under the persistent path
`~/AIorchestrator/m5-baselines-20261220` and are verified by I170 before any
provider call. R18 runs only two C slots, each in a fresh per-slot VM
`vibe-m5r18-s<NN>` with fresh fixture root; it removes only its own transient
slot VM after fixture evidence teardown and never deletes R15/R16/R17/R12 or
historical evidence. Any capacity, retained budget, VM teardown or SQLite
failure stops before admitting the next slot, leaves it pending, writes the
report and preserves evidence.
