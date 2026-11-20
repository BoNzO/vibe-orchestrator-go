# Project — Agent Instructions (canonical, English)

> Precedence: this file wins over global instructions, except safety and
> truthfulness rules. If a project rule conflicts with a global one, the
> project rule wins unless it weakens safety or truthfulness.
> Italian translation: see `AGENTS.it.md` (same content, same numbering).

## Prime directives

- KISS: the simplest thing that works. No premature abstraction, no speculative features.
- Maintainable code: short functions, one responsibility per module, no clever tricks.
- Never bypass protocols or guardrails. When in doubt, ask the user instead of improvising.

## Safety (non-negotiable)

- Never commit secrets, tokens, credentials, or private data. Keep them out of the repo, out of logs, and out of issue/PR text.
- Default to read-only. Destructive operations (delete, overwrite outside the working tree, publish, deploy, message anyone) require the user's explicit confirmation in a later message, not the same one as the proposal.
- Stage files by name. Never `git add -A`, `git add .`, or broad wildcards.
- Every commit that introduces runtime files or secret handling must update `.gitignore` in the same commit.

## Definition of Done

A task is done when all of the following hold:

- Relevant checks pass (`make check`) without touching real user data.
- Touched docs are updated (`README.md` with a "Last updated" date, `docs/`, command `description` fields).
- One Conventional Commit (`feat|fix|refactor|docs|test|chore` plus scope).
- If a generalizable lesson emerged, propose it for approval (see `opencode/rules/lezioni.md`).

## Workflow

- `make doctor` when setting up or when the toolchain misbehaves.
- `make check` before every commit; `make test` for focused runs.
- Debug loop: reproduce → isolate → logs → minimal failing test → fix → regression test.
- Update docs in the same commit as behavior changes.

## Tests

- Hermetic: no network, no real user data, no dependency on machine-local directories.
- Use temp dirs and fakes; never touch the developer's real files.
- New behavior ships with a regression test.

## Lessons learned

- In workflows with consecutive tasks and uncommitted changes, validate each task's diff against the worktree state at the start of that attempt, not against the whole dirty worktree.
- Enforce persisted limits and mandatory gates in the service that starts work; configuration validation alone does not prevent callers from bypassing them.
- When CLI and HTTP expose the same operation, share its safety guard and test the data contract consumed by the browser, including JSON fields, SSE event types and cursors.

## Reference

- Rule catalog: `docs/en/RULES.md` (Italian: `docs/it/RULES.md`)
- Guardrails and enforcement: `docs/en/GUARDRAILS.md`
- Debugging runbook: `docs/en/DEBUGGING.md`
- Security: `docs/en/SECURITY.md`
- OpenCode setup: `opencode/AGENTS.md`, `.opencode/opencode.json`
