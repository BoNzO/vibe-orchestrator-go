# ADR 0030 — Model-independent tool authorization

**Status:** accepted for target design; implementation and verification pending. Revision 1.2.

## Context
OpenCode internal tool mediation capability is not established; adapter validates commands but is not an OS boundary.

## Decision
Integrate typed authorization into Execution Boundary where feasible. Inventory actual coverage M0; deny unknown actions and enforce outer sandbox for unmediated operations. Never claim universal interception.

## Consequences and alternatives
No separate gateway service mandated; no arbitrary shell expansion. Required guarantee unavailable => reopen design, not fallback.

## Supersession / traceability
Refines ADR 0003 and target 0021; H10. Decisions: D55. See ../grill/HARDENING-SPEC.md and ../grill/CONTRACT-CONFLICTS.md. Historical contracts remain until code, tests and docs migrate together.

## v1.2 refinement
D64 requires capability inventory, mandatory unknown fails closed (ADR 0034).
