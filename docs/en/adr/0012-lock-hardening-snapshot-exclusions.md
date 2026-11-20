# ADR 0012 — Lock hardening, snapshot exclusions, non-empty diffs

**Status:** accepted · **Date:** 2026-11-20

## Context

Hardening the run lock for review exposed three follow-ups:

1. The lock was process-exclusive, but `Loop -> replan` re-enters
   `RequestReplan` from the same process: a naive lock deadlocks the
   engine on its own run.
2. Releasing with `close()` alone is not deterministic: on Unix a
   forked-but-not-yet-exec'd child (`go build`, `git`, test helpers
   fork constantly) can still reference the open file description,
   so a re-acquire right after release can spuriously report the lock
   as held. Observed as a flaky "already running under another
   engine" in the parallel suite.
3. The attempt snapshot hashes every git-ignored file, including
   vendored dependencies (measured: 3656 files / 62 MB of
   `node_modules` in this repo), and a gate that legitimately writes
   an ignored path (coverage reports, caches) fails the attempt as
   "gate changed the worktree".
4. `ValidateDiff` accepted an empty diff, so a no-op attempt with an
   empty `changed_files` claim could reach verifying.

## Decision

- **The lock grant is re-entrant in-process** (per-run hold counter)
  and still exclusive cross-process. Releases do an explicit
  `LOCK_UN` (`UnlockFileEx` on Windows) before `close()`, and
  acquisition retries a busy lock briefly: a live engine still fails
  fast, a transient contention does not abort the run. The retry
  preserves fail-closed semantics — it never turns a held lock into
  a grant. `PlanRun` and `RequestReplan` hold the same lock, so
  `vibe plan` / `vibe replan` / `vibe run` / `vibe recover` are
  mutually exclusive per run.
- **Dependency and build-cache directories are excluded from the
  snapshot fingerprint** (`node_modules`, `.venv`, `vendor`,
  `target`, `dist`, `coverage`, and similar; exact segment match, so
  user files merely named alike are still hashed). They are never
  agent work: hashing them only costs time, and gate writes there
  must not invalidate attempts. Plans must not list them as expected
  files.
- **`ValidateDiff` rejects an empty diff when expected files are
  declared.** A task that names `expected_files` must leave at least
  one worktree change; a no-op attempt fails before verifying instead
  of flowing to review with an invented claim.
- **PRD updated** (`docs/en|it/PRD.md` §9/§10): state lives outside
  the worktree by default.

## Consequences

- No flakiness observed across repeated parallel full-suite runs;
  the cross-process exclusivity test keeps guarding the real case.
- Attempt snapshots skip tens of thousands of dependency files while
  still fingerprinting every other ignored path (`.env`, service
  state).
- Empty no-op attempts are rejected at gate time, not debated in
  review.
