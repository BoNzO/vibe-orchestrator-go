# Invariants (v1 contract)

Every invariant below is enforced in code **and** pinned by at least one
test that fails loudly when it breaks. A change that violates one is a
bug, not a tradeoff. If behaviour must change, the invariant is
renegotiated explicitly (ADR) before the code changes.

`make check` runs the full suite; the test names are the contract.

| ID | Category | Invariant | Enforced by (code) | Pinned by (test) |
|---|---|---|---|---|
| I1 | state | At most one engine works a run: `run`, `plan`, `replan` and `recover` are mutually exclusive per run, re-entrant only inside one process. | `orchestrator/runlock.go` | `TestAcquireRunLockReentrantSameProcess`, `TestAcquireRunLockExclusiveAcrossProcesses` |
| I2 | authz | No task is approved without a green gate, an `APPROVE` verdict from the supervisor and evidence for every mapped requirement; a task with a pending skip decision is never scheduled. | `orchestrator/approval.go` (`CanApproveTask`), `orchestrator/transitions.go` (`ApplyTaskApproval`) | `TestCanApproveTask`, `TestApplyTaskApprovalRequiresSupervisorEvidence`, `TestApplyTaskApprovalEndToEnd`, `TestApplyTaskApprovalRejects`, `TestLoopDefersTaskWithPendingSkip` |
| I3 | gate | The worktree diff is a subset of `expected_files`, contains no reserved or escaping path, and is non-empty when expected files are declared. | `gates/diff.go` (`ValidateDiff`) | `TestValidateDiff`, `TestValidateDiffRequiresRealChange`, `TestCollectChangesReportsRenameBothSides` |
| I4 | secrets | No secret reaches an event, a log line or a gate excerpt: keys and values are redacted through both the regex and the reflection path. | `logging/logging.go` (`Redact`, `RedactValue`) | `TestRedactSecrets`, `TestRedactValueNested`, `TestRedactValueTyped`, `TestRedactAuthorizationCode`, `TestRedactValueNestedTypedStrings`, `TestRedactValueArrayKeepsType`, `TestRedactValueNilAndZero` |
| I5 | recovery | A crash in any state is recoverable with the CLI: `running` attempts become `unknown`, clean runs park, interrupted planning resets. | `orchestrator/engine.go` (`RecoverRun`) | `TestRecoverRunMarksUnknown`, `TestRecoverRunStaleRunningStates`, `TestRecoverRunPreservesNewerLease`, `TestRecoverParksCleanRunAsPaused`, `TestRecoverPlanningRunWithoutVersionsResetsCreated`, `TestRecoverPlanningRunWithVersionsBlocks`, `TestLoopBlocksReplanWithoutPRDSnapshot`, `TestMigrateRefusesNewerDatabase` |
| I6 | gate | `completed` is unreachable without every active-plan task approved/skipped and a green final gate; task and final gates execute `scripts/check` without arguments, including the race detector. | `orchestrator/status.go` (`CompleteRunTransition`), `orchestrator/transitions.go` (`ApplyRunCompletion`), `gates/gates.go` (`ValidateMandatoryGateCommand`), `contracts/config.go` (`hasScriptsCheck`) | `TestCompleteRunTransitionGuarded`, `TestApplyRunCompletion`, `TestLoopBlocksWhenFinalGateFails`, `TestValidateMandatoryGateCommand`, `TestLoadConfigRejects` |
| I7 | coverage | Every PRD requirement ID is covered by the plan or the run is refused; mixed ID schemes are refused before any agent runs. | `contracts/prd.go`, `contracts/validate.go` (`CheckCoverage`), `orchestrator/planner.go` | `TestCheckCoverage`, `TestPlanRunRequiresRequirementIDs`, `TestPlanRunRejectsMixedIDScheme`, `TestFindStrayRequirementIDs`, `TestExtractIgnoresTechnicalTokens` |
| I8 | recovery | Recovery is idempotent: running it twice changes nothing and never adds attempts. | `orchestrator/engine.go` (`RecoverRun`) | `TestRecoverRunIdempotent` |
| I9 | budget | Budgets only grow and never block completion bookkeeping: the run-level attempt cap is raised by replans, never lowered, and completion is never gated by it. | `storage/budget.go` (`BumpAttemptCap`), `orchestrator/engine.go` (`CheckRunBudget`) | `TestBumpAttemptCap`, `TestRequestReplanRaisesAttemptCap`, `TestBudgetEnforceAndRecord`, `TestLoopEnforcesAttemptBudget`, `TestApplyTaskTransitionRejectsCountRegression` |
| I10 | isolation | Nothing is written outside the workspace, and no path escapes or touches reserved directories. | `fsx/fsx.go` (`Contain`, `RunDir`), `contracts/paths.go` | `TestContainAllowsInside`, `TestContainRejectsTraversal`, `TestRunDir*`, `TestValidateWorkspacePath`, `TestValidateWorkspacePathWindows`, `TestPlanRejectsEscapingRunID` |
| I11 | isolation | Every absolute path handed to the agent (prompts, schemas, PRD snapshots) must exist and be readable; prompts never point at files the agent cannot open. | `orchestrator/planner.go`, `orchestrator/reviewer.go`, `orchestrator/developer.go` (prompt builders), `opencode/prompt.go` (`WritePromptFile`), `contracts/schema.go` (`MaterializeSchemas`) | `TestPromptAbsolutePathsResolve` |
| I12 | recovery | Recovery runs under the run lock: it refuses a live engine, holds the lock for the whole operation, and releases it when done. | `orchestrator/engine.go` (`RecoverRun`), `orchestrator/runlock.go` | `TestRecoverRunAcquiresAndReleasesLock`, `TestAcquireRunLockExclusiveAcrossProcesses`, `TestRecoverRunMarksUnknown` |
| I13 | recovery | Resume never re-runs a recorded review: a verifying task reuses the persisted per-attempt reviews of each reviewer, and only missing reviewers spawn. | `orchestrator/reviewer.go` (`RunTaskReviews`) | `TestRunTaskReviewsReusesPersistedReviews`, `TestRunTaskReviewsReusesPersistedRework`, `TestRunTaskReviewsOnlyRunsMissingSupervisor` |
| I14 | isolation | `prd check` is read-only and model-free by default: it validates requirement IDs without writing to the workspace and without invoking any model; only an explicit `--suggest` spends one architect call, executed in a temp dir outside the workspace. | `cli/prdcheck.go` (`cmdPRDCheck`) | `TestPRDCheckRejects`, `TestPRDCheckSuggest`, `TestPRDCheckSuggestSkippedWhenValid` |
| I15 | state | The dashboard starts at most one engine loop per run: a second start while one is active is rejected, and `vibe serve` cancels and drains every loop before returning, even when its listener closes unexpectedly, so the state database remains open until workers finish. | `web/runloop.go` (`loopManager`), `web/server.go` (`Serve`) | `TestLoopManagerStartsOnce`, `TestLoopManagerDrainsOnStop`, `TestHandleStartRunRejectsSecondStart`, `TestServeDrainsLoopWhenListenerCloses` |
| I16 | isolation | PRD conversion never overwrites its input and never writes a PRD that fails the ID rule; the model call runs in a temp dir outside the workspace. | `orchestrator/prdconvert.go` (`ConvertPRD`), `cli/prdconvert.go` (`cmdPRDConvert`) | `TestPRDConvertRefusesInvalid`, `TestPRDConvertNeverOverwritesInput` |
| I17 | recovery | A crashing PRD conversion becomes a failed job, never a severed HTTP connection or a silent death: the background worker recovers panics with a stack, the job stays queryable, and the server logs HTTP failures to stderr. | `web/prdconvert.go` (`runConvertJob`), `web/server.go` (`Serve`) | `TestConvertJobPanicBecomesFailed` |
| I18 | state | A run is never deleted while an engine works it (dashboard loop or held run lock), and deletion removes only the run row and `.vibe/runs/<id>`, never the worktree; the append-only event log survives. | `orchestrator/rundelete.go` (`DeleteRun`), `web/api.go` (`handleDeleteRun`) | `TestDeleteRunRefusesBusyEngine`, `TestDeleteRunRemovesRowAndArtifacts`, `TestHandleDeleteRunRejectsActiveLoop` |
| I19 | gate | The local mandatory gate rejects a coverage floor lowered against the current commit, while CI rejects a committed decrease against its base revision. | `scripts/check`, `scripts/coverage-ratchet` | `TestCoverageRatchet`, `TestCheckRejectsLoweredCoverageFloor` |

## Coverage ratchet

`make check` also enforces, on the same instrumented `-race` run:

- total statement coverage **>= 79%** (floor; raise it when the number
  improves, never lower it to make a change pass);
- **no production function at 0%** — an unexecuted function is an
  invariant nobody is checking.

## How to use this list

- A review finding is **actionable** only if it names the invariant it
  violates and the test that should catch it. Anything else is a
  preference, and preferences do not reopen a closed round.
- Adding an invariant requires a failing test first, then the code.
- Removing an invariant requires an ADR that says so.
