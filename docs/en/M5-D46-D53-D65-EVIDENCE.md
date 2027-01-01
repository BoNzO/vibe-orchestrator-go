# M5 release acceptance: D46 and D53–D65 evidence status

Status: evidence recorded 2026-12-19 on candidate commit `7df7bb1`
(`feat(m5): implement D53-D64 acceptance controls and canary oracle`). **Release
remains NO-GO / withheld**: D46 and D53–D64 acceptance cases are closed with
the evidence below, while the D65 complete independently evaluated 45-slot
A/B/C benchmark and the final owner sign-off remain open. No real provider call
was made for this evidence.

Clean-candidate evidence root (outside the repository):
`~/AIorchestrator/m5-release-gates/20261218T235759Z`. Historical R1–R12
campaigns, fixtures, signed verdicts and P1–P5 pinned baselines are unchanged.

## Clean-candidate gates

| Gate | Command / environment | Expected | Observed | Limit |
|---|---|---|---|---|
| Clean checkout gate | fresh clone at `7df7bb1`; `GOTOOLCHAIN=go1.27.5 make check` | green, clean status before/after | GATE GREEN, coverage 80.0% (floor 79%), no unexecuted production functions; empty `clean-status-before.txt` and `clean-status-after.txt`; log `clean-check.log` | Hermetic host gate; no live provider traffic |
| Live CLI contract | fresh clone; `PATH=<m5-live-bin>:$PATH GOTOOLCHAIN=go1.27.5 make check-live` with pinned `opencode 1.18.34` and local mock provider | `tests/live` pass without real provider calls | `ok github.com/BoNzO/vibe-boilerplate-go/tests/live`; `make-check-live.log`, `opencode-version.txt` | Requires pinned CLI; host default `opencode v2.6.0` is outside the tested matrix and its version probe is rejected. The live tier contacts only the local mock provider |
| Distribution | fresh clone; `GOTOOLCHAIN=go1.27.5 make dist` | six pure-Go targets and `SHA256SUMS.txt` | linux/darwin/windows × amd64/arm64 built; six SHA-256 entries in `dist-sha256.txt`; `dist-version.txt` prints `vibe 0.1.0` | Cross-compiled binaries not executed on Linux/Windows in this host rehearsal |
| Issue oracle | clean clone; `scripts/canary-oracle --json`; invariant hashes: EN `857c61c3…`, IT `c9233f15…`; script `a5d56000…` | all eight preregistered critical mutants DETECTED or INCONCLUSIVE | `ok: true`; 8/8 DETECTED on disposable copies; `canary-oracle.json` | Preregistered critical set only; passing tests are evidence of tested behavior, not universal correctness |
| Operational rehearsal | isolated clean fixture root `~/AIorchestrator/m5-ops-rehearsal/20261218T225548Z` | backup/restore, install/upgrade/tamper/rollback, failed backup expected outcomes | all expected outcomes observed; see [M5-EXTERNAL-FIX-REHEARSAL](M5-EXTERNAL-FIX-REHEARSAL.md) | Current host isolated root, not a separate physical clean host; no Podman/provider state touched |

## D46 technical release blockers

| D46 item | Recorded evidence | Outcome | Limit |
|---|---|---|---|
| Concurrent execution | I1, I12, I15, I35, I56, I60, I77, I78, I149, I158; clean gate race suite; `TestAcquireRunLockExclusiveAcrossProcesses`, `TestAcquireRunLockReentrantSameProcess`, and canary mutants `missing_lock`, `early_ownership_release` detected | Closed — single-engine ownership, locks and campaign fixture scope enforced hermetically | No new live multi-engine campaign; historical M5 evidence unchanged |
| Process escape | I10, I23, I35, I41, I43–I48, I51, I59–I61, I64–I68, I75, I92–I94, I97, I111, I112; M2–M4 H.2–H.5 live cards with declared limits | Closed — containment, gateway/relay and denied-isolation boundaries pinned | Live cards have their declared limits; no claim of universal sandbox proof |
| Crash recovery | I5, I8, I12, I20–I22, I24–I29, I31, I33, I36, I38–I40, I49, I55, I56, I60, I71, I72, I79, I80, I116, I126, I127, I145, I146, I150, I156, I160; live recovery R1 4/4 PASS; canary `omitted_reconciliation` detected | Closed on declared recovery criteria | R1 is recovery evidence, not a functional benchmark result |
| Verification tampering | I2, I3, I6, I19, I50–I52, I54, I55, I57, I58, I74, I91, I125, I129, I143, I144, I148, I153, I154, I157; canary `stale_evidence`, `bypassed_gate`, `accepted_claim` detected | Closed hermetically | No complete live release campaign |
| Evidence invalidation | I54, I55, I100, I104, I129, I149, I150, I154, I161, I167; canary `stale_evidence` detected | Closed hermetically | Campaign-wide invalidation behavior is exercised in the D65 campaign only |
| Budget exhaustion | I9, I41, I42, I45, I85, I114, I119, I132–I136, I139, I147, I152, I155, I162; canary `missing_budget_guard` detected; R12 preserved unknown call reservation `0.108134 USD` | Closed hermetically and historical accounting preserved | No complete campaign under the prospective 1 MiB ceiling; over-ceiling remains expected/unknown |
| Integration integrity | I51, I55, I100, I130, I149, I150, I154, I167; clean gate and delivery manifests | Closed hermetically | Integrated final candidate still requires fresh D65 evidence |
| Artifact deletion | I18, I28, I29, I31, I38, I40, I140–I142, I159; canary `unguarded_sole_copy_deletion` detected | Closed hermetically | Destructive confirmation remains an owner procedure |
| Regression, race, coverage, lint, docs, security, live CLI, packaging | clean gate at `7df7bb1` (coverage 80.0%, floor 79%, zero unexecuted production functions), `make check-live` with pinned OpenCode 1.18.34 mock provider, `make dist` six targets + checksums | Closed for this candidate | Linux/Windows binaries cross-compiled only; pinned CLI required |

## D53–D64 additional acceptance tests

| Decision | Recorded proof | Outcome | Limit |
|---|---|---|---|
| D53 Context Manifest | I163; `internal/contextmanifest`; tests `TestContextManifestDeterministicOrderAndIdentity`, `TestContextManifestRolePolicyAndIdentityChanges`, `TestContextManifestMandatorySurvivesTruncationAndBlocksWhenUnfit`, `TestContextManifestDiscoveryReadsAndUntrustedPolicy` | Closed — deterministic role identity/order, requested-only discovery, mandatory never truncated, source/policy/version identity changes, supplied vs observed-read trace, repository policy-override refusal | Hermetic library acceptance; no new live provider run |
| D54 Executable Task Contract | I164; `internal/contracts/task_contract.go`; tests `TestDeriveTaskContractFromApprovedTaskImmutable`, `TestTaskContractOwnerChangeAndEvidenceBinding`; existing I50/I87/I89/I104/I143/I144/I148/I157 | Closed — derived from approved PlanTask/version, mismatch/altered criteria/scope/verification/tamper refused, owner-only material change with new identity, claims/failed/human notes cannot satisfy deterministic conditions | Hermetic; human judgment stays subject to existing approval guards |
| D55 Tool Policy Boundary | M0 feasibility/environment inventory; I41, I43, I46, I47, I51, I59, I88, I93, I94, I108, I111, I112; M2–M4 live H.2–H.5 cards; I168 capability registry | Closed — mediated unknown/invalid/forbidden/role operations refused before effect, bounded timeout/audit, outer isolation enforcement, no secret/permission expansion from model output | Existing live cards' declared limits; no universal interception claim |
| D56 Failure-Aware Retry | I165; `internal/orchestrator/repair.go`; tests `TestFailureRecurrenceFingerprintRules`, `TestAuthorizeRetryFailureAwareAndNoProgress`, `TestAuthorizeRetryBoundsIntegrityAndBudget`, `TestDeltaFeedbackBoundedSanitizedAndConstraintsPreserved`; existing I9/I98/I106/I156/I160/I161 | Closed — normalized redacted fingerprint, hash/exit-code non-novelty, same-exit-only non-recurrence, recorded changed strategy required, bounded transient backoff, integrity stop, no budget/deadline abuse, collision/ambiguity escalation | Hermetic acceptance; replay of R12 failures not run |
| D57 Harness Improvement Loop | I166; `internal/orchestrator/improvement.go`; tests `TestImprovementProposalLifecycleAndAuthority`, `TestImprovementProposalRejectAndValidation` | Closed — traceable proposal with failure refs/hypothesis/invariant/control/regression, distinct statuses, owner-only approval/implementation, failing-before/passing-after and full-regression evidence, no agent self-approval | Lightweight owner process; no autonomous harness editing |
| D58 Independent Correctness Oracle | Owner-approved invariant contract digest (EN `857c61c3…`, IT `c9233f15…`); `scripts/canary-oracle` digest `a5d56000…`; clean run 8/8 critical mutants DETECTED: missing lock, missing budget guard, stale evidence, bypassed gate, early ownership release, omitted reconciliation, accepted claim, unguarded sole-copy deletion; existing concurrency/property/fault-injection suite | Closed with preregistered critical mutant set detected on disposable copies | Passing tests are evidence of tested behavior, not universal correctness; manual-only discoveries still require regression/repeat |
| D59 Evidence Provenance | I2, I24, I50, I52, I55, I57, I100, I101, I105, I141, I144, I148; typed verification manifests and separate owner/task approval paths | Closed hermetically — claims/waivers/human records separate from deterministic verified evidence; legacy/stale/errored/skipped mandatory evidence cannot satisfy guards | Model judgments prove issuance only; independent owner acceptance remains final |
| D60 Idempotent Agent Invocation | I20, I33, I36, I42, I45, I49, I60, I71, I72, I102, I158; live recovery R2/R3 evidence; canary `accepted_claim`, `omitted_reconciliation` detected | Closed on local durable invocation/claim/reconciliation semantics | No external exactly-once assertion; uncertain remote outcomes stay quarantined |
| D61 Budget Reservation and Reconciliation | I9, I42, I45, I119, I132–I135, I139, I147, I152, I155, I162; canary `missing_budget_guard`; R12 unknown reservation `0.108134 USD`; campaign concurrency/cap tests | Closed hermetically and historical accounting preserved | Complete campaign spend remains to be observed under D65; estimates/unknowns stay labeled |
| D62 Immutable Configuration Snapshot | I104, I119, I129, I135, I149, I167; `internal/configsnapshot`; tests `TestConfigSnapshotCanonicalDigestPrecedenceAndSecretSafety`, `TestConfigSnapshotActivePinRevocationAndOwnerChange` | Closed — canonical digest, precedence, active pin under global drift, revocation blocks despite pin, owner material change new identity/invalidation, raw secret refused/absent from receipts | Hermetic acceptance; no dynamic config service introduced |
| D63 No-Progress Repair Stop | I165; `internal/orchestrator/repair.go`; tests `TestFailureRecurrenceFingerprintRules`, `TestAuthorizeRetryFailureAwareAndNoProgress`, `TestAuthorizeRetryBoundsIntegrityAndBudget`, `TestDeltaFeedbackBoundedSanitizedAndConstraintsPreserved` | Closed — normalized recurring failure with no observed progress stops with `REPAIR_NO_PROGRESS`, partial measurable improvement allows bounded changed strategy, hash/exit alone insufficient, delta feedback bounded/sanitized, ambiguity escalates, budget/deadline preserved | Hermetic acceptance; adaptive learning not introduced |
| D64 Execution Capability Registry | I168; `internal/capability`; tests `TestCapabilityRegistryProvenanceAndEvaluate`, `TestCapabilityRegistryReprobeOnMaterialChange`; existing environment/engine allowlists | Closed — versioned keyed registry with status/provenance/version/limitations, required unknown/unsupported fail closed, declared isolation not enforcement, optional disabled/reported, material change re-probes without stale inheritance | Probe evidence comes from recorded tested/observed entries; no automatic runtime claim from declarations |

## D65 and release sign-off (still open)

D65 remains **Pending**: the complete independently evaluated 45-slot A/B/C
campaign, controlled ablations, limitations report and empirical thresholds are
not executed or authorized. R12's 20/60 fulfilled criteria across six evaluated
slots (33.3%, below 90%) remains a partial result only; slots 7–15 remain
pending and unvalued. New benchmark freeze/GO was not prepared by owner
instruction; release remains NO-GO/withheld.
