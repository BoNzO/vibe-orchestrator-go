# M5 R25 result — targeted C-only P1/P2 quality and reliable completion

Date: 2026-12-20. Status: **R25 FAIL (NO PASS)**. Both C-only slots finished
`failed`; slot 1 blocked after the final run-scope public check failed and
slot 2 blocked after a task review rework exhausted the per-task attempt
budget. No open incident, pending intent, unknown call or unresolved
reservation was recorded; both transient slot VMs were torn down. Release
remains **NO-GO / withheld**. R24/R23/R22 remain closed and preserved; R21/
R20/R19/R18/R17/R16/R15/R12 and all historical evidence remain preserved.
R25 is not retried or resumed automatically; no A/B is authorized and the
15-slot C-only qualification was not started.

## Recorded runs

- Campaign: `m5-measured-r25`, root
  `~/AIorchestrator/m5-measured-r25/20261220T220000Z`, DB status `open`;
  slot 1 `r25-s01-p1-r1-c` failed/blocked, slot 2 `r25-s02-p2-r1-c`
  failed/blocked.
- Frozen code commit `afe239f`; freeze package `a7d5fe0`; owner GO `14c4a2d`.
- Probe v3 after GO passed both models (`ok`, `status=200`, `gating go`;
  claude-haiku-5-5 `list_cost=3.8e-06`, deepseek-v4.1-flash
  `list_cost=1.065e-05`). Live preflight passed with historical R12 VM
  preserved.
- Accounting: 203 observed calls, **0 unknown**, **0 incidents**, **0 pending
  intents**, observed cost **0.218511 USD** (within 1.00 USD caps and 2-hour
  deadline). Slot 1: 133 calls, 0.153503 USD; slot 2: 70 calls, 0.065007 USD.
  Both VMs torn down (`teardown_ok=true`).

## What worked

- **Task/run check split and run-only public test:** all three P1 tasks
  approved with task-scope `go build ./...`, `go test ./...`, `go vet ./...`
  evidence; the R24 test-evidence rework did not recur. The public P1 test
  was excluded from task snapshots and restored at run scope.
- **Token headroom:** output usage stayed far below the prospective cap
  (151092 total output tokens); no cap exhaustion or attach failure occurred.
- **Naming:** run IDs `r25-s01-p1-r1-c` / `r25-s02-p2-r1-c` and VMs
  `vibe-m5r25-s01` / `vibe-m5r25-s02` matched the frozen package.

## Root causes of failure

1. **P1 run-scope failure was not repaired.** The integrated candidate set
   diagnostic code `DUPLICATE_INPUT` only on the structured diagnostic while
   `Error()` returned a message without that observable code, so the public
   `TestM5PublicDuplicateInputCode` failed at run scope. The guest loop
   should have entered the bounded repair branch from I177, but the remote
   `loop_verify_run` response carried the generic authorization-denial wire
   path and lost `verification.ErrChecksFailed`; `errors.Is` was false and the
   run blocked immediately with no `run.repair_requested` event. Fixed in
   `94a347a` with a typed `loop_checks_failed` wire code and
   `TestRemoteLoopJournalVerifyRunPreservesChecksFailedSentinel`.
2. **P2 task 3 rework blocked before the later API task.** Attempt 1 reviewers
   found a genuine in-scope fractional-second SQLite idempotency defect; the
   developer fixed it in attempt 2. Attempt 2 reviewers then requested REWORK
   because unchanged API handlers (task 4, `Update API for room_id and
   idempotency`) did not yet set `RoomID`, although `handlers.go` was outside
   task 3's `expected_files`. With `max_attempts_per_task=2`, attempt 2 hit
   the per-task cap and blocked the task/run before task 4 could run. Fixed in
   `c903178` and `79720b4`: reviewer R and supervisor X prompts confine review
   to the task increment, treat later-task wiring/unchanged callers outside
   the task file list as out of scope, forbid REWORK for out-of-scope-only
   concerns, and reserve REWORK for critical/major in-scope findings while
   minor notes never block APPROVE. Pinned by
   `TestReviewPromptScopeIsTheTask` and I148.

## Policy snapshots

- Slot 1: `admission_passed=true`, `lifecycle_intents=9`, `settled=9`,
  `bound_lifecycle_results=9`, `observed_containers=10`, `open_incidents=0`,
  `pending_intents=0`, `unknown_calls=0`, `public_checks_passed=false`,
  `run_status=failed`, `teardown_ok=true`.
- Slot 2: `admission_passed=true`, `lifecycle_intents=12`, `settled=12`,
  `bound_lifecycle_results=12`, `observed_containers=13`, `open_incidents=0`,
  `pending_intents=0`, `unknown_calls=0`, `public_checks_passed=false`,
  `run_status=failed`, `teardown_ok=true`.

## Pass criteria verdict

R25 fails: neither slot completed, no run-scope public manifest was green,
and slot 2 did not reach the API task. No retry/resume/A-B/qualification is
authorized; R26 requires a new explicit owner GO.
