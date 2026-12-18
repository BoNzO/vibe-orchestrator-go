# M5 R9 owner decision — GO (C-only persistent domain)

Status: final owner decision recorded on 2026-12-18. Following the owner's
selection to close R6 after evaluating only A/B, fix both C blockers and run a
C-only campaign, this decision records **GO** for the C-only measured campaign
`m5-measured-r9` against exact code commit
`18e4bbaac3c1978d14435d23825743d6e124895b`, the R9 protocol/freeze digests and
runner below. Historical `m5-measured`, `m5-measured-r2`, `m5-measured-r3`,
preparation-aborted `m5-measured-r4`, C-blocked `m5-measured-r5`, closed
`m5-measured-r6`, preparation-aborted `m5-measured-r7` and blocked
`m5-measured-r8` evidence/verdicts stay closed and immutable. Recovery live R1
(`m5-recovery-r1`, M5-R1–R4 4/4 PASS) is complete and separate.

## Owner decisions recorded

1. **R6 closure and A/B-only evaluation:** approve closing `m5-measured-r6`
   and independently evaluating only its 30 completed A/B runs; 30 signed
   results were produced (A 100/150, B 111/150 fulfilled), C is failed and not
   scored; R6 is never reused for R9.
2. **C-only replacement measurement:** approve a new C-only campaign on the
   corrected code for the 15 scheduled C slots (P1–P5 × 3 repetitions), same
   P1–P5 PRDs, 50-criterion rubric, evaluator Francesco Marconi, models
   Y/X/R, provider-default treatment, campaign cap `10.70 USD`, per-run cap
   `3.21 USD` and twelve-hour deadline. New campaign identity
   `m5-measured-r9` and run IDs `r9-s<slot>-<project>-r<repetition>-c`; no A
   or B slot is rerun.
3. **R9 final GO:** GO for all 15 C-only measured slots under the exact R9
   protocol, freeze, candidate commit, clean-built binaries including Linux
   ARM64 relay, arm C config manifest, clean-checkout gate, persistent-domain
   capacity plan and runner script below. Previous GOs do not cover `18e4bba`,
   R7, R8 or R9.
4. **Recovery and historical evidence:** M5-R1–R4 remain registered 4/4 PASS
   under `m5-recovery-r1`; historical measured campaigns and signed verdicts
   stay untouched. No new dry-run or recovery injection is authorized by this
   GO.
5. **Release designation:** separate from measurement and withheld until the
   complete C-only campaign is independently evaluated.

## Approved commit, protocol, freeze and digests

| Artifact | Value |
|---|---|
| Code candidate commit | `18e4bbaac3c1978d14435d23825743d6e124895b` |
| Protocol body SHA-256 (digest line omitted) | `dd7e928952f82e959fc346d648befd6820ce90b2faff7d6b03de4560266bb262` |
| Protocol file EN SHA-256 | `e3e8f243476fb5e2ee5011703623dbd64106a811b6fba0b9ef2c75ed6302f75d` |
| Freeze draft EN file SHA-256 | `7f23388638dc773680184f5117e507e17eff9f288287f567ae0cd11d611d14ef` |
| R9 arm C configs manifest SHA-256 | `adfe64b720a93af80a9e95bbf84dca2a5a1f19a57474eb6e4635b71bfa3f5e0f` |
| R9 arm C configs `manifest.sha256` | `db2d6e03b96ad62a7f230fa95779ed6991fe65e5bcd8d98571c9ab6ffc875095` |
| C-only run order SHA-256 | `3349f88b977d0e8562d35306b7c2922a6efd9fa1bca9c1159e5753f656ff1027` |
| Runner script `scripts/m5/run-measured-r9.py` SHA-256 | `cd1ab9dd387d39a379b02f2ce877bae722e71aaf4dab1a996381651225ea07f1` |
| Host `vibe` SHA-256 | `22d228435839405722cc1c6982c69696880314a287d062ebee9074c0a72e0400` |
| Guest controller SHA-256 | `43248a5b666e73fd5497b841a43484f3e6ce2f6b28d0623b45cba3d4e83d3eb8` |
| Relay (Linux ARM64 ELF) SHA-256 | `5834d7ea86a27c913df93a726eed09a013a305013f881dfb591463c553e87e6f` |
| Clean-checkout gate | `GOTOOLCHAIN=go1.27.5 make check` -> GATE GREEN, coverage `79.7%` (floor `79%`), log SHA-256 `ac70ee98cba7b09f6863d58b2ca89f4e65a0770e282683c404917cb6ca462e76` |
| Capacity plan / guard | `M5-CAPACITY-PLAN.md` `995c3a03b77d2342af88a14d61548eb78f34c3613e8ee217cb6a2947381b8d13`; `disk_guard.py` `e3e6bf7230797b5728421a720596c34959330979caaefc8ed9f6e4da0bc76260` |
| Campaign / run IDs | `m5-measured-r9` / `r9-s<slot>-<project>-r<repetition>-c` |
| Capacity controls | preflight `>=45 GiB`; hard slot floor `15 GiB` (`--min-free-bytes 16106127360`); retained evidence `<=18 GiB` preserved for the entire campaign; one persistent `20 GiB` C-domain VM reused across all 15 C slots and preserved at end; no cleanup of fixtures during campaign |

## Preparation records

- Protocol: [M5-PROTOCOL-R9](M5-PROTOCOL-R9.md).
- Freeze: [M5-FREEZE-R9](M5-FREEZE-R9.md).
- Capacity plan: [M5-CAPACITY-PLAN](M5-CAPACITY-PLAN.md).
- R6 closure: [M5-R6-CLOSURE](M5-R6-CLOSURE.md).
- Recovery register: `~/AIorchestrator/m5-recovery-r1/RECOVERY-REGISTER.md`.

## Boundaries retained

- Historical `m5-measured`, `m5-measured-r2`, `m5-measured-r3`, aborted
  `m5-measured-r4`, C-blocked `m5-measured-r5`, closed/evaluated
  `m5-measured-r6`, preparation-aborted `m5-measured-r7`, blocked
  `m5-measured-r8` and `m5-recovery-r1` evidence stay untouched; R8/R7/R6/R5/R4
  evidence is preserved separately and never used for R9 C scoring.
- Arm C uses I149 authorized-root registry, I150 reviewer candidate-parent
  baseline, I151 shell-free planner verification, I152 measured stream
  ceilings, I153 candidate-path plan validation, I154 pre-effect candidate
  validation/global wall pause, I155 disk guard/accounting rollback, I156
  contained post-termination stream failure preservation/teardown, I157
  owner-allowance plan-scale attempt cap, I158 persistent shared-root/
  shared-stages C domain history audit and I159 disposable verification
  container removal with fail-closed removal quarantine.
- Release designation remains separate from benchmark results.
