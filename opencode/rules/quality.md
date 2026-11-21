# Quality contract (agent rule)

These rules are non-negotiable in every project that starts from this
boilerplate. They exist because review rounds that rely on inspection
alone keep finding new defects: verification is mechanical, not a
promise. Read `docs/en/PROJECT-CONTRACT.md` for the ten decisions and
`docs/en/INVARIANTS.md` for the current invariant set.

## 1. The gate is mandatory and identical everywhere

- `make check` is the only gate. It must not skip a step: a missing
  tool is a red gate, not a warning. `make tools` installs the pinned
  versions.
- CI runs the same script with the same toolchain. "Green locally" and
  "green in CI" must be the same statement. If you add a check, add it
  to `scripts/check`, never only to CI.

## 2. Red before fix

- A bug is fixed only with a test that fails before the fix and passes
  after. If you cannot write that test, you have not understood the bug.
- One behavioural change per commit. Bundled changes make a regression
  unattributable.

## 3. Invariants are the definition of "done"

- Every invariant in `INVARIANTS.md` names the code that enforces it and
  the test that pins it. `TestQualityContract` fails when a named test
  does not exist.
- Adding behaviour means adding an invariant row **and** its test, or
  extending an existing one. Never add a row without a test.
- All eight categories must stay covered (`gate`, `authz`, `isolation`,
  `recovery`, `budget`, `secrets`, `coverage`, `state`).

## 4. Coverage ratchet

- The floor lives in `.quality/coverage-floor`. Coverage below the floor,
  or any production function at 0%, fails the gate.
- Raise the floor when the number improves. Never lower it to make a
  change pass; that requires an ADR and an entry in `ACCEPTED-RISKS.md`.

## 5. Accepted risks are closed by definition

- `ACCEPTED-RISKS.md` lists the tradeoffs already decided. A finding on
  that list is closed: do not "fix" it without an ADR that removes the
  entry first.
- Anything not on the list is a bug candidate, and must name the
  invariant it violates.

## 6. Review protocol

A finding is actionable only if it either:

- names the violated invariant **and** the test that should have caught
  it (that test must fail; write it first), or
- reproduces a concrete behaviour: command, expected, actual.

Everything else is a preference. Preferences do not reopen a closed
round, and cosmetics are never reported as bugs.

## 7. What tests cannot cover stays explicit

`SMOKE.md` documents the manual verification for integrations the
hermetic suite cannot reach (real model/CLI, real UI, external
services). Run it before a release and record the outcome.

## 8. Do not weaken the contract to unblock yourself

If a rule is wrong, write an ADR, then change the rule and the check in
the same commit. Deleting a test, lowering a floor, emptying a risk
entry, or making a linter optional are all violations of this rule.
