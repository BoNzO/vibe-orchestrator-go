# ADR 0005 — Engine control: start, pause, resume, verify and recovery

**Status:** accepted · **Date:** 2026-11-20

## Context

E0–E7 built the planning, execution and review services, but no engine
service moves a run between its lifecycle states: nothing transitions
`ready → running`, nothing arms completion, nothing pauses or resumes,
and a crash leaves `running` tasks stranded with no reconciliation.
Budgets existed as storage rows and pure check functions with no
wiring; skip approvals had an applier but no request path.

## Decision

- **Explicit engine edges.** `StartRun` (`ready → running`) records the
  engine owner and ensures the budget row; `PauseRun`/`ResumeRun` park
  and restart work; `RequestHuman` parks waiting on judgment;
  `ApplyRunVerifying` arms completion only when every active-plan task
  is approved or skipped.
- **Recovery marks unknown, never replays.** `RecoverRun` finds tasks
  still `running`, marks their latest running attempt `unknown`,
  releases the lease with the stored fencing token (a live engine's
  newer token fails closed instead), and blocks the task and a running
  run for an explicit decision.
- **Budgets are enforced and recorded.** `StartRun` stores caps once;
  attempt and replan entry points read those caps and usage in the same
  transaction that starts work. Zero allowed replans forbids a replan.
  `CheckRunBudget` reads persisted caps for an explicit preflight check;
  every finished attempt records tokens and cost with its outcome.
- **Mandatory gates are checked at service boundaries.** Task execution
  and run completion accept only a `scripts/check` command, as required
  by the validated configuration. A supervisor REPLAN verdict blocks
  the task and run atomically before `RequestReplan` can proceed.
- **Scope skips need a requested, fresh decision.**
  `RequestSkipApproval` binds one task with risk and TTL; approvals
  past expiry can never be decided (`DecideApproval` refuses them) nor
  applied late (`ApplySkipTask` rechecks expiry).

## Consequences

- E8 loop: start → (pause/resume) → verify → complete, with crash
  recovery and budget gates at every step.
- The autonomous task loop and CLI remain E9 work; E8 provides the
  guarded primitives it will compose.
