# Harness Engineering addendum — v1.1 (retained in v1.2)

Owner-approved D53–D57. Source inspiration: Mori, *Harness Engineering: How to Build AI Agents That Actually Work*, supplied text dated 2026-09-27 (source metadata as provided, not independently verified). Sections 2–4, 9–13 motivate the refinements; concrete schemas, policies and tests are Vibe design proposals, not quoted author implementations. Some examples in supplied text are missing; none reconstructed as source facts.

| Decision | Specification | ADR | Milestone |
|---|---|---|---|
| D53 Context Manifest | H08 | 0029 | M3 |
| D54 Executable Task Contract | H09 | 0029 | M1, M3 evidence binding |
| D55 Tool Policy Boundary | H10 | 0030 | M0 feasibility, M2 |
| D56 Failure-Aware Retry | H11 | 0031 | M4 |
| D57 Harness Improvement Loop | H12 | 0031 | M5 validation, usable earlier |

Supporting refinements: concise evidence-backed receipt (H06), concrete counterexample-oriented review (H04), context provenance (H08). These refine existing decisions, not additional numbered approvals. No change to benchmark thresholds, agent roles or milestone count. Do not introduce RAG, separate planner, standalone tool gateway, or autonomous policy updates by default. Exact schemas, budgets and recurrence threshold are open implementation choices.

## Minimal illustrative task projection (not a schema)
```yaml
plan_version: approved-version-id
task_id: existing-task-id
requirement_ids: [FR-01]
expected_files: [internal/orchestrator/example.go]
done_when:
  - trusted_check: owner-approved-check-id
  - mandatory_gate: passed
  - supervisor_review: approve_with_requirement_evidence
context_manifest: manifest-id
limits: owner-authorized-effective-limits
```
This is generated from authorized state and cannot be changed by the agent. Actual check IDs and schema must be defined during implementation. The example is not executable or a new source of truth.
