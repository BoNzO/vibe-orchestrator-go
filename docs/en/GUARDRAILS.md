# Guardrails

How each rule is enforced, and where. A rule without enforcement is a wish;
add the check in the same commit as the rule.

| Rule                       | Enforced by                                     | Where                                      |
| -------------------------- | ----------------------------------------------- | ------------------------------------------ |
| G1 single source of truth  | code review (`/review`)                         | `src/`                                     |
| G2 no string matching      | ast-grep (`no-string-matching`), review         | `.ast-grep/rules/`                         |
| G3 dates compared          | unit tests with fixed clocks (`fixed_now`)      | `tests/`                                   |
| G4 no broad staging        | pre-commit human check, review                  | `.githooks/pre-commit`                     |
| G5 conventional commits    | CI message lint (optional), review              | `.github/workflows/ci.yml`                 |
| G6 docs with code          | contract test (`tests/contract_test.go`), review | `tests/`                                   |
| G7 truthful exit codes     | `scripts/check` fails on first red group        | `scripts/check`                            |
| G8 no silent failures      | contract test + review (no bare `except: pass`) | `tests/`, `.ast-grep/rules/`               |
| G9 opt-in writes           | agent `permission` blocks, command design       | `.opencode/agents/`, `.opencode/commands/` |
| G10 validated agent output | contract: single parser, typed checks           | `src/`, `tests/`                           |
| G11 hermetic tests         | socket-blocking fixture, temp dirs              | `tests/`                                   |
| G12 no external binaries   | contract test for shims, CI without extras      | `tests/`, CI                               |

Language-specific additions live in this table too: add a row with the
rule ID, the check that enforces it, and the place that implements it.

| GO1 gofmt clean | `gofmt -l` empty | `scripts/check` |
| GO2 vet + static analysis | `go vet`, `golangci-lint` | `scripts/check`, `.golangci.yml` |

