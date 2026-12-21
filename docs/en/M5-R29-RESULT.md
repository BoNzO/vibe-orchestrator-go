# M5 R29 result — targeted C-only P1/P2 quality and reliable completion

Date: 2026-12-21. Status: **R29 FAIL (NO PASS)** overall, with **P1
(r29-s01-p1-r1-c) COMPLETED end-to-end** for the first time in the targeted
C-only P1/P2 cycle. P2 (r29-s02-p2-r1-c) failed at task 3 attempt 2 because
an upstream chat stream exceeded the 1 MiB normalized response ceiling by 179
bytes, leaving one unknown call/reservation and a fail-closed
`launch_uncertain` incident; additionally P2 task 3 was blocked by duplicate
`SQLiteStore` placeholder stubs left in `store.go` outside its expected-file
scope. Release remains **NO-GO / withheld**. R28/R27/R26/R25/R24/R23/R22 and
all historical evidence remain preserved. R29 is not retried or resumed
automatically; no A/B is authorized and the 15-slot C-only qualification was
not started.

## Recorded runs

- Campaign: `m5-measured-r29`, root
  `~/AIorchestrator/m5-measured-r29/20261221T110000Z`, DB status `open`;
  slot 1 `r29-s01-p1-r1-c` **completed**, slot 2 `r29-s02-p2-r1-c` failed
  (DB run remains `running` with unresolved intent/incident, preserved).
- Frozen code commit `42c4c2f`; freeze package `3cf1812`; owner GO `1849e07`.
- Probe v3 after GO passed both models (`ok`, `status=200`, `go`;
  claude-haiku-5-5 `list_cost=3.8e-06`, deepseek-v4.1-flash
  `list_cost=1.305e-05`). Live preflight passed with historical R12 VM
  preserved.
- Accounting: 221 campaign calls: **220 observed, 1 unknown, 0 expected**;
  observed cost **0.241492 USD** plus unknown reservation **0.108134 USD**
  (provenance `unknown`). Slot 1: 145 calls, 0.186800 USD, **0 unknown**.
  Slot 2: 76 calls, 75 observed, **1 unknown** (reservation 0.108134 USD),
  observed cost 0.054692 USD. Both VMs torn down (`teardown_ok=true`).

## Slot 1 P1 — completed

- All three planned tasks approved on attempt 1 with green task gates.
- Run-scope public test initially failed
  (`TestM5PublicDuplicateInputCode`: error message lacked observable
  `DUPLICATE_INPUT`), proving the remote bounded-repair path: repair task
  `run-repair-r29-s01-p1-r1-c-1` was created with the concrete finding,
  repair developer changed `duplicateInputErr` to include `DUPLICATE_INPUT`
  in the message, task gates passed, and both reviewers R/X APPROVED using
  the new absent-protected-test semantics.
- Fresh run-scope verification passed (`p1-go-test` green), run transitioned
  to `verifying` and `run.completed` recorded with trusted-verification
  manifest hash `19d866cb…49b`; delivery manifest written.
- Policy snapshot slot 1: `admission_passed=true`, `lifecycle_intents=12`,
  `settled=12`, `bound_lifecycle_results=12`, `observed_containers=13`,
  `public_checks_passed=true`, `run_status=completed`, `unknown_calls=0`,
  `open_incidents=0`, `pending_intents=0`, `teardown_ok=true`.

## Slot 2 P2 — failure causes

1. **1 MiB normalized stream ceiling exceeded by 179 bytes.** At
   `2026-12-21T13:08:42Z` the gateway logged
   `stream copy failed: gateway: response limit: normalized=1048755
   limit=1048576 raw=1098186` on a DeepSeek V4.1 Flash developer request
   (`intent_20s7vm97vw1qhcf2f7m0`, task 3 SQLite attempt 2). Per fail-closed
   accounting the request stayed `expected`, the campaign call was recorded
   `unknown` with its 0.108134 USD reservation, revocation reported upstream
   uncertainty, the worker failed/attached-failed and a `launch_uncertain`
   incident stayed open; the transient VM was torn down and the slot failed.
   R29 capability/authz fixes worked: task 1 approved attempt 1, task 2
   reworked for a genuine inverted-window defect and approved attempt 2,
   task 3 attempt 1 was red-gated on duplicate declarations and reworked.
2. **Cross-task placeholder stubs collision.** Task 1/2 introduced
   `SQLiteStore.ListRooms/GetRoom` placeholder stubs in `store.go` to satisfy
   the interface; task 3 (`expected_files: internal/booking/sqlite_store.go`)
   added real `SQLiteStore` methods there, producing duplicate method
   declarations in `store.go` that task 3 was not authorized to remove.
   Reviewers noted the misplaced stubs as minor on task 2. The planner prompt
   lacked an explicit requirement to include every file needed for a green
   build and forbid placeholder methods outside later task scope.
3. **P2 task 3 attempt 2 ran out of attempts / infrastructure.** The worker
   received a gateway 502 from the response-limit stream failure and exited
   before completing the repair path; no run-scope public manifest was built
   and `public_checks_passed=false`.

## Corrective actions carried to R30 (`91438f9`)

1. **Per-model explicit normalized response ceiling (I162):** token-priced
   models now receive the prospective 2 MiB normalized ceiling (R29 exceeded
   1 MiB by 179 bytes), while character-priced Claude Haiku 5.5 stays at
   1 MiB with worst-case reservation 0.557056 USD within the 1 USD
   per-request bound; token-priced worst-case reservations are derived from
   `MaxOutputTokens` and remain unchanged (DeepSeek 0.1081344 USD). Raw 64 MiB
   ceiling and fail-closed unknown behavior above the cap remain unchanged.
2. **Complete planner expected-file scope (I180):** Planner X prompt requires
   `expected_files` to include every file that must change to keep build and
   tests green, including all interface implementations and existing
   declaration sites, and forbids leaving placeholder methods in a file
   outside a later task's expected files. Plan acceptance still rejects
   non-canonical paths.
3. Invariant count is now 174; gate GREEN on `91438f9`, coverage 79.8%.

## Pass criteria verdict

R29 fails overall because P2 did not complete and carries one unknown call,
open incident and pending intent (preserved, never fabricated or resumed).
P1 completed with both run-scope public manifests green and no open incident.
No retry/resume/A-B/qualification is authorized; R30 requires a new explicit
owner GO.
