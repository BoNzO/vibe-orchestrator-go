# M5 R10 owner decision — GO (C-only persistent domain)

Status: final owner decision recorded on 2026-12-18 after the owner selected a
new C-only campaign following the R9 upstream-timeout block. **GO** for
`m5-measured-r10` on code commit `18e4bbaac3c1978d14435d23825743d6e124895b`,
under the R10 protocol, freeze, configs, clean-built binaries, capacity plan
and runner below. Historical campaigns and signed verdicts (including R6 A/B,
closed R7/R8 and blocked R9) stay closed and immutable.

## Recorded decisions

1. **R9 preservation:** R9 remains closed/blocked and is never scored: slots
   1–3 ran; slot 3 upstream timeout left one unknown call (0.108134 USD
   reserved), 197 calls, 0.226897 USD observed, 12 pending.
2. **R10 C-only measurement:** same P1–P5 PRDs, 50 criteria, evaluator,
   models/settings, caps `10.70`/`3.21 USD` and 12h deadline; 15 C slots only,
   campaign `m5-measured-r10`, run IDs `r10-s<slot>-<project>-r<repetition>-c`.
3. **R10 final GO:** exact frozen artifacts below; previous GOs do not cover
   R10. No new dry-run or recovery injection is authorized.
4. **Release designation:** separate and withheld until complete evaluation.

## Approved artifacts

| Artifact | Value |
|---|---|
| Code commit | `18e4bbaac3c1978d14435d23825743d6e124895b` |
| Protocol body SHA-256 | `38481e38af3b953ef33737a154ba2e52dafad6c1d5b331608b941178c956f17b` |
| Protocol file EN SHA-256 | `ce88c9fbf777096feabf425620fee86e5420aaa81b2980055f31f55715aa343d` |
| Freeze draft EN SHA-256 | `40b501bd2437e91b00e759aeae30eb502cf86c9f3c9a4be3302dc5607f8d4d6d` |
| Arm C configs manifest | `e70838c53d7cfc09d2c8eadf44dd7eec22757a48ebd13d57404701d62ac84a52` |
| Arm C `manifest.sha256` | `d2c4a964c85dc307afde2e6befc4e161f8d7712eecd7257d6d1e0461d9719277` |
| Run order SHA-256 | `3349f88b977d0e8562d35306b7c2922a6efd9fa1bca9c1159e5753f656ff1027` |
| Runner `run-measured-r10.py` | `ac392a2416810d996265b339e87ccf16a0f30d1899dd2db1f5b68625619a6100` |
| Host `vibe` | `22d228435839405722cc1c6982c69696880314a287d062ebee9074c0a72e0400` |
| Guest controller | `43248a5b666e73fd5497b841a43484f3e6ce2f6b28d0623b45cba3d4e83d3eb8` |
| Relay Linux ARM64 | `5834d7ea86a27c913df93a726eed09a013a305013f881dfb591463c553e87e6f` |
| Clean gate log | `ac70ee98cba7b09f6863d58b2ca89f4e65a0770e282683c404917cb6ca462e76` |
| Capacity plan / guard | `995c3a03b77d2342af88a14d61548eb78f34c3613e8ee217cb6a2947381b8d13` / `e3e6bf7230797b5728421a720596c34959330979caaefc8ed9f6e4da0bc76260` |

Preparation records: [M5-PROTOCOL-R10](M5-PROTOCOL-R10.md),
[M5-FREEZE-R10](M5-FREEZE-R10.md), [M5-CAPACITY-PLAN](M5-CAPACITY-PLAN.md).
Release remains separate from benchmark results.
