# M5 public baseline gap evidence

Recorded 2026-12-15. These five tests are public admission checks, not protected evaluator tests. They were run in temporary clones at the commits listed in [the corpus register](../../../docs/en/grill/M5-CORPUS-REGISTER.md). Each repository's original `go test ./...` passed before the gap test was added. The gap test files are stored as `.go.txt` so Vibe's own `go test ./...` does not treat them as packages. To reproduce, copy the file to the listed destination in a disposable checkout at the exact commit, then run the listed command. The source repositories are third-party projects; do not commit these test files upstream.

| ID | Copy test to candidate checkout | Command | Expected baseline failure observed |
|---|---|---|---|
| P1 | `internal/cli/m5_gap_test.go` | `go test ./internal/cli -run '^TestM5StrictDuplicateInputRefusal$' -count=1` | Ordinary reconciliation passes; strict mode returns `unknown flag: --fail-on-duplicates` instead of `DUPLICATE_INPUT` |
| P2 | `internal/api/m5_gap_test.go` | `go test ./internal/api -run '^TestM5RoomCannotBeBookedTwice$' -count=1` | Second booking gets 201, expected 409 |
| P3 | `internal/index/m5_gap_test.go` | `go test ./internal/index -run '^TestM5EqualTimestampContentChangeIsReindexed$' -count=1` | Changed note content yields update count 0, expected 1 |
| P4 | `cmd/migrator/m5_gap_test.go` | `go test ./cmd/migrator -run '^TestM5UpgradeYAMLConfigToJSON$' -count=1` | CLI reports `unknown command "config:upgrade"` |
| P5 | `internal/in/http/api/handlers/stock/m5_gap_test.go` | `go test ./internal/in/http/api/handlers/stock -run '^TestM5StockReservationEndpointExists$' -count=1` | Reservation endpoint returns 404, expected 201 |

P1, P4 and P5 pin a new public interface in addition to the missing behavior. P2 and P3 exercise existing interfaces. A passing result after implementation must also satisfy the rest of the [PRD corpus](../../../docs/en/grill/M5-PRD-CORPUS.md), not merely change the failing assertion. The independent evaluator must prepare separate protected tests and review that each criterion is observable. These public gap tests cannot be used as hidden tests.

Additional public PRD-derived checks for the blockers observed in R22 are in
[`public/`](public/README.md), with tracked control-candidate patches under
`public/controls/` verified green by `scripts/m5/verify_public_controls.py`.
They are separate from the protected rubric; baseline checks and the hardened
C-cycle integration are recorded in
[M5-PUBLIC-PRD-CHECKS](../../../docs/en/M5-PUBLIC-PRD-CHECKS.md).
