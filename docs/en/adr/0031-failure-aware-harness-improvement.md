# ADR 0031 — Failure-aware retry and owner-authorized harness improvement

**Status:** accepted for target design; implementation and verification pending. Revision 1.2.

## Context
Blind retries waste budgets; same exit code does not prove lack of progress (ADR 0004). Existing quality ratchet supports durable fixes.

## Decision
Normalize failure signatures and compare conditions; recurring implementation failure requires recorded different strategy; transient infrastructure backoff, integrity stop. Turn recurrence into owner-reviewed proposal, failing regression, authorized fix and verification.

## Consequences and alternatives
No automatic budget shortening from exit code, no automated policy editing, no new service. Fingerprints approximate symptoms; exact thresholds open.

## Supersession / traceability
Refines ADR 0004,0014,0016 and target 0023; H11,H12. Decisions: D56,D57. See ../grill/HARDENING-SPEC.md and ../grill/CONTRACT-CONFLICTS.md. Historical contracts remain until code, tests and docs migrate together.

## v1.2 refinement
D63 defines no-progress stop; D58 feeds independently discovered failures into improvement loop (ADRs 0032,0035).
