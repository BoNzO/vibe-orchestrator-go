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
- **`resume` refuses blocked runs.** Blocked means incident, with
  possibly stranded leases: only `vibe recover` may leave that
  state, and the error message says so.
- **`RetryRecoveredTask` returns a blocked run to running.** The
  explicit human retry already verifies budget, an uncertain attempt
  and a released lease, so the recovery decision itself restarts the
  run; a following `resume` would otherwise fail. Paused runs stay
  paused.
- **`awaiting_human` is reachable.** `vibe hold` and `POST
  .../hold` park a running run for a human judgment call, distinct
  from an operator pause; `resume` and the loop already handled the
  state on the way out.
- **Run directories are created, not required.** `fsx.RunDir`
  creates `.vibe/runs` (owner-only) so `plan`/`serve` work on a
  workspace that only has `vibe.yaml`.

## Consequences

- An open dashboard no longer fails attempts; skip flows complete;
  blocked runs print the recovery path instead of looping silently.
- Removed `InsertRequirements` (superseded by `UpsertRequirements`)
  and `ReadyForRetry` (superseded by `RetryRecoveredTask`, which
  additionally requires an uncertain attempt and a released lease).
  `EnsureBudget`/`RecordUsage` stay as the tested public budget API.
