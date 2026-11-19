# ADR 0001 — Orchestrator authority and layering

**Status:** accepted · **Date:** 2026-11-19

## Context

The PRD requires a deterministic Go orchestrator with LLM agents (X/Y/R)
that propose but never decide. Without an explicit authority rule, agent
output could drive state, bypass gates, or grant permissions.

## Decision

- **The LLM proposes; Go disposes.** Every state transition is validated
  by a pure function in `internal/orchestrator` and persisted together
  with its audit event in one SQLite transaction.
- **Approval and completion are unreachable through generic transitions.**
  `TaskApproved` and `RunCompleted` are only produced by
  `ApproveTaskTransition` / `CompleteRunTransition`, which enforce
  gate, verdict, evidence, coverage and findings. Direct
  `TransitionTask(verifying, approved)` fails by construction.
- **Layering:** `internal/orchestrator` composes adapters through narrow
  interfaces (`AgentRunner`); state machines, DAG, scheduler, approval
  and budget checks are pure and I/O-free. Storage adapters never
  validate; they persist.
- **Core divergence:** this repo changes shared core files (`Makefile`,
  `scripts/`, `tests/`, `.opencode/`). Sibling boilerplates cannot be
  ported from here, so `CORE_VERSION` is intentionally **not** bumped;
  this ADR records the divergence instead of pretending alignment.

## Consequences

- New transitions must go through `ApplyRunTransition` /
  `ApplyTaskTransition` / `ApplyTaskApproval` / `ApplyRunCompletion`.
- Raw storage updaters remain available for tests and migrations only.
- Agent contracts (`internal/contracts`) are the only accepted LLM
  output shape; unknown fields and invented requirements are rejected.
