# M5 R14 45-slot capacity and fixture-preservation plan

Date: 2026-12-19. Status: prospective capacity plan for R14 full A/B/C
campaign `m5-measured-r14`; no campaign is started or authorized by this
document. Release remains NO-GO regardless of measurement authorization.

## Current capacity observation

After owner-authorized compact-retention cleanup, live free space was observed
at `127106551808` bytes (~118.4 GiB) on `/System/Volumes/Data` before R13
preflight; `df -h` showed ~117–119 GiB free. The R14 preflight reads live
`shutil.disk_usage(path).free` through `scripts/m5/disk_guard_d65.py` with
`>= 85899345920` bytes (80 GiB) required, so the current capacity passes.
This is a prospective observation: the runner must re-check live free space
immediately before initialization and before/after every slot.

## Thresholds and controls (unchanged D65 plan)

| Component | Budget |
|---|---:|
| Preflight minimum free | >= `80 GiB` (`85899345920` bytes) |
| Hard slot floor free | >= `48 GiB` (`51539607552` bytes, persisted `--min-free-bytes`) |
| Retained campaign evidence | <= `31 GiB` |
| One transient C-slot Podman VM | <= `20 GiB` |
| SQLite/system reserve | >= `10 GiB` |

`scripts/m5/disk_guard_d65.py` enforces these values and never deletes
evidence. If capacity, retained budget, VM teardown or SQLite write fails, the
runner stops before admitting the next slot, leaves it pending, writes the
report and preserves all evidence.

## Historical VM policy

The historical stopped VM `vibe-m5r12-20261218T172000Z` is preserved and is
not part of R14 runtime storage. R14 preflight policy
(`scripts/m5/r14_preflight.py`) permits only `podman-machine-default` and that
exact R12 machine, both stopped, and rejects unknown machines, any running
machine, active R12 VM processes, missing default machine, or active R14 slot
VMs. R14 uses its own per-slot VMs named `vibe-m5r14-<stamp>-s<NN>` with
separate guest storage/runroot paths and removes only its own transient slot
VM after fixture evidence teardown.

## Preflight checklist

1. Live free >= 80 GiB; Podman inventory contains stopped default and exact
   stopped historical R12 only; no active R12 process.
2. New campaign DB/root `m5-measured-r14/20261219T113615Z` does not reuse R13 or
   historical campaign DB/root.
3. Clean candidate `8c4fde1` clone/build, helper
   `~/AIorchestrator/m5-freeze-inputs/m5-init-authority` digest, configs-r14,
   protected evaluator signature/manifest, pinned P1–P5 baselines, binaries
   and protocol/freeze/runner digests verify.
4. New explicit owner GO referencing the R14 package and a non-counted provider
   USD probe after that GO; if either the probe or live preflight fails, no slot
   starts.
