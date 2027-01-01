# M5 R23 targeted C-only P1/P2 quality and reliable completion capacity plan

Date: 2026-12-20. Status: prospective capacity plan for targeted R23 C-only
trial `m5-measured-r23`; no campaign starts without a new explicit owner GO.
R22 remains closed and preserved (DB `open`, no resume); R21/R20/R19 remain
stopped/untouched; R18 and all historical evidence remain unchanged. Release
remains **NO-GO**.

| Component | Budget |
|---|---:|
| Preflight minimum free | >= `80 GiB` (`85899345920` bytes) |
| Hard slot floor free | >= `48 GiB` (`51539607552` bytes persisted) |
| Retained campaign evidence | <= `31 GiB` |
| One transient C-slot Podman VM | <= `20 GiB` |
| SQLite/system reserve | >= `10 GiB` |
| Campaign deadline | `2 hours` |

## Domains and preservation

- New root `~/AIorchestrator/m5-measured-r23/20261220T200000Z` with new DB,
  order copy, logs and fixtures; R22/R21/R20/R19/R18/R17/R16/R15/R12 roots
  never reused or modified.
- Two fresh per-slot fixture roots and transient Podman machines
  `vibe-m5r23-s<NN>`, removed one slot at a time. Historical VM
  `vibe-m5r12-20261218T172000Z` remains stopped and preserved.
- Podman policy permits only stopped default + exact stopped R12; unknown or
  running machines/processes refuse admission.
- Persistent baselines remain at
  `~/AIorchestrator/m5-baselines-20261220` (I170), validated before any
  provider call. The runner deletes only its own transient slot VM and never
  deletes historical evidence.

## Preparation observation

R23 freeze preparation observed host free space `84755382272` bytes
(`78.93 GiB`), below the `80 GiB` preflight threshold. R23 freeze preparation
made no provider call and created no campaign root or database. After an owner
GO, the mandatory live preflight is still required; it will block both slots
until host free space is restored to >= `80 GiB` without deleting historical
evidence.
