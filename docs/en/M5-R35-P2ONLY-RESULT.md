# M5 R35 P2-only result — targeted C-only P2 quality and reliable completion

Date: 2026-12-21. Status: **R35 P2-only PASS** for slot
`r35-s01-p2-r1-c` in campaign `m5-measured-r35`: the run finished
`completed`, mandatory public P2 PRD checks passed at run scope
(`public_checks_passed=true`), verification and review concluded
successfully, and there were zero unknown calls, open incidents or pending
intents. R34 was never run (owner NO-GO) and remains untouched. R33/R32/R31/
R30/R29/R28/R27/R26/R25/R24/R23/R22 and all historical evidence remain
preserved. P1 live results remain diagnostic only and are not transferable to
the final 15-slot qualification. Release remains **NO-GO / withheld**.

## Recorded run

- Campaign: `m5-measured-r35`, root
  `~/AIorchestrator/m5-measured-r35/20261221T200000Z`, DB status `open`;
  slot 1 `r35-s01-p2-r1-c` (`P2-R1-C`) **completed**, teardown_ok=true.
- Frozen code commit `29f70a2`; freeze package `5ee0e9d`; owner GO
  `011d9e0`.
- Probe v3 after GO passed both models (`ok`, `status=200`, `go`;
  claude-haiku-5-5 `list_cost=3.8e-06`, deepseek-v4.1-flash
  `list_cost=1.065e-05`). Live preflight passed with historical R12 VM
  preserved.
- Accounting: **98 observed calls, 0 unknown, 0 incidents, 0 pending
  intents**, observed cost **0.132595 USD** (within 1.00 USD caps and 2-hour
  deadline). Budgets: input tokens 2,107,511, output tokens 113,523, wall
  consumed 91 s. VM `vibe-m5r35-s01` torn down.
- Policy snapshot: `admission_passed=true`, `lifecycle_intents=12`,
  `settled=12`, `bound_lifecycle_results=12`, `observed_containers=14`,
  `public_checks_passed=true`, `run_status=completed`, `unknown_calls=0`,
  `open_incidents=0`, `pending_intents=0`, `teardown_ok=true`.

## What worked

- **Bounded planner retry contained and recovered:** first planner attempt
  failed with contained `read-only launcher: invalid event stream`
  (`run.planning_reset`); the one-time retry transitioned created→planning,
  and the second planner attempt completed with terminal `stop`, produced
  plan `plan_k22ey7q17yct388r6qhg` which was approved.
- **Relay cleanup fixed (I183):** the failed planner attempt's relay was
  stopped and removed by the contained-failure path; planning retry and
  subsequent execution preflight inventory passed with no unknown container
  in the dedicated domain.
- **Task flow:** two planned tasks plus one bounded run-scope repair task were
  approved. Task 1 had a supervisor REWORK then APPROVE; task 2 was approved;
  the run-scope `p2-go-test` failed once (`TestM5PublicCancelRefusedSecondTimeAndFreesSlot`:
  second cancel returned 204), created durable repair task
  `run-repair-r35-s01-p2-r1-c-1` with the concrete finding, the repair changed
  `internal/api/handlers.go`, `internal/booking/sqlite_store.go` and
  `internal/booking/store.go` to return refusal on second cancel, both
  reviewers approved, and the fresh run-scope manifest passed with
  `p2-go-test` green (`ok booking-system/internal/api`, `ok
  booking-system/internal/booking`).
- **Completion:** final gate `trusted-verification`, manifest hash
  `022afd963f8825a797f5cbe7f1bc4adc10bc1b574efe51b8c5b8f6f728a84b56`,
  delivery manifest sha256
  `f03c710d92f64e00586e9f9edca5cff9c0eea7471cb7f2dc3149e6b5c0ee98a4`.

## Pass criteria verdict

R35 meets the P2-only live pass criteria: completed run, green public P2
run-scope manifest after bounded repair, successful verification/review, zero
unknown/incidents/pending, observed cost within caps. Per owner direction,
proceed with P3–P5 under new frozen packages and explicit owner GO; P1 returns
in the final C-only 15-slot qualification on the definitive candidate. Release
remains NO-GO.
