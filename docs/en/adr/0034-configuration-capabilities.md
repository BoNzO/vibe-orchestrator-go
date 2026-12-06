# ADR 0034 — Immutable configuration and execution capabilities

**Status:** accepted for target design v1.2; implementation and verification pending.

## Context
Untracked settings and unknown capabilities undermine execution and evidence.

## Decision
Version/digest effective snapshot, safe references, pinned profiles; authorize changes, invalidate material evidence, enforce security revocation. Minimal tested/declared/observed capability inventory; mandatory unknown denied.

## Consequences and alternatives
No dynamic policy service, multi-provider SDK or automatic routing; M0 establishes feasible coverage.

## Traceability
D62,D64; H17,H19. Refines target ADRs 0021,0022,0029,0030; see ../grill/HARDENING-SPEC.md and ../grill/CONTRACT-CONFLICTS.md. Original enforced contracts migrate only with code, tests and bilingual documentation.
