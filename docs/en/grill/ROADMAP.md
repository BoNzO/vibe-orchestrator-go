# Hardening roadmap

M1 has technical acceptance for its documented offline scope; later milestones and hardened release remain pending. Newly introduced D54/D60 M1 targets are not retroactively included in that acceptance and need separate evidence. M0 is a prerequisite feasibility spike, not an additional product feature. Execute sequentially, preserving existing regression gates. No milestone alone authorizes a hardened release.

Current development priority is the active host and isolated guest path. Native-host portability across Linux and Windows is secondary and is not a pre-commit criterion. The pre-commit hook runs the full gate on the developer's current host; separate CI/release checks cover platform builds. The Linux guest isolation and fail-closed security boundary remain required for the hardened execution path. Cross-platform path-rejection tests remain in the gate because they enforce input safety, not native-host support.

| Milestone | Work | Exit evidence |
|---|---|---|
| M0 — feasibility | Disposable Podman/OpenCode/gateway proof of concept; read/write mounts, shared Git metadata protection, registry/network restrictions, termination, protected tests; inventory actual tool mediation (D55) | Real CLI invocation with chosen provider; demonstrable denied host/metadata/credential access and unauthorized network; orphan cleanup; disposable trusted test run; documented mediation limits and owner go/no-go |
| M1 — execution integrity | Canonical ownership, per-run worktrees, private checkpoints, intent/reconciliation, paused manual intervention; derived executable task contract (D54) | Overlap and symlink tests, crash at each protocol stage, repeat recovery, stale-worker refusal, safe restoration and preserved interrupted changes; no task-contract drift |
| M2 — security isolation | Rootless backend, gateway, scoped permissions, pin environment, approved registry access, lifecycle; tool policy boundary (D55) | Denied access tests for agents and gates, no inherited provider secrets, typed mediated-operation rejection, fail-closed unsupported runtime, orphan termination before new writer |
| M3 — verification integrity | Protected criteria/checks, disposable gate copies, manifests, invalidation, outcome ledger; context manifest and task-evidence binding (D53–D54) | Tampering rejected; material manifest changes invalidate evidence; deterministic role context; mandatory inputs survive truncation; final checks fresh; skips not fulfillment; no gate bypass |
| M4 — operational controls | Owner ceilings, failure classification, plan authorization, waiver/exception records, delivery, integration and deletion; failure-aware retry (D56) | Exhaustion and retry accounting, changed-strategy requirement, safe shutdown, owner-only escalation, changed integration reverified, sole-copy deletion guarded |
| M5 — empirical validation | Full regression and live contract suite, eight failure categories, matched real-project benchmark; owner-reviewed improvement loop (D57) | All technical checks and benchmark thresholds met; failure-to-regression proposal traceable; owner records release decision |

## Execution discipline
At each boundary: baseline tests; accepted ADR and conflict amendments; failing regression; implementation; full `make check`; relevant live tests; evidence recorded. Update EN/IT docs, schemas and migration tests together. Preserve backups and rollback paths. M0 failure reopens the affected decisions, never enables an unsandboxed fallback. M5 failure withholds release; simplify measured bottlenecks. No speculative estimates or claim of completion.

## Revision 1.2 milestone refinements (no new stages)

| Stage | Additional work | Additional exit evidence |
|---|---|---|
| M0 | D64 capability inventory; begin D58 oracle design | Versioned real probes, mandatory unknown denied, owner-approved invariants and preregistered canary plan |
| M1 | D60 durable invocation identity | Concurrent duplicate, changed digest, crash before/after dispatch and uncertain outcome tests; no blind replay |
| M2 | D62 immutable config and revocation | Pinned snapshots, authorization/versioning, no raw secret, revocation blocks stale policy |
| M3 | D58/D59 independent oracle and provenance | Protected suite, canary detection, typed evidence, stale/claimed rejection, owner decision distinct |
| M4 | D61 atomic reservation and D63 no-progress stop | Concurrent quota tests, crash/reconcile/unknown usage, selective feedback, no-progress stop and bounded changed strategy |
| M5 | D65 competent baseline and ablations | Original A/C thresholds; independent evaluation and B diagnostic report; controlled ablations and documented limitations |

D58 verification applies from M0, and D60 dispatch implementation must account for reservation interfaces before M4; until reservation is implemented no claim of resource safety. D62 snapshot identity is needed by early operations even if full policy enforcement is delivered at M2. M0/M1 targets added by revision 1.2 require supplemental evidence; they do not retroactively alter the accepted M1 offline scope. No production release at intermediate stages.
