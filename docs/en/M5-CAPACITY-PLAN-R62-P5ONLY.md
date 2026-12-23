# M5 R62 targeted C-only P5-only capacity plan

Date: 2026-12-23 (UTC). Prospective plan for `m5-measured-r62-p5only`, covered
by R49 standing authorization. R61 P2/P3/P4 completed, P5 blocked only by
campaign reservation cap (FAIL/preserved); prior roots preserved; release
**NO-GO** pending final signed qualification.

| Component | Budget |
|---|---:|
| Preflight minimum free | >= `80 GiB` |
| Hard slot floor free | >= `48 GiB` |
| Retained evidence | <= `31 GiB` |
| Transient VM | <= `20 GiB` disk, `4 GiB` memory |
| Verifier | `3072m`, 256m `/tmp`, 768m cache tmpfs |
| SQLite/system reserve | >= `10 GiB` |
| Deadline | `2 hours` |

New root `~/AIorchestrator/m5-measured-r62-p5only/20261223T180000Z`; fresh VM
`vibe-m5r62-s01`; historical R12 VM preserved; baselines
`~/AIorchestrator/m5-baselines-20261220` (I170).
