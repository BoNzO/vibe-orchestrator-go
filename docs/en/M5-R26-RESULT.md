# M5 R26 result — targeted C-only P1/P2 quality and reliable completion

Date: 2026-12-21. Status: **R26 FAIL (NO PASS)**. Both C-only slots finished
`failed`: slot 1 failed in planning when the planner emitted a non-canonical
expected file path (`schemas/`), and slot 2 blocked after task 2 attempt 2
produced a red task-scope test gate caused by a developer-written test that
contradicted the P2 PRD. No open incident, pending intent, unknown call or
unresolved reservation was recorded; both transient slot VMs were torn down.
Release remains **NO-GO / withheld**. R25/R24/R23/R22 remain closed and
preserved; R21/R20/R19/R18/R17/R16/R15/R12 and all historical evidence remain
preserved. R26 is not retried or resumed automatically; no A/B is authorized
and the 15-slot C-only qualification was not started.

## Recorded runs

- Campaign: `m5-measured-r26`, root
  `~/AIorchestrator/m5-measured-r26/20261220T230000Z`, DB status `open`;
  slot 1 `r26-s01-p1-r1-c` failed, slot 2 `r26-s02-p2-r1-c` failed.
- Frozen code commit `79720b4`; freeze package `540bd2c`; owner GO `3441572`.
- Probe v3 after GO passed both models (`ok`, `status=200`, `go`;
  claude-haiku-5-5 `list_cost=3.8e-06`, deepseek-v4.1-flash
  `list_cost=1.245e-05`). Live preflight passed with historical R12 VM
  preserved.
- Accounting: 74 observed calls, **0 unknown**, **0 incidents**, **0 pending
  intents**, observed cost **0.087676 USD** (within 1.00 USD caps and 2-hour
  deadline). Slot 1: 9 calls, 0.006822 USD; slot 2: 65 calls, 0.080854 USD.
  Both VMs torn down (`teardown_ok=true`).
- Policy snapshots: slot 1 `admission_passed=false`, `lifecycle_intents=0`,
  `observed_containers=1`, `public_checks_passed=false`, `run_status=failed`;
  slot 2 `admission_passed=true`, `lifecycle_intents=10`, `settled=10`,
  `bound_lifecycle_results=10`, `observed_containers=11`,
  `public_checks_passed=false`, `run_status=failed`.

## What worked

- **Task-increment review scope:** P2 task 1 was reworked only for a genuine
  in-scope SQLite migration defect and approved on attempt 2; task 2 attempt 1
  was reworked only for the genuine in-scope fractional-second idempotency
  defect. No reviewer demanded future API wiring outside the task files, and
  no minor note blocked approval.
- **No infrastructure or cap failure:** no token-cap exhaustion, attach
  failure, unknown cost, open incident or pending intent; output usage stayed
  far below the prospective cap.
- **Naming:** run IDs `r26-s01-p1-r1-c` / `r26-s02-p2-r1-c` and VMs
  `vibe-m5r26-s01` / `vibe-m5r26-s02` matched the frozen package.

## Root causes of failure

1. **P1 planner emitted a non-canonical directory path.** Planner X proposed
   `expected_files` including `"schemas/"`; plan validation correctly rejected
   the trailing-slash directory path as non-canonical and the run failed before
   any worker started. The planner prompt lacked canonical file-path rules and
   explicit guidance to name generated artifact files. Fixed in `4a79228`:
   `BuildPlannerPrompt` now requires exact repository-relative file paths with
   forward slashes, forbids directory paths/trailing slashes/globs/absolute
   paths/`.`/`..`/reserved metadata directories, and asks to inspect the repo
   and list generated artifact files explicitly. Pinned by
   `TestPlannerPromptRequiresCanonicalFilePathScope`,
   `TestPlanRunRejectsTrailingSlashExpectedFile` and I178; the invariant count
   is now 172.
2. **P2 developer wrote a test contradicting the PRD, and the prompt lacked
   the mapped PRD constraint.** Attempt 2 fixed the fractional-second
   idempotency defect with `RFC3339Nano`, but added
   `TestSQLiteStore_SubSecondBoundaries` expecting `ErrOverlap` for two
   bookings with different stylists in different rooms whose intervals
   overlapped by 0.3s. P2 FR-01 explicitly allows different stylists in
   different rooms to share an interval, and the implementation correctly
   allowed it, so the test failed (`p2-task-test`, exit 1) and the red task
   gate blocked review/approval at attempt 2 of the frozen
   `max_attempts_per_task=2`. The gate behaved correctly. A post-R26 audit of
   the actual attempt 2 prompt found that the developer received the review
   rework reason/findings but not the authoritative PRD requirement text and
   acceptance criteria for mapped requirements (task-level acceptance did not
   restate the different-stylist/different-room allowance), and no failed
   test existed before attempt 2 because attempt 1 gates were green; the
   gate-feedback path exists for a subsequent attempt after a red gate but
   `max_attempts=2` left no third attempt. Fixed in `bd73548`: developer
   prompts now include mapped PRD requirement text and acceptance criteria,
   plus existing bounded review/gate feedback (I179, 173 invariants); pinned
   by `TestOfflineReworkPromptReceivesPersistedReviewFeedback` and
   `TestTaskGateFeedbackFeedsNextDeveloperPromptFromLatestAttempt`.
   `max_attempts=2` remains frozen by `M5-RATIFICATION`.

## Pass criteria verdict

R26 fails: neither slot completed, no run-scope public manifest was green,
and slot 1 never reached the worker. No retry/resume/A-B/qualification is
authorized; R27 requires a new explicit owner GO.
