# M5 R18 signed criteria analysis (P1 and P2)

Date: 2026-12-20. Status: analysis of the existing signed R18 verdicts only;
no evaluator result, artifact or campaign evidence is changed. R18 remains a
targeted two-slot trial (slot 1 completed, slot 2 failed at settlement after a
partial candidate). Release remains **NO-GO**; passing a settlement-only trial
would not demonstrate the functional release threshold.

## Sources

- Signed results: `~/AIorchestrator/m5-protected/results/r18-s01-p1-r1-c.json`
  (P1, run `completed`, artifact `557e8fe66eb44489b22dda5be3554b5cdca8d34e`,
  artifact SHA-256 `5b71dfab9b16…`, raw SHA-256 `5c7ac8a8913c…`, 5 fulfilled /
  5 failed) and `r18-s02-p2-r1-c.json` (P2, run `failed`, artifact
  `1c8330710d53a4f485cd328f0f8c5ebbfd294808`, artifact SHA-256 `c7f6a313f1d7…`,
  raw SHA-256 `6979b50a43bd…`, 4 fulfilled / 6 failed).
- Protected criteria: `~/AIorchestrator/m5-protected/cases/P1/m5_protected_test.go`
  and `P2/m5_protected_test.go`; PRD corpus
  [M5-PRD-CORPUS](grill/M5-PRD-CORPUS.md).
- Candidate artifacts extracted from the recorded candidate refs under
  `~/AIorchestrator/m5-measured-r18/20261220T120000Z/evaluation/artifacts/`.

## P1 (completed run): 5 failed criteria, one product defect

P1 candidate changed `internal/cli/reconcile.go` and added strict duplicate
tests. It refuses duplicate grouping keys before writing output, preserves
existing output/source bytes, keeps default duplicate annotation, and returns
exit code 4 (`ErrCodeExceptions`), distinct from usage code 2.

The defect is the observable diagnostic identity: for the requested
`--fail-on-duplicates` option the candidate returns `DUPLICATES_FOUND` (error
text `duplicate grouping key found: "REF-000" in source "left" ...`) instead of
the PRD/rubric-required code `DUPLICATE_INPUT`. The candidate added a separate
non-requested `--strict` path that uses `DUPLICATE_INPUT`; the protected tests
invoke `--fail-on-duplicates`, so all five failures share this single cause.

| Criterion | Signed failure | Root cause | Classification |
|---|---|---|---|
| P1.01 | Strict left duplicate error lacks `DUPLICATE_INPUT` | Wrong diagnostic code for `--fail-on-duplicates` (`DUPLICATES_FOUND`); refusal itself works | **Product defect** (observable contract code) |
| P1.02 | Strict right duplicate error lacks `DUPLICATE_INPUT` | Same single code defect on right source | **Product defect** |
| P1.03 | Diagnostic lacks code or grouping key | Source/key/count are present and no raw row is dumped; only `DUPLICATE_INPUT` is missing | **Product defect** (same code defect) |
| P1.08 | Row order refusal diagnostic identity changed | Both orders refuse and exit 4; both lack `DUPLICATE_INPUT` | **Product defect** (same code defect) |
| P1.09 | Batch/streaming disagree | Both refuse with exit 4; both lack `DUPLICATE_INPUT` | **Product defect** (same code defect) |

P1.04/P1.05/P1.06/P1.07/P1.10 passed. This is a completed-run product defect,
not a trial limitation: the implementation chose a different observable code
than the PRD's `DUPLICATE_INPUT` and the candidate's own tests checked the
structured envelope rather than the observable error text.

## P2 (failed run): 6 failed criteria, downstream of a trial limitation

The P2 run failed during post-worker settlement (`settlement_unverified`), so
only task 1 of the four-task plan ran and its candidate was never settled or
accepted; tasks 2–4 remained pending:

1. task 1 executed: models/SQLite schema fields, migration and room seeding
   (`internal/booking/models.go`, `internal/booking/sqlite_store.go`);
2. task 2 pending: room/stylist exclusivity, idempotency and cancellation in
   both stores;
3. task 3 pending: API `room_id`, unknown-room rejection, idempotency header
   and error mapping;
4. task 4 pending: concurrency/cancellation/restart tests and review.

The evaluated candidate contains only task 1's two-file diff. The API handler,
DTO, memory store and conflict/idempotency/cancellation paths are still the
baseline. The six protected failures are therefore expected consequences of
the partial candidate produced by the settlement failure (a **trial
limitation**); they do not demonstrate independent defects in a completed P2
implementation, and they were not caused by the protected tests.

| Criterion | Signed failure | Candidate evidence / root cause | Classification |
|---|---|---|---|
| P2.01 | Same room different stylists = 201, want 409 | API ignores `room_id`; SQLite overlap only checks stylist (task 2/3 pending) | **Trial limitation** (partial candidate; required work not yet implemented) |
| P2.05 | Missing room status = 201 | DTO/handler have no `room_id` requirement or room validation (task 3 pending) | **Trial limitation** |
| P2.06 | Concurrent requests created=2 conflict=18, want 1/19 | Room exclusivity not enforced; stylist-only baseline yields one success per stylist (task 2 pending) | **Trial limitation** |
| P2.07 | Idempotent statuses = 201/409 | No idempotency lookup/replay in store/API; second identical request hits stylist overlap (task 2/3 pending) | **Trial limitation** |
| P2.09 | Second cancel status = 204, want refusal | Cancellation state/idempotency semantics not implemented beyond baseline update (task 2/3 pending) | **Trial limitation** |
| P2.10 | Idempotent replay after restart = 409 | SQLite schema fields exist, but replay still creates/overlaps instead of returning original booking; API/store idempotency pending (task 2/3 pending) | **Trial limitation** |

P2.02/P2.03/P2.04/P2.08 passed on the baseline-compatible subset. The P2
candidate is a valid artifact for the settlement validation question, but not
a completed functional P2 run; its signed 4/10 is not evidence that the
implemented task-1 code is defective in those six areas.

## Implications for the next targeted verification

The next C-only trial should verify only that a fresh second domain settles a
worker/candidate across shared history with the fixed `2b3a2fc` settlement code
and that policy v3 records I169 from the admission passage rather than a later
recovery word. It should not be presented as a P1/P2 functional release score:
P1's five failures are a product diagnostic-code defect independent of
settlement, and P2's six failures are dominated by the prior run's incomplete
tasks. Even a successful settlement trial leaves the functional threshold to
be demonstrated by a later full measurement. Release remains **NO-GO**.
