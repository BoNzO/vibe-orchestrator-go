# Differentiated recovery policy

Status: implemented offline and wired into productive contained-abort recovery;
no live campaign or provider call is implied.

`internal/orchestrator/recovery_policy.go` classifies typed failures into ten
recovery classes and maps each to one bounded action with a deterministic
trace:

1. planner schema → bounded targeted schema correction;
2. long output → bounded compact-output retry;
3. compile failure → targeted repair inside expected files;
4. functional test failure → targeted repair with required observed proof;
5. ambiguous review → owner escalation, no automatic replan;
6. oversized task → controlled split replan only within the persisted replan
   budget;
7. scope violation → targeted scope rework inside expected files;
8. infrastructure → bounded retry of the same scope;
9. uncertain provider call → stop/quarantine, never retried or replanned;
10. ambiguous requirements → owner escalation, no automatic replan.

## Productive integration (F2)

- `finishOfflineAbort` classifies contained worker-length aborts through
  `RecoveryDecisionFor`/`ClassifyRecovery` and persists the decision as an
  `execution.recovery_decision` event carrying class, action, constraints and
  trace before choosing rework or block. The existing attempt/retry caps stay
  unchanged; exhausted budget escalates and blocks instead of requeueing.
- Abort bookkeeping remains idempotent: a repeated abort call for the same
  attempt writes no duplicate recovery event and cannot retry twice.
- `RecordRecoveryDecision` exposes the same typed classification and durable
  audit event for any productive caller without executing the action itself.
- Existing equivalent controls remain authoritative: planner stage retries,
  worker-length batching guidance, scope diff rejection, review verdicts,
  provider-unknown stop/quarantine and remediation readiness checks. No budget,
  max-attempt, quarantine or execution-authority setting was relaxed.
