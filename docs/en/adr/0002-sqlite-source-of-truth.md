# ADR 0002 — SQLite as the source of truth

**Status:** accepted · **Date:** 2026-11-19

## Context

Runs, tasks, leases, approvals and the audit trail need crash-safe
persistence without external services (PRD: local-first, SQLite).

## Decision

- **Pure-Go driver** (`modernc.org/sqlite`, pinned to a version compatible
  with the CI toolchain): no CGO, simple cross-compilation.
- **Single writer** (`SetMaxOpenConns(1)`), WAL, `foreign_keys=ON`,
  `busy_timeout`, `synchronous=FULL`.
- **Append-only audit:** SQLite triggers reject `UPDATE`/`DELETE` on
  `events`; every state change commits its event in the same transaction.
- **Versioned migrations** applied in order, each in its own transaction,
  with a **consistent pre-upgrade backup via `VACUUM INTO`** (a plain file
  copy would miss uncheckpointed WAL content).
- **Fixed-width timestamps** (`2006-01-02T15:04:05.000000000Z07:00`) so
  lexical ordering matches chronological ordering.
- **Fenced leases:** one active lease per task; the fencing token must
  grow monotonically, enforced by the store, so a stale worker can never
  commit over a newer attempt.
- **Review requirement evidence** is persisted (migration 0002), not just
  validated in memory.

## Consequences

- Storage methods take a `Conn` (`*sql.DB` or `*sql.Tx`); services compose
  transitions and events inside `Transact`.
- New schema changes add a numbered migration; ad-hoc DDL is forbidden.
- Lease operations belong inside the attempt transaction.
