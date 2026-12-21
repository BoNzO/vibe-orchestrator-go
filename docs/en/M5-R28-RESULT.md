# M5 R28 result — targeted C-only P1/P2 quality and reliable completion

Date: 2026-12-21. Status: **R28 FAIL (NO PASS)**. Both C-only slots finished
`failed` after product work progressed further than previous rounds: P1
reached bounded repair after the run-scope public check failed, and P2
approved all four tasks on first attempt before its run-scope public check
failed and the repair invocation collided with an existing repair task ID.
No open incident, pending intent, unknown call or unresolved reservation was
recorded; both transient slot VMs were torn down. Release remains **NO-GO /
withheld**. R27 remains frozen and unrun after owner NO-GO; R26/R25/R24/R23/
R22 remain closed and preserved; R21/R20/R19/R18/R17/R16/R15/R12 and all
historical evidence remain preserved. R28 is not retried or resumed
automatically; no A/B is authorized and the 15-slot C-only qualification was
not started.

## Recorded runs

- Campaign: `m5-measured-r28`, root
  `~/AIorchestrator/m5-measured-r28/20261221T090000Z`, DB status `open`;
  slot 1 `r28-s01-p1-r1-c` failed, slot 2 `r28-s02-p2-r1-c` failed.
- Frozen code commit `bd73548`; freeze package `7cea4aa`; owner GO `fa1ae14`.
- Probe v3 after GO passed both models (`ok`, `status=200`, `go`;
  claude-haiku-5-5 `list_cost=3.8e-06`, deepseek-v4.1-flash
  `list_cost=2.13e-05`). Live preflight passed with historical R12 VM
  preserved.
- Accounting: 240 observed calls, **0 unknown**, **0 incidents**, **0 pending
  intents**, observed cost **0.388947 USD** (within 1.00 USD caps and 2-hour
  deadline). Slot 1: 0.314747 USD; slot 2: 0.074201 USD. Both VMs torn down
  (`teardown_ok=true`).
- Policy snapshots: slot 1 `admission_passed=true`, `lifecycle_intents=9`,
  `settled=9`, `bound_lifecycle_results=9`, `observed_containers=10`,
  `public_checks_passed=false`, `run_status=failed`; slot 2
  `admission_passed=true`, `lifecycle_intents=12`, `settled=12`,
  `bound_lifecycle_results=12`, `observed_containers=13`,
  `public_checks_passed=false`, `run_status=failed`.

## What worked

- **P1 planner/path fix:** Planner X produced canonical file paths and both
  planned tasks were approved with green task gates.
- **P2 prompt/reviewer fixes:** all four P2 tasks were approved on attempt 1
  with no rework; reviewer scope stayed task-local and the developer prompts
  carried mapped PRD constraints.
- **Bounded repair trigger over remote loop:** the P1 run-scope public check
  failed (`TestM5PublicDuplicateInputCode`: error message still lacked the
  observable `DUPLICATE_INPUT` code), and the guest loop successfully invoked
  repair, created `run-repair-1`, ran the repair developer and task gates.
- **Repair developer fix applied:** repair candidate `c03af90` changed
  `duplicateInputErr` to prefix the error message with `DUPLICATE_INPUT`,
  matching the public test assertion, and passed build/test/vet task gates.
- **Naming:** run IDs `r28-s01-p1-r1-c` / `r28-s02-p2-r1-c` and VMs
  `vibe-m5r28-s01` / `vibe-m5r28-s02` matched the frozen package.

## Root causes of failure

1. **P1 repair reviewers blocked on an intentionally absent protected test.**
   Repair reviewers R and X returned BLOCKED because the finding named
   `m5_public_test.go`, a run-only protected test intentionally excluded from
   the task snapshot and not editable in task scope; they stated they could
   not verify the assertion and deferred to the host. The repair code change
   was present and task gates were green. Fixed in `42c4c2f`: repair task
   descriptions and reviewer/supervisor prompts now state that run-only
   protected public test files are intentionally absent, must not be edited,
   are re-run by the host after approval, and never justify BLOCKED/REWORK
   solely because the named protected file is unavailable. Pinned by
   `TestReviewPromptScopeIsTheTask`, updated hardened repair test, I148/I177.
2. **P2 repair task ID collision across runs in one campaign DB.** Run-scope
   public test failed (`TestM5PublicCancelRefusedSecondTimeAndFreesSlot`:
   second cancel returned 204 instead of refusal). The repair branch fired,
   but `RepairRun` attempted to create global task ID `run-repair-1` again;
   slot 1 had already created that ID in the shared campaign database, and
   `storage: create engine task run-repair-1: constraint failed: UNIQUE
   constraint failed: tasks.id (1555)` aborted the guest session before the
   P2 repair task could run. Fixed in `42c4c2f`: repair task IDs are
   namespaced by run (`run-repair-<runID>-<n>`), pinned by
   `TestRepairTaskIDsAreNamespacedPerRun` and I177.
3. **P2 second-cancel behavior remains a product repair target.** The P2
   candidate returned 204 for cancelling an already-cancelled booking instead
   of refusing; R29 repair will have to address it within authorized files
   and be re-verified by the host.

## Pass criteria verdict

R28 fails: neither slot completed and no run-scope public manifest was green,
though both reached bounded repair and the P2 tasks all approved. No
retry/resume/A-B/qualification is authorized; R29 requires a new explicit
owner GO.
