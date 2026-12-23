# M5 R61 targeted C-only P2-P5 capacity plan

Date: 2026-12-23 (UTC). Prospective capacity plan for targeted R61
`m5-measured-r61-p2p5`, covered by R49 standing owner authorization. R60 P4
completed, P2/P3/P5 failed functionally (FAIL preserved); prior roots
preserved; release **NO-GO** pending final signed qualification.

| Component | Budget |
|---|---:|
| Preflight minimum free | >= `80 GiB` |
| Hard slot floor free | >= `48 GiB` |
| Retained evidence | <= `31 GiB` |
| Transient VM | <= `20 GiB` disk, `4 GiB` memory |
| Verifier | `3072m`, 256m `/tmp`, 768m cache tmpfs |
| SQLite/system reserve | >= `10 GiB` |
| Deadline | `2 hours` |

New root `~/AIorchestrator/m5-measured-r61-p2p5/20261223T160000Z`; prior roots
preserved/never reused; VMs `vibe-m5r61-s01..s04`; historical R12 VM untouched;
persistent baselines `~/AIorchestrator/m5-baselines-20261220` (I170).
