# ADR 0014 — Convergent quality process: invariants, mandatory linters, freeze

**Status:** accepted · **Date:** 2026-11-20

## Context

Repeated review rounds kept finding new defects after each round of
fixes. Measured over five rounds: roughly one third of the findings were
introduced by the previous round's fixes, the analysis sampled files
instead of measuring coverage, and the local gate skipped every
available linter because none was installed (`skip: ... not installed`).

Coverage measurement made the structural cause explicit: overall
statement coverage was 77%, but the *unhappy paths* — the ones that
decide whether a run gets stuck — were unexecuted (`stopBlocked` 0%,
`replanStep` 0%, `blockRun` 0%, `redactInto` 0%, `cmdServe` 0%,
`isBusyError` 0%; `reviewStep` 44%, `loopStep` 51%, `RecoverRun` 55%).

## Decision

- **Ten invariants are the contract** (`docs/en|it/INVARIANTS.md`), each
  enforced in code and pinned by named tests. A finding is actionable
  only if it names the violated invariant and the test that should catch
  it.
- **The gate is mandatory and identical locally and in CI.**
  `scripts/check` now fails when `golangci-lint`, `staticcheck`,
  `deadcode`, `gitleaks` or `govulncheck` is missing instead of skipping
  it; `make tools` installs the pinned versions. CI runs `make tools &&
  ./scripts/check`, so "green locally" and "green in CI" are the same
  statement.
- **Toolchains are aligned**: CI moves to Go 1.27 (matching the dev
  machine) and golangci-lint v2 with the migrated config; the v1 config
  was incompatible with the newer loader.
- **The paths that were never executed now have tests**, including the
  unhappy ones: blocked verdicts, replan, recovery of stale running
  states, recovery idempotency, redaction through the reflection path,
  the SQLite busy classifier and the `serve` validation branches.
- **A coverage ratchet runs inside the gate**: the instrumented
  `-race` run also fails when total coverage drops below 78% or when any
  production function is at 0%. New code must ship with a test that
  executes it — the precise failure mode that produced the last rounds.
- **Accepted risks are written down** (`docs/en|it/ACCEPTED-RISKS.md`).
  A tradeoff on that list is closed; anything else is a bug candidate.
- **v1 is frozen**: no new features until the invariant suite stays green
  for a full release cycle; only fixes with regression tests.
- **The real-agent contract stays manual** (`docs/en|it/SMOKE.md`): the
  fake CLI cannot prove prompt → schema → agent → output.

## Consequences

- A review round now has a binary outcome: an invariant is broken (with
  a failing test) or the round is empty. "I read five more files and
  found three more things" is no longer a valid report.
- New defects can still be introduced by a fix. The mitigation is
  structural, not a promise: the fix must break a test to be accepted,
  and the linters run on every gate.
