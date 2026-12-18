# M5 release acceptance: D46 and D53–D65 evidence status

Status: evidence inventory recorded 2026-12-19. **This is not release
acceptance and it does not tick any checkbox in
[RELEASE-ACCEPTANCE](../grill/RELEASE-ACCEPTANCE.md).** It separates invariant
and hermetic evidence already present on the current commit from release
evidence still missing. Every item keeps its open checkbox until the owner
records acceptance against the complete M5 evidence set.

The current commit has `GOTOOLCHAIN=go1.27.5 make check` green with coverage
79.8% (floor 79%) and no unexecuted production functions. `make check-live` and
`make dist` release evidence, a complete 15-slot A/B/C measured campaign and
owner sign-off are not claimed here.

## D46 technical release blockers

Legend: **Hermetic** means pinned by invariants and hermetic tests; **Live**
means a live observation exists in the declared M2–M5 evidence cards; **Open**
means release evidence is still missing.

| D46 item | Current evidence | Assessment |
|---|---|---|
| Concurrent execution | Invariants I1, I12, I15, I35, I56, I60, I77, I78, I149, I158 pin single-engine ownership, locks, authority identity and campaign fixture scope. | Hermetic; no complete multi-engine live release campaign. Open. |
| Process escape | Invariants I10, I23, I35, I41, I43–I48, I51, I59, I60, I61, I64–I68, I75, I92–I94, I97, I111, I112 pin containment, relay/gateway boundaries and denied isolation; M2–M4 H.2–H.5 live cards exist with declared limits. | Hermetic plus declared live cards; release sign-off absent. Open. |
| Crash recovery | Invariants I5, I8, I12, I20–I22, I24–I29, I31, I33, I36, I38–I40, I49, I55, I56, I60, I71, I72, I79, I80, I116, I126, I127, I145, I146, I150, I156, I160 pin durable recovery; live recovery R1 is 4/4 PASS on its declared criteria. | Hermetic plus 4/4 live recovery PASS; not a functional campaign result. Open. |
| Verification tampering | Invariants I2, I3, I6, I19, I50–I52, I54, I55, I57, I58, I74, I91, I125, I129, I143, I144, I148, I153, I154, I157 pin trusted verification, protected tests and candidate scope. | Hermetic; no complete release campaign. Open. |
| Evidence invalidation | Invariants I54, I55, I100, I104, I129, I149, I150, I154, I161 pin immutable classification, bound manifests, plan material and scoped feedback. | Hermetic partial coverage; full cross-item release matrix not demonstrated. Open. |
| Budget exhaustion | Invariants I9, I41, I42, I45, I85, I114, I119, I132–I136, I139, I147, I152, I155, I162 pin reservations, caps, ceilings and unknown accounting. R12 preserved one unknown call reservation (`0.108134 USD`); the prospective 1 MiB arm C ceiling is tested hermetically, with 2 MiB rejected on worst-case budget. | Hermetic and historical accounting evidence; no complete campaign under the prospective ceiling. Open. |
| Integration integrity | Invariants I51, I55, I100, I130, I149, I150, I154 pin candidate verification, delivery manifests, snapshot binding and no implicit integration. | Hermetic; no complete integrated release candidate campaign. Open. |
| Artifact deletion | Invariants I18, I28, I29, I31, I38, I40, I140–I142, I159 pin busy-engine refusal, retained artifacts, verified preservation and bounded confirmation. | Hermetic; no release-wide destructive-operation sign-off. Open. |
| Regression, race, coverage, lint, docs, security, live CLI and packaging | `make check` green on the clean commit (coverage 79.8%, floor 79%, no unexecuted production functions); `check-live` and packaging checks are separate release-tier checks. | Gate green; release-tier `check-live`, `dist` and owner sign-off not claimed here. Open. |

## D53–D57 additional acceptance tests

| Decision | Current evidence | Assessment |
|---|---|---|
| D53 Context Manifest | Invariants I11, I143, I148, I161 pin readable prompt paths, task-scope prompts and bounded review feedback; deterministic versioned role-manifest identity/order is not established by these alone. | Partial; deterministic context-manifest identity, discovery-scope and trace-source evidence missing. Open. |
| D54 Executable Task Contract | Invariants I50, I87, I89, I104, I143, I144, I148, I157 pin owner-versioned criteria, plan source, prompt contract and approval evidence. | Partial; full derived immutable contract and agent-edit refusal evidence not demonstrated as one acceptance case. Open. |
| D55 Tool Policy Boundary | Invariants I41, I43, I46, I47, I51, I59, I88, I93, I94, I108, I111, I112 pin mediated provider routes, allowlisted harnesses, isolation and role boundaries; M0 feasibility and M2 live cards exist. | Partial; complete mediated-action allow/deny matrix and reviewed M0 inventory evidence not closed. Open. |
| D56 Failure-Aware Retry | Invariants I9, I98, I106, I156, I160, I161 pin budget non-reduction, typed failure classification, contained exits and rework feedback. | Partial; explicit strategy/fingerprint recurrence and collision/ambiguity acceptance cases not demonstrated. Open. |
| D57 Harness Improvement Loop | Invariant I98 records typed failure outcomes and I161 improves rework prospectively; workflow rules define proposal practice. | Not demonstrated as an implemented owner-reviewed proposal/status lifecycle with failing-before/passing-after evidence. Open. |

## D58–D65 additional acceptance tests

| Decision | Current evidence | Assessment |
|---|---|---|
| D58 Independent Correctness Oracle | Invariant I105 pins a hermetic pinned evaluation corpus; the sealed protected roster was signature-verified for M5. | Partial; preregistered critical canary-mutant suite and detection/INCONCLUSIVE evidence missing. Open. |
| D59 Evidence Provenance | Invariants I2, I24, I50, I52, I55, I57, I100, I101, I105, I141, I144, I148 pin typed evidence, manifests, claims not authorizing transitions and human decisions kept separate. | Partial; full legacy/untyped/stale/skipped/errored rejection matrix as a release acceptance case not closed. Open. |
| D60 Idempotent Agent Invocation | Invariants I20, I33, I36, I42, I45, I49, I60, I71, I72, I102, I158 pin durable invocation identity, atomic claims, uncertain outcomes and no blind replay; live recovery R2/R3 evidence exists. | Partial; controlled concurrent duplicate and full crash-before/after-dispatch acceptance matrix not closed for release. Open. |
| D61 Budget Reservation and Reconciliation | Invariants I9, I42, I45, I119, I132–I135, I139, I147, I152, I155, I162 pin atomic reservation, conservative unknown retention, durable caps and store fail-closed behavior. | Hermetic plus historical R12 unknown-reservation evidence; complete concurrent acceptance and owner-audit case not closed. Open. |
| D62 Immutable Configuration Snapshot | Invariants I104, I119, I129, I135, I149 pin config fingerprint, persisted caps, plan-material binding and campaign fixture identity. | Partial; canonical effective-config digest, revocation precedence and raw-secret sentinel acceptance evidence not demonstrated as one case. Open. |
| D63 No-Progress Repair Stop | Invariants I98, I156, I160, I161 pin failure classification, contained failures and bounded review feedback. | Not demonstrated; explicit no-progress stop with normalized-recurrence/partial-improvement cases and budget/deadline preservation is still pending. Open. |
| D64 Execution Capability Registry | M0 feasibility/environment manifests and the pinned OpenCode/engine allowlists provide declared environment evidence. | Not demonstrated as a versioned runtime capability registry with provenance, re-probe on material change and required/optional unknown semantics. Open. |
| D65 Competent Baseline Benchmark | Protocol/config/freeze documents define the matched B arm and isolation; R12 evaluated only six executed C slots and preserved unknown/pending state. | Not demonstrated; complete independently evaluated 45-slot A/B/C campaign, reported limitations and controlled ablations are missing. Open. |

## Empirical benchmark and release sign-off

The empirical benchmark thresholds remain **Pending**: functional acceptance
rate, recovery success, critical false approvals, unplanned human interventions,
time saved and cost per accepted requirement have no complete campaign result.
R12's 20/60 fulfilled criteria across six evaluated slots (33.3%, below the 90%
threshold) is a partial result only; slots 7–15 remain pending and unvalued.

The four sign-off checkboxes remain open. No item in this inventory authorizes a
new campaign, changes historical R1–R12 evidence, or changes the release
NO-GO/withheld status. Complete acceptance requires an owner decision on frozen
protocol/evaluator/environment/commit, a new explicit GO, the full independent
campaign, and owner sign-off.
