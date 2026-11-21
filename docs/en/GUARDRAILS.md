# Guardrails

How each rule is enforced, and where. A rule without enforcement is a wish;
add the check in the same commit as the rule.

| Rule                       | Enforced by                                     | Where                                      |
| -------------------------- | ----------------------------------------------- | ------------------------------------------ |
| G1 single source of truth  | code review (`/review`), contract tests         | `internal/`, `cmd/`                        |
| G2 no string matching      | review; typed errors, no panic-driven control   | `internal/`, `tests/`                      |
| G3 dates compared          | unit tests with fixed clocks                    | `internal/clock/`, `tests/`                |
| G4 no broad staging        | pre-commit human check, review                  | `.githooks/pre-commit`                     |
| G5 conventional commits    | CI message lint (optional), review              | `.github/workflows/ci.yml`                 |
| G6 docs with code          | contract test (`tests/contract_test.go`), review | `tests/`                                   |
| G7 truthful exit codes     | `scripts/check` fails on first red group        | `scripts/check`                            |
| G8 no silent failures      | contract test + review (no ignored errors)      | `tests/`, `scripts/check`                  |
| G9 opt-in writes           | agent `permission` blocks, command design       | `.opencode/agents/`, `.opencode/commands/` |
| G10 validated agent output | contract: single parser, typed checks           | `internal/contracts/`, `tests/`            |
| G11 hermetic gate tests    | temp dirs, fake clock, no network in the gate   | `tests/`                                   |
| G12 no external binaries in the gate | repo-built test helpers only, review  | `tests/`, CI                               |

| QG1 gate cannot be skipped | `scripts/check` fails when a tool is missing; CI runs the same script | `scripts/check`, `Makefile` (`tools`), `.github/workflows/ci.yml` |
| QG2 invariants are pinned | `tests/contract_test.go` (`TestQualityContract`) verifies every named test exists and all categories are covered | `tests/`, `docs/en/INVARIANTS.md` |
| QG3 coverage ratchet | floor from `.quality/coverage-floor`; no production function at 0% | `scripts/check`, CI |
| QG4 accepted risks written | contract test rejects placeholders and empty registers | `tests/contract_test.go`, `docs/en/ACCEPTED-RISKS.md` |
| QG5 quality contract complete | `make doctor` exits 2 while the contract has placeholders | `scripts/doctor`, `docs/en/PROJECT-CONTRACT.md` |
| QG6 live contract is release-gated | `make check-live` drives the real CLI via a mock provider; never in the per-commit gate | `tests/live/`, `.github/workflows/live.yml`, ADR-0015 |

Language-specific additions live in this table too: add a row with the
rule ID, the check that enforces it, and the place that implements it.

| GO1 gofmt clean | `gofmt -l` empty | `scripts/check` |
| GO2 vet + static analysis | `go vet`, `golangci-lint` | `scripts/check`, `.golangci.yml` |

