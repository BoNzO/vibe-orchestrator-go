# M5 R38 P3-P5 result — targeted C-only P3–P5 quality and reliable completion

Date: 2026-12-22 (UTC). Status: **R38 FAIL (NO PASS)** overall. P3 reached
task 2 and failed on a reviewer/plan conflict with an existing test outside
task files; P4 failed closed with **1 unknown call, 1 open incident and 1
pending intent** after the M2 gateway 90s per-request stream timeout hit a
slow DeepSeek response; P5 remained pending because the runner stopped closed
after the P4 incident. All VMs torn down; historical R12 VM preserved. Both
root causes fixed in `07ffa4d` (I187/I188, 182 invariants). Release remains
**NO-GO / withheld**. R38 is preserved (DB `open`) and not resumed.

## Recorded runs

- Campaign `m5-measured-r38`, root
  `~/AIorchestrator/m5-measured-r38/20261222T010000Z`, DB `open`; frozen code
  `992a5cb`; freeze `473baee`; owner GO `c0c89e0`; probe v3 ok both models;
  live preflight PASS.
- Accounting: **83 calls: 82 observed, 1 unknown**, observed cost
  **0.119640 USD**, reserved 0.108134 USD, provenance `unknown`; P3 68 calls
  (0.104560 USD, 0 unknown), P4 15 calls (0.015080 observed, 1 unknown), P5
  pending 0 calls. Open incident: `launch_uncertain` on
  `intent_qwx1gbmvzsy53nqjyy7g`; pending intent: same intent `authorized`.
  All VMs torn down (teardown_ok=true).

## Slot outcomes and root causes

1. **P3 `r38-s01-p3-r1-c` failed (blocked)**: task 1 approved (verifier `/tmp`
   256m fixed the e2e ENOSPC: `gote/e2e` passed 18.5s in task 2 gate and
   `p3-task-test` passed for task 1). Task 2 attempt 1 passed task gates but
   reviewers requested removing the zero-counter heuristic in
   `internal/ops/index.go`; attempt 2 removed it and task `go test ./...`
   then failed existing `cmd/gote TestBinaryE2E` (outside task 2
   expected_files), which expects `reindex --json` `Added == 2` on the
   existing flow. The reviewer finding was in a task file but its fix broke an
   existing test outside the task file list without the plan including that
   test. Fixed in `07ffa4d`: planner prompt now requires expected_files to
   include existing test files whose assertions on changed CLI or JSON output
   fields/counters become stale; reviewer/supervisor prompts forbid blocking
   REWORK that would break existing tests outside the task files list (I188).
2. **P4 `r38-s02-p4-r1-c` failed closed (infrastructure/unknown)**: planning
   retry succeeded and plan was approved; worker launch hit
   `gateway: stream copy failed: context deadline exceeded` at exactly 90s on
   a slow DeepSeek response, making the provider outcome uncertain. The
   launcher contained the post-termination attach failure, but gateway
   `Revoke` reported `ErrUpstreamUncertain`, so `completeContainedM2`
   returned before stopping/removing the relay; recovery inventory then hit
   `unknown container in dedicated domain` (`managed=relay` leftover), opening
   `launch_uncertain` with 1 unknown call, 1 pending intent and 1 open
   incident. The runner stopped closed and left P5 pending. Fixed in
   `07ffa4d`: M2 real-provider per-request timeout cap raised from 90s to
   300s so slow reasoning/stream responses finish observed, and
   `completeContainedM2` always stops/removes the relay even when revoke
   reports upstream uncertainty while returning the joined revoke error
   fail-closed (I187).
3. **P5 `r38-s03-p5-r1-c` remained pending** (fresh fixture/VM never created)
   because slot 2 policy stopped the campaign on incident/unknown/pending.

## Pass criteria verdict

R38 fails overall: P3 and P4 failed, P5 pending, one unknown call/incident/
pending intent preserved fail-closed. R39 repeats P3–P5 on candidate
`07ffa4d`; R38 remains preserved and is not retried.
