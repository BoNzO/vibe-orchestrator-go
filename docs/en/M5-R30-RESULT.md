# M5 R30 result — targeted C-only P1/P2 quality and reliable completion

Date: 2026-12-21. Status: **R30 FAIL (NO PASS)** overall, with **P1
(r30-s01-p1-r1-c) COMPLETED end-to-end again**. P2
(r30-s02-p2-r1-c) progressed through task 1 and task 2 on first attempt,
then task 3 produced a red task gate on changed existing-test expectations,
passed gates on attempt 2, and reviewers returned REPLAN for a plan ambiguity
that was actually satisfiable inside the task files; the guest loop then
failed trying to run local replan with no local schema/db. No unknown call,
incident or pending intent occurred. Release remains **NO-GO / withheld**.
R29/R28/R27/R26/R25/R24/R23/R22 and all historical evidence remain preserved.
R30 is not retried or resumed automatically; no A/B is authorized and the
15-slot C-only qualification was not started.

## Recorded runs

- Campaign: `m5-measured-r30`, root
  `~/AIorchestrator/m5-measured-r30/20261221T130000Z`, DB status `open`;
  slot 1 `r30-s01-p1-r1-c` **completed**, slot 2 `r30-s02-p2-r1-c` failed
  (run blocked with `replan_requested=true`).
- Frozen code commit `91438f9`; freeze package `5d83970`; owner GO `0b6da04`.
- Probe v3 after GO passed both models (`ok`, `status=200`, `go`;
  claude-haiku-5-5 `list_cost=3.8e-06`, deepseek-v4.1-flash
  `list_cost=1.605e-05`). Live preflight passed with historical R12 VM
  preserved.
- Accounting: **201 observed calls, 0 unknown, 0 incidents, 0 pending
  intents**, observed cost **0.262478 USD** (within 1.00 USD caps and 2-hour
  deadline). Slot 1: 135 calls, 0.183900 USD; slot 2: 66 calls, 0.078577 USD.
  Both VMs torn down (`teardown_ok=true`).
- Policy snapshots: slot 1 `admission_passed=true`, `lifecycle_intents=9`,
  `settled=9`, `bound_lifecycle_results=9`, `observed_containers=10`,
  `public_checks_passed=true`, `run_status=completed`; slot 2
  `admission_passed=true`, `lifecycle_intents=10`, `settled=10`,
  `bound_lifecycle_results=10`, `observed_containers=11`,
  `public_checks_passed=false`, `run_status=failed`.

## What worked

- **P1 completed again:** two planned tasks approved; run-scope public check
  failed on message text without `DUPLICATE_INPUT`; bounded repair task
  `run-repair-r30-s01-p1-r1-c-1` created, developer fix approved by both
  reviewers, fresh run-scope verification `p1-go-test` green, `run.completed`
  recorded with trusted-verification manifest hash `5f6ba7e4…0eab9`.
- **Planner scope and stream ceiling fixes worked in P2:** planner produced
  task 1 with full storage-layer scope including both stores and no
  placeholders; task 1 and task 2 were approved on attempt 1 with green
  gates; the 2 MiB token-priced response ceiling was not hit and no unknown
  cost/incident occurred.
- **Task 3 rework feedback:** attempt 1 task 3 was red-gated on existing
  handler tests expecting 201 with empty `room_id`; attempt 2 received gate
  feedback, passed build/test/vet, and reviewers judged the plan conflict
  rather than the code.

## Root cause of failure

1. **Plan ambiguity escalated to REPLAN, but guest replan path was broken.**
   P2 task 3 required missing `room_id` to return 400 while existing
   `handlers_test.go` paid no room_id; reviewers R/X returned REPLAN because
   the plan appeared internally inconsistent (they noted the options but not
   that an absent-key-vs-empty-string distinction can satisfy both within
   `dto.go`/`handlers.go`). The guest loop then called `replanStep` with no
   local database/runner and empty `SchemaPlan`, failing with
   `orchestrator: empty schema reference` after the run was already blocked
   with `replan_requested=true`.
2. **Planner needed explicit consistency rules.** The planner had recorded
   the room_id/existing-tests conflict as a risk/open question instead of
   producing a concrete compatibility rule in task acceptance criteria, and
   reviewers lacked guidance to prefer in-scope REWORK when a compatible
   implementation exists.
3. **P2 task 3 had no further attempt for a fix** because reviewers chose
   REPLAN and the run blocked; no public run-scope manifest was built.

## Corrective actions carried to R31 (`df292e3`, `17242bc`)

1. **Guest REPLAN fails closed cleanly (I181):** in a guest loop without a
   local database/runner, a REPLAN verdict stops the run blocked with reason
   `replan requested; owner replan required` and returns no infrastructure
   error; local loops keep the existing versioned replan flow awaiting owner
   approval. Pinned by `TestGuestLoopReplanBlocksWithoutLocalReplan` and
   existing local replan tests.
2. **Planner consistency requirements (I180):** planner prompt requires
   resolving contradictions/open questions into concrete internally
   consistent task acceptance criteria, exact compatibility rules such as
   distinguishing an absent field from an empty value, and only including
   existing test files when the requirement explicitly permits updating them.
3. **Reviewer REPLAN boundary (I148):** reviewer R and supervisor X use
   REPLAN only when the plan cannot be satisfied within the listed task files
   at all; when a compatible in-scope implementation exists (e.g., absent JSON
   field vs empty value), they request REWORK with the concrete fix instead.
4. Invariant count is now 175; gate GREEN on `17242bc`, coverage 79.9%.

## Pass criteria verdict

R30 fails overall because P2 did not complete and no run-scope public manifest
was green, though there were zero unknown calls, incidents or pending intents.
P1 completed with both run-scope public manifests green. No retry/resume/A-B/
qualification is authorized; R31 requires a new explicit owner GO.
