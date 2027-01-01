# M5 R12 owner decision — GO (C-only persistent domain)

Status: final owner decision recorded on 2026-12-18. **GO** for
`m5-measured-r12` on code commit `1cc15f4e5928d1e0edd0bd7af58fb95c071d181c`
(I160 follow-up), under the R12 protocol, freeze, configs, clean-built
binaries, capacity plan and runner below. Historical campaigns and signed
verdicts stay closed and immutable (R9–R11 blocked/never scored).

## Recorded decisions

1. **R11 preservation:** R11 remains closed/blocked. Slot 1 invalid stream
   contained; slot 2 rework; slot 3 non-zero exit containment left start
   runtime effect expected, recovery quarantined domain (`remote-operation/
   runtime_uncertain`); slots 4–15 quarantined. 242 observed calls, 0.276752
   USD, never scored.
2. **1cc15f4 fix:** for confirmed terminated non-zero worker exits, record
   `runtime/start:<cid>` observed before preserving stdout and settling
   contained abort, so no expected runtime effect remains; unproven
   termination still quarantines.
3. **R12 C-only measurement:** same P1–P5 PRDs, 50 criteria, evaluator,
   models/settings, caps `10.70`/`3.21 USD`, 12h deadline; 15 C slots only,
   campaign `m5-measured-r12`, run IDs `r12-s<slot>-<project>-r<repetition>-c`.
4. **R12 final GO:** exact frozen artifacts below; previous GOs do not cover
   R12. No new dry-run or recovery injection is authorized.
5. **Release designation:** separate and withheld until complete evaluation.

## Approved artifacts

| Artifact | Value |
|---|---|
| Code commit | `1cc15f4e5928d1e0edd0bd7af58fb95c071d181c` |
| Protocol body SHA-256 | `5505fe1f626873cbd3ac9621c1e1aa4695368b5ff7b606b1f459345a6ac0d95f` |
| Protocol file EN SHA-256 | `402989def85bf7040a0cc9c859d45d31264ec75e9840b3cb84179f452265fd10` |
| Freeze draft EN SHA-256 | `56d96e40b7c293b94015b036b832017ec19ec787dbbd6e2a465bb5514e438fa7` |
| Arm C configs manifest | `7df6e0843d8fbf5c3f535cf70b71284ddcc04988b234e8508e640b7d92739de0` |
| Arm C `manifest.sha256` | `dac0a6a36fb0503c15dee13336d4adf24349a67397f90e4f1f01811cce530cf0` |
| Run order SHA-256 | `3349f88b977d0e8562d35306b7c2922a6efd9fa1bca9c1159e5753f656ff1027` |
| Runner `run-measured-r12.py` | `d731b81a2991060c62315221b88251b56f5c55fbb5fca84239587f6afdca694a` |
| Host `vibe` | `2e8bdeb05382be9aefa7a90c9a9098cb1aad15c185e023e9e08850ecd5dea4a2` |
| Guest controller | `e71df4f0126c5b1ee900161cd39c447fd295cfa51ab68e26a05d52304eab252e` |
| Relay Linux ARM64 | `4a45a62548681241630422ea9903beb5938f9393aed2e6019f79626e73aaa83d` |
| Clean gate log | `9d4f31d70ee924d699e3ff77890566fd733639e6a2f26c789f2017e01159913d` |
| Capacity plan / guard | `995c3a03b77d2342af88a14d61548eb78f34c3613e8ee217cb6a2947381b8d13` / `e3e6bf7230797b5728421a720596c34959330979caaefc8ed9f6e4da0bc76260` |

Preparation records: [M5-PROTOCOL-R12](M5-PROTOCOL-R12.md),
[M5-FREEZE-R12](M5-FREEZE-R12.md), [M5-CAPACITY-PLAN](M5-CAPACITY-PLAN.md).
Release remains separate from benchmark results.
