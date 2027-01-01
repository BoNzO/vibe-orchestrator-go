# M5 R19 targeted C-only two-domain capacity plan

Date: 2026-12-20. Status: prospective capacity plan for the targeted R19
C-only settlement verification `m5-measured-r19`; no campaign starts without
a new explicit owner GO. R18 and all historical evidence remain unchanged.
Release remains **NO-GO**.

## Capacity thresholds

R19 uses the same frozen disk thresholds as R18. The runner re-checks live
free space before campaign initialization and before/after every slot; any
failure stops before admitting another slot, leaves it pending, writes the
report and preserves evidence.

| Component | Budget |
|---|---:|
| Preflight minimum free | >= `80 GiB` (`85899345920` bytes) |
| Hard slot floor free | >= `48 GiB` (`51539607552` bytes persisted) |
| Retained campaign evidence | <= `31 GiB` |
| One transient C-slot Podman VM | <= `20 GiB` |
| SQLite/system reserve | >= `10 GiB` |
| Campaign deadline | `2 hours` |

## Domains and preservation

- New campaign root `~/AIorchestrator/m5-measured-r19/20261220T160000Z` with
  new DB, order copy, logs and fixtures; R18/R17/R16/R15/R12 roots are never
  reused or modified.
- Two fresh per-slot fixture roots and two fresh transient Podman machines
  `vibe-m5r19-s<NN>` (created, run and removed one slot at a time). Historical
  VM `vibe-m5r12-20261218T172000Z` remains stopped and preserved.
- Podman policy permits only the stopped default machine and the exact stopped
  historical R12 machine; unknown/running machines or active R12 processes
  refuse admission.
- Persistent baselines remain at
  `~/AIorchestrator/m5-baselines-20261220` and are validated by I170 before
  any provider call.
- The runner deletes only its own transient slot VM after fixture evidence
  teardown; it never deletes historical evidence.
