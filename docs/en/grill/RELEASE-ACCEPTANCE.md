# Hardened v1 release acceptance

Status: hardened v1 release not evaluated. D46 and D53–D64 acceptance cases have recorded evidence in [M5-D46-D53-D65-EVIDENCE](../M5-D46-D53-D65-EVIDENCE.md); the D65 complete A/B/C benchmark, empirical thresholds and final sign-off checkboxes remain open; the narrower accepted M1 evidence is recorded in [STATUS.md](STATUS.md).

**Evidence inventory 2026-12-19.** [M5-D46-D53-D65-EVIDENCE](../M5-D46-D53-D65-EVIDENCE.md) records proof, outcome and limit per requirement on candidate `7df7bb1`, including clean `make check`, pinned-CLI mock-provider `make check-live`, `make dist` checksums and 8/8 critical canary mutants detected. D46 and D53–D64 cases are closed; D65 benchmark, thresholds and release sign-off remain open.

**Evidence snapshot 2026-12-09 (recorded, not acceptance).** M2 H.1 and F.2 were accepted by the Architect (M2 §21/§22, ADR 0026/0027); M4 delivered ADR 0040–0044 and I98–I102. Live campaigns executed FM-08/09/10-L/12-L, FM-22 and the H.2–H.5 set with the limits declared in each evidence card; M3.5 real-provider baseline PASS within owner caps; the FreeHand pilot was executed with a NO-GO on role switching. RC1 findings AUD-01/02/03/10/11 are closed in this snapshot. **None of this ticks a release checkbox below**: M5 is not demonstrated, the hardened release remains not evaluated, and the owner sign-off in [HARDENED-V1-READINESS](../HARDENED-V1-READINESS.md) covers the evidence set, not release acceptance. The original PRD §14, RELEASE.md, `make check`, live OpenCode contract and coverage ratchet remain applicable where not superseded. Documentation checks validate this merge, not the new runtime requirements.

## Technical release blockers (D46)
- [x] Concurrent execution: two engines targeting identical, aliased or overlapping workspaces cannot both write; isolated worktrees safe; orphan processes cannot outlive ownership.
- [x] Process escape: agent and gate cannot modify protected host files, shared Git metadata, protected inputs or read protected credentials; network policy and fail-closed behavior exercised.
- [x] Crash recovery: inject interruption before/after intent, checkpoint creation and identity recording; reconcile consistently or block; preserve interrupted work; repeated recovery idempotent.
- [x] Verification tampering: mutable repository scripts cannot bypass trusted checks; trusted test side effects cannot change authoritative source.
- [x] Evidence invalidation: source, criteria, policy, environment or other material input change prevents stale evidence from authorizing completion.
- [x] Budget exhaustion: retries/replans cannot exceed enforceable owner ceiling; active execution terminated safely; recovery resources remain available.
- [x] Integration integrity: changed integrated candidate cannot inherit evidence from another snapshot; no silent merge/rebase/push.
- [x] Artifact deletion: active or orphan execution refused; only retained undelivered changes protected by explicit destructive confirmation; original workspace and audit intact.
- [x] Existing regression, race, coverage floor (79% or raised baseline), zero uncovered production functions, lint, docs, security, live CLI and packaging checks pass; unsupported execution environments fail closed.

## Additional acceptance tests (D53–D57)
These concrete test cases for approved decisions are evidenced in [M5-D46-D53-D65-EVIDENCE](../M5-D46-D53-D65-EVIDENCE.md); they are not new numerical benchmark thresholds.

- [x] D53: same material inputs generate same role manifest identity/order; role differences match policy; authorized discovery expands only requested sources; mandatory context survives truncation or execution blocks; changed source/policy/version changes identity; trace distinguishes supplied from observed-read sources; repo text cannot change trusted rules.
- [x] D54: derive contract from approved PlanTask without parallel state; reject missing/mismatched version or altered criteria; reject agent attempts to edit contract or claim completion without actual required evidence; preserve mandatory gate, scope, requirement coverage and typed supervisor approval; material changes go through owner authorization.
- [x] D55: M0 capability inventory reviewed; mediated actions reject unknown operation, invalid arguments, forbidden paths and role violations before effect; bounded timeout and audit outcome; unmediated operations denied by outer enforcement where required; missing isolation fails closed; no secret exposure or permission expansion from model output.
- [x] D56: repeated implementation symptom under equivalent conditions cannot launch unchanged strategy automatically; different exit codes or source hashes alone do not prove novelty; same exit code alone does not establish recurrence; recorded strategy and rationale required; transient infrastructure retries remain bounded with backoff and accounting; integrity failure stops; no unauthorized budget increase or silent budget reduction. Fingerprint collisions/ambiguous classification tested.
- [x] D57: recurring failure produces traceable owner-reviewed proposal with affected invariant and regression case; unapproved change cannot alter trusted policy; approved fix has failing-before/passing-after evidence and full regression; status remains proposed/agreed/implemented/verified distinct. No autonomous harness edits.
- [ ] Receipt is a concise projection of recorded source/evidence/outcomes, not agent claims; unknown/unobserved data explicitly identified; review prompts request concrete disconfirming scenarios without inventing findings.

## Additional acceptance tests (D58–D65)
D58–D64 evidenced 2026-12-19 in [M5-D46-D53-D65-EVIDENCE](../M5-D46-D53-D65-EVIDENCE.md); D65 empirical benchmark remains pending.

- [x] D58: owner-approved immutable invariants; independent verifier context and protected hidden tests; concurrency/property/fault injection suite; all preregistered applicable critical canary mutants detected on disposable copies or INCONCLUSIVE; record manual-only defects, regressions and repeat affected checks. Example mutants: missing lock, missing budget guard, stale evidence, bypassed gate, early ownership release, omitted Git/SQLite reconciliation, accepted claim, unguarded sole-copy deletion. Exact set approved before tests.
- [x] D59: claims cannot pass deterministic blockers; verified results carry check/version/digest and applicable manifest; model verdict issuance distinguished from content truth; human waiver/acceptance recorded separately; legacy/untyped, stale, skipped or errored evidence rejected for mandatory checks.
- [x] D60: simultaneous same logical invocation/digest creates one local claim/dispatch in controlled non-ambiguous test; duplicate in progress and terminal returns recorded status; mismatched digest rejected; crash before/after dispatch, uncertain external outcome and fenced stale worker cannot blindly redispatch; authorized new attempt has new identity; no external exactly-once assertion.
- [x] D61: concurrent reservations cannot overspend deterministic test units; reserve and claim atomic before dispatch; duplicate reconciliation cannot double release/charge; uncertain usage retained conservatively, store unavailable fails closed; owner increases audited; recovery allocation available; estimates/unknowns explicitly labeled.
- [x] D62: same effective config canonical digest; global edits do not silently change active run; material authorized changes produce new identity and invalidate affected evidence; revoked security policy blocks despite pin; raw secret sentinel absent from snapshot/receipt; verify precedence.
- [x] D63: repeated normalized failure without observed progress stops automatic repair; partial measurable improvement can justify bounded changed strategy; identical exit code alone insufficient; changed hash alone insufficient; delta feedback bounded and sanitized; ambiguous contract escalates, transient retry bounded, integrity failure stops; no reset of budget/deadline.
- [x] D64: registry versioned and records capability provenance; unknown/unsupported required capability denied, optional unavailable reported; material changes require re-probe; declared support alone does not establish sandbox enforcement.
- [ ] D65: matched competent B baseline documented, isolated evaluator and arm contexts, hidden-test protection and preregistered protocol; report all A/B/C results and controlled ablations with limitations, no invented thresholds. Original A/C release criteria unchanged.

## Empirical benchmark (D13,D22,D52,D65)
Five distinct real PRDs, three repetitions per PRD (15 Vibe runs plus 15 matched direct OpenCode runs). Owner establishes independent acceptance criteria before execution. Same baseline source, requirements, models and evaluation criteria for each pair; record tooling/version/environment differences. Record every run including failed/aborted runs. Owner assesses acceptance using protected tests and manual inspection where needed. Add a matched OpenCode-with-competent-guardrails B arm for diagnosis: 15 proposed B runs, 45 A/B/C runs total, with no B-vs-C numerical release threshold. Keep the original A/C thresholds unchanged. Preregister and isolate arms, evaluator, hidden tests, budgets and exclusions; report all runs and measurement provenance. Do not use architect self-assessment as ground truth.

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

## Diagnostic ablations (D65)

Compare selective context vs full authorized context, failure-aware vs ordinary bounded retry, optional Reviewer R on/off, replanning on/off and full governance vs competent scripts. Use separately isolated benchmark environments; never disable required production isolation, hard ceilings or protected final acceptance. Preregister comparable budgets, sample size, model/settings, evaluation and run order. Report raw observations including failures, uncertainty and confounders. Do not equate aggregate gain with individual feature effect. Separate evaluator/harness errors from product failures with explicit inclusion/exclusion rules. No new numeric thresholds approved.

## Sign-off
- [ ] Feasibility and M1–M5 evidence reviewed.
- [ ] All target requirements implemented and independently verified; status matrix updated.
- [ ] Every benchmark threshold passed with recorded evidence.
- [ ] Owner explicitly approves hardened release designation.

If any blocker fails or cannot be measured, withhold designation. Investigate and simplify; any changed criteria must be justified and owner-approved prospectively. Release, integration, distribution and product acceptance remain distinct decisions.
