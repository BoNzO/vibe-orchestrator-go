# M5 R65 targeted C-only P2-P5 capacity plan

Date: 2026-12-24 (UTC). Prospective plan for targeted R65 P2-P5
`m5-measured-r65-p2p5`, covered by R49 standing authorization. R64 completed
P2/P3/P4 but P5 failed product review for unsynchronized service
read-check-write capacity checks; all roots preserved; release **NO-GO**.

| Component | Budget |
|---|---:|
| Preflight minimum free | >= `80 GiB` |
| Hard slot floor free | >= `48 GiB` |
| Retained evidence | <= `31 GiB` |
| Transient VM | <= `20 GiB` disk, `4 GiB` memory |
| Verifier | `3072m`, 256m `/tmp`, 768m cache tmpfs |
| SQLite/system reserve | >= `10 GiB` |
| Deadline | `4 hours` |

New root `~/AIorchestrator/m5-measured-r65-p2p5/20261224T001500Z`; fresh VMs
`vibe-m5r65-s01..s04`; historical R12 VM preserved; baselines
`~/AIorchestrator/m5-baselines-20261220` (I170).
