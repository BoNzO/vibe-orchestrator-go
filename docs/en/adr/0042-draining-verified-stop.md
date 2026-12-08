# ADR 0042 — Draining and verified stop before checkpoint

Status: accepted (2026-12-08) — implementation in M4 (WP-M4.2)

## Context

The CLI cancels its context on SIGTERM, but there is no procedure that proves a
writer stopped before a checkpoint is taken, and no invocation watchdog with a
verified forced stop. A timeout kill is not proof of cessation.

## Decision

- Every shutdown follows one procedure: record the request and reason (when the
  DB is available), block dispatch and new grants, request cooperative stop with
  a bounded grace, escalate to terminate/kill, **verify** process/socket
  cessation with the trusted observer, then checkpoint and consolidate evidence.
  If cessation is ambiguous, quarantine the domain and never reuse the workspace.
- Invocation watchdog (TM-02) and progress watchdog (TM-09) only signal; they
  never retry. Heartbeat is not progress; a trusted checkpoint/event is.
- SIGTERM and SIGKILL are distinct tests: SIGKILL must preserve everything and
  must never claim persistence happened.
- Monitoring a stop never depends on the agent's self-report.

## Tests and invariant

- FM-18 (stall), FM-19 (SIGTERM during write/gate), FM-20 (SQLite unavailable).
- Invariant **I99** (reserved): "shutdown completes only after a verified writer
  stop; SIGKILL preserves state and declares nothing persisted."
- Acceptance: no dispatch after stop begins; no checkpoint without verified
  cessation; partial finalization is explicit.

## Consequences

- Delivery finalization and M5 measurements depend on this stop protocol.
- Parking semantics stay out of scope (V2).
