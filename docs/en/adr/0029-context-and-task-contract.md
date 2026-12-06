# ADR 0029 — Deterministic context and executable task contract

**Status:** accepted for target design; implementation and verification pending. Revision 1.2.

## Context
PlanTask already contains acceptance criteria, expected_files, requirement_ids and verification; prompts already differ by role. Avoid duplicated planning and excessive context.

## Decision
Versioned role Context Manifest with mandatory inputs and progressive authorized discovery; derive immutable task contract from approved PlanTask with verifiable done_when, limits and evidence binding. Record supplied/observed context separately.

## Consequences and alternatives
No RAG or second planner; mandatory safety context cannot be truncated; exact schema/budget open. Preserve I2,I3,I6,I11; no agent edits.

## Supersession / traceability
Extends ADR 0003,0004,0013 and target ADR 0022; H08,H09. Decisions: D53,D54. See ../grill/HARDENING-SPEC.md and ../grill/CONTRACT-CONFLICTS.md. Historical contracts remain until code, tests and docs migrate together.

## v1.2 refinement
D62 pins effective context/contract settings; D59 distinguishes claims (ADRs 0032,0034).
