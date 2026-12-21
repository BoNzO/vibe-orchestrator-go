# M5 R32 result — targeted C-only P1/P2 quality and reliable completion

Date: 2026-12-21. Status: **R32 FAIL (NO PASS)** overall, with **P1
(r32-s01-p1-r1-c) COMPLETED end-to-end for the fourth consecutive live slot**
(R29/R30/R31/R32). P2 (r32-s02-p2-r1-c) failed during initial planning after
the new one-time planner retry because the read-only Claude planner hit its
8192-token output cap on both attempts with the R31-added consistency prompt
paragraph; the slot aborted before any task or admission. No unknown call,
incident or pending intent occurred. Release remains **NO-GO / withheld**.
R31/R30/R29/R28/R27/R26/R25/R24/R23/R22 and all historical evidence remain
preserved. R32 is not retried or resumed automatically; no A/B is authorized
and the 15-slot C-only qualification was not started.

## Recorded runs

- Campaign: `m5-measured-r32`, root
  `~/AIorchestrator/m5-measured-r32/20261221T170000Z`, DB status `open`;
  slot 1 `r32-s01-p1-r1-c` **completed**, slot 2 `r32-s02-p2-r1-c` failed
  (two initial planner attempts both contained invalid event stream, run reset
  to `created`, campaign slot failed).
- Frozen code commit `9db54fe`; freeze package `76593a2`; owner GO `fd17957`.
- Probe v3 after GO passed both models (`ok`, `status=200`, `go`;
  claude-haiku-5-5 `list_cost=3.8e-06`, deepseek-v4.1-flash
  `list_cost=2.445e-05`). Live preflight passed with historical R12 VM
  preserved.
- Accounting: **145 observed calls, 0 unknown, 0 incidents, 0 pending
  intents**, observed cost **0.186046 USD** (within 1.00 USD caps and 2-hour
  deadline). Slot 1: 0.168297 USD; slot 2: 0.017749 USD. Both VMs torn down
  (`teardown_ok=true`).
- Policy snapshots: slot 1 `admission_passed=true`, `lifecycle_intents=12`,
  `settled=12`, `bound_lifecycle_results=12`, `observed_containers=13`,
  `public_checks_passed=true`, `run_status=completed`; slot 2
  `admission_passed=false`, `lifecycle_intents=0`, `observed_containers=2`,
  `public_checks_passed=false`, `run_status=failed` (no task/admission
  passage).

## What worked

- **P1 completed again:** two planned tasks approved, run-scope public check
  failed, bounded repair created and developer fix approved by reviewers,
  fresh run-scope `p1-go-test` green, `run.completed`, delivery manifest
  written, zero unknown/incidents/pending.
- **Planner retry containment:** both read-only planner invalid-stream
  attempts were settled aborted with zero unknown cost/incidents/pending; the
  bounded retry executed exactly once and failed closed after two attempts as
  designed (I182).
- **Naming:** run IDs `r32-s01-p1-r1-c` / `r32-s02-p2-r1-c` and VMs
  `vibe-m5r32-s01` / `vibe-m5r32-s02` matched the frozen package.

## Root cause of P2 failure

1. **R31-added planner consistency paragraph pushed P2 planning deterministically
   over 8192 output tokens.** Both planner attempts (two fresh intents) used
   exactly 8192 output tokens on their final provider request and returned
   `read-only launcher: invalid event stream`; R29/R30 P2 planning with the
   shorter planner prompt succeeded normally. The extra consistency/conflict
   instruction was over-constrained and caused a deterministic cap hit, so
   the retry could not recover. Fixed in `0c8395e`: remove the over-constrained
   consistency paragraph from Planner X's prompt while keeping canonical
   expected-file scope, complete interface/declaration file coverage and the
   no-cross-task-placeholder rule; rely on the reviewer REPLAN boundary
   (I148: REWORK with concrete in-scope compatible fix when possible) plus the
   clean guest REPLAN stop (I181) for ambiguous plans. Planner one-time retry
   (I182) remains for contained invalid-stream flakes.
2. **R30/R31 P2 behavioral fixes were again not exercised live** because
   planning failed; R33 carries all of them together with the reverted prompt.

## Pass criteria verdict

R32 fails overall because P2 did not complete and no run-scope public manifest
was green, though there were zero unknown calls/incidents/pending intents and
P1 completed cleanly. No retry/resume/A-B/qualification is authorized; R33
requires a new explicit owner GO.
