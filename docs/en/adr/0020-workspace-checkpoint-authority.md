# ADR 0020 — Workspace ownership and Git checkpoint authority

**Status:** accepted for target design; M1 offline scope technically accepted, with remaining guarantees pending. See [the status ledger](../grill/STATUS.md). **Date:** 2026-11-24.

## Context
Per-run locks and uncommitted work alone cannot establish exclusive workspace ownership or recover source after an interrupted attempt.

## Decision
Retain per-run lock; canonical overlapping-root ownership, clean Git baseline, isolated worktrees, private orchestrator-controlled refs, durable intents and idempotent reconciliation. Release only after all execution stops.

## Alternatives and consequences
Filesystem snapshots or ordinary branch commits avoid some Git plumbing but add custom recovery or pollute user history. Git becomes mandatory for execution; cross-store consistency must be reconciled.

## Supersession
ADR 0002, 0004, 0011, 0012 in affected clauses. Historical contracts remain recorded; migrate tests and code together under the conflict register.

## Traceability
D4, D7–8, D15–16, D23–24, D36–37, D44, D48. See ../grill/HARDENING-SPEC.md and ../grill/CONTRACT-CONFLICTS.md.

## v1.2 refinement
D60 adds atomic operation claims and uncertain dispatch reconciliation (ADR 0033).
