# Project quality contract — fill this before writing code

Every project starts by pinning these ten decisions. Each one has an
artifact and an automated check; a project is not "started" until every
line below is concrete and `make check` enforces it.

`make doctor` blocks (exit 2) while this file or the contracts it points
to still contain placeholders.

| # | Decision | Value in this project | Enforced by |
|---|---|---|---|
| S1 | Mandatory gate command, with no skippable step | `make check` (format, build, vet, golangci-lint, staticcheck, deadcode, docs contract, UI tests, `-race`, coverage ratchet, gitleaks, govulncheck) | `scripts/check`, CI runs the same script |
| S2 | Pinned toolchain (same locally and in CI) | Go 1.27.5 for development and CI (product minimum 1.25.0, T20 frozen at 1.27.5), golangci-lint v2.15.0, staticcheck 2026.2.2 | `go.mod`, `Makefile` (`tools`), `.github/workflows/ci.yml` |
| S3 | Invariants, each with a category and at least one existing test | 326 invariants, all eight categories covered | `docs/en/INVARIANTS.md`, `tests/contract_test.go` (`TestQualityContract`) |
| S4 | Coverage floor and ratchet policy | floor 79%, no production function at 0%, floor never decreases | `.quality/coverage-floor`, `scripts/check`, `scripts/coverage-ratchet`, CI |
| S5 | Accepted risks register | 15 documented tradeoffs, closed by definition | `docs/en/ACCEPTED-RISKS.md`, `TestQualityContract` |
| S6 | Manual smoke procedure for what tests cannot cover | real-agent single-run procedure with triage | `docs/en/SMOKE.md` |
| S7 | Review protocol (what counts as an actionable finding) | names a violated invariant and the test that should catch it, or reproduces a behaviour | `docs/en/PROJECT-CONTRACT.md` |
| S8 | Freeze and exit criteria | feature freeze while invariants stay green; DoD requires a regression test | `docs/en/DOD.md`, `docs/en/ACCEPTED-RISKS.md` |
| S9 | Tool registry | `make tools` installs pinned linters; the gate fails when they are missing | `Makefile`, `scripts/check` |
| S10 | Ownership of the artifacts | the maintainer named in `OWNERS`-equivalent section below | this file |

## Invariant categories (all mandatory)

Every project must have **at least one invariant per category**:

| Category | What it protects | This project |
|---|---|---|
| `gate` | Work cannot complete without the mandatory checks | I3, I6 |
| `authz` | No privileged action without an explicit decision | I2 |
| `isolation` | Nothing is written outside the allowed scope | I10 |
| `recovery` | A crash anywhere is recoverable, and recovery is idempotent | I5, I8 |
| `budget` | Limits are enforced and monotonic | I9 |
| `secrets` | No secret reaches a persisted artifact | I4 |
| `coverage` | Every declared requirement is covered or the input is refused | I7 |
| `state` | Concurrency and state transitions are serialized and validated | I1 |

## How to instantiate this in a new project

1. Copy the repo as the starting point (do not delete `scripts/check`,
   `tests/contract_test.go`, `.quality/`, or the three quality docs).
2. Replace the invariant statements with the project's own, keeping the
   eight categories and the `I<n>` ID scheme. Every row must name a test
   that exists; write the test first when it does not.
3. Set `.quality/coverage-floor` to the measured baseline: run
   `go test -coverpkg=./... -coverprofile=c.out ./... && go tool cover
   -func=c.out | tail -1`. The floor only goes up.
4. Fill `ACCEPTED-RISKS.md` with the tradeoffs you consciously accept.
   Anything not listed there is a bug, not a preference.
5. Write `SMOKE.md` for the integration your tests cannot reach.
6. Keep S1/S2 true: CI must run the same script with the same tools.
7. Do not weaken a check to make a change pass. If a rule must change,
   write an ADR first, then change the rule and the check together.

## Review protocol

A review finding is actionable only when it either:

- names the invariant it violates **and** the test that should have
  caught it (that test must fail; add it before the fix), or
- reproduces a concrete behaviour: command, expected result, actual
  result.

Everything else is a preference and does not reopen a closed round.
Tradeoffs already listed in `ACCEPTED-RISKS.md` are closed by definition.
