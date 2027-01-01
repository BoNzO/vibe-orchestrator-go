# M5 accounting reconciliation authority (A06)

Last updated: 2026-12-26. Hermetic; no provider call, R69 untouched.

## What changed

- **Production fail-closed:** `Ledger.ReconcileCall` and
  `ReconcileExecutionCall` return `ErrReconciliationUnavailable` unless an
  authoritative `ReconciliationVerifier` is explicitly installed. No production
  path installs one because the provider exposes no documented reconciliation
  API; only hermetic tests inject a simulated verifier directly on the Ledger.
  A syntactically valid digest plus caller-supplied cost is **not** sufficient.
- **Bound identity:** each reconciliation derives the canonical original
  request fingerprint from persisted ledger state (campaign, run, execution,
  call, model, reservation bound, created_at) and requires the verifier to
  return a matching campaign/run/execution/call, provider, request fingerprint,
  authority, evidence digest, issued-at timestamp and measured usage/cost. The
  caller cannot substitute cost/usage after verification; claim and verified
  evidence must agree on measured provenance and non-empty billing source.
- **Single-use immutable history:** migration 0030 stores bound evidence in
  `campaign_call_reconciliation_evidence` with unique evidence digest and
  immutability triggers (no update/delete). The call transition and evidence
  insert are one SQLite transaction; failed update rolls back both so the
  unknown call and its reservation remain and the evidence is not consumed.
- **Tests (simulated authority only):**
  `TestReconciliationFailClosedWithoutAuthority`,
  `TestReconciliationAuthorityBindsIdentityCostUsageAndSingleUse`,
  `TestReconciliationExecutionDomainBinding` cover production
  unavailability, forged proof/digest, altered cost, wrong call/provider/
  fingerprint/authority/digest/provenance/timestamp, crash rollback, idempotent
  second reconciliation rejection, evidence reuse and immutable history.
- R69 remains untouched with its unknown call, 0.557056 USD reservation and
  pending intent. Production reconciliation remains unavailable until an
  authoritative provider evidence source and an owner-approved rule exist.
