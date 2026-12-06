# ADR 0023 — Owner ceilings over dynamic execution allocation

**Status:** accepted for target design; implementation and verification pending. **Date:** 2026-11-24.

## Context
Additive replans can expand attempt allocation and do not bound time or spend.

## Decision
Independent owner caps govern dynamic allocation; classify failures, bound retries and shutdown, reserve recovery resources; unknown monetary usage remains explicit.

## Alternatives and consequences
Single attempt cap is simpler but weak; strict monetary cap cannot be claimed without enforceable accounting. More accounting and termination tests required.

## Supersession
ADR 0016 in affected clauses. Historical contracts remain recorded; migrate tests and code together under the conflict register.

## Traceability
D5, D12, D20, D41, D45. See ../grill/HARDENING-SPEC.md and ../grill/CONTRACT-CONFLICTS.md.

## v1.2 refinement
D61 reservation/reconciliation and D63 no-progress stop refine budget policy (ADRs 0033,0035).
