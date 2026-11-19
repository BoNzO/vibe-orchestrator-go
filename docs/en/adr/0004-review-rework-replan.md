# ADR 0004 — Reviewer, supervised approval, bounded rework and versioned replan

**Status:** accepted · **Date:** 2026-11-19

## Context

After a developer attempt passes gates, an independent review (R) and the
supervisor (X) must decide the task outcome without reintroducing
self-approval, unbounded loops, or silent plan changes.

## Decision

- **Two reviews per attempt, both persisted.** R (optional, read-only)
  reports concrete findings; X (mandatory, read-only) receives those
  findings and issues a typed verdict. R and X have distinct agent names;
  a reviewer worktree change blocks the task. Review output or gate
  evidence is never trusted from memory:
  `BuildApprovalInput` derives requirement IDs, gate passage, verdict
  and critical findings from persisted rows only, and the X verdict must
  come from a review recorded under the supervisor's agent name. Evidence
  required for approval must also come from X, not R.
- **Approval is derive-then-transition.** `ApplyTaskApproval` refuses
  when any gate failed, when X did not say APPROVE, when evidence is
  missing for a mapped requirement, or when any persisted finding is
  critical. A failed attempt leaves the task open for bounded rework.
- **Rework is bounded and explicit.** Attempts are capped per task. The
  same gate exit code does not prove lack of progress, so it does not
  shorten the configured retry budget. Returning to `ready` is audited.
- **Replans are versioned, never silent.** Only a blocked run can replan
  (`RequestReplanTransition`: blocked → planning, unavailable on the
  generic machine), the PRD snapshot must be unchanged, replans are
  budgeted, each plan version stores canonical PRD wording, and task IDs
  are namespaced by run and version. Completion checks only the active
  plan; old blocked tasks remain as history.
- **Expected files are an allowlist, enforced twice.** A content snapshot
  before the agent isolates its changes from approved uncommitted work.
  `ValidateDiff` rejects changes outside the task's `expected_files`;
  another snapshot after the gates rejects any gate rewrite, including a
  rewrite of a file already listed by the task.
- **The final gate runs inside completion.** `ApplyRunCompletion` executes
  the command and records its real output hash. Callers cannot supply an
  asserted exit code or hash.
- **Gates run with a filtered environment and a process-group kill plus a
  bounded drain.** A grandchild that outlives the child can delay the
  verdict but never hang it; an incomplete drain fails the gate instead
  of producing partial evidence.

## Consequences

- E7 loop: review → (approve | rework → retry | block | replan).
- Skipping in-scope work and planning without approval stay impossible
  through the generic transition tables; they require their guarded paths.
