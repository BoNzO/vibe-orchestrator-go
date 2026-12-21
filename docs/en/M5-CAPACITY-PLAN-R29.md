# M5 R29 targeted C-only P1/P2 quality and reliable completion capacity plan

Date: 2026-12-21. Status: prospective capacity plan for targeted R29 C-only
trial `m5-measured-r29`; no campaign starts without a new explicit owner GO.
R28 is closed FAIL and preserved (DB `open`, no resume); R27 remains frozen
and unrun after owner NO-GO; R26/R25/R24/R23 are closed FAIL and preserved;
R22 remains closed and preserved; R21/R20/R19 remain stopped/untouched; R18
and all historical evidence remain unchanged. Release remains **NO-GO**.

| Component | Budget |
|---|---:|
| Preflight minimum free | >= `80 GiB` (`85899345920` bytes) |
| Hard slot floor free | >= `48 GiB` (`51539607552` bytes persisted) |
| Retained campaign evidence | <= `31 GiB` |
| One transient C-slot Podman VM | <= `20 GiB` |
| SQLite/system reserve | >= `10 GiB` |
| Campaign deadline | `2 hours` |

## Domains and preservation

- New root `~/AIorchestrator/m5-measured-r29/20261221T110000Z` with new DB,
  order copy, logs and fixtures; R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/
  R17/R16/R15/R12 roots never reused or modified.
- Two fresh per-slot fixture roots and transient Podman machines
  `vibe-m5r29-s<NN>`, removed one slot at a time. Historical VM
  `vibe-m5r12-20261218T172000Z` remains stopped and preserved.
- Podman policy permits only stopped default + exact stopped R12; unknown or
  running machines/processes refuse admission.
- Persistent baselines remain at
  `~/AIorchestrator/m5-baselines-20261220` (I170), validated before any
  provider call. The runner deletes only its own transient slot VM and never
  deletes historical evidence.

## Preparation observation

R29 freeze preparation observed host free space `86772297728` bytes
(`80.81 GiB`), above the `80 GiB` preflight threshold. R29 freeze preparation
made no provider call and created no campaign root or database. After GO, the
mandatory live preflight is still required before slot 1.
