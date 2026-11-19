# ADR 0004 — Reviewer, supervised approval, bounded rework and versioned replan

**Status:** accepted · **Date:** 2026-11-19

## Context

After a developer attempt passes gates, an independent review (R) and the
supervisor (X) must decide the task outcome without reintroducing
self-approval, unbounded loops, or silent plan changes.

## Decision

- **Two reviews per attempt, both persisted.** R (optional, read-only)
  reports concrete findings; X (mandatory, read-only) issues a typed
  verdict. Review output or gate evidence is never trusted from memory:
  `BuildApprovalInput` derives requirement IDs, gate passage, verdict
  and critical findings from persisted rows only, and the X verdict must
  come from a review recorded under the supervisor's agent name.
- **Approval is derive-then-transition.** `ApplyTaskApproval` refuses
  when any gate failed, when X did not say APPROVE, when evidence is
  missing for a mapped requirement, or when any persisted finding is
  critical. A failed attempt leaves the task open for bounded rework.
- **Rework is bounded and explicit.** Attempts are capped per task with a
  no-progress detector (same gate failing twice in a row blocks the task
  instead of burning the budget); returning to `ready` requires an
  explicit, audited `ReadyForRetry` step.
- **Replans are versioned, never silent.** Only a blocked run can replan
  (`RequestReplanTransition`: blocked → planning, unavailable on the
  generic machine), the PRD snapshot must be unchanged, replans are
  budgeted, each plan version stores canonical PRD wording, and task IDs
  are namespaced per version so history is preserved and collisions are
  impossible.
- **Expected files are an allowlist, enforced twice.** `ValidateDiff`
  rejects any worktree change outside the task's `expected_files`, and a
  second validation runs after the gates, so a verification step that
  writes files (e.g. a formatter) cannot smuggle unreviewed changes into
  `verifying`.
- **Gates run with a filtered environment and a process-group kill plus a
  bounded drain.** A grandchild that outlives the child can delay the
  verdict but never hang it; an incomplete drain fails the gate instead
  of producing partial evidence.

## Consequences

- E7 loop: review → (approve | rework → retry | block | replan).
- Skipping in-scope work and planning without approval stay impossible
  through the generic transition tables; they require their guarded paths.
