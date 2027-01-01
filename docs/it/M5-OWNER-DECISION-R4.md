# Decisione owner M5 R4 — GO (IT)

Status: final owner decision recorded on 2026-12-17. Following the owner's
selection after remediation closure and recovery verification, this decision
records **GO** for the complete 45-slot A/B/C measured campaign
`m5-measured-r4` against exact code commit
`adc637f6f7884efe8cab4e7686f22f3395399488`, the R4 protocol/freeze digests and
runner below. It does not reopen or replace `m5-measured`, `m5-measured-r2` or
`m5-measured-r3`; those remain closed and immutable. Recovery live R1
(`m5-recovery-r1`, M5-R1–R4 4/4 PASS) is complete and separate.

## Owner decisions recorded

1. **New complete measurement:** approve a new complete A/B/C campaign on the
   corrected code after R3 remediation. Same P1–P5 PRDs, 50-criterion rubric,
   evaluator Francesco Marconi, models Y/X/R, provider-default treatment,
   45-slot frozen order, campaign cap `10.70 USD`, per-run cap `3.21 USD` and
   twelve-hour deadline. New campaign identity `m5-measured-r4` and run IDs
   `r4-s<slot>-<project>-r<repetition>-<arm>`.
2. **R4 final GO:** GO for all 45 measured slots on `m5-measured-r4` under the
   exact R4 protocol, freeze, candidate commit, clean-built binaries, arm C
   config manifest, clean-checkout gate, capacity plan and runner script below.
   Previous GOs covering `fc43c3c`/`d5f917b` do not cover `7e63bbf`–`adc637f`.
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
| Protocol body SHA-256 (digest line omitted) | `764264c5825bd45ed41a77e624a0c4d8098775124d7c3028c5d3218d06271c00` |
| Protocol file EN SHA-256 | `8a97825be82def70ac7f9dc8edf27bdd352dc306e16bd07725bbd2d1fab902b7` |
| Freeze draft EN file SHA-256 | `ae80aaf2ee08b29920cf87e56931ad6745662d73e8288bdd30626e498bba4774` |
| R4 arm C configs manifest SHA-256 | `8d6cb6445fc3c7b296d64aa0089cbbb8df85c4c42d4787d8ba250918eb0e402b` |
| R4 arm C configs `manifest.sha256` | `f629920f49006f73b27a9b12581b5b255a176017a2051e99413adc7ff9c4fb6a` |
| Runner script `scripts/m5/run-measured-r4.py` SHA-256 | `fed8b175c0636ba18f15c3fbf85db9a482e85b73fd4b1f86b2da4080f01d4dcc` |
| Host `vibe` SHA-256 | `c7e1060719cc522c54034de7e90169425565017ee93c1971db9fd5d7cfb85ddd` |
| Guest controller SHA-256 | `b8891e6dd73bdb3b027952deebb11220ac2cff0f487f0b0215ff63485c6da8a7` |
| Relay SHA-256 | `cfeab8081e5548bd15b7bfdddd94f41ac0939b345ec00784ae5d71d85fdc10c1` |
| Clean-checkout gate | `GOTOOLCHAIN=go1.27.5 make check` -> GATE GREEN, coverage `79.8%` (floor `79%`), log SHA-256 `1608d6162e45abfb1ce1c7eafad3d739ccb64ce391a004a740cc51d98c17fbc0` |
| Capacity plan / guard | `M5-CAPACITY-PLAN.md` `1be28ae0e76a0e617c409ca2c172a717a411ec02240983af2f95f3fa99b18573`; `disk_guard.py` `230327c5ec1c91fb2543fb49ee226e9f44d379f00a9359daca6128389cac1598` |
| Campaign / run IDs | `m5-measured-r4` / `r4-s<slot>-<project>-r<repetition>-<arm>` |
| Capacity controls | preflight `>=80 GiB`; hard slot floor `48 GiB` (`--min-free-bytes 51539607552`); retained evidence `<=31 GiB` preserved for the entire campaign; no cleanup of fixtures during campaign |

## Preparation records

- Protocol: [M5-PROTOCOL-R4](M5-PROTOCOL-R4.md).
- Freeze: [M5-FREEZE-R4](M5-FREEZE-R4.md).
- Capacity plan: [M5-CAPACITY-PLAN](M5-CAPACITY-PLAN.md).
- Remediation closure: [M5-REMEDIATION-CLOSURE](M5-REMEDIATION-CLOSURE.md).
- Recovery register: `~/AIorchestrator/m5-recovery-r1/RECOVERY-REGISTER.md`.

## Boundaries retained

- Historical `m5-measured`, `m5-measured-r2`, `m5-measured-r3` and
  `m5-recovery-r1` evidence stay untouched.
- Arm C uses I149 authorized-root registry, I150 reviewer candidate-parent
  baseline, I151 shell-free planner verification, I152 measured stream
  ceilings, I153 candidate-path plan validation, I154 pre-effect candidate
  validation/global wall pause and I155 disk guard/accounting rollback.
- Release designation remains separate from benchmark results.
