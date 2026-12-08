# ADR 0044 — Logical effect identity distinct from attempt and transport

Status: accepted (2026-12-08) — implementation in M4 (WP-M4.6)

## Context

Deduplication today is keyed by `kind\x00resource` inside one intent. That is
enough for the current single-attempt flows, but it cannot recognise "the same
logical operation" across attempts, and it cannot flag a conflicting replay with
different material parameters.

## Decision

- Add a logical identity `(intent, kind, logical-id)` stored in a new nullable
  column with a unique index (migration `0018`), while the existing
  `kind\x00resource` key remains the read path.
- The logical-id is derived by the controller from durable data (domain and
  intent plus a resource identity), never from agent text. The same logical-id
  with different material parameters is a conflict and must block, not merge.
- Existing rows keep working without backfill; new writes carry the identity.
  No new table and no second ledger.
- A new attempt is distinct from a replay of the same effect.

## Tests and invariant

- FM-04/FM-05 dedup tests, migration test, crash-matrix regression.
- Invariant **I102** (reserved): "the logical identity of an effect is durable
  and controller-owned; a conflicting replay blocks."
- Acceptance: crash matrix green; migration reversible in tests; no duplicate
  external effect after recovery.

## Consequences

- This is the only M4 item with a schema migration; it lands last and alone.
- Rejected: idempotency keys offered to providers (not assumed to exist).
