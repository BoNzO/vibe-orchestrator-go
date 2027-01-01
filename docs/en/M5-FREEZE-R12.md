# M5 R12 freeze record (prospective, C-only persistent domain)

Status: candidate freeze for owner-ratified C-only campaign `m5-measured-r12`, 2026-12-18. Historical `m5-measured` through `m5-measured-r11` remain closed and immutable; R6 A/B signed results never count for R12 C scoring. Recovery live R1 remains separate 4/4 PASS.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R12 protocol body (digest line omitted) | `5505fe1f626873cbd3ac9621c1e1aa4695368b5ff7b606b1f459345a6ac0d95f` |
| M5 R12 protocol file (EN) | `402989def85bf7040a0cc9c859d45d31264ec75e9840b3cb84179f452265fd10` |
| Code candidate commit | `1cc15f4e5928d1e0edd0bd7af58fb95c071d181c` (I153–I160 including observed start effect before contained abort settlement; clean gate GREEN, coverage `79.7%`) |
| M5 R12 arm C configs manifest | `7df6e0843d8fbf5c3f535cf70b71284ddcc04988b234e8508e640b7d92739de0` |
| M5 R12 arm C configs `manifest.sha256` | `dac0a6a36fb0503c15dee13336d4adf24349a67397f90e4f1f01811cce530cf0` |
| M5 C-only run order `run-order-c-r7.csv` | `3349f88b977d0e8562d35306b7c2922a6efd9fa1bca9c1159e5753f656ff1027` |
| Runner `scripts/m5/run-measured-r12.py` | `d731b81a2991060c62315221b88251b56f5c55fbb5fca84239587f6afdca694a` |
| Host `vibe` | `2e8bdeb05382be9aefa7a90c9a9098cb1aad15c185e023e9e08850ecd5dea4a2` |
| Guest controller | `e71df4f0126c5b1ee900161cd39c447fd295cfa51ab68e26a05d52304eab252e` |
| Relay Linux ARM64 ELF | `4a45a62548681241630422ea9903beb5938f9393aed2e6019f79626e73aaa83d` |
| Fixture authority helper | `b1e72cf14fedbd454e6d56b751d5af9b77b9978a733faa2208e10e09346347cd` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN.md` | `995c3a03b77d2342af88a14d61548eb78f34c3613e8ee217cb6a2947381b8d13` |
| Capacity guard `scripts/m5/disk_guard.py` | `e3e6bf7230797b5728421a720596c34959330979caaefc8ed9f6e4da0bc76260` |
| Clean-checkout gate log `clean-1cc15f4-make-check.txt` | `9d4f31d70ee924d699e3ff77890566fd733639e6a2f26c789f2017e01159913d` |

## Host, runtime and models

OpenCode CLI `1.18.34`; Podman `6.2.0`; Go `1.27.5`; developer/verifier image digests and image tar digests unchanged from R10/R11 freeze; models Y `opencode-go/deepseek-v4.1-flash`, X/R `opencode-go/claude-haiku-5-5`; evaluator sealed host package unchanged; PRD/baseline/rubric/protected manifests unchanged.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r12` (new C-only DB/fixtures; no reuse) |
| Run IDs | `r12-s<slot>-<project>-r<repetition>-c` |
| Slots | 15 immutable C-only slots |
| Caps / deadline | `10.70 USD` campaign; `3.21 USD` per-run; 12 hours (`20261218T172000Z` stamp) |
| Arm C | `max_attempts: 2`; `wall_semantics: active-v2`; `max_wall_seconds: 43200`; provider budget `100`/`3.21 USD`; I157 plan cap; I160 containment records observed start effect |
| Persistent domain | one `vibe-m5r12-<stamp>` VM (`--disk-size 20`), shared root `slots/` at `/fence`, shared `stages`/controller `bin/`, per-slot isolated fixtures; I158 historical audit; I159 verification container removal; VM preserved at end |
| Capacity | preflight `>=45 GiB`; floor `15 GiB` (`--min-free-bytes 16106127360`); retained `<=18 GiB`; SQLite reserve `>=10 GiB`; no fixture cleanup during campaign |
| Configs | `~/AIorchestrator/m5-runtime/measured-configs-r12` checked by `manifest.sha256` |

## Approval status

Final owner GO recorded in [M5-OWNER-DECISION-R12](M5-OWNER-DECISION-R12.md).
