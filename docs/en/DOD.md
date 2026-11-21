# Definition of Done

A task is done when ALL of the following hold:

1. `make check` is green on a clean checkout. It is mandatory and
   complete: format, build, vet, golangci-lint, staticcheck, deadcode,
   docs contract, dashboard UI, `-race` tests, coverage ratchet, gitleaks
   and govulncheck. A missing tool is a red gate (`make tools` installs
   the pinned versions); CI runs the same script. Nothing is skipped.
2. New behavior has automated tests, including at least one regression
   test for every fixed bug.
3. Touched docs are updated: `README.md` (with "Last updated" date),
   `docs/en|it`, command `description`s.
4. One Conventional Commit per logical change; no unrelated files staged.
5. No `TODO`/`FIXME` left behind unless tracked as an issue with a link.
6. No performance regression beyond noise (`make bench` before/after on
   suspicious changes).
7. The quality contract holds: every invariant touched is still pinned by
   a passing test (`docs/en/INVARIANTS.md`), the coverage floor was not
   lowered (`.quality/coverage-floor`), and any new tradeoff is written in
   `docs/en/ACCEPTED-RISKS.md`.
