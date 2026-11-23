# ADR 0018 — A PRD converter with its own model

**Status:** accepted · **Date:** 2026-11-23

## Context

The platform consumes a PRD only in one shape: a Markdown requirements
table whose first cell is a canonical `FR-##`/`NFR-##` ID, one testable
row per requirement. Real PRDs arrive in other shapes — prose, user
stories, `REQ-1` numbering — and `plan` refuses them. Until now the only
help was `prd check --suggest`, which prints insertion advice and writes
nothing: the operator still had to rewrite the document by hand.

## Decision

- A fourth, **optional** agent (`agents.converter`) rewrites a PRD into
  the platform format. When it is not configured, conversion borrows the
  architect **model** but keeps the converter's own instructions, so the
  answer stays a Markdown document rather than the architect's JSON plan.
- The converter definition (`prd-converter.md`) is always scaffolded by
  `init`; `doctor` checks it only when a converter is configured.
- `ConvertPRD` runs the model in a temp dir with the PRD inline, so it can
  never touch the workspace, and refuses any answer that fails the same
  ID rule the planner enforces. A rejected answer is an error, never a
  document a caller could write; the CLI keeps it as `<out>.rejected.md`.
- `vibe prd convert` never overwrites its input: `--out` defaults to
  `<input>.vibe.md` and aliasing the input is refused.

## Consequences

- Operators can hand over an unoptimized PRD and get a planable one,
  from the CLI, from `new-project --convert`, or from the dashboard's
  Adapt button.
- The ID rule guarantees the document is *planable*, not *faithful*: the
  converted PRD is a proposal the operator reviews before planning. That
  residual is recorded in `ACCEPTED-RISKS.md`.
- Existing `vibe.yaml` files stay valid (the converter is optional), but
  an existing workspace needs `vibe init --agents` once to gain the
  converter definition.
- Pinned by I16 (`TestPRDConvertRefusesInvalid`,
  `TestPRDConvertNeverOverwritesInput`).
