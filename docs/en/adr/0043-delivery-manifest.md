# ADR 0043 — Delivery manifest as the only delivery claim

Status: accepted (2026-12-08) — implementation in M4 (WP-M4.3)

## Context

`integrated_head.go` tracks integration identity and the delete path guards an
active run, but there is no single artifact that states what was delivered, for
which snapshot, with which outcomes, costs and owner decisions. H06 requires a
reproducible, explicit package.

## Decision

- Extend the existing integrated-head/events model with a delivery manifest:
  version, run/plan, baseline and candidate SHA, artifact references with
  digests, per-requirement outcome, evidence applicability, attempts/times and
  known/unknown costs, owner decisions, and separate completion, integration and
  acceptance status with explicit incompleteness reasons.
- The manifest never contains secrets. A partial package is declared partial; it
  is never implied complete.
- A delivered mark requires integrity verification first. If the integration
  target snapshot changes, authorization and verification are re-evaluated before
  any integration claim.
- Delete keeps refusing active runs/orphans and requires explicit destructive
  confirmation for a sole undelivered copy; cleanup touches run-owned resources
  only.

## Tests and invariant

- FM-21 (snapshot changed after delivery), FM-22 (sole copy / active run), FM-26
  (partial delivery, failed cleanup), OB-T6.
- Invariant **I100** (reserved): "a package is delivered only with an intact,
  verified manifest; the partial is declared, never implied."
- Acceptance: no delivery claim without a verified manifest; separate statuses
  for completion, integration and acceptance.

## Consequences

- M5 scoring can read costs and outcomes from one authoritative artifact.
- No new service or store: the manifest is derived state over existing rows and
  events.
