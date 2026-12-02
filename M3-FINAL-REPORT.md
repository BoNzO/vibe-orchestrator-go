# M3 Verification Integrity — final report

**Date:** 2026-12-01
**Scope:** the hermetic/local perimeter explicitly authorised by the owner (Option 1).

**Status statements (binding):**

- **M2 acceptance: NOT GRANTED.** M2 remains NO-GO for unrestricted traffic.
- **Live gate execution: NOT DEMONSTRATED.** No live disposable verification ran.
- **M3 full acceptance: PENDING LIVE VALIDATION.** The green gate below proves the
  hermetic perimeter, not live verification.

No provider call, live execution, domain reset, journal/registry change, operational
database change, commit, merge, push or deploy was performed. The three historical
journals remain untouched and contained; ADR 0026 remains fully applicable.

## 1. Outcome classes

### IMPLEMENTED AND HERMETICALLY VERIFIED

- **A — Verification authority.** Owner-only, immutable, versioned acceptance
  criteria and trusted policy; material criteria changes require a non-empty owner
  authorization; every change is recorded in `verification_decisions`. Agents cannot
  create or lower criteria/policy.
- **B — Isolated verification runner (contracts + fake boundary).** Candidate is
  extracted with `git archive` into a disposable directory; owner-protected tests are
  restored over any agent-modified version; checks run through a `Runtime` interface;
  the authoritative workspace tree is hashed before and after; a mandatory admission
  gate (`AdmitDomain`) checks the real persisted quarantine; nil runtime or nil
  admission fails closed; no host fallback exists.
- **C — Manifest and evidence.** Canonical manifest binds candidate/baseline,
  criteria version+hash, policy version+hash, protected-tests hash, runtime identity,
  dependency identity, results, provenance and evidence hash. Evidence validity
  (hash) and applicability (current identities) are separate. Material changes
  invalidate conservatively with an explicit reason.
- **D — Lifecycle integration.** When a trusted policy exists, `ApplyTaskApproval`
  requires a passing, applicable, fresh manifest bound to the attempt; a red
  mandatory check cannot be approved even with an APPROVE reviewer verdict.
  `ApplyRunCompletion` requires applicable manifests for every approved active-plan
  task, and the final gate is still executed fresh every time. Skipped tasks remain
  allowed by the lifecycle but are not fulfillment.
- **Hermetic closure (P0).** Explicit immutable `runs.hardened` (migration 0014);
  admitted verification records (`verification_admissions`) as the trusted source of
  material identities; full applicability (no empty-field wildcards); authoritative
  manifest publication (result set and command hashes validated, status consistent,
  timestamp forced, admission consumed atomically); verification checks inside the
  approval/completion transaction; fresh run-scope manifest for the integrated
  candidate; owner-side `vibe verify` CLI; real child-process crash seams.
- **E — Mission Control V2 read-only integration.** `GET /changes` returns a bounded
  diff restricted to run-bound commits and authorized safe paths. Evidence exposes
  verification result, manifest hash, applicability, invalidation reason and
  fulfilled/unfulfilled/waived sets. Timeline has provenance filters. `/v2` keeps its
  layout/CSS/navigation, vanilla stack and existing SSE/API; no write path was added.

### LIVE EXECUTION NOT DEMONSTRATED

- Real Podman verification of a disposable candidate, real gate exit codes and real
  runtime identity. The shipped `Runtime` is the synthetic fake only.
- Crash during an in-flight check execution (the runtime boundary) and during a
  real Podman run. Publication, approval and completion seams are covered by real
  child-process kills; the in-runtime window is not.
- The full M2 hostile matrix and ADR 0026 remote fencing, which gate live verification
  availability.

### BLOCKED BY M2

- Any live verification admission in the current account: three historical journals
  remain `unresolved`, so `AdmitDomain` refuses. No reset, new account/home or bypass
  was created.
- Real isolated execution runner integration with Podman: the M2 boundary is not
  reopened and no host fallback was added.

### NOT IMPLEMENTED

- Automatic invocation of verification inside a normal agentic `vibe run`; the
  owner-side `vibe verify` commands exist, but no agentic path selects a runtime or
  creates criteria/policy implicitly.
- Owner product acceptance as a recorded state (out of M3 scope; task approval, run
  completion and verification are already distinct).
- Dashboard access to account-level continuity through a trusted path. It shows
  `not verifiable here` instead of inventing a privileged read.
- Evidence-store manifest integration (still reported unavailable; no privileged
  filesystem access from the web process).
- M4/M5 items: owner ceilings, delivery/integration, benchmark.

## 2. H04 / ADR 0022 evidence matrix

| Requirement | Implementation | Test evidence | Status |
|---|---|---|---|
| Owner-controlled versioned acceptance criteria | `verification_criteria`; `SaveCriteria` owner-only; first version or explicit authorization | `TestCriteriaOwnerAuthorizationAndHistory` | Implemented + hermetic |
| Trusted verification policy | `verification_policies`; validated checks, no shells, caps, coverage of mandatory criteria | `TestCriteriaOwnerAuthorizationAndHistory`, `TestManifestTamperAndApplicability` | Implemented + hermetic |
| Immutable input identity | Manifest binds candidate, baseline, criteria/policy hashes, protected tests, runtime, dependencies | `TestRunnerRestoresProtectedTestsAndLeavesSourceUntouched` | Implemented + hermetic |
| Separate project vs trusted tests | Protected files copied from `ProtectedRoot`, overwrite candidate versions | `TestRunnerRestoresProtectedTestsAndLeavesSourceUntouched` | Implemented + hermetic |
| Explicit authorization for material criteria change | Non-empty authorization required after v1; decision row | `TestCriteriaOwnerAuthorizationAndHistory` | Implemented + hermetic |
| Decision history | `verification_decisions`; owner decision entries in chronology | `TestSummaryReportsFulfillmentAndWaivers`, `TestEvidenceAndChronologyExposeVerification` | Implemented + hermetic |
| Disposable candidate copy | `git archive` + safe tar extraction; no `.git` | `TestRunnerRestoresProtectedTestsAndLeavesSourceUntouched` | Implemented + hermetic |
| No write to authoritative source | Tree hash before/after; change aborts | `TestRunnerDetectsAuthoritativeMutation`, first runner test | Implemented + hermetic |
| No protected Git metadata in copy | `.git` skipped/rejected; copy has no metadata | `SafeRelativePath` + extraction tests | Implemented + hermetic |
| No real credentials | Runner env is only `PATH`; no provider/gateway path used | Runner tests (no credential inputs exist) | Implemented + hermetic |
| Scratch space isolation | `os.MkdirTemp`, removed after run | Runner tests | Implemented + hermetic |
| Environment/dependency identity | Required `RuntimeIdentity`, `DependencyIdentity` in manifest | `TestRunnerRestoresProtectedTestsAndLeavesSourceUntouched` | Implemented + hermetic |
| Duration and output limits | Per-check timeout, output cap, archive cap | Runner code/tests (caps exercised indirectly) | Implemented + hermetic |
| Admission and quarantine respected | `AdmitDomain` reads real persisted incidents; nil gate fails closed | `TestRunnerRespectsQuarantine`, `TestBoardDomainIncidentIsNotClean` | Implemented + hermetic |
| No host fallback | Nil runtime/admission errors; no exec on host in verification | `TestRunnerMandatoryFailureAndNoHostFallback` | Implemented + hermetic |
| Manifest fields and canonical hashes | `WithHashes`, `ValidateManifest`, append-only table | `TestManifestTamperAndApplicability` | Implemented + hermetic |
| Historical evidence preservation | Manifests are inserts; no updater/deleter | Store implementation + tests | Implemented + hermetic |
| Conservative invalidation | `Applicability` reasons for candidate/criteria/policy/protected/runtime/deps | `TestManifestTamperAndApplicability` | Implemented + hermetic |
| Validity vs applicability | Hash validation separate from identity comparison | `TestManifestTamperAndApplicability` | Implemented + hermetic |
| Developer success ≠ verification | Red trusted manifest blocks approval despite APPROVE | `TestTaskApprovalRequiresVerificationManifest` | Implemented + hermetic |
| Manifest match ≠ fresh final gate | `ApplyRunCompletion` always executes the final gate | Existing completion tests + `TestRunCompletionRequiresApplicableVerification` | Implemented + hermetic |
| Fulfilled / waived / unfulfilled | `SummaryForRun`; waiver recorded but never fulfillment | `TestSummaryReportsFulfillmentAndWaivers` | Implemented + hermetic |
| Reviewer cannot convert red to green | Manifest check before approval; red test | `TestTaskApprovalRequiresVerificationManifest` | Implemented + hermetic |
| Skip/waiver not fulfillment | Summary separates sets; skips allowed by lifecycle | `TestSummaryReportsFulfillmentAndWaivers` | Implemented + hermetic |
| Changes safety | Run-bound commits, authorized safe paths, bounded diff, no worktree read | `TestChangesIsBoundedToAuthorizedFiles`, `TestChangesRejectsUnsafePathsAndMissingCandidate`, `TestChangesTruncatesLargeDiff` | Implemented + hermetic |
| Evidence trusted/limited | DB-only summary; no filesystem access from web | `TestEvidenceAndChronologyExposeVerification`, `TestBuildEvidenceReportsUnavailableCandidateHonestly` | Implemented + hermetic |
| Timeline read-only | Provenance filters; no POST/mutation in v2 JS | `TestMissionControlRendersTextAndHasNoMutationPath` | Implemented + hermetic |
| Live gate execution | — | — | **NOT DEMONSTRATED** |
| Crash during verification/publication | — | — | **NOT DEMONSTRATED** |
| M2 hostile matrix / ADR 0026 fencing | — | — | **BLOCKED BY M2** |

## 3. Schema and migration

Migration `0013_verification.sql` (append-only, no destructive change):

- `verification_criteria(run_id, version, criteria_json, criteria_hash, actor, authorization, created_at)`
- `verification_policies(run_id, version, policy_json, policy_hash, criteria_version, actor, created_at)`
- `verification_manifests(id, run_id, task_id, attempt_id, candidate_commit, status, manifest_json, created_at)`
- `verification_decisions(id, run_id, kind, actor, approved, reason, payload_json, created_at)`

`currentVersion` is 13. No existing table was modified. No operational database was
migrated: tests use temporary databases only.

## 4. Validation matrix (requested behaviours)

| Behaviour | Result | Evidence |
|---|---|---|
| Agent changes to project tests cannot bypass trusted tests | PASS (hermetic) | `TestRunnerRestoresProtectedTestsAndLeavesSourceUntouched` |
| Altering protected criteria is refused | PASS (hermetic) | `TestCriteriaOwnerAuthorizationAndHistory` |
| Gate side effects cannot modify authoritative source | PASS (hermetic) | `TestRunnerDetectsAuthoritativeMutation` |
| Different candidate invalidates evidence | PASS (hermetic) | `TestManifestTamperAndApplicability` (`candidate_changed`) |
| Criteria/policy/environment/dependency change invalidates | PASS (hermetic) | `TestManifestTamperAndApplicability` |
| Missing or corrupt evidence blocks approval | PASS (hermetic) | `TestCheckTaskApprovalRejectsMissingCorruptAndStale`, `TestTaskApprovalRequiresVerificationManifest` |
| Red mandatory gate blocks completion | PASS (hermetic) | Existing completion tests; red manifest blocks approval |
| Skip and waiver are not fulfillment | PASS (hermetic) | `TestSummaryReportsFulfillmentAndWaivers` |
| Fresh final gate is mandatory | PASS (hermetic) | `ApplyRunCompletion` executes it; `TestRunCompletionRequiresApplicableVerification` |
| Crash during verification/publication preserves integrity | **NOT DEMONSTRATED** | No crash injection; no manifest on runner error |
| Changes cannot read unauthorized files/candidates | PASS (hermetic) | `TestChangesRejectsUnsafePathsAndMissingCandidate` |
| Mission Control distinguishes claim/observation/evidence/acceptance | PARTIAL | Provenance chips, intent vs observed writer, evidence summary; owner product acceptance is out of scope |
| M1/M2 regressions remain green | PASS | Full `make check` below |

Mission Control semantic negative checks:

| Check | Test |
|---|---|
| Unsettled intent is not an observed worker | `TestBoardIntentAloneIsNotAnObservedWorker` |
| No run incident does not mean domain clean | `TestBoardDomainIncidentIsNotClean` |
| Missing data is declared | `TestBuildEvidenceReportsUnavailableCandidateHonestly`, `TestChangesRejectsUnsafePathsAndMissingCandidate`, `TestSummaryWithoutCandidateIsExplicitlyUnverifiable` |
| Untrusted agent text is rendered as text; no mutation path | `TestMissionControlRendersTextAndHasNoMutationPath` |
| Unknown runtime state is not turned into `stopped` | UI shows `unknown` fallback; no `stopped` inference in `v2.js` |
| Stale run responses cannot overwrite the selection | `loadSelected` sequence guard; not covered by a browser-level test |
| Replay/Timeline execute nothing | `TestMissionControlRendersTextAndHasNoMutationPath` (no POST/method) |

## 5. UI and API results

- `GET /api/v1/runs/{id}/changes`: 200 with binding, authorized files, files, bounded
  diff, truncation flag, applicability; 404 for unknown run. Tested.
- `GET /api/v1/runs/{id}/evidence`: now includes `verification` (status, manifest
  hash, applicability, invalidation, fulfilled/unfulfilled/waived, runtime/deps,
  protected binding). Tested, including the no-policy and no-candidate states.
- `GET /api/v1/runs/{id}/board`: writer is split into `intent`, `observed`, `max`;
  domain incidents make the board unclean. Tested.
- `/v2`: Changes tab renders the bounded diff or an explicit reason; Evidence shows
  the verification card; Timeline has a provenance filter. Verified in a real Chrome
  session against a seeded run: Changes showed `Diff unavailable — no candidate
  commit`, Evidence showed `no trusted policy`, no console errors. The populated
  verification card is covered by API tests, not by a live run.
- Legacy dashboard unchanged (`tests/web_ui.test.cjs` 33/33 in the gate).

## 6. Full `make check` output

```text
./scripts/check

==> gofmt -l
ok: format

==> go mod tidy
ok: modules tidy

==> go build
ok: build

==> go vet
ok: vet

==> golangci-lint
ok: lint

==> staticcheck
ok: staticcheck

==> deadcode
ok: deadcode

==> docs contract
ok: docs

==> dashboard UI
ok: dashboard UI

==> go test -race
ok: tests
ok  	github.com/BoNzO/vibe-boilerplate-go/internal/web	12.490s	coverage: 19.9% of statements in ./...
ok  	github.com/BoNzO/vibe-boilerplate-go/internal/workspace	10.413s	coverage: 4.6% of statements in ./...
ok  	github.com/BoNzO/vibe-boilerplate-go/tests	31.234s	coverage: 0.5% of statements in ./...
ok  	github.com/BoNzO/vibe-boilerplate-go/tests/live	1.604s	coverage: 0.0% of statements in ./...

==> coverage
ok: coverage 79.3% (floor 79%)
ok: no unexecuted production functions

==> coverage floor ratchet
ok: coverage floor ratchet

==> gitleaks
ok: secrets

==> govulncheck
ok: vuln

GATE GREEN
```

**Coverage:** 79.3% (floor 79), no unexecuted production function. Six invariants
were added (I50–I55, S3=55) with the named tests above.

## 7. Residual limits and blockers

1. **M2 is not accepted.** Hostile matrix and ADR 0026 fencing remain NOT
   DEMONSTRATED; three journals stay `unresolved`.
2. **Live gate execution is not demonstrated.** Only the synthetic runtime boundary
   was exercised; real Podman verification requires an authorised environment.
3. **No automatic verification inside agentic runs**: the owner-side `vibe verify`
   commands exist and hardened enforcement is active, but a normal `vibe run` does
   not invoke the verifier or create criteria/policy implicitly.
4. **Crash consistency of the real runtime** is not demonstrated. Admission, synthetic
   in-flight runtime, publication, approval and completion seams are covered with real
   child-process kills; real Podman windows remain blocked by M2.
5. **Protected files must be supplied by the caller.** The runner restores and hashes
   them, but selecting their trusted source is an integration responsibility.
6. **Dashboard account continuity** remains unverifiable by design; no privileged
   path was added.
7. **Owner product acceptance** remains separate and unrecorded by M3.

## 8. Files and provenance

New: `internal/verification/{verification.go,store.go,authority.go,runner.go,fake.go,*_internal_test.go}`,
`internal/cli/verify.go`, `internal/cli/verify_internal_test.go`,
`internal/storage/migrations/{0013_verification.sql,0014_run_hardening.sql}`,
`internal/storage/hardened_internal_test.go`, `internal/web/changes.go`,
`internal/web/{changes,verification_view}_internal_test.go`,
`docs/en|it/M3-VERIFICATION-INTEGRITY.md`, this report.
Modified: `internal/storage/{migrate.go,repos.go,effects_test.go,intents_test.go}`,
`internal/orchestrator/{transitions.go,verification_integration_test.go,crash_internal_test.go}`,
`internal/web/{api.go,projections.go,static/v2.html,static/v2.js,static/v2.css,*_internal_test.go}`,
`docs/en|it/INVARIANTS.md`, `docs/en|it/PROJECT-CONTRACT.md`, `README.md`, `README.it.md`.

Full diff: `M3-FINAL-DIFF.patch`. Nothing was committed.

## 9. Hermetic closure update — P0 findings

This section records the architect findings and their closure. M3 hermetic
implementation is not M3 full acceptance: live gate execution remains NOT
DEMONSTRATED and M2 remains NOT GRANTED.

| P0 | Initial regression / gap | Correction | Tests / evidence | Final status | Residual limit |
|---|---|---|---|---|---|
| P0.1 | Hardened and legacy runs were indistinguishable; a policy was the only implicit trigger. | `runs.hardened` column (0014), immutable trigger, set only at creation; hardened runs fail closed without criteria/policy/manifest/admission; legacy without policy keeps old behaviour; legacy with policy keeps enforcement. | `TestHardenedClassificationImmutable`, `TestMigration13To14PreservesLegacyRuns`, `TestHardenedClassificationAndLegacyCompatibility`, CLI `verify init` tests. | PASS (hermetic) | No in-place conversion; historic runs stay legacy. |
| P0.2 | Approval compared only candidate/criteria/policy; protected/runtime/dependency could be wildcards. | Admission record attests all material identities; task approval requires completed admission and full match; new admission for the same attempt supersedes old evidence; UI reports full/partial/unknown explicitly and historical passed ≠ current fulfillment. | `TestApprovalFullApplicabilityAndSupersession`, `TestSummaryLevelsAndWaivers`, `TestManifestAuthenticity`, runner identity tests. | PASS (hermetic) | Partial assessment is UI-only, never sufficient for approval. |
| P0.3 | A coherent hash did not prove origin; actor was caller-supplied. | `verification_admissions` + authoritative `SaveManifest`: validates admitted identities, policy/criteria versions, exact checks, command hashes, status consistency, attempt/task/run and durable candidate; forces timestamp; consumes admission atomically. `SaveCriteria`/`SavePolicy` have no actor parameter and are reachable only through the owner CLI; no web write route. | `TestManifestAuthenticity`, `TestCriteriaMaterialChangeAndPolicyValidation`, CLI `verify criteria` tests, `TestVerifyRuntimeDefaultsFailClosed`. | PASS (hermetic) | Local trust boundary; no cryptographic signatures. |
| P0.4 | Checks ran before the approval transaction (TOCTOU). | `CheckTaskApprovalTx`/`CheckRunCompletionTx` run on the same connection inside `ApplyTaskApproval`/`ApplyRunCompletion`; crash hooks at pre/post-commit seams. | `TestApprovalCommitCrashConsistency`, `TestCompletionCommitCrashConsistency`, `TestManifestPublicationCrashConsistency`. | PASS (hermetic) | Concurrent writer behaviour relies on SQLite transaction semantics; no distributed CAS. |
| P0.5 | Admission was a standalone journal check; no lifecycle wiring; multi-candidate completion risk. | `vibe verify init/criteria/policy/task/final/status`; `AdmitVerification` uses the persisted quarantine; runner takes a mandatory admission gate; run completion requires a fresh run-scope manifest for the current candidate; fake runtime injected only by tests via an unexported factory. | CLI tests (`init`, criteria authorization, policy, status, production runtime fail-closed), `TestRunCompletionRequiresFreshRunScopeManifest`, `TestRunnerRespectsQuarantine`. | PASS (hermetic) | No live runtime; no automatic verification in agentic runs. |
| P0.6 | No crash-consistency evidence. | Real child-process SIGKILL at manifest pre/post-commit, approval pre/post-commit, completion pre/post-commit; asserts no false pass, no partial approval/completion, durable post-commit outcome. | `TestManifestPublicationCrashConsistency`, `TestApprovalCommitCrashConsistency`, `TestCompletionCommitCrashConsistency`. | PASS (hermetic, three seams) | In-flight runtime and real Podman crash windows NOT DEMONSTRATED. |

Mission Control corrections: Evidence shows `applicability_level` and a
"Historical passed manifest" note; waived remains separate from fulfilled; Changes
shows the bounded run-bound diff or an explicit reason; no new write path.

## 10. Final consolidation (handoff mission)

| Area | Correction | Evidence | Status |
|---|---|---|---|
| Hardened ingress coverage | Only `vibe verify init` creates hardened runs; `runs.hardened` is immutable and no other ingress can set it. Historic runs stay legacy. | `TestVerifyInitCreatesImmutableHardenedRun`, `TestHardenedClassificationImmutable`, `TestMigration13To14PreservesLegacyRuns`. | Verified hermetic |
| CLI path safety | `verify init` validates the run id before any filesystem effect, uses `fsx.ValidateRunID`/`RunDir`, refuses existing/symlinked directories, writes PRD with `O_EXCL`, and preserves uncertain artifacts on a post-directory database failure. | `TestVerifyInitPathSafety` (traversal, `.`/`..`, symlink, pre-existing dir, overwrite, post-dir failure). | Verified hermetic |
| Current vs historical applicability | The trusted policy binds `ProtectedTestsHash`, `RuntimeIdentity`, `DependencyIdentity`; a separate owner `verify attest` recomputes protected identity and must match the policy. Approval/completion require the current attestation, not the verification-time admission alone. A changed identity without a matching policy/attestation fails closed. | `TestApprovalFullApplicabilityAndSupersession`, `TestRunCompletionRequiresFreshRunScopeManifest`, `TestVerifyCriteriaRequiresOwnerAuthorizationForMaterialChange`, admission/policy tests. | Verified hermetic; partial UI assessment is explicit |
| Trusted lifecycle | Admissions must match the policy; `SaveManifest` validates admitted identities, policy/criteria, exact check set, command hashes and status, and consumes the admission; publication is reachable in production only through the CLI lifecycle. | `TestManifestAuthenticity`, `TestAdmissionCrashConsistency`, `TestRuntimeCrashConsistency`. | Verified hermetic |
| Final gate authority | Hardened completion does not execute the legacy host gate: it preflights trusted verification before any effect and completes from the fresh run-scope manifest for the authorized candidate. Legacy runs keep the host gate. | `TestHardenedCompletionNeverRunsLegacyHostGate`, `TestRunCompletionRequiresApplicableVerification`. | Verified hermetic; real runtime blocked by M2 |
| Crash and admission | Admission before/after commit and synthetic runtime in-flight are killed with real child processes; no manifest, no false pass, admission remains admitted. | `TestAdmissionCrashConsistency`, `TestRuntimeCrashConsistency`. | Verified hermetic; real Podman not demonstrated |
| Quality | Behavioural regressions added; floor kept at 79; no package exclusion changed. | `make check` above. | Verified hermetic |

**Test-harness note:** one full-gate run under heavy parallel load showed a
transient completion-crash failure; the next two full-gate runs were green with the
same code. The crash harness remains load-sensitive and should be treated as a
residual test-infrastructure risk until reproduced deliberately.

### Status classes

- **Verified hermetic:** hardened classification/migration, policy-bound identities,
  attestations, admission-authoritative publication, atomic approval/completion,
  hardened completion without host gate, CLI path safety, crash seams (admission,
  synthetic runtime, manifest, approval, completion), Mission Control semantics.
- **Partial hermetic:** UI applicability is partial-by-construction and labelled;
  task/run selection semantics are covered at API level, not browser-level.
- **Blocked by M2:** real Podman verification runtime, real CR-gate execution,
  account-level continuity read from the dashboard.
- **Not demonstrated:** live gate execution, real runtime crash windows, full hostile
  matrix, ADR 0026 fencing.
- **Not implemented:** automatic verification invocation inside an agentic
  `vibe run`; owner product acceptance; evidence-store manifest mount.

## 11. M2/M3 integrated validation handoff

**Open technical dependencies**

- ADR 0026 fencing and reconciliation for the three unresolved journals.
- Full hostile worker/product ingress matrix.
- Real Podman verification runtime behind admission/ownership/continuity.
- Trusted, bounded read of account-level continuity by the dashboard.

**Guarantees required before connecting the real Podman runtime**

- Account-level authority continuity and exclusive workspace ownership checked
  before admission, without a second admission protocol.
- The real runtime must implement the existing `verification.Runtime` boundary only;
  no runner, scheduler, ledger or authority changes.
- Runtime identity, dependency identity and protected-test identity must come from
  the trusted controller and match the policy-bound values.
- Real gate exit/output must be the only source of check results; synthetic results
  must be impossible through production entry points.

**Mandatory live tests**

- Disposable candidate extraction, protected-test restoration and gate execution on
  a real isolated runtime; authoritative source unchanged.
- SIGKILL before/after admission, during runtime, before/after manifest publication,
  before/after approval and completion, with real Podman.
- Quarantine and continuity: a quarantined account cannot admit verification; a
  reset/new journal cannot bypass unresolved incidents.
- Stale evidence: candidate, criteria, policy, protected tests, runtime or dependency
  change invalidates approval/completion until a fresh verification and attestation.

**Quarantine and fencing dependencies**

- The three historical journals stay `unresolved`; no reset, new account or
  containment clearing is authorized.
- Live verification remains blocked wherever admission would create a writer without
  verified fencing.

**Architectural decisions actually needed**

- Whether a future real runtime may share the M2 launcher/relay or needs a separate
  trusted verification launcher; either way it must reuse the existing admission,
  ownership and continuity authority.
- Whether owner product acceptance is recorded in the existing approval ledger or a
  separate owner decision record (out of M3).
