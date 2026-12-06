# ADR 0036 — Independent competent-baseline benchmark

**Status:** accepted for target design v1.2; implementation and verification pending.

## Context
Direct OpenCode alone cannot isolate value of orchestrator from simple guardrails.

## Decision
Keep A/C release thresholds and sample; add matched B diagnostic arm and isolated ablations, independent hidden-test evaluator, preregister protocol and report all outcomes.

## Consequences and alternatives
Additional experiment cost; no B threshold or 270-run mandate, no claim of statistical proof. No weakened production protections.

## Traceability
D65; H20. Refines target ADRs 0025; see ../grill/HARDENING-SPEC.md and ../grill/CONTRACT-CONFLICTS.md. Original enforced contracts migrate only with code, tests and bilingual documentation.
