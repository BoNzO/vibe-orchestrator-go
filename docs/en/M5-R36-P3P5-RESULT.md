# M5 R36 P3-P5 result — targeted C-only P3–P5 quality and reliable completion

Date: 2026-12-21. Status: **R36 FAIL (NO PASS)** overall. All three slots
ran on fresh fixtures/VMs and ended failed with zero unknown calls, zero open
incidents, zero pending intents, observed cost 0.251838 USD (within caps) and
clean VM teardown. Each failure exposed a distinct structural gap; all three
were fixed together in candidate `b66f2c7` with hermetic tests and invariants
I184/I185 (179 invariants). R35 P2-only remains PASS and preserved; R34 was
never run (NO-GO); R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22 and all
historical evidence remain preserved. Release remains **NO-GO / withheld**.

## Recorded runs

- Campaign `m5-measured-r36`, root
  `~/AIorchestrator/m5-measured-r36/20261221T220000Z`, DB `open`; frozen code
  `29f70a2`; freeze `72ad441`; owner GO `2519c3d`; probe v3 ok both models;
  live preflight PASS; historical R12 VM preserved.
- Accounting: **161 observed calls, 0 unknown, 0 incidents, 0 pending
  intents**, cost **0.251838 USD** (P3 0.023632, P4 0.019298, P5 0.208909).
  All three VMs torn down (`teardown_ok=true`).

## Slot outcomes and root causes

1. **P3 `r36-s01-p3-r1-c` failed (blocked)**: planning and admission passed
   (`2` lifecycle intents settled/bound, `3` observed containers), task 1
   attempt 1 and 2 passed build/vet but task-scope `go test ./...` failed in
   `github.com/banorton/gote/e2e` (the e2e suite builds and executes helper
   binaries under hardcoded `/tmp`). The verification container mounted
   `/tmp` with `noexec`, so the repo's own e2e tests could never pass; the
   task exhausted rework budget and blocked. Fixed in `b66f2c7`: verifier
   `/tmp` is executable (still `nosuid,nodev`, networkless, read-only,
   privilege-dropped) and verifier container memory is raised from 1536m to
   3072m (I184).
2. **P4 `r36-s02-p4-r1-c` failed (worker contained stream `length`)**: P4
   planning retry succeeded and plan was approved (`1` lifecycle intent
   settled), then DeepSeek's first developer turn used all 8192 output tokens
   as reasoning (`step_finish reason=length, output=0, reasoning=8192`). The
   worker launcher correctly contained the post-termination invalid stream,
   but `executeOfflineTask` returned it as a fatal infrastructure error,
   leaving the run `running` and the attempt `running` instead of using
   bounded task rework. Fixed in `b66f2c7`: deterministic contained worker
   failures now reconcile as aborted-with-evidence attempts and mark the task
   rework while attempt budget remains (or block cleanly at exhaustion); the
   developer prompt also asks for concise reasoning/smaller edits (I185).
3. **P5 `r36-s03-p5-r1-c` failed (blocked)**: planning retry succeeded, tasks
   1 and 2 approved; task 3 attempt 1 failed task-scope `go test`/`go vet`
   with a real compile/interface mismatch in `reservation_test.go` (caught by
   the new task checks), sent to rework; attempt 2 failed only with
   `modernc.org/sqlite/lib ... vet: signal: killed`, i.e. cgroup OOM while
   compiling the heavy sqlite package inside the 1536m verifier container
   with the 768m executable cache tmpfs. Fixed in `b66f2c7`: verifier memory
   3072m (I184) and R37 runner VM memory 4096m; task-scope checks had already
   proven they catch a real task increment defect.

## Pass criteria verdict

R36 fails overall (no slot completed, no green run manifest). Zero unknown
calls/incidents/pending intents and clean teardown. R37 repeats P3–P5 on the
fixed candidate `b66f2c7`; R36 remains preserved and is not resumed.
