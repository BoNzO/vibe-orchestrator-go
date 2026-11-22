# ADR 0017 — The dashboard may start engine runs (manually, one at a time)

**Status:** accepted · **Date:** 2026-11-22

## Context

The dashboard was observe-and-decide only: it could plan a run
(`POST /runs` plans and returns), but execution stayed in the CLI
(`vibe run`). Users asked to approve *and* run from the dashboard, which
is reasonable: after `run.plan_ready` the only human step left is the
decision, and the dashboard already shows the live log.

The blocker was never the UI: it was safe execution. `vibe run` and the
dashboard share one state database and one worktree, and the run lock is
re-entrant within a process, so a naive server-side start would race a
CLI engine and, worse, two dashboard clicks could run two loops on the
same run inside the same process.

## Decision

- `POST /api/v1/runs/{id}/run` starts the engine loop in a goroutine
  and returns 202 immediately. It is a mutation (bearer + same-origin),
  gated on status `ready`.
- A server-side `loopManager` holds at most one live loop per run id:
  a second start is rejected with 409 while one is active. The file
  lock still guards against a CLI engine started elsewhere.
- `Serve` cancels every loop on shutdown and drains them before the
  HTTP server stops, so `cmdServe` never closes the state database
  under a running engine.
- A loop that fails before its first event writes `run.start_failed`
  (best-effort) instead of failing silently: the UI already streams it.

## Consequences

- The dashboard no longer needs the CLI loop to execute an approved
  plan, but running from two places at once is refused loudly instead
  of racing: the second engine (whichever side it comes from) gets a
  held-lock error or a 409, and no new state is produced.
- Ctrl-C on `serve` now means "stop the world": running loops are
  cancelled and awaited up to a bounded timeout before the port closes.
- The loop is the unmodified orchestrator: same budgets, gates, leases
  and audits as `vibe run`, observed through the same event stream.
- Pinned by I15 (`TestLoopManagerStartsOnce`,
  `TestLoopManagerDrainsOnStop`, `TestHandleStartRunRejectsSecondStart`).
