# Decisione owner M5 R5 — GO (IT)

Status: final owner decision recorded on 2026-12-17. Following the owner's
selection after remediation closure and recovery verification, and after R4
preparation was aborted before any slot completed because the copied runner
emitted an `r3-` run-id prefix, this decision records **GO** for the replacement
complete 45-slot A/B/C measured campaign `m5-measured-r5` against exact code commit
`adc637f6f7884efe8cab4e7686f22f3395399488`, the R5 protocol/freeze digests and
runner below. It does not reopen or replace `m5-measured`, `m5-measured-r2`,
`m5-measured-r3` or preparation-aborted `m5-measured-r4`; they remain closed
and immutable. Recovery live R1
(`m5-recovery-r1`, M5-R1–R4 4/4 PASS) is complete and separate.

## Owner decisions recorded

1. **New complete measurement:** approve a new complete A/B/C campaign on the
   corrected code after R3 remediation. Same P1–P5 PRDs, 50-criterion rubric,
   evaluator Francesco Marconi, models Y/X/R, provider-default treatment,
   45-slot frozen order, campaign cap `10.70 USD`, per-run cap `3.21 USD` and
   twelve-hour deadline. New campaign identity `m5-measured-r5` and run IDs
   `r5-s<slot>-<project>-r<repetition>-<arm>`.
2. **R5 final GO:** GO for all 45 measured slots on `m5-measured-r5` under the
   exact R5 protocol, freeze, candidate commit, clean-built binaries, arm C
   config manifest, clean-checkout gate, capacity plan and runner script below.
   Previous GOs covering `fc43c3c`/`d5f917b` and the aborted R4 preparation do not cover
   `7e63bbf`–`adc637f` or this R5 campaign.
3. **Recovery and historical evidence:** M5-R1–R4 remain registered 4/4 PASS
   under `m5-recovery-r1`; historical measured campaigns and signed verdicts
   stay untouched. No new dry-run or recovery injection is authorized by this
   GO.
4. **Release designation:** separate from measurement and withheld until the
   complete campaign is independently evaluated.

## Approved commit, protocol, freeze and digests

| Artifact | Value |
|---|---|
| Code candidate commit | `adc637f6f7884efe8cab4e7686f22f3395399488` |
| Protocol body SHA-256 (digest line omitted) | `cefd2aeb45fa91de09f30ffad28b2652fca15442ebc6366910c2078c9959f46a` |
| Protocol file EN SHA-256 | `742eea3d2a0f0e4f58e471c248e21ee2a490692f6945c20ca737e42666014ad7` |
| Freeze draft EN file SHA-256 | `8a24d24c4fb62e582cf8a465d88099e4e645125cb5a057f250f02b48659173d3` |
| R5 arm C configs manifest SHA-256 | `16cdf0024e0a13ce963df2bbf65860ab63dc174fe8a25c243621732b9320f7c4` |
| R5 arm C configs `manifest.sha256` | `7cd40d9bfdd54cd6e18b144efe9efdd7dd1127495f3dcb4feaaa4c7c25a0a232` |
| Runner script `scripts/m5/run-measured-r5.py` SHA-256 | `606e9abf61f9b80333c45fae3509f0b2139bbd2e7771216c7753e73e62737509` |
| Host `vibe` SHA-256 | `c7e1060719cc522c54034de7e90169425565017ee93c1971db9fd5d7cfb85ddd` |
| Guest controller SHA-256 | `b8891e6dd73bdb3b027952deebb11220ac2cff0f487f0b0215ff63485c6da8a7` |
| Relay SHA-256 | `cfeab8081e5548bd15b7bfdddd94f41ac0939b345ec00784ae5d71d85fdc10c1` |
| Clean-checkout gate | `GOTOOLCHAIN=go1.27.5 make check` -> GATE GREEN, coverage `79.8%` (floor `79%`), log SHA-256 `1608d6162e45abfb1ce1c7eafad3d739ccb64ce391a004a740cc51d98c17fbc0` |
| Capacity plan / guard | `M5-CAPACITY-PLAN.md` `1be28ae0e76a0e617c409ca2c172a717a411ec02240983af2f95f3fa99b18573`; `disk_guard.py` `230327c5ec1c91fb2543fb49ee226e9f44d379f00a9359daca6128389cac1598` |
| Campaign / run IDs | `m5-measured-r5` / `r5-s<slot>-<project>-r<repetition>-<arm>` |
| Capacity controls | preflight `>=80 GiB`; hard slot floor `48 GiB` (`--min-free-bytes 51539607552`); retained evidence `<=31 GiB` preserved for the entire campaign; no cleanup of fixtures during campaign |

## Preparation records

- Protocol: [M5-PROTOCOL-R5](M5-PROTOCOL-R5.md).
- Freeze: [M5-FREEZE-R5](M5-FREEZE-R5.md).
- Capacity plan: [M5-CAPACITY-PLAN](M5-CAPACITY-PLAN.md).
- Remediation closure: [M5-REMEDIATION-CLOSURE](M5-REMEDIATION-CLOSURE.md).
- Recovery register: `~/AIorchestrator/m5-recovery-r1/RECOVERY-REGISTER.md`.

## Boundaries retained

- Historical `m5-measured`, `m5-measured-r2`, `m5-measured-r3`, aborted
  `m5-measured-r4` and `m5-recovery-r1` evidence stay untouched; R4 aborted
  preparation observations/reservation are preserved separately and not used
  for scoring or counted as R5 results.
- Arm C uses I149 authorized-root registry, I150 reviewer candidate-parent
  baseline, I151 shell-free planner verification, I152 measured stream
  ceilings, I153 candidate-path plan validation, I154 pre-effect candidate
  validation/global wall pause and I155 disk guard/accounting rollback.
- Release designation remains separate from benchmark results.
