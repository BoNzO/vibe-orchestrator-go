# M5 R31 result — targeted C-only P1/P2 quality and reliable completion

Date: 2026-12-21. Status: **R31 FAIL (NO PASS)** overall, with **P1
(r31-s01-p1-r1-c) COMPLETED end-to-end for the third consecutive live slot**
(R29, R30, R31). P2 (r31-s02-p2-r1-c) failed during initial planning because
the read-only Claude planner hit its 8192-token output cap and returned a
contained `read-only launcher: invalid event stream`; the slot aborted before
any task or admission. No unknown call, incident or pending intent occurred.
Release remains **NO-GO / withheld**. R30/R29/R28/R27/R26/R25/R24/R23/R22 and
all historical evidence remain preserved. R31 is not retried or resumed
automatically; no A/B is authorized and the 15-slot C-only qualification was
not started.

## Recorded runs

- Campaign: `m5-measured-r31`, root
  `~/AIorchestrator/m5-measured-r31/20261221T150000Z`, DB status `open`;
  slot 1 `r31-s01-p1-r1-c` **completed**, slot 2 `r31-s02-p2-r1-c` failed
  (run reset to `created` after initial plan failure, campaign slot failed).
- Frozen code commit `17242bc`; freeze package `8c59968`; owner GO `f9cd860`.
- Probe v3 after GO passed both models (`ok`, `status=200`, `go`;
  claude-haiku-5-5 `list_cost=3.8e-06`, deepseek-v4.1-flash
  `list_cost=1.065e-05`). Live preflight passed with historical R12 VM
  preserved.
- Accounting: **144 observed calls, 0 unknown, 0 incidents, 0 pending
  intents**, observed cost **0.211615 USD** (within 1.00 USD caps and 2-hour
  deadline). Slot 1: 0.202263 USD; slot 2: 0.009352 USD. Both VMs torn down
  (`teardown_ok=true`).
- Policy snapshots: slot 1 `admission_passed=true`, `lifecycle_intents=12`,
  `settled=12`, `bound_lifecycle_results=12`, `observed_containers=13`,
  `public_checks_passed=true`, `run_status=completed`; slot 2
  `admission_passed=false`, `lifecycle_intents=0`, `observed_containers=1`,
  `public_checks_passed=false`, `run_status=failed` (no task/admission
  passage).

## What worked

- **P1 completed again:** two planned tasks approved, run-scope public check
  failed, bounded repair created and developer fix approved by reviewers,
  fresh run-scope `p1-go-test` green, `run.completed` with trusted-verification
  manifest hash `5f6ba7e4…0eab9` (same candidate family; actual event manifest
  in DB), delivery manifest written, zero unknown/incidents.
- **Read-only planner containment:** the read-only launcher contained the
  invalid planner stream without opening an incident, settled the planner
  intent aborted with `agent launch failed`, and preserved zero pending intents
  and zero unknown cost.
- **Naming:** run IDs `r31-s01-p1-r1-c` / `r31-s02-p2-r1-c` and VMs
  `vibe-m5r31-s01` / `vibe-m5r31-s02` matched the frozen package.

## Root cause of P2 failure

1. **Planner hit 8192 output tokens and returned a non-terminal read-only
   stream.** At `2026-12-21T15:45:12Z` planner request ordinal 5 used exactly
   8192 output tokens and ended with a contained `read-only launcher: invalid
   event stream` (the read-only launcher requires terminal `stop` and a single
   valid session stream). The planner prompt is now longer and the R31
   candidate includes new consistency rules; the model emitted a maximal
   response in this run. Initial planning had no retry, so the first contained
   planner stream failure aborted the slot before any task ran. The failure
   was clean: intent settled aborted, no incident/unknown/pending.
   Fixed in `9db54fe`: initial planning retries exactly once on a contained
   `read-only launcher: invalid event stream`, transitioning the run from
   `created` back to `planning` without persisting a partial plan or replaying
   a settled intent; two consecutive such failures fail closed after two total
   attempts and other errors are not retried. Pinned by
   `TestPlanRunRetriesReadOnlyInvalidStreamOnce` and I182 (176 invariants).
2. **R30 P2 fixes (I181/I180/I148) were not exercised live in R31** because
   P2 failed before any task; they remain in the R32 candidate for the next
   live validation along with the planner retry.

## Pass criteria verdict

R31 fails overall because P2 did not complete and no run-scope public manifest
was green, though there were zero unknown calls/incidents/pending intents and
P1 completed cleanly. No retry/resume/A-B/qualification is authorized; R32
requires a new explicit owner GO.
