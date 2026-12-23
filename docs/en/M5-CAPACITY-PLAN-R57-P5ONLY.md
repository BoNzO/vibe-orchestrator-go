# M5 R57 P5-only targeted C-only quality and reliable completion capacity plan

Date: 2026-12-23 (UTC). Status: prospective capacity plan for targeted R57
P5-only trial `m5-measured-r57-p5only`, covered by R49 standing owner
authorization through GO LIVE. R56 final qualification stopped at slot 2
(FAIL and preserved); R55/R54/R53/R52/R51/R50/R49/R48/R47/R46/R45 P5-only
runs preserved; R44 P3-only preserved; release remains **NO-GO** until signed
C-only qualification >=135/150 and all release gates pass.

| Component | Budget |
|---|---:|
| Preflight minimum free | >= `80 GiB` |
| Hard slot floor free | >= `48 GiB` |
| Retained campaign evidence | <= `31 GiB` |
| Transient C-slot Podman VM | <= `20 GiB` disk, `4 GiB` memory |
| Verifier container | `3072m` memory, 256m exec `/tmp`, 768m cache tmpfs |
| SQLite/system reserve | >= `10 GiB` |
| Campaign deadline | `2 hours` |

New root `~/AIorchestrator/m5-measured-r57-p5only/20261223T220000Z`; all prior
roots never reused; fresh VM `vibe-m5r57-s01`; baselines remain
`~/AIorchestrator/m5-baselines-20261220` (I170); historical evidence preserved.
Preparation observed host free space above 80 GiB after clearing regenerable
caches (including cache-only model artifacts; no repository or campaign
evidence touched) and old clean clones/builds. No R57 campaign root/DB exists.
