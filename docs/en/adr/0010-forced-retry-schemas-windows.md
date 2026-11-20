# ADR 0010 — Forced retry, replan-aware budget, worktree-free schemas, Windows skips

**Status:** accepted · **Date:** 2026-11-20

## Context

A follow-up review of the hardened codebase (ADR-0009) found four
remaining defects. The run-level attempt cap froze at the initial plan
size, so a replan adding tasks blocked before legitimate work could
run. A task blocked by an exhausted per-task budget had no path
forward after the environment was fixed: normal retry refuses failed
attempts past budget, and `skip` discards the work. Rewriting agent
schemas under `.vibe` mid-run invalidated in-flight attempts, because
the snapshot hashes worktree files. The Windows CI job never ran, and
shell-dependent tests would fail on it.

## Decision

- **The run-level attempt cap is recomputed on every plan, raise-only.**
  `runPlanningPipeline` bumps the cap to per-task allowance × new
  tasks after persisting each plan version (`BumpAttemptCap`); a
  shrinking plan keeps the higher cap as a harmless upper bound, so
  budgets stay decided at start and replans that grow the plan can
  still execute. CLI, loop replan and web plan paths all thread the
  per-task allowance through.
- **Forced retry is an explicit, audited override.**
  `vibe retry --force` retries a failed attempt past the per-task
  budget and raises the run-level cap by exactly one attempt, so the
  loop can schedule it. The grant is a one-shot task flag
  (`force_next_attempt`, migration 0004), consumed by the next attempt
  start — stale grants cannot authorize later attempts. The decision
  is audited with `"forced":true` on the task.ready event. A
  succeeded or still-running attempt can never be retried, and an
  active lease always blocks: force overrides budgets, never fencing.
  A forced attempt that fails goes back to blocked (one shot per
  explicit decision). A `vibe replan` command and recover/retry web
  endpoints stay out of scope for a separate milestone.
- **Agent schemas live in a temp dir outside the worktree.**
  `MaterializeSchemas` writes the embedded contracts to a fresh
  `os.MkdirTemp` directory per process; CLI setup, `init`-time
  reference copies and the web server no longer touch `.vibe`.
  `init` writes no schemas at all, and a regression test asserts
  nothing but `runs/` and `.gitignore` lives under `.vibe`.
- **Shell-dependent tests skip on Windows.**
  Tests executing the `#!/bin/sh` quality-gate stub skip via
  `requireSh`/`requireShGate` (`runtime.GOOS` check: git-bash on PATH
  does not make extensionless scripts executable). Go-built fake
  binaries append `.exe` so non-shell tests keep running on Windows.

## Consequences

- Replans that add tasks complete within their per-task budgets;
  a task blocked by budget exhaustion can be retried once per human
  decision with a full audit trail; schema refreshes can no longer
  fail attempts; the Windows CI job has a green path.
