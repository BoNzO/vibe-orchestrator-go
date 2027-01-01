# M5 R10 freeze record (prospective, C-only persistent domain)

Status: candidate freeze for owner-ratified C-only campaign `m5-measured-r10`,
2026-12-18. Historical `m5-measured` through `m5-measured-r9` campaigns remain
closed and immutable; R6 A/B signed results (A 100/150, B 111/150) never count
for R10 C scoring. Recovery live R1 remains separate 4/4 PASS.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R10 protocol body (digest line omitted) | `38481e38af3b953ef33737a154ba2e52dafad6c1d5b331608b941178c956f17b` |
| M5 R10 protocol file (EN) | `ce88c9fbf777096feabf425620fee86e5420aaa81b2980055f31f55715aa343d` |
| Code candidate commit | `18e4bbaac3c1978d14435d23825743d6e124895b` (I153–I159; clean gate GREEN, coverage `79.7%`) |
| M5 R10 arm C configs manifest | `e70838c53d7cfc09d2c8eadf44dd7eec22757a48ebd13d57404701d62ac84a52` |
| M5 R10 arm C configs `manifest.sha256` | `d2c4a964c85dc307afde2e6befc4e161f8d7712eecd7257d6d1e0461d9719277` |
| M5 C-only run order `run-order-c-r7.csv` | `3349f88b977d0e8562d35306b7c2922a6efd9fa1bca9c1159e5753f656ff1027` |
| Runner `scripts/m5/run-measured-r10.py` | `ac392a2416810d996265b339e87ccf16a0f30d1899dd2db1f5b68625619a6100` |
| Host `vibe` (build `build-18e4bba`) | `22d228435839405722cc1c6982c69696880314a287d062ebee9074c0a72e0400` |
| Guest controller | `43248a5b666e73fd5497b841a43484f3e6ce2f6b28d0623b45cba3d4e83d3eb8` |
| Relay Linux ARM64 ELF | `5834d7ea86a27c913df93a726eed09a013a305013f881dfb591463c553e87e6f` |
| Fixture authority helper | `b1e72cf14fedbd454e6d56b751d5af9b77b9978a733faa2208e10e09346347cd` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN.md` | `995c3a03b77d2342af88a14d61548eb78f34c3613e8ee217cb6a2947381b8d13` |
| Capacity guard `scripts/m5/disk_guard.py` | `e3e6bf7230797b5728421a720596c34959330979caaefc8ed9f6e4da0bc76260` |
| Clean-checkout gate log `clean-18e4bba-make-check.txt` | `ac70ee98cba7b09f6863d58b2ca89f4e65a0770e282683c404917cb6ca462e76` |

## Host, runtime and models

OpenCode CLI `1.18.34` (`7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea`);
Podman `6.2.0`; Go `1.27.5`; developer image
`sha256:9e2522432255ffa17f11c6f414fa0ab896e7fcf4a4a99664d7c5ffb426aab3d8`;
verifier image
`sha256:85748d6371188f0d940e4ed13d55acf79f4cc80b64c5a58cd0ad2aa316140258`;
image tars unchanged (`golang.tar` `f045696c...`, `opencode.tar` `67afa984...`);
models Y `opencode-go/deepseek-v4.1-flash`, X/R `opencode-go/claude-haiku-5-5`,
output cap `8192`; provider-default treatment; evaluator sealed host package
`~/AIorchestrator/m5-protected`; PRD/baseline/rubric/protected manifests
unchanged from R9 freeze.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r10` (new C-only DB/fixtures; no reuse) |
| Run IDs | `r10-s<slot>-<project>-r<repetition>-c` (15 new IDs) |
| Slots | 15 immutable C-only slots from `run-order-c-r7.csv` |
| Caps / deadline | campaign `10.70 USD`; per-run `3.21 USD`; 12 hours (`20261218T154000Z` stamp) |
| Arm C config | `max_attempts: 2`; `wall_semantics: active-v2`; `max_wall_seconds: 43200`; provider budget `100`/`3.21 USD`; I157 owner-allowance plan cap |
| Persistent domain | one `vibe-m5r10-<stamp>` VM (`--disk-size 20`), shared host root `slots/` mounted at `/fence`, shared `stages` and shared controller `bin/`, isolated per-slot fixture subdirs; historical workers retained; I159 disposable verification containers removed after observed identity; VM preserved at end |
| Root authority / contracts | I149–I159 including shared-root historical audit and missing-container fail-closed; I153–I159 path/accounting/stream/container contracts |
| Capacity | preflight `>=45 GiB`; hard slot floor `15 GiB` (`--min-free-bytes 16106127360`); retained `<=18 GiB`; SQLite reserve `>=10 GiB`; no fixture cleanup during campaign |
| Configs outside repo | `~/AIorchestrator/m5-runtime/measured-configs-r10` verified by `manifest.sha256` |

## Approval status

Final owner GO recorded in [M5-OWNER-DECISION-R10](M5-OWNER-DECISION-R10.md).
