# M5 R8 owner decision — GO (C-only persistent domain)

Status: final owner decision recorded on 2026-12-18. Following the owner's
selection to close R6 after evaluating only A/B, fix both C blockers and run a
C-only campaign, this decision records **GO** for the C-only measured campaign
`m5-measured-r8` against exact code commit
`9f840d7ce136d632e096f489b1c21e86ce8f42ed`, the R8 protocol/freeze digests and
runner below. Historical `m5-measured`, `m5-measured-r2`, `m5-measured-r3`,
preparation-aborted `m5-measured-r4`, C-blocked `m5-measured-r5`, closed
`m5-measured-r6` and preparation-aborted `m5-measured-r7` evidence/verdicts
stay closed and immutable. Recovery live R1 (`m5-recovery-r1`, M5-R1–R4 4/4
PASS) is complete and separate.

## Owner decisions recorded

1. **R6 closure and A/B-only evaluation:** approve closing `m5-measured-r6`
   and independently evaluating only its 30 completed A/B runs; 30 signed
   results were produced (A 100/150, B 111/150 fulfilled), C is failed and not
   scored; R6 is never reused for R8.
2. **C-only replacement measurement:** approve a new C-only campaign on the
   corrected code for the 15 scheduled C slots (P1–P5 × 3 repetitions), same
   P1–P5 PRDs, 50-criterion rubric, evaluator Francesco Marconi, models
   Y/X/R, provider-default treatment, campaign cap `10.70 USD`, per-run cap
   `3.21 USD` and twelve-hour deadline. New campaign identity
   `m5-measured-r8` and run IDs `r8-s<slot>-<project>-r<repetition>-c`; no A
   or B slot is rerun.
3. **R8 final GO:** GO for all 15 C-only measured slots under the exact R8
   protocol, freeze, candidate commit, clean-built binaries including Linux
   ARM64 relay, arm C config manifest, clean-checkout gate, persistent-domain
   capacity plan and runner script below. Previous GOs do not cover `e128a1a`/
   `9f840d7`, R7 or R8.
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
| Protocol body SHA-256 (digest line omitted) | `b8ffbc2ce96648d4dbac23d7fcf2d23ec21e428ce16a50e2459fec929c543920` |
| Protocol file EN SHA-256 | `b8612d397c2441a4f8bd01595ecb9912299b134a438a966788514dacb02ebb51` |
| Freeze draft EN file SHA-256 | `7cb06e4de01947cf097be3a910f4226ce69185f9e165c10ca5cdbe6058d200d4` |
| R8 arm C configs manifest SHA-256 | `c8012b40d711fa855de9c5b0e3b7a71782f31bbca36404f7b65af95714780d1b` |
| R8 arm C configs `manifest.sha256` | `738845c29b64ce969c6eede1a690356602e2d68fd121f880ee546270f9a63593` |
| C-only run order SHA-256 | `3349f88b977d0e8562d35306b7c2922a6efd9fa1bca9c1159e5753f656ff1027` |
| Runner script `scripts/m5/run-measured-r8.py` SHA-256 | `24e04e24060fcbbad297dd3fb1182d3056e667e7f59b0ab52fce1312e4199dca` |
| Host `vibe` SHA-256 | `24af5a8c368358c3ec56d558f82bbee688d99080f8c052d899cf1f7dcfc7ba5d` |
| Guest controller SHA-256 | `10eff49e1f38223c4e7715743091380038feca89c223b836c02b6ecaab49b7e6` |
| Relay (Linux ARM64 ELF) SHA-256 | `99de0f372376d488141aae3204902db359d5801188ba6c61c298de5eeaec1b54` |
| Clean-checkout gate | `GOTOOLCHAIN=go1.27.5 make check` -> GATE GREEN, coverage `79.7%` (floor `79%`), log SHA-256 `bdbd8f5c99c98e2d96f278174c8eceba16c8b7c055f8a150a516f116c8cf46e8` |
| Capacity plan / guard | `M5-CAPACITY-PLAN.md` `995c3a03b77d2342af88a14d61548eb78f34c3613e8ee217cb6a2947381b8d13`; `disk_guard.py` `e3e6bf7230797b5728421a720596c34959330979caaefc8ed9f6e4da0bc76260` |
| Campaign / run IDs | `m5-measured-r8` / `r8-s<slot>-<project>-r<repetition>-c` |
| Capacity controls | preflight `>=45 GiB`; hard slot floor `15 GiB` (`--min-free-bytes 16106127360`); retained evidence `<=18 GiB` preserved for the entire campaign; one persistent `20 GiB` C-domain VM reused across all 15 C slots and preserved at end; no cleanup of fixtures during campaign |

## Preparation records

- Protocol: [M5-PROTOCOL-R8](M5-PROTOCOL-R8.md).
- Freeze: [M5-FREEZE-R8](M5-FREEZE-R8.md).
- Capacity plan: [M5-CAPACITY-PLAN](M5-CAPACITY-PLAN.md).
- R6 closure: [M5-R6-CLOSURE](M5-R6-CLOSURE.md).
- Recovery register: `~/AIorchestrator/m5-recovery-r1/RECOVERY-REGISTER.md`.

## Boundaries retained

- Historical `m5-measured`, `m5-measured-r2`, `m5-measured-r3`, aborted
  `m5-measured-r4`, C-blocked `m5-measured-r5`, closed/evaluated
  `m5-measured-r6`, preparation-aborted `m5-measured-r7` and
  `m5-recovery-r1` evidence stay untouched; R7/R6/R5/R4 evidence is preserved
  separately and never used for R8 C scoring.
- Arm C uses I149 authorized-root registry, I150 reviewer candidate-parent
  baseline, I151 shell-free planner verification, I152 measured stream
  ceilings, I153 candidate-path plan validation, I154 pre-effect candidate
  validation/global wall pause, I155 disk guard/accounting rollback, I156
  contained post-termination stream failure preservation/teardown, I157
  owner-allowance plan-scale attempt cap and I158 persistent shared-root/
  shared-stages C domain history audit.
- Release designation remains separate from benchmark results.
