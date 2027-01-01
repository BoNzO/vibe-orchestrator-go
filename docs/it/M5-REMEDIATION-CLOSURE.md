# Chiusura remediation M5 R3

Status: remediation **formally closed** on 2026-12-17; M5 measurement is **not**
passed. Historical campaigns `m5-measured`, `m5-measured-r2` and
`m5-measured-r3` remain failed or blocked/partial results with immutable
evidence. No 45-slot measured campaign has run on the corrected code; release
designation remains withheld and separate.

## I153–I155 linked to commits, tests and evidence

| Invariant | Fix commit | Code and tests | Gate/evidence |
|---|---|---|---|
| I153 candidate-path plan validation | `7e63bbf` (`fix(planner): validate expected files as candidate paths`) | `workspace.ValidateCandidatePath`, `orchestrator.ValidatePlanForRun`; `TestValidatePlanForRunRejectsUnsafeExpectedFiles`, `TestOfflineSchedulerRejectsUnboundedCandidatePaths`, `TestCandidateAllowsParenthesizedAndBracketedPaths` | `GOTOOLCHAIN=go1.27.5 make check` green, coverage 79.8% |
| I154 pre-effect candidate validation + global wall pause | `74da716` (`fix(recovery): reject invalid candidate scope before effects`) | `workspace.ValidateCandidateChanges`, `offline.Pipeline.ExecuteSettled`, `executeOfflineTask`, `phaseb.pauseWallAfterPlan`; `TestInvalidCandidatePathDoesNotCreateIntentOrEffect`, `TestCampaignSecondCSlotPausesOnlyWhenHistoricalEffectsResolved` | `GOTOOLCHAIN=go1.27.5 make check` green, coverage 79.8% |
| I155 free-disk guard + write-failure accounting rollback | `63851a9` (`fix(campaign): guard free disk space and pin accounting rollback`) | `campaign/disk*.go`, `Start`/`admitRun`, migration 0026 `campaign_disk_limits`, `m5 init --min-free-bytes`, `scripts/m5/disk_guard.py`; `TestFreeSpaceHelpersAndRefusals`, `TestCampaignDiskPreflightAndAdmissionGuard`, `TestCampaignObserveWriteFailurePreservesExpectedReservation`, `TestGatewayObserveWriteFailurePreservesExpectedReservation`, `TestMigration0026CampaignMinFreeSpace`, `TestM5CLIInitMinFreeBytesGuard` | `GOTOOLCHAIN=go1.27.5 make check` green, coverage 79.8% |
| Docs/results | `e76805e` (`docs(m5): record R3 remediation and live recovery R1 results`) | `M5-R3-REMEDIATION.md`, recovery protocol/freeze/results | docs contract green; full gate green |

Focused hermetic consecutive-C-slot/remediation logs are outside the repo at
`~/AIorchestrator/m5-remediation/20261217-r3-remediation/`.

## Recovery live evidence verification (4/4 PASS)

All four verdicts were verified with `ssh-keygen -Y verify -f
m5-protected/seal/allowed_signers -I francesco -n m5-protected`
(`Good "m5-protected" signature for francesco`), and each evidence manifest
was rechecked. Register: `~/AIorchestrator/m5-recovery-r1/RECOVERY-REGISTER.md`.

| Case | Run ID | Verdict | Manifest SHA-256 | Evidence summary |
|---|---|---|---|---|
| M5-R1 | `rec-r1c` | PASS | `6f764bdbee0184c62b966e726d9c207ea8dae2890a94c76edbca5f1d9d88ea01` | Live SIGKILL after durable plan material/config before approval; `awaiting_plan_approval` unchanged after restart, plan/material/config unchanged, zero Y/R attempts, retry refused pending owner approval; earlier attempts preserved. |
| M5-R2 | `m2-first` | PASS | `a39560a6022605d8df613cdcc55b6318a0fab3b2fdfe724893df71fd724972c7` | Live SIGKILL after gateway reserve; grant `uncertain`, request `expected`, open `m2_runtime_unacked` quarantine, replay/fresh admission refused, no duplicate call. **Synthetic/mock provider path with 0 USD synthetic cost, not real provider consumption; no cost fabricated.** |
| M5-R3 | `crashrun` | PASS | `37c9b74cdae12af8d8c143bd021cd053f186d67dc07ce603dfb27d8e53889d97` | Live SIGKILL at `before.evidence` and `after.completion`; candidates preserved, idempotent resume, no re-execution or false completion/delivery. |
| M5-R4 | `rec-r4` | PASS | `4f72b9e1d8e2c214c93f72261a5d6fdc754a004de4a79d86d7288f653b8f3c1f` | Earlier separate live execution on candidate `fc43c3c`: 3s coordinator deadline, active `timed_out`, unstarted `campaign_timeout`, campaign `expired`, zero calls/cost/reservation, no post-stop admission. Same approved M5-R4 safe outcome criterion; signed verdict created and verified. |

Recovery live registration is 4/4 PASS on the approved recovery criteria.
Actual recovery spend is **0.00 USD** of the approved `3.21 USD` total /
`1.00 USD` per-case cap. This is not a 45-slot functional acceptance result;
R2's cost is synthetic/mock, R4 predates the R1 candidate commit and uses the
same approved outcome criterion.

## Capacity and next decision

The explicit 45-slot capacity, monitoring and fixture-preservation plan is
[M5-CAPACITY-PLAN](M5-CAPACITY-PLAN.md). Before any new complete measured
campaign, the owner must choose between:

1. stop here with release withheld and remediation verified; or
2. approve a new complete A/B/C campaign on a newly frozen commit/protocol,
   configurations, digests and space plan, with a clean-checkout gate and a new
   GO (the previous GOs cover `fc43c3c`/`d5f917b` only and do not cover
   `7e63bbf`–`e76805e`).

No further dry-run or recovery injection is planned. Only a new complete
measurement can determine whether arm C reaches the 90% functional acceptance
threshold after these fixes.
