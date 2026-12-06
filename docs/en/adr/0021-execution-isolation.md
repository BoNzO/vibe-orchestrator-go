# ADR 0021 — Fail-closed rootless execution and credential gateway

**Status:** accepted for target design; implementation and verification pending. **Date:** 2026-11-24.

## Context
Agent permissions and path checks are not OS isolation.

## Decision
One rootless backend, Podman conditional on feasibility; scoped mounts/network, gateway outside sandbox, no host credentials or shared Git metadata, isolate agents and gates, fail closed.

## Alternatives and consequences
Native sandbox or multiple runtimes may improve portability but increase maintenance; direct provider auth is easier but exposes secrets. Linux-first and limited provider compatibility accepted.

## Supersession
ADR 0003, 0011, 0018 in affected clauses. Historical contracts remain recorded; migrate tests and code together under the conflict register.

## Traceability
D3, D9, D19, D29, D32–34, D40, D42, D48–50. See ../grill/HARDENING-SPEC.md and ../grill/CONTRACT-CONFLICTS.md.

## v1.2 refinement
D62/D64 add effective snapshot and capability checks (ADR 0034).
