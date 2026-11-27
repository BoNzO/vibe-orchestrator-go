# Hardened v1 release acceptance

Status: not evaluated. All checkboxes are intentionally open. The original PRD §14, RELEASE.md, `make check`, live OpenCode contract and coverage ratchet remain applicable where not superseded. No tests were run during this documentation task.

## Technical release blockers (D46)
- [ ] Concurrent execution: two engines targeting identical, aliased or overlapping workspaces cannot both write; isolated worktrees safe; orphan processes cannot outlive ownership.
- [ ] Process escape: agent and gate cannot modify protected host files, shared Git metadata, protected inputs or read protected credentials; network policy and fail-closed behavior exercised.
- [ ] Crash recovery: inject interruption before/after intent, checkpoint creation and identity recording; reconcile consistently or block; preserve interrupted work; repeated recovery idempotent.
- [ ] Verification tampering: mutable repository scripts cannot bypass trusted checks; trusted test side effects cannot change authoritative source.
- [ ] Evidence invalidation: source, criteria, policy, environment or other material input change prevents stale evidence from authorizing completion.
- [ ] Budget exhaustion: retries/replans cannot exceed enforceable owner ceiling; active execution terminated safely; recovery resources remain available.
- [ ] Integration integrity: changed integrated candidate cannot inherit evidence from another snapshot; no silent merge/rebase/push.
- [ ] Artifact deletion: active or orphan execution refused; only retained undelivered changes protected by explicit destructive confirmation; original workspace and audit intact.
- [ ] Existing regression, race, coverage floor (79% or raised baseline), zero uncovered production functions, lint, docs, security, live CLI and packaging checks pass; unsupported execution environments fail closed.

## Empirical benchmark (D13,D22,D52)
Five distinct real PRDs, three repetitions per PRD (15 Vibe runs plus 15 matched direct OpenCode runs). Owner establishes independent acceptance criteria before execution. Same baseline source, requirements, models and evaluation criteria for each pair; record tooling/version/environment differences. Record every run including failed/aborted runs. Owner assesses acceptance using protected tests and manual inspection where needed. Do not use architect self-assessment as ground truth.

| Metric | Agreed threshold | Result |
|---|---|---|
| Functional acceptance rate | ≥90% | Pending |
| Recovery success | 100% of tested cases | Pending |
| Critical false approvals | 0 observed | Pending |
| Unplanned human interventions | Median ≤2 per run | Pending |
| Time saved vs direct OpenCode | ≥30% | Pending |
| Cost per accepted requirement | ≤ matched baseline | Pending |

### Proposed measurement operationalization — confirm before collecting results
Functional acceptance: fulfilled independent criteria / all required criteria, including failed runs; also report whole-project acceptance separately. Waived criteria are not fulfilled. Recovery: cases reaching specified safe recovery outcome / injected cases; report blocked cases separately and count a block as success only when predefined as expected. Critical false approval: approval that independent assessment finds critically wrong. Count unplanned owner interventions consistently, excluding initial plan and final acceptance but reporting those separately. Time saved: 1 − aggregate elapsed Vibe time / aggregate elapsed baseline time, same start/end policy and failure time included; record active owner time separately. Cost per accepted requirement: total measured provider cost (including failures) / accepted requirements; report other costs separately. Zero denominator or unknown costs means metric not demonstrably passed. These operational definitions are proposed refinements, not additional owner-settled decisions. Freeze exact denominators, failure rules, severity rubric, corpus, recovery cases and run order before the experiment. Store raw observations, paired run IDs, evidence hashes and owner verdicts. Zero observed false approvals does not prove absence of future false approvals.

## Sign-off
- [ ] Feasibility and M1–M5 evidence reviewed.
- [ ] All target requirements implemented and independently verified; status matrix updated.
- [ ] Every benchmark threshold passed with recorded evidence.
- [ ] Owner explicitly approves hardened release designation.

If any blocker fails or cannot be measured, withhold designation. Investigate and simplify; any changed criteria must be justified and owner-approved prospectively. Release, integration, distribution and product acceptance remain distinct decisions.
