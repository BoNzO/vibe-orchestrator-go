# Differentiated recovery policy

Status: implemented offline; no live campaign or provider call is implied.

`internal/orchestrator/recovery_policy.go` classifies typed failures into
ten recovery classes and maps each to one bounded action with a deterministic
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

Classification uses wrapped sentinel errors, never free-text inspection.
Exhausted attempt or replan budgets escalate instead of bypassing limits;
the oversized-task replan carries explicit split and preservation
constraints and a trace.
