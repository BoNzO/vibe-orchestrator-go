# M5 R33 result — targeted C-only P1/P2 quality and reliable completion

Date: 2026-12-21. Status: **R33 FAIL (NO PASS)** overall, with **P1
(r33-s01-p1-r1-c) COMPLETED end-to-end for the fifth consecutive live slot**
(R29/R30/R31/R32/R33). P2 (r33-s02-p2-r1-c) **planned successfully on the
second bounded attempt** and was approved, started and moved to task ready,
then failed immediately at execution preflight because the first planner
attempt's contained invalid-stream failure had left its `managed=relay`
container in the dedicated domain; the next inventory refused it as
`unknown container in dedicated domain`. No unknown call, incident or pending
intent occurred. Release remains **NO-GO / withheld**. R32/R31/R30/R29/R28/
R27/R26/R25/R24/R23/R22 and all historical evidence remain preserved. R33 is
not retried or resumed automatically; no A/B is authorized and the 15-slot
C-only qualification was not started.

## Recorded runs

- Campaign: `m5-measured-r33`, root
  `~/AIorchestrator/m5-measured-r33/20261221T180000Z`, DB status `open`;
  slot 1 `r33-s01-p1-r1-c` **completed**, slot 2 `r33-s02-p2-r1-c` failed
  after plan approval at execution preflight (plan version 1 created, run
  status `running` in DB, campaign slot failed).
- Frozen code commit `0c8395e`; freeze package `9dddfa0`; owner GO `511718f`.
- Probe v3 after GO passed both models (`ok`, `status=200`, `go`;
  claude-haiku-5-5 `list_cost=3.8e-06`, deepseek-v4.1-flash
  `list_cost=1.125e-05`). Live preflight passed with historical R12 VM
  preserved.
- Accounting: **179 observed calls, 0 unknown, 0 incidents, 0 pending
  intents**, observed cost **0.235029 USD** (within 1.00 USD caps and 2-hour
  deadline). Slot 1: 0.213846 USD; slot 2: 0.021183 USD. Both VMs torn down
  (`teardown_ok=true`).
- Policy snapshots: slot 1 `admission_passed=true`, `lifecycle_intents=9`,
  `settled=9`, `bound_lifecycle_results=9`, `observed_containers=10`,
  `public_checks_passed=true`, `run_status=completed`; slot 2
  `admission_passed=false`, `lifecycle_intents=0`, `observed_containers=2`,
  `public_checks_passed=false`, `run_status=failed`.

## What worked

- **P1 completed again:** run-scope public check failed, bounded repair
  created and developer fix approved by reviewers, fresh run-scope
  `p1-go-test` green, `run.completed`, delivery manifest written, zero
  unknown/incidents/pending.
- **Bounded planner retry worked live:** first planner attempt hit 8192
  output tokens (`read-only launcher: invalid event stream`), the retry
  transitioned the run created→planning, the second planner attempt completed
  with terminal `stop`, wrote the output and produced a valid plan that was
  approved; the previous R31/R32 deterministic planner failure is gone.
- **Naming:** run IDs `r33-s01-p1-r1-c` / `r33-s02-p2-r1-c` and VMs
  `vibe-m5r33-s01` / `vibe-m5r33-s02` matched the frozen package.

## Root cause of P2 failure

1. **Contained read-only failure left the relay container behind.** On the
   first planner attempt's deterministic post-termination failure (invalid
   event stream), `LaunchReadOnly` called `completeM2`, which revokes the
   provider grant but intentionally skips `finishM2` on a launch error. Unlike
   the worker launcher (which marks such failures `contained` and calls
   `completeContainedM2` to stop/remove the relay), the read-only launcher
   never removed its relay. The leftover container carries
   `io.vibe.managed=relay`, which the dedicated-domain `Inventory` rejects as
   an unknown container; the next attempt after successful planning then
   failed at execution preflight with `unknown container in dedicated
   domain` before any task ran. Fixed in `29f70a2`: once the read-only agent
   container is confirmed exited/inactive, deterministic failure is marked
   contained and the relay is stopped and removed before returning, exactly
   like the worker path (I183). Pinned by
   `TestLaunchReadOnlyInvalidStreamRemovesRelay` (red before fix, green
   after) and I183 (177 invariants).
2. **R30/R31 P2 behavioral fixes were still not exercised live** because the
   slot stopped before any task; R34 carries all of them with the launcher
   containment fix.

## Pass criteria verdict

R33 fails overall because P2 did not complete and no run-scope public manifest
was green, though there were zero unknown calls/incidents/pending intents,
P1 completed cleanly and P2 planning succeeded through the retry. No
retry/resume/A-B/qualification is authorized; R34 requires a new explicit
owner GO.
