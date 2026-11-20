# ADR 0009 — Review hardening: snapshots, skips, resume, hold

**Status:** accepted · **Date:** 2026-11-20

## Context

A senior review of the E0–E11 codebase found four real defects and
dead control paths. The most severe: the audit of ignored files made
any concurrent SQLite reader (open dashboard, `vibe status`) fail
in-flight attempts, because WAL/SHM sidecars were fingerprinted as
worktree changes.

## Decision

- **Snapshots exclude SQLite WAL/SHM (and journal) sidecars, never
  the database file.** Every connection rewrites the sidecars —
  including read-only dashboard polling — so fingerprinting them
  fails attempts on unrelated activity. The main database file stays
  hashed: direct agent tampering with state is still caught, and the
  `ignored service state` regression tests keep passing.
- **A skipped dependency satisfies dependents.** Skipping in-scope
  work must let the run proceed; completion already treated skipped
  tasks as done, and the scheduler now agrees instead of deadlocking.
- **Resume is guarded by stranded work, not by status alone.** A
  blocked (or verifying) run resumes when no active-plan task is
  running and no lease is unreleased; otherwise `vibe recover` is
  required. `RecoverRun` parks a clean run as `paused` instead of
  blocking it with no way forward, and the loop re-attempts a final
  gate for runs stranded in `verifying`.
- **The loop resumes crashed reviews.** A task left `verifying`
  with a succeeded attempt re-enters review instead of blocking the
  run; anything else stuck in `verifying` blocks loudly.
- **Run-level attempt budgets are enforced.** `StartRun` persists a
  cap derived from per-task allowance × active-plan tasks, and the
  loop checks it before scheduling new work — but never as a
  precondition for completing already-approved work. Replan budget
  stays enforced only at replan time, so an exhausted allowance
  cannot strand a completable run.
- **`awaiting_human` is reachable.** `vibe hold` and `POST
  .../hold` park a running run for a human judgment call, distinct
  from an operator pause; `resume` and the loop already handled the
  state in and out.

## Consequences

- An open dashboard no longer fails attempts; skips unblock
  dependents; blocked runs resume when clean and name recovery when
  stranded; crashed reviews and verifications complete instead of
  deadlocking the run.
- Removed dead code: `internal/health`, `IsTerminalTask`,
  `opencode.Result.UnknownTypes`, `EnsureBudget`, `RunUsage`,
  `RecordUsage`, `CheckRunWallBudget` (superseded by `CheckRunBudget`).
