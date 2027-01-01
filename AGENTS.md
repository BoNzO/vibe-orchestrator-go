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

## Quality contract (non-negotiable)

- The gate is `make check`. It never skips a step: a missing tool is a red gate (`make tools` installs the pinned ones). CI runs the same script with the same toolchain, so local green and CI green mean the same thing.
- Every bugfix starts with a failing test. One behavioural change per commit.
- `docs/en/INVARIANTS.md` is the contract: each invariant names the code that enforces it and the test that pins it. New behaviour means a new invariant row **and** its test.
- `.quality/coverage-floor` is a ratchet: coverage below the floor, or any production function at 0%, fails the gate. Never lower the floor to pass a change.
- `docs/en/ACCEPTED-RISKS.md` lists closed tradeoffs. A finding on that list is closed; anything else must name the invariant it violates.
- `docs/en/PROJECT-CONTRACT.md` holds the ten decisions to pin before writing code; `docs/en/SMOKE.md` covers the manual integration check.
- Never weaken the contract to unblock yourself: if a rule is wrong, write an ADR and change rule and check together.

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
- Validate the entire command for a mandatory gate, including its arguments; reject flags that disable required checks.
- When CLI and HTTP expose the same operation, share its safety guard and test the data contract consumed by the browser, including JSON fields, SSE event types and cursors.
- When mocking a model provider for a real CLI, separate auxiliary calls (no tools offered, e.g. the session title) from agent turns, and always answer in the stream shape the CLI requires; otherwise the harness measures the mock, not the CLI.
- In live fixtures, fix the VM identity before creating authority, and verify file permissions and runtime IDs against the real runtime output.
- An attestation that can never become positive is a coded refusal, not a control: prove the positive branch with a test, or delete the claim.
- In host/guest architectures, path-keyed ledger entries must be view-independent (relative identity): readers on either side compute keys from their own view.
- An intent lives in the workspace of the agent that executes it (the execution repo), not in the fixture: candidate verification fails otherwise.
- For checks scoped to a task or run, zero applicable checks require zero runtime effects; compare both the total effects and valid observed effects so extra, pending, or mismatched effects cannot pass.

## Reference

- Quality contract: `docs/en/PROJECT-CONTRACT.md`, invariants: `docs/en/INVARIANTS.md`, accepted risks: `docs/en/ACCEPTED-RISKS.md`, smoke: `docs/en/SMOKE.md`
- Rule catalog: `docs/en/RULES.md` (Italian: `docs/it/RULES.md`)
- Guardrails and enforcement: `docs/en/GUARDRAILS.md`
- Debugging runbook: `docs/en/DEBUGGING.md`
- Security: `docs/en/SECURITY.md`
- OpenCode setup: `opencode/AGENTS.md`, `.opencode/opencode.json`
