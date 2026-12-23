# M5 R64 targeted C-only P2-P5 capacity plan

Date: 2026-12-23 (UTC). Prospective plan for targeted R64 P2-P5
`m5-measured-r64-p2p5`, covered by R49 standing authorization. R63 stopped on
P2 public-check visibility failure and P4 unknown upstream stream timeout; all
roots preserved; release **NO-GO**.

| Component | Budget |
|---|---:|
| Preflight minimum free | >= `80 GiB` |
| Hard slot floor free | >= `48 GiB` |
| Retained evidence | <= `31 GiB` |
| Transient VM | <= `20 GiB` disk, `4 GiB` memory |
| Verifier | `3072m`, 256m `/tmp`, 768m cache tmpfs |
| SQLite/system reserve | >= `10 GiB` |
| Deadline | `4 hours` |

New root `~/AIorchestrator/m5-measured-r64-p2p5/20261223T220000Z`; fresh VMs
`vibe-m5r64-s01..s04`; historical R12 VM preserved; baselines
`~/AIorchestrator/m5-baselines-20261220` (I170).
