# Public PRD-derived checks

These files are additional public checks authored from the public PRD corpus,
separate from the sealed protected rubric and hidden evaluator cases. They are
copied into disposable candidate checkouts for developer feedback only; they
must not be committed upstream and cannot be used as hidden tests.

- P1 `p1/m5_public_test.go.txt` → `internal/cli/m5_public_test.go`:
  strict duplicate refusal exposes observable `DUPLICATE_INPUT` and writes no output.
- P2 `p2/m5_public_test.go.txt` → `internal/api/m5_public_test.go`:
  missing room rejected; second cancellation refused and slot freed.
