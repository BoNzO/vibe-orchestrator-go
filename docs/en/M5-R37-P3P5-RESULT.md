# M5 R37 P3-P5 result — targeted C-only P3–P5 quality and reliable completion

Date: 2026-12-21/22 (UTC). Status: **R37 FAIL (NO PASS)** overall, with
**P4 (`r37-s02-p4-r1-c`) COMPLETED end-to-end** and green public `p4-go-test`
manifest. P3 and P5 failed with zero unknown calls, open incidents, pending
intents and clean teardown. R36 fixes worked partially and exposed two
remaining structural gaps: verifier `/tmp` 64m tmpfs too small for P3 gote e2e
(two 40MB binaries) and contained-aborted attempts consuming the productive
attempt budget so a legitimate reviewer REWORK on P5 task 4 could not get its
second productive attempt. Both fixed in `992a5cb` (I184/I186, 180
invariants). R35 P2-only remains PASS; R34 never run (NO-GO); R33/R32/R31/R30/
R29/R28/R27/R26/R25/R24/R23/R22 and historical evidence preserved. Release
remains **NO-GO / withheld**.

## Recorded runs

- Campaign `m5-measured-r37`, root
  `~/AIorchestrator/m5-measured-r37/20261221T233000Z`, DB `open`; frozen
  code `b66f2c7`; freeze `c3c1234`; owner GO `fd8e86c`; probe v3 ok both
  models; live preflight PASS; historical R12 VM preserved.
- Accounting: **192 observed calls, 0 unknown, 0 incidents, 0 pending
  intents**, cost **0.222470 USD** (P3 0.015241, P4 0.083570, P5 0.123659).
  All VMs torn down.

## Slot outcomes and remaining root causes

1. **P3 `r37-s01-p3-r1-c` failed (blocked)**: task 1 attempt 1 and 2 passed
   task-scope build/vet but task `go test ./...` failed `github.com/banorton/gote/e2e`
   in ~5.2s. Root cause: `e2e/TestMain` builds two `gote` binaries (~40MB each)
   into hardcoded `/tmp`; the verifier `/tmp` tmpfs was 64m, so the second
   build hits ENOSPC and Go reports only the package `FAIL` line (no `--- FAIL`
   test line). Fixed in `992a5cb`: `/tmp` exec tmpfs enlarged to 256m (I184).
2. **P4 `r37-s02-p4-r1-c` COMPLETED**: planner retry succeeded, task 1
   approved first attempt, task 2 gates red (caught real increment issue) then
   reworked and approved, task 3 approved; final run manifest
   `p4-go-test` green; `run.completed` trusted-verification manifest hash
   `9ed18f00fda50cd897630ae4fbecbe8daf2affcca85905d01d84d79156b2f005`,
   delivery manifest sha256
   `cc0614ad9f7df276441bac9424a5671ebd01675f7bd3a1e988dc3e2dbbc74c92`;
   zero unknown/incidents/pending.
3. **P5 `r37-s03-p5-r1-c` failed (blocked)**: planner retry succeeded;
   tasks 1–3 approved; task 4 attempt 1 hit DeepSeek 8192 reasoning-token cap
   (`length`) and was contained/reworked (attempt status `unknown`); attempt 2
   passed all task gates but reviewers correctly demanded enforcing the
   acceptance criterion "Balance equation occupied+reserved+remaining=capacity
   holds in returned values" in `reservation.go`; because attempt 1 (unknown)
   consumed the productive budget, `reworkOrBlock` saw attemptN=2 >=
   max_attempts=2 and blocked instead of allowing the second productive
   attempt. Fixed in `992a5cb`: per-task start, reviewer rework budget and
   `CountRunAttempts` count only productive attempts (status != `unknown`);
   total rows remain bounded by the contained requeue guard (I186).

## Pass criteria verdict

R37 fails overall because P3 and P5 did not complete, though P4 completed
cleanly and there were zero unknown/incidents/pending. R38 repeats P3–P5 on
candidate `992a5cb`; R37 preserved and not resumed.
