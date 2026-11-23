# ADR 0019 — Hard run deletion

**Status:** accepted · **Date:** 2026-11-24

## Context

Runs accumulate: abandoned spikes, mis-scoped plans, crashed attempts
that were superseded. The dashboard lists every run forever and the
artifact directories grow, with no way to clean up. Operators asked
for a way to delete runs from the panel.

Deletion is destructive and irreversible, so it needed explicit rules:
what goes, what is refused, and what never changes.

## Decision

- `orchestrator.DeleteRun` hard-deletes one run: the database row
  (operational child tables cascade) plus `.vibe/runs/<id>`. The
  worktree is never touched: files the run produced stay where they
  are.
- Deletion is refused while an engine works the run. The dashboard
  checks its own loop registry first — the file lock is re-entrant
  in-process and would not stop a dashboard-started loop — then the
  service checks the run lock and returns `ErrRunBusy`.
- The append-only event log survives by design: the `events` table
  carries no foreign key and the `events_no_update`/`events_no_delete`
  triggers reject any write, so the audit trail cannot be removed
  without a migration. No panel or API lists events without a run.
- Both surfaces share the service and the guard: `DELETE
  /api/v1/runs/{id}` (bearer + same-origin; 200 with the verdict, 404
  for unknown runs, 400 for malformed ids, 409 while an engine holds
  the run) and `vibe delete --run <id> --yes` (`--yes` is mandatory).
- Dashboard deletion requires an explicit confirmation dialog naming
  the run id and its status.

## Consequences

- Operators clean up dead runs from the table (Actions column) or the
  run detail menu; deleting the open run returns home.
- A failed artifact-dir removal does not fail the deletion: the row is
  already gone by design (the database is the authority) and the
  result reports `artifacts_removed: false` with a warning instead.
- Pinned by I18 (`TestDeleteRunRefusesBusyEngine`,
  `TestDeleteRunRemovesRowAndArtifacts`,
  `TestHandleDeleteRunRejectsActiveLoop`).
