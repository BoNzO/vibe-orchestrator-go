# Hardened Scheduler E2E

**AUTOMATED HARDENED SCHEDULER E2E: PASS**

One command drives the real `orchestrator.Loop` from an approved hardened plan to
`run.completed`, with the real offline execution pipeline (durable intent,
checkpoint, candidate import, result settlement), real SQLite/Git, protected
verification, reviewer transition, task approval, fresh run-scope manifest and
completion. Only the external runtime/provider boundaries are synthetic; no live
Podman/VM, no provider, no operational data.

## Exact reproduction

```
cd <REPO_ROOT>
go test -count=1 -v -run '^TestHardenedSchedulerE2E$' ./internal/orchestrator/
```

Observed: `--- PASS: TestHardenedSchedulerE2E`.

## Scheduler call path

`orchestrator.Loop` → `loopStep` → `executeOfflineTask` →
`offline.Pipeline.Execute` (real intent/checkpoint/launcher/import/settlement) →
`finishOfflineTask` (task `verifying`) → `offlineSchedulerReview` →
`verifyHardenedTask` (admission, runner, manifest, attestation, gate results) →
`reviewStep` (`RunTaskReviews` → `ApplyTaskApproval`) → no eligible task →
`finishOrBlock` → `verifyHardenedRunScope` → `ApplyRunCompletion`.

Legacy offline runs still stop at `stopOfflineReview`; hardened-only branch.

## Durable trace from the run

- run `run-h`, status `completed`
- task `planned.Order[0]`, status `approved`
- baseline `bd657a5f967b71c99a0a1f326c32ac87a8a05605`
- candidate `367246e62beac1fa891fd676f14609d1c5712f86` (created by the trusted
  `workspace.ImportCandidate` inside the real pipeline, not by the test)
- run-scope manifest `vman_dbzedn195jp852t37ndg`, hash
  `eb6666924ba9a0cc1c4065613834b5197aefcb2bbfc1f61c3c54c806de1bc9c8`
- authoritative checkout HEAD unchanged and `git status --porcelain` empty
- candidate's committed `scripts/check` remains the developer's weakened copy; the
  trusted protected copy is restored only in the disposable verification copy

## What the test actually creates

- one hardened run via `PlanRequest.Hardened` + deterministic owner-approved plan
  (`CreateHardenedRun` in the planner path), one task, one mandatory criterion;
- real `offline.New` pipeline with a synthetic launcher that writes the developer
  files into the disposable staging copy; the real pipeline creates the durable
  intent, checkpoint, candidate and settlement;
- real `workspace.ImportCandidate` commit, real `execution_results` binding;
- real protected verification runner over a `git archive` disposable copy with a
  `verification.FakeRuntime` (synthetic external check boundary only);
- real gateway with a deterministic synthetic upstream: authorized request, `200`
  response, usage accounting, revocation; no external network;
- reviewer response through the existing `queueStub`/`RunTaskReviews` boundary;
- no pre-created succeeded attempt, gate, review, candidate, manifest or settlement.

## Negative coverage

- Developer/launcher failure: existing `schedulerPipeline.fail` scheduler test keeps
  the task running and never approves.
- Admission denied / conflicting ownership / stale generation: authority suite
  (`TestGuestBindingAndStaleGeneration`, `TestFenceRevocationFailureRetriesToSettled`).
- Incomplete/fabricated reconciliation: `TestFenceTerminationRecoveryAndReopen`.
- Red protected verification: `TestTaskApprovalRequiresVerificationManifest`.
- Stale manifest: `TestRunCompletionRequiresApplicableVerification`.
- No host fallback for hardened: completion in this test succeeds with the empty
  legacy `FinalGate`; `TestHardenedCompletionNeverRunsLegacyHostGate`.
- No unauthorized completion: `CheckRunCompletionTx` tests and stale-manifest case.
- No second writer: canonical authority single-create and exclusive intent/result
  lifecycle.

## Quality

`make check` → **GATE GREEN**, coverage **79.0%** (floor 79), zero unexecuted
production functions, all existing invariants. Full output archived at
`/tmp/hardened-scheduler-check2.log`.

## Remaining live-validation dependencies

- Real cross-VM SSH transport and live libkrun observer are still not demonstrated.
- Real rootless Podman verification runtime and hostile-worker isolation remain live.
- Production admission and historical journal reconciliation remain closed.
- The synthetic gateway request is local/deterministic; no real provider call.

M2 acceptance NOT GRANTED. Live gate execution NOT DEMONSTRATED. M3 full acceptance
PENDING LIVE VALIDATION.
