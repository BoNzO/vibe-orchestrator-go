# Public PRD-derived checks

These files are additional public checks authored from the public PRD corpus,
separate from the sealed protected rubric and hidden evaluator cases. They are
copied into disposable candidate checkouts for developer feedback only; they
must not be committed upstream and cannot be used as hidden tests.

- P1 `p1/m5_public_test.go.txt` → `internal/cli/m5_public_test.go`:
  strict duplicate refusal exposes observable `DUPLICATE_INPUT` and writes no output.
- P2 `p2/m5_public_test.go.txt` → `internal/api/m5_public_test.go`:
  missing room rejected; second cancellation refused and slot freed.

Controls and green-branch verification:

- `controls/p1.patch` and `controls/p2.patch`: tracked control-candidate diffs
  against the pinned P1/P2 baselines; both make the public checks pass.
- `GOTOOLCHAIN=go1.27.5 python3 scripts/m5/verify_public_controls.py`: applies
  each patch and public test in disposable baseline copies and runs the checks
  offline; it never touches the repo or baselines.
- In the hardened C cycle, public checks run in task and run scope from trusted
  copies; failed findings reach the next developer prompt and block approval
  or completion. See [M5-PUBLIC-PRD-CHECKS](../../../../docs/en/M5-PUBLIC-PRD-CHECKS.md).

For T20 after R25, P5 uses a run-only check in `cmd/api/m5_public_test.go`.
FR-01 and FR-02 are interpreted together. The existing GET stock detail
returns numeric capacity, occupied, reserved and remaining under data,
including zero values. Legacy used_capacity counts products only. The test
uses Fiber in process and temporary SQLite with project migrations. It
checks an empty stock, product occupancy and an active reservation. A
separate balance endpoint can coexist with the detail route.

After R30, P5 makes the FR-01 release operation explicit. Creation returns
a reservation id. The public check calls
`DELETE /api/v1/stocks/{id}/reservations/{reservation_id}` through the router.
A wrong parent and a repeated release must return 4xx without changing the
balance. Only the first matching release returns 2xx and restores capacity.
The check reads the balance after each request with product occupancy present.
