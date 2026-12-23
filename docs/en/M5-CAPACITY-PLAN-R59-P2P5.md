# M5 R59 targeted C-only P2-P5 capacity plan

Date: 2026-12-23 (UTC). Status: prospective capacity plan for targeted R59
P2-P5 trial `m5-measured-r59-p2p5`, covered by R49 standing owner
authorization through GO LIVE. R58 stopped at slot 6 (FAIL preserved, 9
pending, 1 unknown/incident/pending); R57 P5-only PASS diagnostic; all prior
roots preserved; release remains **NO-GO** until final signed C-only
qualification >=135/150 and all release gates pass.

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

- New root `~/AIorchestrator/m5-measured-r59-p2p5/20261223T120000Z` with new
  DB, order copy, logs and fixtures; all prior roots (`r58` down to `r12`)
  are preserved and never reused or modified.
- Four fresh per-slot fixture roots and transient Podman machines
  `vibe-m5r59-s01` ... `vibe-m5r59-s04` (4096m guest memory), each removed at
  slot end. Historical VM `vibe-m5r12-20261218T172000Z` remains stopped and
  preserved.
- Podman policy permits only stopped default + exact stopped R12; unknown or
  running machines/processes refuse admission.
- Persistent baselines remain at `~/AIorchestrator/m5-baselines-20261220`
  (I170), validated before any provider call. The runner deletes only its own
  transient slot VM and never deletes historical evidence.
- Regenerable go caches, old clean clones/builds and cache-only model artifacts
  were cleared to restore host free space above 80 GiB before the campaign;
  per-slot floor remains 48 GiB.
