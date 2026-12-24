# M5 R64 result — targeted C-only P2–P5 after public-check visibility fix

Date: 2026-12-23/24 (UTC). Status: **R64 FAIL (NO PASS)**. Three of four slots
completed: P2, P3 and P4 reached `completed` with `public_checks_passed=true`
and zero unknown/incident/pending. Slot 4 P5 failed product review: tasks
`tVDAx` and `tVDAy` were approved, but `tVDAz` (reservation service) exhausted
its two productive attempts after two reviewer REWORK verdicts demanding the
service's read-check-write critical section be serialized with a mutex and a
mock-only concurrent test; the final candidate used an unsynchronized
`ByKey`/capacity-check/`Reserve` sequence even though the SQL repository
enforces capacity atomically. Campaign accounting and teardown were clean.
Release remains **NO-GO / withheld**. R63 and all historical roots are
preserved; R64 is preserved untouched and never resumed/reused.

## Recorded campaign

- Campaign `m5-measured-r64-p2p5`, root
  `~/AIorchestrator/m5-measured-r64-p2p5/20261223T220000Z`, DB status `open`;
  protocol `72096942…f844d`, code candidate
  `f3c3794d104a7c483ac7c211cdd0f7b71427cb2c` (`f3c3794`), package commit
  `2cd2025`.
- Fresh R64 probe v3 passed both models (`ok`, HTTP 200,
  `billing_source=go`); live preflight passed at 88.18 GiB free (>=80 GiB),
  historical R12 VM preserved, configs/order/caps/policy/binaries verified.
- Accounting: 416 calls, **416 observed, 0 unknown, 0 expected**; observed
  cost **0.476075 USD**, reserved 0, allowance 1.281988 USD; input 8,425,564
  tokens, output 432,599 tokens. All slots within campaign cap 4.00 USD and
  per-run cap 1.00 USD; teardown succeeded for all four VMs (historical R12
  preserved). No open incidents, no pending intents.
- P2/P3/P4/P5 post-slot free remained ≥77 GiB; retained evidence ≤3.3 GiB.

## Slot outcomes

| Slot | Project | Run ID | Status | Calls / unknown | Cost USD | Public check |
|---:|---|---|---|---:|---:|---|
| 1 | P2 | `r64-s01-p2-r1-c` | `completed` | 124 / 0 | 0.125495 | `true` |
| 2 | P3 | `r64-s02-p3-r1-c` | `completed` | 86 / 0 | 0.092507 | `true` |
| 3 | P4 | `r64-s03-p4-r1-c` | `completed` | 88 / 0 | 0.079947 | `true` |
| 4 | P5 | `r64-s04-p5-r1-c` | `failed` (blocked after review REWORK) | 118 / 0 | 0.178126 | `false` |

### Slot 1 P2 — completed and public check green

The I198 fix worked: the developer prompt carried the visible public test
(`room-1`), the planner generated tasks seeding `room-1` and `room-2`, all
five tasks were approved, task gates passed, and run-scope `p2-go-test`
passed. One repair task `run-repair-r64-s01-p2-r1-c-1` was created for a
cancel-refusal finding and approved without repo change; the fresh run-scope
manifest passed (`public_checks_passed=true`). No unknown/incident/pending.

### Slots 2 and 3 P3/P4 — completed

Both completed with all tasks approved on productive attempt budgets, task and
run verification green (`public_checks_passed=true`), zero unknown/incident/
pending, and clean teardown.

### Slot 4 P5 — product review failure at tVDAz

- `tVDAx` (domain reservation model) approved attempt 1.
- `tVDAy` (durable SQL repository) attempt 1 failed task gates on test/build
  compile issues; attempt 2 ended as a contained unknown/aborted execution
  (productive budget preserved under I197, gateway accounting still observed);
  attempt 3 passed gates and both reviewers APPROVE. Its repository `Reserve`
  runs one transaction, locks the stock row, checks capacity, enforces
  idempotency and rejects over-capacity writes.
- `tVDAz` (reservation service) attempt 1 failed task gates because the
  developer misused `validated.AddQuantity` (2-value assignment vs single
  return). Attempt 2 passed build/test/vet gates but both reviewers returned
  **REWORK**: `Service.Reserve` performs `ByKey` lookup, `ReservedQuantity`
  capacity check and repository `Reserve` as an unsynchronized read-check-
  write critical section, so two concurrent service calls can both pass the
  pre-check; they requested a `sync.Mutex` around the critical section plus a
  mock-only concurrent goroutine test. With max_attempts=2 productive attempts
  exhausted, the task and run blocked (`public_checks_passed=false`).

The failure is a product-review quality failure (not gateway/infra, not an
unknown call). The repository layer already enforces atomic capacity, but the
service layer's own atomicity acceptance ("atomic capacity checks") was not
implemented with synchronization, and the task acceptance criteria did not
explicitly require serialization/concurrent test. No data fabricated.

## Pass criteria verdict

R64 fails because all four slots did not complete; P5 blocked on reviewer
REWORK with `public_checks_passed=false`. R64 preserved; no resume/reuse.

## Corrective actions

1. Extend developer and planner prompts (I195 extended): when a service method
   performs a multi-call read-check-write critical section (lookup, capacity/
   ownership/state check, then repository mutation), serialize the whole
   critical section with a mutex or a single atomic repository operation and
   add a mock-only concurrent goroutine test; planner details must require
   this criterion for atomic capacity/ownership/uniqueness/idempotency tasks.
2. Prepare a fresh R65 targeted P2–P5 campaign on the new commit/candidate
   with fresh root/VMs/probe/preflight; after positive P2–P5, freeze and run
   the final 15-slot C-only qualification on the same commit with independent
   signed evaluation ≥135/150 and all release gates.
