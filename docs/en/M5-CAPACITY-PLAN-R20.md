# M5 R20 targeted C-only two-domain capacity plan

Date: 2026-12-20. Status: prospective capacity plan for the targeted R20
C-only settlement verification `m5-measured-r20`; no campaign starts without
a new explicit owner GO. R19 remains failed/untouched; R18 and all historical
evidence remain unchanged. Release remains **NO-GO**.

| Component | Budget |
|---|---:|
| Preflight minimum free | >= `80 GiB` (`85899345920` bytes) |
| Hard slot floor free | >= `48 GiB` (`51539607552` bytes persisted) |
| Retained campaign evidence | <= `31 GiB` |
| One transient C-slot Podman VM | <= `20 GiB` |
| SQLite/system reserve | >= `10 GiB` |
| Campaign deadline | `2 hours` |

## Domains and preservation

- New campaign root `~/AIorchestrator/m5-measured-r20/20261220T170000Z` with
  new DB, order copy, logs and fixtures; R19/R18/R17/R16/R15/R12 roots are
  never reused or modified.
- Two fresh per-slot fixture roots and fresh transient Podman machines
  `vibe-m5r20-s<NN>`, removed one slot at a time. Historical VM
  `vibe-m5r12-20261218T172000Z` remains stopped and preserved.
- Podman policy permits only stopped default + exact stopped R12; unknown or
  running machines/processes refuse admission.
- Persistent baselines remain at
  `~/AIorchestrator/m5-baselines-20261220` (I170), validated before any
  provider call. The runner deletes only its own transient slot VM and never
  deletes historical evidence.
