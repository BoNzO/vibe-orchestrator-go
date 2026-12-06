# ADR 0024 — Candidate delivery and protected deletion

**Status:** accepted for target design; implementation and verification pending. **Date:** 2026-11-24.

## Context
Isolated worktrees and private refs make deletion or integration capable of losing or invalidating verified output.

## Decision
Delivery packages, explicit merge/push authorization, verify changed integrated snapshot, protect sole undelivered copies and audit; cleanup only run-owned resources.

## Alternatives and consequences
Automatic integration and deletion are convenient but risk stale evidence or data loss. Additional owner decisions at destructive boundaries.

## Supersession
ADR 0019 and integration-related PRD clauses. Historical contracts remain recorded; migrate tests and code together under the conflict register.

## Traceability
D24–25, D30, D38. See ../grill/HARDENING-SPEC.md and ../grill/CONTRACT-CONFLICTS.md.

## v1.2 refinement
D59–D62 require typed provenance, operation, accounting and config references in receipts (ADRs 0032–0034).
