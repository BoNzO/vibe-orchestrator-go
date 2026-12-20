# M5 R18 settlement recovery remediation (prospective)

Date: 2026-12-20. Status: code/policy remediation only; no new live trial is
authorized. R18 remains a targeted two-slot validation: slot 1 completed with
5/10 evaluator criteria and slot 2 failed after lifecycle admission. Release
stays **NO-GO** because independent sufficient C evaluation and owner sign-off
are still missing. R15/R16/R17, the R18 campaign DB/evidence and the frozen
R18 policy/runner/protocol digests are untouched.

## Defect reproduced

In the fresh-domain R18 slot 2, historical slot 1 results were durable in the
shared campaign journal but slot 1's host artifacts were absent from the new
VM. Guest discovery called `outputFor`, which required the historical observed
stage physically and returned an error that the result-binding check ignored;
that surfaced as the misleading
`recovery evidence: discovery: result not bound to candidate and output effects`.

`TestR18CrossDomainHistoricalResultVerification` reproduces the same shared
journal across two fresh domains with the first domain disposed and fails
before the fix with that exact error. It keeps mandatory result/candidate/output
bindings and verifies that altered historical result/candidate rows are still
refused.

## Settlement fix

- Discovery now resolves each run's canonical root through the trusted host
  authorized-root registry (`AuthorizedRoot` on the verifier/journal protocol).
  Guest `/fence` resources are mapped for the intent's own run and cannot leak
  into the current slot fixture. Historical foreign-domain artifacts are
  structurally checked in the guest and physically re-verified by the trusted
  host (`VerifyHistorical`) through their authorized roots, while physical
  checks stay mandatory for the current/local domain and for the host audit
  over all registered roots.
- `outputFor`/`stageFor` have explicit mode variants; result and candidate
  paths now propagate `outputFor` errors instead of discarding them. The result
  binding also requires observed candidate/output state and matching output
  identity/hash.
- Tests: `TestR18CrossDomainHistoricalResultVerification`,
  `TestProductVerifierCampaignRootsScopeAndRestart` (authorized root lookup
  including restart/refusals),
  `TestProductVerifierVerifyHistoricalUsesAuthorizedRootAndRejectsTamper`
  (physical historical output digest tamper refused), plus existing host/local
  physical tamper tests.

## Policy marker fix (separate, prospective)

Frozen R18 policy v2 stays byte-identical. New prospective
`scripts/m5/c_only_policy_v3.py` removes the broad `"discovery:"` audit marker
and bases the I169 verdict only on the recorded admission passage
(`snapshot.admission_passed`, computed by a future runner from the durable
lifecycle execution-repo intent; legacy `lifecycle_intents > 0` is used only
when the field is absent). A later recovery message can no longer flip an
already-recorded admission to failed; an absent/failed passage still fails
closed, and specific historical-audit causes still stop slot 1 before slot 2.
Covered by `TestCOnlyPolicyV3I169UsesRecordedAdmissionNotRecoveryWords`.

No runner/order/config/probe is prepared for a further trial in this change. A
new C-only trial would still require a fresh owner GO and prospective package
after the full gate is green.
