# M5 R60 targeted C-only P2-P5 capacity plan

Date: 2026-12-23 (UTC). Status: prospective capacity plan for targeted R60
`m5-measured-r60-p2p5`, covered by R49 standing owner authorization. R59
P2 passed but P3/P4 failed and P5 hit provider HTTP/2 reset (FAIL/preserved);
R58 stopped slot6 (FAIL/preserved); R57 P5 PASS diagnostic; prior roots
preserved; release remains **NO-GO**.

| Component | Budget |
|---|---:|
| Preflight minimum free | >= `80 GiB` |
| Hard slot floor free | >= `48 GiB` |
| Retained campaign evidence | <= `31 GiB` |
| One transient VM | <= `20 GiB` disk, `4 GiB` memory |
| Verifier | `3072m`, 256m exec `/tmp`, 768m cache tmpfs |
| SQLite/system reserve | >= `10 GiB` |
| Campaign deadline | `2 hours` |

New root `~/AIorchestrator/m5-measured-r60-p2p5/20261223T150000Z`; prior roots
preserved and never reused; fresh VMs `vibe-m5r60-s01..s04`; historical R12 VM
stopped/preserved; persistent baselines `~/AIorchestrator/m5-baselines-20261220`
(I170). Regenerable go caches/old clean builds cleared before campaign.
