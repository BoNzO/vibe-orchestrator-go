# Decisione owner M5 R6 — GO (IT)

Status: final owner decision recorded on 2026-12-18. Following the owner's
selection to fix the R5 contained worker-stream defect and prepare a new
measurement, this decision records **GO** for the replacement complete 45-slot
A/B/C measured campaign `m5-measured-r6` against exact code commit
`a67587962f5b48deb24585057e34f39f857fe9ea`, the R6 protocol/freeze digests and
runner below. It does not reopen or replace `m5-measured`, `m5-measured-r2`,
`m5-measured-r3`, preparation-aborted `m5-measured-r4` or C-blocked
`m5-measured-r5`; they remain closed and immutable. Recovery live R1
(`m5-recovery-r1`, M5-R1–R4 4/4 PASS) is complete and separate.

## Owner decisions recorded

1. **New complete measurement:** approve a new complete A/B/C campaign on the
   corrected code after R3 remediation. Same P1–P5 PRDs, 50-criterion rubric,
   evaluator Francesco Marconi, models Y/X/R, provider-default treatment,
   45-slot frozen order, campaign cap `10.70 USD`, per-run cap `3.21 USD` and
   twelve-hour deadline. New campaign identity `m5-measured-r6` and run IDs
   `r6-s<slot>-<project>-r<repetition>-<arm>`.
2. **R6 final GO:** GO for all 45 measured slots on `m5-measured-r6` under the
   exact R6 protocol, freeze, candidate commit, clean-built binaries, arm C
   config manifest, clean-checkout gate, capacity plan and runner script below.
   Previous GOs covering `fc43c3c`/`d5f917b`, aborted R4 and R5 do not cover
   `7e63bbf`–`a675879` or this R6 campaign.
3. **Recovery and historical evidence:** M5-R1–R4 remain registered 4/4 PASS
   under `m5-recovery-r1`; historical measured campaigns and signed verdicts
   stay untouched. No new dry-run or recovery injection is authorized by this
   GO.
4. **Release designation:** separate from measurement and withheld until the
   complete campaign is independently evaluated.

## Approved commit, protocol, freeze and digests

| Artifact | Value |
|---|---|
| Code candidate commit | `a67587962f5b48deb24585057e34f39f857fe9ea` |
| Protocol body SHA-256 (digest line omitted) | `526c02ace0d34e75873a1896b4a4a4193caf8bfa7798ddd53635a6b1025567b5` |
| Protocol file EN SHA-256 | `9b43f7e930a23901085d135cf3a2466f034fca0132b83b747e5947e218be8e31` |
| Freeze draft EN file SHA-256 | `4fd64a70ad821dba77a171441d7ce818eff372c50a3233bb54b7a15bcd1ad3ae` |
| R6 arm C configs manifest SHA-256 | `ad7429bbeb63d53fbf57803c1f2731e3a8641a61af22a74d2e7b487eeef04952` |
| R6 arm C configs `manifest.sha256` | `6981d442f06c45536635d68b31b9efebf0a5e398f3651c5e7d22e179e896beb4` |
| Runner script `scripts/m5/run-measured-r6.py` SHA-256 | `54e586514671e320fbb839b25fbfa0ae6ec165681c11f0e74212393f9a4e413f` |
| Host `vibe` SHA-256 | `7d67483afec8bde7f921e65c41e217615fec167bd356a4821215dd0b62389f47` |
| Guest controller SHA-256 | `3f20685b5b474acdfec9de20d79cb60b7727e5cc7897f2fc592033a768516949` |
| Relay SHA-256 | `07f3182b30a1a201f3c5af87f31eea7527f6b77205c29f44a7a62ef16b01a8e9` |
| Clean-checkout gate | `GOTOOLCHAIN=go1.27.5 make check` -> GATE GREEN, coverage `79.7%` (floor `79%`), log SHA-256 `0b1c791fdb69eefa7b462c8b02e517ae6abe35d66a1baf60a3409e554e4221f9` |
| Capacity plan / guard | `M5-CAPACITY-PLAN.md` `1be28ae0e76a0e617c409ca2c172a717a411ec02240983af2f95f3fa99b18573`; `disk_guard.py` `230327c5ec1c91fb2543fb49ee226e9f44d379f00a9359daca6128389cac1598` |
| Campaign / run IDs | `m5-measured-r6` / `r6-s<slot>-<project>-r<repetition>-<arm>` |
| Capacity controls | preflight `>=80 GiB`; hard slot floor `48 GiB` (`--min-free-bytes 51539607552`); retained evidence `<=31 GiB` preserved for the entire campaign; no cleanup of fixtures during campaign |

## Preparation records

- Protocol: [M5-PROTOCOL-R6](M5-PROTOCOL-R6.md).
- Freeze: [M5-FREEZE-R6](M5-FREEZE-R6.md).
- Capacity plan: [M5-CAPACITY-PLAN](M5-CAPACITY-PLAN.md).
- Remediation closure: [M5-REMEDIATION-CLOSURE](M5-REMEDIATION-CLOSURE.md).
- Recovery register: `~/AIorchestrator/m5-recovery-r1/RECOVERY-REGISTER.md`.

## Boundaries retained

- Historical `m5-measured`, `m5-measured-r2`, `m5-measured-r3`, aborted
  `m5-measured-r4`, C-blocked `m5-measured-r5` and `m5-recovery-r1` evidence stay
  untouched; R4/R5 evidence is preserved separately and never used for R6
  scoring or counted as R6 results.
- Arm C uses I149 authorized-root registry, I150 reviewer candidate-parent
  baseline, I151 shell-free planner verification, I152 measured stream
  ceilings, I153 candidate-path plan validation, I154 pre-effect candidate
  validation/global wall pause, I155 disk guard/accounting rollback and I156
  contained post-termination stream failure preservation/teardown.
- Release designation remains separate from benchmark results.
