# M5 R11 owner decision — GO (C-only persistent domain)

Status: final owner decision recorded on 2026-12-18 after the owner selected
continued C-only measurement following R10's blocked result. **GO** for
`m5-measured-r11` on code commit `63fa8e45662a7091bf1be82f3db2e54493904c18`
(I160), under the R11 protocol, freeze, configs, clean-built binaries,
capacity plan and runner below. Historical campaigns and signed verdicts stay
closed and immutable (R9 and R10 blocked/never scored).

## Recorded decisions

1. **R10 preservation:** R10 remains closed/blocked: slot 1 output-token budget
   exhaustion caused a deterministic non-zero worker exit; pre-I160 it opened
   `launch_uncertain` and slots 2–15 were domain-quarantined. 178 observed
   calls, 0.225040 USD, never scored.
2. **I160 containment:** a non-zero worker attach failure is contained only
   after independent proof the same worker container is exited and inactive;
   raw stdout is preserved as observed output and M2 resources torn down so
   the intent settles aborted. Unproven termination remains uncertain.
3. **R11 C-only measurement:** same P1–P5 PRDs, 50 criteria, evaluator,
   models/settings, caps `10.70`/`3.21 USD`, 12h deadline; 15 C slots only,
   campaign `m5-measured-r11`, run IDs `r11-s<slot>-<project>-r<repetition>-c`.
4. **R11 final GO:** exact frozen artifacts below; previous GOs do not cover
   R11. No new dry-run or recovery injection is authorized.
5. **Release designation:** separate and withheld until complete evaluation.

## Approved artifacts

| Artifact | Value |
|---|---|
| Code commit | `63fa8e45662a7091bf1be82f3db2e54493904c18` |
| Protocol body SHA-256 | `11d2711ce6f542a1fce3cb41dd85270629e8eec97b08ea5ef56ea05e505e1db1` |
| Protocol file EN SHA-256 | `6bfb52eec866c2551d0346406beb6da2dfca745a6eec0ae097d5aa48a44292c2` |
| Freeze draft EN SHA-256 | `971177e276d46c7f89515ada6940a4aa5afed140bb5808a15a4b1edb559514fb` |
| Arm C configs manifest | `7cdbeb3842ff46a60d9e0836411e7f4232061e67bd2b2a85eed94d04356b6673` |
| Arm C `manifest.sha256` | `d01c99d6db0449700039e56e6ecadfde3868b06c1c7f20f3346f275f83fdc925` |
| Run order SHA-256 | `3349f88b977d0e8562d35306b7c2922a6efd9fa1bca9c1159e5753f656ff1027` |
| Runner `run-measured-r11.py` | `2dc7d843fc952e7d9fc9f5b086bf79a18897f686cfe486ae623c7d4632f1e2b3` |
| Host `vibe` | `7896247c752e9cbab9d163b11eb85ab0cffc4b1f73ca358ebb98496f37afa76e` |
| Guest controller | `97657662c524f1dbc6bb6f0efb4c8c7c25170773d22cc2100eec3e472029ec1a` |
| Relay Linux ARM64 | `1f0bfcf3ba4e6cf24d4a9e973a53cc00ca88d6a558e44474ca291550b9a92b3a` |
| Clean gate log | `c8e67c5ddfef5d2febe91e0992ae70c3b424661c31ac0a936d7855c4b85e7e26` |
| Capacity plan / guard | `995c3a03b77d2342af88a14d61548eb78f34c3613e8ee217cb6a2947381b8d13` / `e3e6bf7230797b5728421a720596c34959330979caaefc8ed9f6e4da0bc76260` |

Preparation records: [M5-PROTOCOL-R11](M5-PROTOCOL-R11.md),
[M5-FREEZE-R11](M5-FREEZE-R11.md), [M5-CAPACITY-PLAN](M5-CAPACITY-PLAN.md).
Release remains separate from benchmark results.
