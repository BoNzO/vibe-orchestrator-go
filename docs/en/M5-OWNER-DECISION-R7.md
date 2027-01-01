# M5 R7 owner decision — GO (C-only persistent domain)

Status: final owner decision recorded on 2026-12-18. Following the owner's
selection to close R6 after evaluating only A/B, fix both C blockers and run a
C-only campaign, this decision records **GO** for the C-only measured campaign
`m5-measured-r7` against exact code commit
`9f840d7ce136d632e096f489b1c21e86ce8f42ed`, the R7 protocol/freeze digests and
runner below. Historical `m5-measured`, `m5-measured-r2`, `m5-measured-r3`,
preparation-aborted `m5-measured-r4`, C-blocked `m5-measured-r5` and closed
`m5-measured-r6` evidence/verdicts stay closed and immutable. Recovery live R1
(`m5-recovery-r1`, M5-R1–R4 4/4 PASS) is complete and separate.

## Owner decisions recorded

1. **R6 closure and A/B-only evaluation:** approve closing `m5-measured-r6`
   and independently evaluating only its 30 completed A/B runs; 30 signed
   results were produced (A 100/150, B 111/150 fulfilled), C is failed and not
   scored; R6 is never reused for R7.
2. **C-only replacement measurement:** approve a new C-only campaign on the
   corrected code for the 15 scheduled C slots (P1–P5 × 3 repetitions), same
   P1–P5 PRDs, 50-criterion rubric, evaluator Francesco Marconi, models
   Y/X/R, provider-default treatment, campaign cap `10.70 USD`, per-run cap
   `3.21 USD` and twelve-hour deadline. New campaign identity
   `m5-measured-r7` and run IDs `r7-s<slot>-<project>-r<repetition>-c`; no A
   or B slot is rerun.
3. **R7 final GO:** GO for all 15 C-only measured slots under the exact R7
   protocol, freeze, candidate commit, clean-built binaries, arm C config
   manifest, clean-checkout gate, persistent-domain capacity plan and runner
   script below. Previous GOs do not cover `e128a1a`/`9f840d7` or R7.
4. **Recovery and historical evidence:** M5-R1–R4 remain registered 4/4 PASS
   under `m5-recovery-r1`; historical measured campaigns and signed verdicts
   stay untouched. No new dry-run or recovery injection is authorized by this
   GO.
5. **Release designation:** separate from measurement and withheld until the
   complete C-only campaign is independently evaluated.

## Approved commit, protocol, freeze and digests

| Artifact | Value |
|---|---|
| Code candidate commit | `9f840d7ce136d632e096f489b1c21e86ce8f42ed` |
| Protocol body SHA-256 (digest line omitted) | `e3a2e102b18f06d553151820210c8fa4296cc81eb0b5f7b2bc2cea506fdda63d` |
| Protocol file EN SHA-256 | `66dd30acf7215af46c28b9cffeb3794c32a7eb15ee4272041d1f715444b38908` |
| Freeze draft EN file SHA-256 | `692948cfbac1d207baf3cbfaa879cacbf8cd8f59866da17bf6a8dadcb246a7f3` |
| R7 arm C configs manifest SHA-256 | `4a1356501c7e4f68f45da6235aaba5788ea95ee554d2150bded2f841ae0e8087` |
| R7 arm C configs `manifest.sha256` | `851e395d2c282ab6baa31bacf662b4575734072dbc8c9e35d44d74be0793b840` |
| C-only run order SHA-256 | `3349f88b977d0e8562d35306b7c2922a6efd9fa1bca9c1159e5753f656ff1027` |
| Runner script `scripts/m5/run-measured-r7.py` SHA-256 | `6ba1268ee81d923fbfa092a680b1556e1416f0a65c39ac52acd8b58631d46c02` |
| Host `vibe` SHA-256 | `24af5a8c368358c3ec56d558f82bbee688d99080f8c052d899cf1f7dcfc7ba5d` |
| Guest controller SHA-256 | `10eff49e1f38223c4e7715743091380038feca89c223b836c02b6ecaab49b7e6` |
| Relay SHA-256 | `c668d38b13fe0a4503c25fd21fe148ee64ebe94914400c67ee8bf223124ded3d` |
| Clean-checkout gate | `GOTOOLCHAIN=go1.27.5 make check` -> GATE GREEN, coverage `79.7%` (floor `79%`), log SHA-256 `bdbd8f5c99c98e2d96f278174c8eceba16c8b7c055f8a150a516f116c8cf46e8` |
| Capacity plan / guard | `M5-CAPACITY-PLAN.md` `995c3a03b77d2342af88a14d61548eb78f34c3613e8ee217cb6a2947381b8d13`; `disk_guard.py` `e3e6bf7230797b5728421a720596c34959330979caaefc8ed9f6e4da0bc76260` |
| Campaign / run IDs | `m5-measured-r7` / `r7-s<slot>-<project>-r<repetition>-c` |
| Capacity controls | preflight `>=45 GiB`; hard slot floor `15 GiB` (`--min-free-bytes 16106127360`); retained evidence `<=18 GiB` preserved for the entire campaign; one persistent `20 GiB` C-domain VM reused across all 15 C slots and preserved at end; no cleanup of fixtures during campaign |

## Preparation records

- Protocol: [M5-PROTOCOL-R7](M5-PROTOCOL-R7.md).
- Freeze: [M5-FREEZE-R7](M5-FREEZE-R7.md).
- Capacity plan: [M5-CAPACITY-PLAN](M5-CAPACITY-PLAN.md).
- R6 closure: [M5-R6-CLOSURE](M5-R6-CLOSURE.md).
- Recovery register: `~/AIorchestrator/m5-recovery-r1/RECOVERY-REGISTER.md`.

## Boundaries retained

- Historical `m5-measured`, `m5-measured-r2`, `m5-measured-r3`, aborted
  `m5-measured-r4`, C-blocked `m5-measured-r5`, closed/evaluated
  `m5-measured-r6` and `m5-recovery-r1` evidence stay untouched; R6/R5/R4
  evidence is preserved separately and never used for R7 C scoring.
- Arm C uses I149 authorized-root registry, I150 reviewer candidate-parent
  baseline, I151 shell-free planner verification, I152 measured stream
  ceilings, I153 candidate-path plan validation, I154 pre-effect candidate
  validation/global wall pause, I155 disk guard/accounting rollback, I156
  contained post-termination stream failure preservation/teardown, I157
  owner-allowance plan-scale attempt cap and I158 persistent shared-root/
  shared-stages C domain history audit.
- Release designation remains separate from benchmark results.
