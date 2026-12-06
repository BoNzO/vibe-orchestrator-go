# ADR 0032 — Independent correctness oracle and evidence provenance

**Status:** accepted for target design v1.2; implementation and verification pending.

## Context
Correlated AI-generated tests and claims can falsely authorize completion.

## Decision
Owner approves versioned invariants; isolated verifier prepares protected suite; stress/property/fault injection and preregistered canary mutants test the suite. Surviving critical mutant => INCONCLUSIVE. Evidence typed verified/claimed/human decision; model judgment is not deterministic proof. Legacy evidence revalidated.

## Consequences and alternatives
No permanent fourth agent or cryptographic signing infrastructure. Additional verification effort and suite quality review required.

## Traceability
D58,D59; H13,H14. Refines target ADRs 0022,0024,0025,0029; see ../grill/HARDENING-SPEC.md and ../grill/CONTRACT-CONFLICTS.md. Original enforced contracts migrate only with code, tests and bilingual documentation.
