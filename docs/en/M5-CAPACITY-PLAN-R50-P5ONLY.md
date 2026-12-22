# M5 R50 P5-only targeted C-only quality and reliable completion capacity plan

Date: 2026-12-23 (UTC). Status: prospective capacity plan for targeted R50
P5-only C-only trial `m5-measured-r50`, covered by the R49 standing owner
authorization for all frozen iterations/slots through GO LIVE. R49/R48/R47/
R46/R45 P5-only closed FAIL and preserved; R44 P3-only closed PASS and
preserved; R43 was never run (owner NO-GO); R42/R41/R40/R39/R38/R37/R36
closed FAIL/preserved; R35 closed PASS/preserved; R34 was never run (NO-GO);
R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23 are closed and preserved; R22
remains closed and preserved; R21/R20/R19 remain stopped/untouched; R18 and
all historical evidence remain unchanged. Release remains **NO-GO** until the
signed C-only qualification reaches >=135/150 and all release gates pass.

| Component | Budget |
|---|---:|
| Preflight minimum free | >= `80 GiB` (`85899345920` bytes) |
| Hard slot floor free | >= `48 GiB` (`51539607552` bytes persisted) |
| Retained campaign evidence | <= `31 GiB` |
| One transient C-slot Podman VM | <= `20 GiB` disk, `4 GiB` memory |
| Verifier container | `3072m` memory, 256m exec `/tmp` tmpfs, 768m exec cache tmpfs |
| SQLite/system reserve | >= `10 GiB` |
| Campaign deadline | `2 hours` |

## Domains and preservation

- New root `~/AIorchestrator/m5-measured-r50/20261223T070000Z` with new DB,
  order copy, logs and fixture; R49/R48/R47/R46/R45/R44/R43/R42/R41/R40/R39/
  R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/
  R20/R19/R18/R17/R16/R15/R12 roots never reused or modified.
- One fresh per-slot fixture root and transient Podman machine
  `vibe-m5r50-s01` (4096m guest memory), removed at slot end. Historical VM
  `vibe-m5r12-20261218T172000Z` remains stopped and preserved.
- Podman policy permits only stopped default + exact stopped R12; unknown or
  running machines/processes refuse admission.
- Persistent baselines remain at
  `~/AIorchestrator/m5-baselines-20261220` (I170), validated before any
  provider call. The runner deletes only its own transient slot VM and never
  deletes historical evidence.

## Preparation observation

R50 freeze preparation observed host free space above the `80 GiB` preflight
threshold after clearing regenerable caches. R50 freeze preparation made no
provider call and created no campaign root or database. After freeze, the
mandatory live probe/preflight is still required before the slot.
