# Definition of Done

A task is done when ALL of the following hold:

1. `make check` is green on a clean checkout (format, build, vet, tests,
   docs contract; optional local lint and scans). CI runs the pinned linter
   and security scans.
2. New behavior has automated tests, including at least one regression
   test for every fixed bug.
3. Touched docs are updated: `README.md` (with "Last updated" date),
   `docs/en|it`, command `description`s.
4. One Conventional Commit per logical change; no unrelated files staged.
5. No `TODO`/`FIXME` left behind unless tracked as an issue with a link.
6. No performance regression beyond noise (`make bench` before/after on
   suspicious changes).
