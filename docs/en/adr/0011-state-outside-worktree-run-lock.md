# ADR 0011 — State outside the worktree, run lock, planning recovery

**Status:** accepted · **Date:** 2026-11-20

## Context

A follow-up senior review found three structural defects with a common
theme: the engine trusts the operator where it could verify.

1. The state database lives in `.vibe/state.db`, inside the hashed
   worktree. WAL checkpoints or a concurrent writer can rewrite the
   main DB file mid-attempt, and `ValidateDiff` then fails the attempt
   as forbidden tampering. Exclusions cover only WAL/SHM sidecars.
2. Nothing stops two `vibe run` processes on the same run: no engine
   ownership check exists, leases are per-task, so two engines execute
   different tasks concurrently on the same worktree, violating serial
   execution. `vibe recover` against a live engine is equally
   unenforced; the fencing token cannot prove liveness because leases
   are never renewed mid-attempt.
3. A crash during planning leaves the run in `planning` permanently:
   `plan` requires `created`, `replan` requires `blocked`, `resume`
   requires a parked run, `run` rejects anything else, and `recover`
   leaves `planning` untouched.

## Decision

- **State defaults outside the worktree.**
  `contracts.DefaultStatePath` resolves an unset `storage.path` to
  `<XDG_STATE_HOME>/vibe/<workspace>-<hash>/state.db`
  (`%LOCALAPPDATA%/vibe` on Windows). An explicit path stays
  workspace-relative for backward compatibility; absolute paths stay
  rejected so config cannot redirect state to system locations. When
  the default is selected but a legacy `.vibe/state.db` exists, the
  legacy file is reused with a stderr warning instead of silently
  forking state. Tests pin `XDG_STATE_HOME` to a temp dir.
- **One engine per run, enforced by a file lock.**
  `Loop`, `PlanRun` and `RequestReplan` hold an exclusive non-blocking
  `flock` on `.vibe/runs/<id>/.engine.lock` for the whole operation
  (`LockFileEx` on Windows); a second engine fails fast with a clear
  message. The lock file has stable content, so worktree snapshots
  never see it change. The grant is re-entrant in-process (so `Loop ->
  replan` works) and cross-process exclusive. Releases use an explicit
  `LOCK_UN` before close: `close()` alone is not a reliable release
  when a forked-but-not-yet-exec'd child still references the open
  file description. Acquisition retries a busy lock briefly (a live
  engine still fails); `RecoverRun` probes the same lock and refuses a
  live engine, which enforces the previously documented-only
  precondition ("ensure the previous engine stopped").
- **Recovery resets interrupted planning.**
  `RecoverRun` moves a `planning` run back to `created` when no plan
  version exists (so `vibe plan` retries) or to `blocked` otherwise
  (so `vibe replan` or resume proceeds), audited with
  `run.planning_reset` / `run.blocked`. The `planning → created` edge
  is added to the run transition table.

## Consequences

- Engine state can no longer invalidate worktree diffs; concurrent
  engines and recover-vs-live races fail closed with explicit errors.
- Crash windows during planning are recoverable with the existing
  commands; no manual DB edits.
- Existing workspaces keep working (legacy path + warning); new ones
  get the outside default automatically.
- `vibe replan` as a CLI command stays deferred to a separate
  milestone, as decided.
