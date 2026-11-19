# Rules catalog

Canonical IDs. `AGENTS.md` states the principles; this file pins the
mechanics. Every rule has at least one automated enforcement (see
`GUARDRAILS.md`).

## Conventions

- `G1` — **Single source of truth.** IDs, keys, formats, validators,
  filters, paths and secrets live in exactly one module. No copies, no
  re-parsing, no homonymous constants.
- `G2` — **Plain-text first.** Structured output is validated; stringly
  matching on exceptions, URLs, or paths is forbidden.
- `G3` — **Dates are compared, never eyeballed.** Parse to datetimes with
  timezones; windows always have both bounds (`(start, end]`); reject
  future timestamps unless explicitly expected.
- `G4` — **No broad staging.** `git add -A`, `git add .`, and bare wildcards
  are forbidden. Stage files by name.
- `G5` — **Conventional Commits.** `feat|fix|refactor|docs|test|chore` plus
  scope. Never rewrite published history.
- `G6` — **Docs ship with code.** `README.md` (with "Last updated" date),
  `docs/`, and command `description` fields change in the same commit as
  the behavior they describe.
- `G7` — **Truthful exit codes.** Exit 0 only when the job did what it
  claims. Expected no-ops (empty input, nothing to do) are success, never
  fake failures — and never fake successes.
- `G8` — **No silent failures.** Every error is typed, logged, and either
  handled or surfaced. Warnings aggregate; housekeeping never fails a gate.
- `G9` — **Opt-in writes.** Read is the default; create/update/delete,
  publish, deploy, or message anyone only after explicit user confirmation
  in a later message.
- `G10` — **Agent output is validated.** LLM JSON passes a single schema
  validator on entry; on mismatch, fail loudly with the expected shape.
- `G11` — **Hermetic tests.** No network, no real user data, no dependency
  on machine-local state. Temp dirs and fakes; failures must reproduce on
  any machine.
- `G12` — **No new external binaries in tests.** Tests run with the repo
  toolchain only; binaries that may not exist are stubbed or skipped
  explicitly, never assumed.

## Project-specific rules

Add project rules here with the next free `G` number, a one-line rationale,
and a pointer to the enforcing test or hook.
