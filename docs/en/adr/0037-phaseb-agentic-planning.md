# ADR 0037 — Agentic planning with an offline execution scope

**Status:** ACCEPTED (2026-12-07). Implementation of the isolated X/R launcher is pending.
**Related decisions:** D3, D8, D15–16, D34, D36–37, D50; ADR 0021, 0022, 0026, 0027, 0036.

## Context

Phase B authorizes an offline execution scope (workspace and baseline) and an
offline invocation, then forces the plan to be owner-supplied deterministic
input (`planner.go` rejected any offline scope without `DeterministicPlan`).
That guard made H.1 impossible: the architect X never planned, and the
reviewer R stayed disabled behind a synthetic oracle.

The scope exists to bound *where and against what* a run may execute. It does
not determine who produces the plan. Owner approval remains the authorization
boundary and was already mandatory for deterministic plans.

## Decision

1. An offline scope may accompany either plan source:
   - owner deterministic input, or
   - an isolated agentic planner (X) configured with `Executable` and `Agent`.
2. An offline scope with neither source still fails closed.
3. An offline invocation requires an offline scope; it no longer requires a
   deterministic plan, because it configures execution, not planning.
4. Owner approval stays mandatory. Agentic plans are validated by the same
   coverage and DAG checks as deterministic plans.
5. X and R must run isolated (separate container permissions from Y and the
   gate), with X/R read-only. Until that launcher is wired, Phase B keeps its
   deterministic plan and `ReviewerEnabled=false`; this ADR does not weaken
   isolation by itself.

## Consequences

- The planner guard no longer blocks H.1 wiring.
- The isolated X/R container launcher, the Phase B production wiring and the
  live H.1 proof remain required before H.1 is attested.
- No existing deterministic-plan behaviour changes: approval, validation and
  persistence paths are shared.

## Addendum: verified closure of read-only intents

X and R do not create a second completion API. Their output is decoded against the role contract (`contracts.DecodePlan`, `contracts.DecodeReview`) by the trusted host controller, settled as `reconciled` with the output hash as evidence, bound as an execution result whose candidate ref is the staged checkpoint and whose candidate commit is the exported snapshot, and then completed through `CompleteVerifiedExecutionResult`. The completion is audited (`execution.result.verified`) and, like the worker, a reconciled-but-uncompleted read-only intent blocks the next admission. This keeps the quarantine invariant untouched.
