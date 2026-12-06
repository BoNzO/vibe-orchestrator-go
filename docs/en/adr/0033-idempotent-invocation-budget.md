# ADR 0033 — Durable invocation identity and budget reservation

**Status:** accepted for target design v1.2; implementation and verification pending.

## Context
Crash or concurrent dispatch can duplicate operations and quota consumption.

## Decision
Atomic claim and reservation before external dispatch; same key/digest returns existing record; conflict on changed payload; uncertain external outcomes reconciled, not blindly replayed. Hold uncertain reservations, account once, fail closed.

## Consequences and alternatives
No exactly-once external guarantee, distributed broker or guaranteed provider billing cap; durable storage and recovery tests required.

## Traceability
D60,D61; H15,H16. Refines target ADRs 0020,0023; see ../grill/HARDENING-SPEC.md and ../grill/CONTRACT-CONFLICTS.md. Original enforced contracts migrate only with code, tests and bilingual documentation.
