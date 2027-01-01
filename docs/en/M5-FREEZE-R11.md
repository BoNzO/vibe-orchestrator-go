# M5 R11 freeze record (prospective, C-only persistent domain)

Status: candidate freeze for owner-ratified C-only campaign `m5-measured-r11`, 2026-12-18. Historical `m5-measured` through `m5-measured-r10` remain closed and immutable; R6 A/B signed results never count for R11 C scoring. Recovery live R1 remains separate 4/4 PASS.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R11 protocol body (digest line omitted) | `11d2711ce6f542a1fce3cb41dd85270629e8eec97b08ea5ef56ea05e505e1db1` |
| M5 R11 protocol file (EN) | `6bfb52eec866c2551d0346406beb6da2dfca745a6eec0ae097d5aa48a44292c2` |
| Code candidate commit | `63fa8e45662a7091bf1be82f3db2e54493904c18` (I153–I160; clean gate GREEN, coverage `79.7%`) |
| M5 R11 arm C configs manifest | `7cdbeb3842ff46a60d9e0836411e7f4232061e67bd2b2a85eed94d04356b6673` |
| M5 R11 arm C configs `manifest.sha256` | `d01c99d6db0449700039e56e6ecadfde3868b06c1c7f20f3346f275f83fdc925` |
| M5 C-only run order `run-order-c-r7.csv` | `3349f88b977d0e8562d35306b7c2922a6efd9fa1bca9c1159e5753f656ff1027` |
| Runner `scripts/m5/run-measured-r11.py` | `2dc7d843fc952e7d9fc9f5b086bf79a18897f686cfe486ae623c7d4632f1e2b3` |
| Host `vibe` | `7896247c752e9cbab9d163b11eb85ab0cffc4b1f73ca358ebb98496f37afa76e` |
| Guest controller | `97657662c524f1dbc6bb6f0efb4c8c7c25170773d22cc2100eec3e472029ec1a` |
| Relay Linux ARM64 ELF | `1f0bfcf3ba4e6cf24d4a9e973a53cc00ca88d6a558e44474ca291550b9a92b3a` |
| Fixture authority helper | `b1e72cf14fedbd454e6d56b751d5af9b77b9978a733faa2208e10e09346347cd` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN.md` | `995c3a03b77d2342af88a14d61548eb78f34c3613e8ee217cb6a2947381b8d13` |
| Capacity guard `scripts/m5/disk_guard.py` | `e3e6bf7230797b5728421a720596c34959330979caaefc8ed9f6e4da0bc76260` |
| Clean-checkout gate log `clean-63fa8e4-make-check.txt` | `c8e67c5ddfef5d2febe91e0992ae70c3b424661c31ac0a936d7855c4b85e7e26` |

## Host, runtime and models

OpenCode CLI `1.18.34`; Podman `6.2.0`; Go `1.27.5`; developer/verifier image digests and image tar digests unchanged from R10 freeze; models Y `opencode-go/deepseek-v4.1-flash`, X/R `opencode-go/claude-haiku-5-5`; evaluator sealed host package unchanged; PRD/baseline/rubric/protected manifests unchanged.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r11` (new C-only DB/fixtures; no reuse) |
| Run IDs | `r11-s<slot>-<project>-r<repetition>-c` |
| Slots | 15 immutable C-only slots |
| Caps / deadline | `10.70 USD` campaign; `3.21 USD` per-run; 12 hours (`20261218T162500Z` stamp) |
| Arm C | `max_attempts: 2`; `wall_semantics: active-v2`; `max_wall_seconds: 43200`; provider budget `100`/`3.21 USD`; I157 plan cap; I160 confirmed non-zero worker exit containment |
| Persistent domain | one `vibe-m5r11-<stamp>` VM (`--disk-size 20`), shared root `slots/` at `/fence`, shared `stages`/controller `bin/`, per-slot isolated fixtures; I158 historical audit; I159 verification container removal; VM preserved at end |
| Capacity | preflight `>=45 GiB`; floor `15 GiB` (`--min-free-bytes 16106127360`); retained `<=18 GiB`; SQLite reserve `>=10 GiB`; no fixture cleanup during campaign |
| Configs | `~/AIorchestrator/m5-runtime/measured-configs-r11` checked by `manifest.sha256` |

## Approval status

Final owner GO recorded in [M5-OWNER-DECISION-R11](M5-OWNER-DECISION-R11.md).
