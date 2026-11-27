# ADR 0026 — Remote Runtime Uncertainty and Fencing

**Status:** Accepted

**Related decisions:** D5, D8, D29, D36, D37, D40, D45, D47, D50.

## Context

A remote Podman operation may continue after the local client times out, disconnects, or terminates.

A successful inventory request, including an empty inventory, does not independently establish that previously submitted mutating operations have completed.

## Decision

1. Persist the expected external effect before submitting any mutating runtime operation.

2. Treat an ambiguous remote operation outcome as an integrity incident.

3. Persistently quarantine the affected execution domain.

4. Deny all new execution admissions in the quarantined domain, including after controller restart.

5. Never automatically replay an operation whose outcome remains uncertain.

6. Do not accept elapsed time, repeated empty inventories, arbitrary evidence strings, or owner confirmation alone as proof of runtime quiescence.

7. Resolve quarantine only through a trusted procedure that independently establishes that previous runtime operations cannot produce additional writers, verifies runtime quiescence, reconciles retained effects, and records durable evidence.

8. If no verified fencing mechanism exists, quarantine remains unresolved indefinitely. Fail-closed behavior is mandatory.

9. Preserve all interrupted changes, checkpoints, output, and audit history. Destructive recovery actions require explicit owner authorization.

10. M1 may demonstrate safe containment of ambiguous remote operations without providing automatic recovery for those operations. This does not waive any eventual release acceptance requirement.

## Consequences

Availability may be reduced after ambiguous remote failures.

No additional distributed infrastructure is mandated for M1.

Normal offline executions and recoverable crash scenarios must continue to satisfy their original acceptance criteria.

Runtime fencing feasibility remains a tracked release blocker wherever mandatory recovery or acceptance requirements cannot be demonstrated.

No weakened isolation, automatic quarantine clearing, or host execution fallback is permitted.
