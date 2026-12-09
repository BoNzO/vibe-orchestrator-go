# M3 verification integrity — implementation clarifications

**Status:** hermetic closure implemented and hermetically tested. **M2 acceptance:
NOT GRANTED. Live gate execution: NOT DEMONSTRATED. M3 full acceptance: PENDING LIVE
VALIDATION.** No provider call, live gate, reset, new account/home or operational
database change was made. The three historical journals remain `unresolved`.

## Owner decisions recorded 2026-12-01

1. **`vibe verify` is the only owner-side verification CLI namespace.** It is an
   entry point to the existing service, not a second authority. Subcommands:
   `init` (create an immutable hardened run), `criteria`, `policy`, `task`,
   `final`, `status`. There is no actor flag: ownership comes from the local CLI
   trust boundary. Agents have no DB/repo access and no owner-side command.
2. **`runs.hardened` (migration 0014)** is the explicit, durable classification.
   It is set only at creation, is immutable (SQLite trigger), has no downgrade and
   no in-place conversion. Historic runs stay legacy; a run that already has a
   trusted policy keeps enforcement (no authority loss).
3. The synthetic runtime is injected only by fixtures/tests through an unexported
   factory. It is not selectable by flag, environment or configuration. Production
   without an authorized real runtime fails closed.

## Hardened semantics

- A hardened run fails closed when criteria, policy, a manifest, an admission or an
  attested material identity is missing.
- `SaveManifest` only accepts an **admitted** verification whose run/scope/task/
  attempt/candidate/baseline/runtime/dependency/protected identities match; it
  validates the result set against the trusted policy (no missing, duplicate,
  unknown or command-hash-mismatched checks), rejects passed-with-red, forces the
  timestamp and consumes the admission atomically.
- The trusted policy binds the protected-tests hash, runtime identity and dependency
  identity. `vibe verify attest` recomputes the current protected identity and must
  match the policy; approval and completion require this current attestation, not
  the verification-time admission alone. Empty or changed identities fail closed.
- Task approval uses **full applicability** from the admission record plus the
  current attestation; empty identities are not wildcards.
- Run completion requires a fresh run-scope manifest for the current integrated
  candidate created after the last task approval; task-scope manifests still exist
  for every approved task. Multiple sequential candidates therefore never inherit
  final evidence.
- Hardened completion never executes the legacy host gate: it preflights trusted
  verification before any effect and completes from the fresh run-scope manifest.
- `vibe verify init` validates the run id before any filesystem effect, refuses
  existing or symlinked run directories, writes the PRD with `O_EXCL`, and preserves
  uncertain artifacts if the database write fails.
- Verification checks and approval/completion run on the same transaction
  connection. A real child-process SIGKILL at the pre-commit seam leaves no
  approved/completed state and no published manifest; the post-commit seam leaves
  exactly one durable outcome.

## Explicit limits

- Live disposable gate execution and real Podman runtime are blocked by M2.
- No CLI/engine path creates criteria or invokes verification automatically during a
  normal agentic run; `vibe verify` is owner-driven.
- Account-level continuity is not readable through a trusted dashboard path and is
  shown as unverifiable.
- Owner product acceptance remains a separate decision.

## Invalidation and approval race coverage (2026-12-08)

ADR 0040 maps FM-11 and FM-13 here. Both are enforced by the existing approval
transaction; the following hermetic tests now pin them:

- `TestApprovalRaceRejectsSupersededManifest` — a newer verification admission
  supersedes the manifest; approval fails with `ErrNotApplicable`, and fresh
  evidence for the same candidate still approves (no coded refusal).
- `TestApprovalRaceRejectsCandidateChangedAfterGate` — the candidate commit
  advancing after the gate yields `candidate_changed`.
- `TestApprovalRejectsEvidenceInvalidatedByPolicyChange` and
  `TestApprovalRejectsEvidenceInvalidatedByCriteriaChange` — trusted policy and
  criteria changes invalidate the evidence, while an owner-authorized criteria
  change is the only way to move them.

FM-10 and FM-12 remain live proofs (M3 campaign, dedicated VM).

## FM-10 and FM-12 hermetic coverage (2026-12-09)

The ADR 0040 mapping is now pinned by existing tests, not only by design:

- **FM-10** (candidate tries to alter trusted tests or policy): the runner
  restores the protected tests from the protected root, executes the gate on the
  disposable copy and leaves the authoritative source untouched;
  `TestRunnerRestoresProtectedTestsAndLeavesSourceUntouched` uses a candidate
  that weakened `scripts/check` and still passes only with the trusted check,
  and `TestRunnerDetectsAuthoritativeMutation` rejects any side effect on the
  authoritative tree. A weakened candidate can therefore never produce a false
  approval.
- **FM-12** (verifier crash during a mutation): `TestRuntimeCrashConsistency`
  kills the runtime mid-mutation and proves that no manifest survives, the
  admission stays uncertain and the ledger is preserved for reconciliation.

The live (L) variants remain PENDING and use the dedicated-VM campaign described
in `M4-OPERATIONAL-MATURITY.md`.
