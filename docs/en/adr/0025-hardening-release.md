# ADR 0025 — Empirical release gate and minimal deployment

**Status:** accepted for target design; implementation and verification pending. **Date:** 2026-11-24.

## Context
Feature-complete status and hermetic tests cannot establish practical value.

## Decision
Personal-first hardening; M0 feasibility then five milestones; existing regressions plus failure injection and 15 matched benchmark runs; withhold release if thresholds fail. Keep deployment local and minimal.

## Alternatives and consequences
Feature freeze alone is cheaper but insufficient; distributed architecture premature. Benchmark cost accepted and criteria revisions prospective.

## Supersession
ADR 0008, 0014 and freeze/release clauses. Historical contracts remain recorded; migrate tests and code together under the conflict register.

## Traceability
D1, D5–6, D13, D22, D31, D39, D46–47, D50–52. See ../grill/HARDENING-SPEC.md and ../grill/CONTRACT-CONFLICTS.md.

## v1.2 refinement
D58 and D65 add oracle validation and diagnostic B/ablation arm; unchanged original thresholds (ADRs 0032,0036).
