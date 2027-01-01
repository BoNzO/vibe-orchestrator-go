# M5 hermetic fault-injection matrix (T11)

Last updated: 2026-12-26. Hermetic only: no provider call, no credentials, no
user data. Simulated upstreams are local `httptest` servers; recovery/runtime
tests use fake or fixture transports.

| Boundary / fault | Test(s) | Verified state |
|---|---|---|
| Before send, deterministic no-send proof | `TestInvalidationRefusesCallsAndQuarantineBlocksAdmission`, `TestFaultInjectionCampaignCrashBoundaries` | Any recorded call/unknown/expected or open quarantine refuses original invalidation/replacement; no fabricated send proof; restart preserves state |
| After reservation, before send | `TestFaultInjectionCampaignCrashBoundaries` | Expected call and reservation survive restart, duplicate reservation refused; deadline turns it unknown with reservation; no release/replay/false completion; deadline enforcement idempotent |
| Before headers (explicit 429 quota refusal) | `TestFaultInjectionGatewayQuotaAndMidStreamResetStayUnknown`, `TestGatewayOverLimitResponseLeavesUnknownRequestUncertain` | One upstream send, response 502, gateway request `expected`, campaign call `unknown` with reservation, authorization `uncertain` after revoke, subsequent request denied without second send, quota class diagnostic only |
| Mid-stream reset / truncated SSE | `TestFaultInjectionGatewayQuotaAndMidStreamResetStayUnknown`, `TestGatewayDeadlineBeforeTerminalUsageStaysUnknownNoReplay` | Partial stream retained, no observed usage/cost, call unknown with reservation, revoke uncertain, replay denied and no second send, no completion |
| After terminal + usage | `TestFaultInjectionGatewayTerminalUsageSettlesOnce`, `TestGatewayDeadlineAfterTerminalUsageIsAccounted` | One settlement, observed cost once, reservation cleared, duplicate settlement refused, request cap prevents second send, completion allowed |
| After settlement, before binding | `TestFaultInjectionCampaignCrashBoundaries`, `TestKilledAfterSettlementBeforeBinding` | Observed settlement persists across restart once; duplicate event refused; second completion refused; killed pipeline leaves binding recoverable without double charge |
| Execution-domain journal response loss / disk full | `TestFaultInjectionExecutionDiskFullAndQuarantineRestart`, `TestCampaignObserveWriteFailurePreservesExpectedReservation`, `TestRemoteJournalLostEffectResponseRemainsExpected` | Write failure rolls back observation while expected reservation remains, blocks completion; retry after recovery settles once; lost response never replays |
| Attach failure, active worker | `TestOfflineLauncherAttachFailureWithActiveWorkerQuarantines`, `TestFaultInjectionExecutionDiskFullAndQuarantineRestart` | Active worker opens durable quarantine; restart preserves quarantine and blocks admission/reservations/invalidation globally |
| Attach failure, terminated worker | `TestOfflineLauncher`, `TestM2ReconcileRelayExitedRecovered` | Confirmed-terminated worker is contained/reconciled without inventing effects; uncertain cases remain quarantined |
| Incoherent inventory / journal loss during recovery | `TestQuiesceRequiresEmptyInventory`, `TestRemoteJournalLostPrepareResponseDoesNotReplay`, `TestM2ReconcileRelayRunningQuarantined`, `TestM2ReconcileGrantUncertainStateQuarantined` | Non-empty or mismatched inventory fails closed; uncertain grant/runtime quarantined; no blind replay |
| Historical artifact alteration | `TestProductVerifierVerifyHistoricalUsesAuthorizedRootAndRejectsTamper`, `TestProductVerifierRejectsMissingReplacedOrForeignArtifacts`, `TestProductVerifierCampaignRootArtifactsFailClosed` | Tampered/replaced/foreign historical artifacts fail verification; authorized-root identity remains required |
| Relay/VM cleanup failure | `TestLaunchReadOnlyInvalidStreamRemovesRelay`, `TestPodmanRuntimeRemovesDisposableContainerAndQuarantinesRemovalFailure`, `TestLaunchReadOnlyCompletesWithMockRelay` | Contained failure removes relay; removal failure quarantines verification/runtime; no silent leftover assumed clean |

## Scenario invariants

- Every injected unknown keeps its reservation and blocks admission/completion;
  only authoritative single-use evidence can reconcile it (`ReconcileCall` /
  `ReconcileExecutionCall`).
- No test permits a second upstream send after an uncertain outcome; request
  counts are asserted on the simulated upstream.
- Restart is exercised by closing and reopening the same SQLite path for
  campaign boundaries; idempotent recovery calls are repeated.
- Runtime/attach/inventory/artifact scenarios reuse the existing hermetic
  recovery suite; they are not reimplemented as mocks that would only test
  the mock.
