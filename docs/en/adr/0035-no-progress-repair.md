# ADR 0035 — Observable progress and bounded Delta Feedback

**Status:** accepted for target design v1.2; implementation and verification pending.

## Context
Repeated symptoms may represent stalled work, but same exit code can mask improvement.

## Decision
Compare symptoms and observable progress separately; stop automatic no-progress repair, record reason and selective feedback; guarded changed strategy or owner resolution, same limits.

## Consequences and alternatives
No imported fixed repair count or automatic budget reduction; progress rubric and diagnostic sanitization need tests.

## Traceability
D63; H18. Refines target ADRs 0023,0031; see ../grill/HARDENING-SPEC.md and ../grill/CONTRACT-CONFLICTS.md. Original enforced contracts migrate only with code, tests and bilingual documentation.
