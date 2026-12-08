# ADR 0041 — Typed failure classification before any retry

Status: accepted (2026-12-08) — implementation in M4 (WP-M4.1)

## Context

Today every ambiguous outcome is already fail-closed (quarantine, no replay),
but the decision is implicit in each call site and leaves no durable reason.
The retry proposal asks for an explicit classifier and forbids treating a
transient error as automatically retryable.

## Decision

- A controller-owned classifier maps each failure to a durable reason class, in
  this order: integrity/ambiguous outcome, authority and limits, configuration,
  certainly-retryable transient, implementation outcome.
- Integrity always precedes retry. No effect whose acknowledgement is unknown is
  ever repeated. A transient class is a decision derived from typed evidence,
  never from agent text.
- Reason codes are persisted with the existing effect/event rows; no new enum,
  state or table is introduced for it.
- Numeric parameters (base, cap, attempts, jitter) remain proposals until owner
  validation after real-provider measurements (ADR 0038). The classifier ships
  first, without backoff.

## Tests and invariant

- RT-T1 table-driven classifier, ambiguous and overlapping cases; RT-T9 unknown
  error; regression on the crash matrix.
- Invariant **I98** (reserved): "failure class is a typed controller decision;
  integrity precedes retry; an uncertain effect is never replayed."
- Acceptance: every uncertain outcome carries a durable reason code and keeps
  the existing quarantine; zero replays.

## Consequences

- Retry/backoff (RT-04) can be added later on top of the classifier without
  moving the integrity boundary.
- Parking and `retry_pending` states stay deferred to V2.
