# M5 R39 P3-P5 result — targeted C-only P3–P5 quality and reliable completion

Date: 2026-12-22 (UTC). Status: **R39 FAIL (NO PASS)** overall; all three
slots failed with **zero unknown calls, zero open incidents, zero pending
intents**, observed cost 0.066012 USD, clean teardown. Three separate issues:
P3 failed before planning because the provider usage preflight endpoint
transiently refused the run; P5 planner hit 8192 output tokens on both
bounded attempts after the R39 planner-prompt sentence was added; P4 task 1
attempt 2 was contained after a productive attempt and blocked because
contained requeue used `N < MaxAttempts`. All VMs torn down, historical R12 VM
preserved. Candidate `db24a68` removes the planner-prompt sentence (keeping
the reviewer/supervisor compatibility rule) and fixes contained requeue after
rework (I185/I186/I188, 182 invariants). Release remains **NO-GO / withheld**.

## Recorded runs

- Campaign `m5-measured-r39`, root
  `~/AIorchestrator/m5-measured-r39/20261222T110000Z`, DB `open`; frozen code
  `07ffa4d`; freeze `8e932e4`; owner GO `55340de`; probe v3 ok both models;
  live preflight PASS.
- Accounting: **45 observed calls, 0 unknown, 0 incidents, 0 pending
  intents**, cost **0.066012 USD**; P3 0 calls, P4 32 calls (0.039426 USD),
  P5 13 calls (0.026587 USD). All VMs torn down.

## Slot outcomes and root causes

1. **P3 `r39-s01-p3-r1-c` failed before planning**: `phaseb: provider usage
   preflight refused the run` (`ProbeUsage` not Ready) at slot start; zero
   provider calls, zero intents, zero unknown/incidents/pending. This is a
   transient provider usage-meter refusal, preserved fail-closed; not a
   product failure.
2. **P4 `r39-s02-p4-r1-c` failed blocked**: planner retry succeeded, task 1
   attempt 1 gates passed but reviewers requested a valid in-scope fix
   (`redactedError.Unwrap` returning the unredacted error that leaks the
   password); attempt 2 hit DeepSeek 8192 reasoning-token cap (terminal
   `length`, contained, attempt status `unknown`). `FinishOfflineAbort` blocked
   because `current.N=2 < MaxAttempts=2` was false, even though only one
   productive attempt had occurred. Fixed in `db24a68`: contained aborts
   requeue for replacement while `MaxAttempts > 1 && N <= MaxAttempts`,
   bounded to `MaxAttempts+1` rows, and `executeOfflineTask` returns the
   matching requeued/blocked sentinel; reviewer rework and attempt starts keep
   counting only productive attempts (I185/I186).
3. **P5 `r39-s03-p5-r1-c` failed during planning**: both bounded planner
   attempts hit 8192 output tokens and were contained as
   `read-only launcher: invalid event stream`, resetting the run to created
   and failing closed. Root cause: the R39-added planner expected-files
   sentence over-constrained the planner prompt like the R31 paragraph before.
   Fixed in `db24a68`: remove that planner sentence while keeping canonical
   expected-files/no-cross-task-placeholder rules, bounded planner retry and
   the reviewer/supervisor compatibility rule against breaking existing tests
   outside task files (I188).

## Pass criteria verdict

R39 fails overall (no slot completed; zero unknown calls/incidents/pending).
R40 repeats P3–P5 on candidate `db24a68`; R39 preserved and not resumed.
