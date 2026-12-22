# M5 R41 P3-P5 result — targeted C-only P3–P5 quality and reliable completion

Date: 2026-12-22 (UTC). Status: **R41 FAIL (NO PASS)** overall; all three slots
failed with **zero unknown calls, zero open incidents, zero pending intents**,
observed cost 0.222988 USD, clean teardown. R41 confirmed:
- P3 task 1 implementation changed reindex output to `updated:2` on the
  existing `cmd/gote` flow and failed existing `TestBinaryE2E` (which asserts
  `added:2`); the planner had omitted `cmd/gote/main_test.go` from
  expected_files; task 1 exhausted its productive attempts and blocked.
- P4 task 1 attempt 1 DeepSeek reasoning cap (contained/requeued), attempt 2
  gates passed but reviewers issued a valid in-scope REWORK (identical rerun
  must check target mode), attempt 3 gates passed then the reviewer itself hit
  the read-only 8192 output cap (`invalid event stream`) and blocked the task.
- P5 planner hit the 8192-token cap on all three bounded retry attempts.
All VMs torn down, R12 VM preserved. Candidate `dc7b8a1` adds explicit
stale-test expected-files scope to the planner prompt, compact review JSON
guidance and bounded read-only reviewer retries (I189, 183 invariants).
Release remains **NO-GO / withheld**.

## Recorded runs

- Campaign `m5-measured-r41`, root
  `~/AIorchestrator/m5-measured-r41/20261222T130000Z`, DB `open`; frozen code
  `373ed75`; freeze `e697c4f`; owner GO `a1c3cc6`; probe v3 ok both models;
  live preflight PASS.
- Accounting: **145 observed calls, 0 unknown, 0 incidents, 0 pending
  intents**, cost **0.222988 USD**; P3 79 calls (0.105402), P4 49 calls
  (0.078356), P5 17 calls (0.039230). All VMs torn down.

## Root causes fixed in `dc7b8a1`

1. **Stale existing tests in expected_files (I180):** planner prompt now
   explicitly requires expected_files to include existing test files whose
   assertions on changed output or counters become stale, so a task that
   changes reindex output owns `cmd/gote/main_test.go` and can update its
   expectation instead of hitting an unwinnable gate.
2. **Reviewer output cap containment (I189):** reviewer/supervisor prompts ask
   for compact JSON (concise rationale, only concrete findings, no repeating
   code/specs) and read-only reviewer runs retry the contained
   `read-only launcher: invalid event stream` up to two times (three total
   attempts) without consuming task attempts; three consecutive failures or
   other review errors still block cleanly. P4's valid REWORK/REWORK findings
   remain honored; the retry only covers the contained read-only failure.
3. **Planner retries remain bounded to two (three total attempts, I182)** and
   task-local acceptance ownership remains in the prompt (I180).

## Pass criteria verdict

R41 fails overall (no slot completed; zero unknown calls/incidents/pending).
R42 repeats P3–P5 on candidate `dc7b8a1`; R41 preserved and not resumed.
