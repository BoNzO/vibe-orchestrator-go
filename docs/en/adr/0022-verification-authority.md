# ADR 0022 — Protected verification and versioned evidence

**Status:** accepted for target design; implementation and verification pending. **Date:** 2026-11-24.

## Context
Green project checks and historical reviews may be stale or mutually mistaken.

## Decision
Owner-controlled criteria and trusted gates; disposable verification copies, manifest-bound evidence, conservative invalidation, full final verification; separate approval/completion/acceptance. Initial plan approval, immutable PRD, bounded authorized replan.

## Alternatives and consequences
Selective invalidation saves compute but adds correctness risk. Mutable project tests remain useful but cannot redefine trusted approval. Owner retains waiver authority without fabricating passing evidence.

## Supersession
ADR 0003, 0004 in affected clauses. Historical contracts remain recorded; migrate tests and code together under the conflict register.

## Traceability
D2, D10–11, D14, D17–18, D21, D26–28, D35, D43, D49. See ../grill/HARDENING-SPEC.md and ../grill/CONTRACT-CONFLICTS.md.

## v1.2 refinement
D58/D59 strengthen independent verification and evidence typing; D62 binds material configuration (ADRs 0032,0034).
