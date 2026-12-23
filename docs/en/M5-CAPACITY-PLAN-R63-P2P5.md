# M5 R63 targeted C-only P2-P5 capacity plan

Date: 2026-12-23 (UTC). Prospective plan for targeted R63 P2-P5
`m5-measured-r63-p2p5`, covered by R49 standing authorization. R62 P5 failed
product review, R61 P2-P4 completed on prior candidate; all roots preserved;
release **NO-GO**.

| Component | Budget |
|---|---:|
| Preflight minimum free | >= `80 GiB` |
| Hard slot floor free | >= `48 GiB` |
| Retained evidence | <= `31 GiB` |
| Transient VM | <= `20 GiB` disk, `4 GiB` memory |
| Verifier | `3072m`, 256m `/tmp`, 768m cache tmpfs |
| SQLite/system reserve | >= `10 GiB` |
| Deadline | `4 hours` |

New root `~/AIorchestrator/m5-measured-r63-p2p5/20261223T210000Z`; fresh VMs
`vibe-m5r63-s01..s04`; historical R12 VM preserved; baselines
`~/AIorchestrator/m5-baselines-20261220` (I170).
