# M5 R17 C-only two-slot capacity and fixture-preservation plan

Date: 2026-12-20. Status: prospective capacity plan for the R17 C-only
two-slot I169 validation campaign `m5-measured-r17`; no campaign starts
without a new owner GO. Release remains NO-GO.

## Current capacity observation

Live free space on `/System/Volumes/Data` was observed at `102405304320` bytes
(~95.4 GiB) during preparation, passing the live preflight threshold
`>= 85899345920` bytes (80 GiB). `scripts/m5/disk_guard_d65.py` reads live
`shutil.disk_usage(path).free`; the R17 runner re-checks immediately before
initialization and before/after every slot.

| Component | Budget |
|---|---:|
| Preflight minimum free | >= `80 GiB` (`85899345920` bytes) |
| Hard slot floor free | >= `48 GiB` (`51539607552` bytes persisted) |
| Retained campaign evidence | <= `31 GiB` |
| One transient C-slot Podman VM | <= `20 GiB` |
| SQLite/system reserve | >= `10 GiB` |

Historical VM `vibe-m5r12-20261218T172000Z` remains stopped and preserved;
R17 policy permits only stopped `podman-machine-default` and that exact
stopped historical R12 machine, refuses unknown/running machines and active
R12 processes. Pinned baselines are reconstructed under the persistent path
`~/AIorchestrator/m5-baselines-20261220` (not `/private/tmp`) and verified by
`scripts/m5/baseline_preflight.py`; R17 runs only two C slots, each in a fresh
per-slot VM `vibe-m5r17-s<NN>` with its own guest storage/runroot paths and
fresh fixture root. It removes only its own transient slot VM after fixture
evidence teardown and never deletes R15/R16/R12 or historical evidence. Any
capacity, retained budget, VM teardown or SQLite failure stops before admitting
the next slot, leaves it pending, writes the report and preserves evidence.
