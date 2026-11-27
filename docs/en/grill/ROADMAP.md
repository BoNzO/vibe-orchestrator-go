# Hardening roadmap

All milestones pending. M0 is a prerequisite feasibility spike, not an additional product feature. Execute sequentially, preserving existing regression gates. No milestone alone authorizes a hardened release.

| Milestone | Work | Exit evidence |
|---|---|---|
| M0 — feasibility | Disposable Podman/OpenCode/gateway proof of concept; read/write mounts, shared Git metadata protection, registry/network restrictions, termination, protected tests | Real CLI invocation with chosen provider; demonstrable denied host/metadata/credential access and unauthorized network; orphan cleanup; disposable trusted test run; documented limits and owner go/no-go |
| M1 — execution integrity | Canonical ownership, per-run worktrees, private checkpoints, intent/reconciliation, paused manual intervention | Overlap and symlink tests, crash at each protocol stage, repeat recovery, stale-worker refusal, safe restoration and preserved interrupted changes |
| M2 — security isolation | Rootless backend, gateway, scoped permissions, pin environment, approved registry access, lifecycle | Denied access tests for agents and gates, no inherited provider secrets, fail-closed unsupported runtime, orphan termination before new writer |
| M3 — verification integrity | Protected criteria/checks, disposable gate copies, manifests, invalidation, outcome ledger | Tampering rejected; material manifest changes invalidate evidence; final checks fresh; skips not fulfillment; no gate bypass |
| M4 — operational controls | Owner ceilings, failure classification, plan authorization, waiver/exception records, delivery, integration and deletion | Exhaustion and retry accounting, safe shutdown, owner-only escalation, changed integration reverified, sole-copy deletion guarded |
| M5 — empirical validation | Full regression and live contract suite, eight failure categories, matched real-project benchmark | All technical checks and benchmark thresholds met; owner records release decision |

## Execution discipline
At each boundary: baseline tests; accepted ADR and conflict amendments; failing regression; implementation; full `make check`; relevant live tests; evidence recorded. Update EN/IT docs, schemas and migration tests together. Preserve backups and rollback paths. M0 failure reopens the affected decisions, never enables an unsandboxed fallback. M5 failure withholds release; simplify measured bottlenecks. No speculative estimates or claim of completion.
