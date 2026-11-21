# ADR 0013 — Plan gating: dependency-only snapshots, non-empty diffs, strict IDs, detached web planning

**Status:** accepted · **Date:** 2026-11-20

## Context

Follow-up review of the still-uncommitted hardening found four issues:

1. The snapshot exclusion list covered build outputs (`dist`,
   `build`, `coverage`) that are legitimate agent deliverables: a task
   producing them could never satisfy the diff, while a gate writing
   there silently passed.
2. Nothing forced a task to leave a real worktree change: a no-op
   attempt with an empty claim could reach verifying and be approved
   on invented evidence.
3. A PRD mixing requirement ID schemes (or with malformed IDs) lost
   the non-canonical requirements silently: coverage was computed
   against the extracted set only.
4. A browser refresh during web planning cancelled the request
   context, aborting the architect run and stranding the run in
   `planning` (recoverable, but hostile).

## Decision

- **Snapshot excludes dependency directories only** (`node_modules`,
  `.venv`, `vendor`, `.gradle`, and similar package-manager-owned
  trees). Build outputs stay fingerprinted: they remain valid
  deliverables, and gate writes there keep failing loudly instead of
  being silently ignored.
- **`ValidateDiff` rejects an empty diff when expected files are
  named.** A task that declares `expected_files` must leave at least
  one worktree change; a no-op attempt fails before verifying.
- **Unrecognized requirement IDs fail the plan explicitly.**
  `FindStrayRequirementIDs` reports table first cells shaped like an
  ID but outside the `FR-##`/`NFR-##` scheme, limited to tables that
  already declare a canonical ID (a pure `step-##` table is not a
  requirements table and stays untouched). `PlanRun` rejects the PRD
  naming every stray ID instead of silently descoping it; replan
  reuses the already-hashed snapshot so no second check is needed.
- **Web planning is detached from the request.** `handleCreateRun`
  runs `PlanRun` under `context.WithoutCancel`: a refresh or
  disconnect no longer kills the architect run. The planner's own
  timeouts still bound the work; a server shutdown mid-plan leaves a
  recoverable `planning` run, which `RecoverRun` now resets.

## Consequences

- Attempts in `dist/` and friends work again; dependency hashing cost
  stays gone where it matters (`node_modules` was the measured bulk).
- Empty claims fail fast with an explicit reason instead of reaching
  review.
- Mixed-scheme PRDs are rejected with the offending IDs named, before
  any agent runs.
- The dashboard can be closed mid-plan without consequences.
