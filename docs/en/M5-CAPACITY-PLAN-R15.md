# M5 R15 45-slot capacity and fixture-preservation plan

Date: 2026-12-19. Status: prospective capacity plan for R15 full A/B/C
campaign `m5-measured-r15`; no campaign starts without owner GO. Release
remains NO-GO.

## Current capacity observation

After owner-authorized compact-retention cleanup, live free space on
`/System/Volumes/Data` is ~115 GiB and passes the live preflight threshold
`>= 85899345920` bytes (80 GiB). `scripts/m5/disk_guard_d65.py` reads live
`shutil.disk_usage(path).free`; R15 re-checks immediately before initialization
and before/after every slot.

| Component | Budget |
|---|---:|
| Preflight minimum free | >= `80 GiB` (`85899345920` bytes) |
| Hard slot floor free | >= `48 GiB` (`51539607552` bytes persisted) |
| Retained campaign evidence | <= `31 GiB` |
| One transient C-slot Podman VM | <= `20 GiB` |
| SQLite/system reserve | >= `10 GiB` |

Historical VM `vibe-m5r12-20261218T172000Z` remains stopped and preserved;
R15 policy permits only stopped `podman-machine-default` and that exact
stopped historical R12 machine, refuses unknown/running machines and active
R12 processes. R15 uses per-slot VMs `vibe-m5r15-s<NN>` (<= 30 chars) with its
own guest storage/runroot paths and removes only its own transient slot VM.
Any capacity, retained budget, VM teardown or SQLite failure stops before
admitting the next slot, leaves it pending, writes the report and preserves
evidence.
