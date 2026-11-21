# ADR 0016 — The attempt budget is additive across plan versions

**Status:** accepted · **Date:** 2026-11-21

## Context

The run-level attempt cap is `max_attempts × tasks in the plan`, set when
the run starts (`StartRun`) and raised by the planner only when a replan
carried *more* tasks than the previous version
(`BumpAttemptCap(maxAttempts × newTasks)`, raise-only).

That rule assumed the cap measures the shape of the plan, not the work
already done. In practice the cap is consumed by attempts: after the
initial plan spent its allowance, a replan with the *same* number of
tasks computed exactly the cap that was already in place, so
`BumpAttemptCap` changed nothing. `CheckRunBudget` then rejected the
first new attempt with "attempt budget exhausted", and the run could not
execute the tasks it had just planned. The cap had become a lifetime
allowance for the run instead of a budget for the remaining work.

## Decision

- The planner sets the cap to **`used + max_attempts × len(newTasks)`**,
  where `used` is `CountRunAttempts(run)` inside the same transaction
  that stores the new plan version.
- `BumpAttemptCap` stays raise-only, so a shrinking plan never lowers the
  cap and no plan version can revoke a budget a previous one granted.
- The invariant is unchanged in spirit: `max_attempts` still bounds the
  attempts per task per plan version, and `MaxReplans` still bounds how
  many times the plan can grow. Only the arithmetic becomes additive.

## Consequences

- A replan after a consumed cap executes: each task in the new version
  gets its full per-task allowance on top of what was spent.
- The cap is no longer derivable from the latest plan alone; it records
  history. `vibe report` shows the persisted value, which is what the
  engine enforces.
- A replan loop that keeps failing can consume `max_attempts × tasks` per
  version; `MaxReplans` is the bound that stops it, not the attempt cap.
- Pinned by `TestReplanRaisesAttemptCapOnTopOfSpentAttempts` (4 spent +
  2 tasks × 3 = 10, where the old rule kept 6) and by the existing
  `TestRequestReplanRaisesAttemptCap` (0 spent → 9, unchanged).
