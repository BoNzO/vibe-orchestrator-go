# M5 prerequisite closure matrix

Status: technical closure evidence assembled, 2026-12-17. **Owner recorded a
conditional approval and NO-GO against the prior candidate; a new GO/NO-GO is
pending against this updated candidate; no measured run is authorized.** This
matrix keeps hermetic proof separate from live observations and does not turn a
dry run into a measured result.

## Owner decision history (2026-12-17)

- Corpus PRD P1–P5, the 50-criterion rubric and evaluator Francesco Marconi were
  approved **subject to manifest/signature verification of the protected
  roster**; verification passed (`Good "m5-protected" signature for francesco`,
  all manifest entries OK).
- Environment approval was conditioned on: freezing C configurations for
  P1–P5; recording effective provider defaults or explicitly approving their
  treatment; resolving the OCI evaluator image requirement in the protocol by
  formally adopting the sealed host runner or producing the image; recording
  final digests/decisions before runs. These are addressed in the updated
  candidate: [M5-ARM-CONFIGS](M5-ARM-CONFIGS.md), the provider-default protocol
  amendment and the sealed host-runner protocol amendment.
- The owner recorded **NO-GO** for the 45 measured runs against commit
  `cd322ab791cd686a93e0d078421250871d15f972` and protocol digest
  `9de713cc…`. After these conditions close, the updated commit and digests are
  presented for a **new GO/NO-GO**; no measured run starts in this session.

## Phase and requirement matrix

| Requirement / phase | Evidence | Result / limit |
|---|---|---|
| 1. Feasibility | [M5-FEASIBILITY](M5-FEASIBILITY.md) computed from R2–R9 coordinator timestamps; owner decision 2026-12-17 | Frozen one-hour deadline cannot fit 15 blocks (observed 3h13m–8h18m; median 6h01m). Owner chose a prospective new protocol version with **12-hour deadline**; R2–R9 unchanged. Final GO pending. |
| 2. FR-01 evidence | [M5-FR-01-EVIDENCE-REVIEW](M5-FR-01-EVIDENCE-REVIEW.md); commit `2d41585`; invariant `I148`; `TestReviewPromptsCarryRequirementEvidenceMapping`, `TestReviewPromptScopeIsTheTask` | R9 attempt 1 lacked `FR-01` in `requirement_evidence` because R/X prompts omitted mapped requirement IDs; `CanApproveTask` correctly blocked approval. Prompts fixed and hermetic test passed after red. **Limit:** no live post-fix rerun; R9 remains final dry run. |
| 3. Reproducible source | Commit `2d41585a25d2990597c281efc0c00d1548dec243`; clean clone `~/AIorchestrator/m5-runtime/clean-2d41585`; gate log `clean-2d41585-check.log`; evidence `~/AIorchestrator/m5-dry-run/evidence-runtime-consolidation-2d41585` | Gate green on clean checkout: `GOTOOLCHAIN=go1.27.5 make check`, coverage 79.7% (floor 79%), status clean. Host `vibe` `vcs.revision=2d41585...`, `vcs.modified=false`; guest controller and relay built from the same clean clone. Final docs/protocol commit is re-gated from clean checkout and recorded in local evidence. |
| 4. Corpus | [M5-PRD-CORPUS](../grill/M5-PRD-CORPUS.md), [M5-CORPUS-REGISTER](../grill/M5-CORPUS-REGISTER.md), [M5-BASELINE-LOCK](../grill/M5-BASELINE-LOCK.md) | Five PRDs finalized and **approved by owner 2026-12-17**; all baselines pinned with commit/tree/file hashes and gap tests. Final protocol ratification/GO pending. |
| 4. Evaluator / protected roster | [M5-EVALUATOR-FREEZE](M5-EVALUATOR-FREEZE.md), [M5-EVALUATOR-RUBRIC](../grill/M5-EVALUATOR-RUBRIC.md), sealed `~/AIorchestrator/m5-protected` | Evaluator identity Francesco (approved); rubric 50 binary criteria (approved); manifest `7baffd...` and signature verified (condition passed). All 50 test functions executed against baselines with zero skips; P3/P5 harness defects fixed before re-seal. Final protocol ratification/GO pending. |
| 5. Environment | [M5-ENVIRONMENT](M5-ENVIRONMENT.md), [M5-ARM-CONFIGS](M5-ARM-CONFIGS.md); clean baseline logs `~/AIorchestrator/m5-runtime/phase5-clean-baselines` | Five pinned baseline suites pass offline under frozen `go1.27.5` (`GOPROXY=off`, fresh GOCACHE), clean before/after; OpenCode `1.18.34` digest `7b63...`, image digests, run order, arm-B script and caps recorded. Technical conditions closed: P1–P5 C static configs frozen (`6a03e1...`), provider defaults frozen as provider-default/not independently measured, sealed host-side evaluator runtime adopted in protocol; final owner approval pending. |
| 6. USD accounting and caps | `TestCampaignPerCallAccountingAndCaps`, `TestCampaignGlobalCapAndConcurrency`, `TestCampaignAdmissionGlobalCapAndClosedStatus`, `TestGatewayCampaignGuardReservesAndObserves`, `TestGatewayCampaignGuardRecordsUnknownWhenUsageUnavailable`, `TestRunGuardReservesObservesAndReleasesForFixedRun`, `TestPhaseBExplicitProviderBudgetValidation`, `TestExplicitRealBudgetRequiresFundedWorstCase`, `TestMigration0024OutputCap` | Hermetic tests pin reservation, caps and unknown fail-closed behavior. Live R9: 201 observed/measured calls, 0 unknown, `0.428299 USD` campaign; caps and provider budget respected. |
| 6. Deadline / M5-R4 | `TestCommandDeadlinePolicy`, `TestComposeGuestCommandCarriesCoordinatorDeadline`, `TestGuestMainHonorsSuppliedDeadline`, `TestCampaignDeadlineTransition`, `TestCampaignDeadlineDuringSecondReviewRecordsUnknownAndPreservesCandidate`, `TestM5ArmCPropagatesCoordinatorDeadline` | Hermetic tests pin inherited coordinator deadline, earlier-deadline precedence, interruption during second review, unknown reservation and no false completion. **Live limit:** C never completed; no observation past 15 minutes (R9 ended 13m17s on grounded rework). The new 12-hour deadline is prospective and not live-tested; no R10 is planned. |
| 6. M5-R1 | `TestProductPlanContinuityIsHermetic`, `TestOwnerApprovalLifecycleUnblocksPendingAgenticPlan`, `TestSeedAgenticWithoutFixtureRecordsNoApproval` | Hermetic: plan material/config binding durable, `awaiting_plan_approval` preserved, retry requires owner approval. Not injected live in R2–R9. |
| 6. M5-R2 | `TestGatewayReservationSurvivesRestartAndBlocksReplay`, `TestGatewayRevocationWithPendingRequestKeepsAdmissionBlocked`, `TestCampaignObserveValidationAndCompletePending`, `TestGatewayCampaignGuardRecordsUnknownWhenUsageUnavailable` | Hermetic: durable reservation/unknown accounting, no blind replay, fail-closed containment. Live R3/R5/R8 recorded unknown/reserved explicitly; no fabricated USD. |
| 6. M5-R3 | `TestHermeticPositiveReviewApprovalDeliveryCompletion`, `TestOfflineSchedulerRecoversBookkeepingWithoutReplay`, `TestApprovalCrashChild`, `TestApprovalCommitCrashConsistency`, `TestCompletionCommitCrashConsistency`, `TestDiscoveryDeduplicatesSharedCandidateCheckpointAfterRework` | Hermetic: candidate settled is reused, verification/delivery resume, no false completion. **Live limit:** C delivery never observed; R9 blocked before delivery. |
| 7. Final decision | This matrix plus protocol/freeze/ratification candidate digests | Owner must approve corpus/evaluator/environment and record GO or NO-GO against the exact final code commit and new protocol version. No measured campaign before that record. |

## Explicit live limits (not converted into proof)

- C completion and delivery were not observed live; R9 attempt 2 ended in
  grounded REWORK/blocked.
- C execution beyond 15 minutes was not observed live; R9 C ran 13m17s and did
  not reach the historical timeout boundary.
- M5-R1, M5-R2, M5-R3 and M5-R4 safe outcomes are supported by hermetic tests and
  observed failure/unknown records, not by a full live injection campaign.
- R2–R9 are non-counted dry runs, not measured 45-slot results; no benchmark
  threshold or release criterion is claimed.
- No new live provider call was made for this closure.

## Owner decision required

The owner must now review the feasibility decision, the finalized corpus/rubric,
the sealed evaluator package, the environment manifest and the limits above,
then:

1. approve the corpus, evaluator identity/rubric/protected roster and environment
   (including the remaining model-settings/per-project-config/evaluator-runtime
   confirmation); and
2. record **GO or NO-GO** against the exact final commit and new protocol/freeze
   digests.

Until that record exists, the 45-slot measured campaign remains **NO-GO**.
