# Hardening design decisions — revision 1.2

Owner-approved direction for v1 hardening: D01–D52 from the 2026-11-24 interview, plus D53–D65 from the supplied v1.2 design. These decisions are target contracts, not claims that the current implementation meets them. The accepted M1 scope and later progress are recorded in [STATUS.md](STATUS.md). See [HARDENING-SPEC.md](HARDENING-SPEC.md) and [CONTRACT-CONFLICTS.md](CONTRACT-CONFLICTS.md) for target-contract changes.

1. Personal-first; reusable platform later.
2. Task approval, run completion and product acceptance are distinct.
3. Threat model: unreliable agents, including accidental permission violations.
4. Exclusive workspace write ownership during execution.
5. Correctness, then resource efficiency, then autonomy.
6. Real-project acceptance benchmarks; freeze features, not architectural assumptions.
7. Canonical roots; reject overlapping roots; allow isolated Git worktrees.
8. Release ownership only after execution environments stop (see D37); reconcile before resume; invalidate stale evidence.
9. Linux-first OS or container isolation.
10. Owner-approved acceptance criteria and protected independent acceptance tests.
11. Distinguish fulfilled, waived and unfulfilled requirements.
12. Dynamic execution allocation subordinate to owner ceiling.
13. Five projects, three repetitions each, matched direct OpenCode baseline; >=90% functional acceptance, 100% tested recovery, >=30% time saved, zero observed critical false approvals, median <=2 unplanned interventions, cost per accepted requirement no greater than baseline.
14. Immutable historical approvals; current evidence required for completion.
15. Checkpoint before attempts; preserve interrupted changes; restore verified state or block.
16. Git required for execution, initially clean worktree, isolated per-run worktrees.
17. Owner authorizes versioned criteria changes; revalidate affected evidence.
18. Immutable PRD; material scope changes create linked successor runs.
19. Deny-by-default isolation for agents and gates.
20. Multiple independent resource ceilings; only owner may increase.
21. Explicit waivers and documented exceptions, never fabricated successful verification.
22. Owner-led independent benchmark acceptance, identical criteria for both workflows.
23. SQLite owns orchestration state; Git owns source versions; reconcile inconsistencies before execution.
24. Private Git checkpoint refs; explicit merge/push authorization.
25. Candidate changes; no silent merge/rebase; verify integrated results.
26. Conservative evidence invalidation; full mandatory final verification.
27. Initial plan approval and material change authorization; bounded automatic replanning.
28. Optional Reviewer R; configurable model diversity; prioritize independent evidence.
29. Fail closed without isolation; non-execution operations may remain cross-platform.
30. Reproducible delivery packages; partial packages for incomplete runs.
31. Explicit v1 hardening milestone; safety and correctness release blockers; defer new features.
32. One rootless container backend for v1; defer additional backends.
33. Trusted external provider gateway; limited provider compatibility accepted.
34. Approved registries inside sandbox; explicit authorization for other destinations; pin environments and dependencies.
35. Separate mutable project checks from protected owner-controlled verification policies.
36. Durable intents, deterministic checkpoint identities and idempotent reconciliation.
37. Release ownership only after execution environments stop; reconcile orphaned processes before permitting another writer. This refines decision 8.
38. Protect undelivered changes; explicit destructive confirmation; preserve audit history and original working files.
39. Sequential milestones: execution integrity, security isolation, verification integrity, operational controls, empirical validation. Regression and acceptance criteria at each boundary; no production release until all pass.

40. Rootless Podman as initial target, conditional on feasibility testing.
41. Separate infrastructure, implementation and integrity failures; bounded safe retries subject to owner budgets.
42. Authorized project dependencies permitted; owner approval for trusted infrastructure changes; record environment identity.
43. Bind verification to a versioned manifest of all material inputs; invalidate stale evidence.
44. Permit owner modifications while safely paused; record, reconcile, checkpoint and revalidate.
45. Bounded shutdown followed by forced termination; preserve interrupted changes and reserve recovery resources.
46. Release blockers: concurrent execution, process escape, crash recovery, verification tampering, evidence invalidation, budget exhaustion, integration integrity and artifact deletion tests.
47. Minimal local deployment; no distributed infrastructure or unnecessary services.

48. Orchestrator exclusively controls Git metadata, checkpoint references and integration operations.
49. Trusted verification runs against disposable source copies with isolated temporary storage.
50. Initial feasibility milestone required; reopen affected decisions if mandatory guarantees cannot be achieved.
51. Version hardening specification, explicitly supersede conflicting contracts; distinguish agreed, implemented and verified.
52. Withhold hardened release if benchmarks fail; investigate and simplify rather than retrospectively lowering thresholds.

53. **D53** — Context Manifest: selective, deterministic, role-specific context with progressive disclosure.
54. **D54** — Executable Task Contract: derive from existing plan; verifiable completion conditions not modifiable by agents.
55. **D55** — Tool Policy Boundary: authorize operations independently of model, within Execution Boundary, conditional on feasibility.
56. **D56** — Failure-Aware Retry: identify recurring errors and require a different corrective strategy for repeated implementation failures.
57. **D57** — Harness Improvement Loop: turn recurring failures into owner-authorized improvement proposals, deterministic checks and regression tests.

58. **D58** — Independent Correctness Oracle: Owner-approved invariants, independent suite, property testing, fault injection and critical canary mutants to validate the checks.
59. **D59** — Evidence Provenance: Distinguish verified evidence, claimed assertions and human decisions; claims cannot satisfy mandatory deterministic checks.
60. **D60** — Idempotent Agent Invocation: Durable operation identity, atomic deduplication and reconciliation of uncertain outcomes without promising external exactly-once execution.
61. **D61** — Budget Reservation and Reconciliation: Atomically reserve resources before dispatch, reconcile consumption and conservatively handle uncertain reservations.
62. **D62** — Immutable Configuration Snapshot: Versioned identity of effective configuration, policies, agent profiles and execution environment.
63. **D63** — No-Progress Repair Stop: Selective Delta Feedback and stop automatic retries when recurring errors show no observable progress.
64. **D64** — Execution Capability Registry: Minimal inventory of actual OpenCode, gateway and sandbox capabilities with provenance and explicit unknown state.
65. **D65** — Competent Baseline Benchmark: Diagnostic comparison with OpenCode plus competent guardrails, independent evaluator, isolated experiments and ablation testing.
