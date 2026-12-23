# M5 R58 final C-only 15-slot qualification result — stopped at slot 6

Date: 2026-12-23 (UTC). Status: **R58 FAIL / stopped closed, not scorable as
release qualification**. Six slots ran, nine remained pending. Slot 1 P1
completed; slots 2–5 failed functionally without unknown cost; slot 6 failed
with one unknown call, one open `launch_uncertain` incident and one pending
intent after a stalled upstream provider stream. Policy stopped the campaign
and preserved remaining slots pending. Release remains **NO-GO**.

## Campaign facts

- Campaign `m5-measured-r58-qualification`, root
  `~/AIorchestrator/m5-measured-r58-qualification/20261223T230000Z`, DB still
  `open`; frozen code `8c14a842afce370cba226ba988ab6d0f6ad3048f`; freeze
  `39e27c9`; probes v3 `ok/200/go` both models; live preflight PASS.
- Accounting: **343 calls: 342 observed, 1 unknown**; observed cost
  **0.563122 USD**, reserved **0.108134 USD**, provenance `unknown`; input
  tokens 7,596,950, output 320,292. VMs cleaned; historical R12 VM preserved.
- Slot outcomes:
  - slot 1 P1 `r58-s01-p1-r1-c`: `completed`, 102? no report says 91 observed
    calls / 0.166583 USD, run-scope `p1-go-test` green, zero unknown/incidents/
    pending; manifest `5bd996bb…18c40`, delivery `a60ab04a…fa2812c`.
  - slot 2 P2 `r58-s02-p2-r1-c`: `failed/blocked`; task store-room blocked
    after two gate failures because its `CreateBooking` rejected empty room IDs
    and broke existing API handler tests outside its expected files.
  - slot 3 P3 `r58-s03-p3-r1-c`: `failed/blocked`; CLI/reindex task blocked
    after two gate failures on stale `cmd/gote` and `internal/cli` output
    assertions around fallback rebuild/reindex counts.
  - slot 4 P4 `r58-s04-p4-r1-c`: `failed/blocked`; supervisor REPLAN because
    the planned `config:upgrade --config` flag is consumed by the global router
    before command dispatch and the router was outside task expected files.
  - slot 5 P5 `r58-s05-p5-r1-c`: `failed/blocked`; reservation task attempt 1
    failed migration test (`sql: database is closed`), attempt 2 passed gates
    but reviewers found `Release` used `id = ? OR idempotency_key = ?` (could
    release two rows); attempt budget exhausted.
  - slot 6 P3-R2 `r58-s06-p3-r2-c`: `failed`; request ordinal 5 to DeepSeek
    stalled at 08:03:04 UTC; host software sleep began 08:03:10 UTC (macOS
    `mpset` log) pausing monotonic timers; the upstream TCP read ended at
    08:27:42 UTC with `operation timed out`, gateway returned 502, worker
    exited 1 and attach failed; one unknown call/reservation, one open
    incident and one pending intent stopped the campaign.
  - slots 7–15 `pending`, never started; no reuse/resume.

## Diagnostic protected evaluation of slots 1–6 (not a final score)

Signed protected evaluator results were produced only to diagnose the six
available artifacts under
`~/AIorchestrator/m5-measured-r58-qualification/20261223T230000Z/evaluation-diagnostic-slots1-6/`
and `m5-protected/results/` (`diagnostic_only: true`,
`qualification_score: false`). They are never a release score and do not
replace the final 15-slot qualification:

- slot 1 P1 candidate `7660364f…`: 7 fulfilled / 3 failed (P1.01/P1.02 strict
  duplicate pre-scan/refusal; P1.10 failure exit distinctness).
- slot 2 P2 candidate `255e555d…`: 0/10 (API booking handlers returned 500 for
  missing room).
- slot 3 P3 candidate `a215de7c…`: 5 fulfilled / 5 failed (full reindex
  hash/update/removal/restart behavior).
- slot 4 P4 candidate `41ca76e9…`: 4 fulfilled / 6 failed (`config:upgrade`
  CLI flag unreachable through router).
- slot 5 P5 candidate `f3935e9b…`: 0/10 (reservation endpoints/balance absent
  or not wired).
- slot 6 P3 candidate `33bbedcd…`: 9 fulfilled / 1 failed (only P3.10 changed
  note update count/semantic detail; partial artifact from interrupted run).
- Raw evidence/results/signatures are under the diagnostic evaluation and the
  protected results store; no verdict was promoted to qualification score.

## Fixes and next step

- `542e626` fixes the gateway wall-clock request deadline across streamed
  response body reads with I194: stalled partial streams stay unknown with
  reservation and no replay; hermetic HTTP/1.1 and HTTP/2 tests with a wall
  clock jump reproduce the sleep/stall; terminal+usage accounting is preserved.
  Attach containment remains verified separately by existing non-zero/invalid
  stream/m2 tests.
- `a0a5449` fixes R58 P2–P5 prompt causes with I195: every planner task must
  keep full repository build/tests green using only its own expected_files,
  include all stale tests/callers (cmd/e2e), preserve legacy behavior, inspect
  the real CLI router/global flags and test via the router; developer prompts
  require primary-key-only updates/deletes/releases, no OR with other columns,
  single-close test resources and preserving existing caller/CLI behavior.
- R58 stays preserved and unmodified. R59 runs targeted C-only P2–P5 on
  `a0a5449`; only after a positive R59 will a separate final 15-slot
  qualification package on `a0a5449` be frozen and independently signed.
