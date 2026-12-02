# FIRST HARDENED END-TO-END RUN

**PRIMARY E2E: PASS**

One command executes the complete synthetic hardened path with real Vibe application
logic (SQLite, Git, admission/intent, continuity validation, verification authority,
manifest, approval, completion, read-only Mission Control). Only the external developer
runtime and provider upstream are synthetic. No provider call, no live Podman/VM
mutation, no operational database/journal/registry change, no admission reopening.

## Exact reproduction command

```
cd <REPO_ROOT>
go test -count=1 -run '^TestHardenedEndToEndSyntheticBoundaries$' ./internal/web/ -v
```

Observed: `--- PASS: TestHardenedEndToEndSyntheticBoundaries`.

## Durable execution trace

1. `CreateHardenedRun` — run `run-e2e`, status `verifying`, hardened by construction.
2. Real plan/tasks — plan `pv-e2e`, task `t1` (mandatory acceptance `C1`).
3. Real Git — baseline `83dc3826e06a10bf16901ea236e0c9f6c2c3cdc0`; synthetic developer
   writes `app.txt` and commits candidate
   `22e0d7ab749e95666541e56c45c70df74a0932a9` (also modifies `scripts/check`, restored
   from the protected root later).
4. Continuity/ownership — existing account registry fixture with the current
   `active` session token; canonical authority created with `{domain, journal, VM,
   machine, instance, epoch, token}`. A second authority is rejected.
5. Admission/intent — `prepared → checkpointed → authorized → settled/reconciled`;
   candidate result bound to `att-e2e`.
6. Policy — one trusted check `trusted`, mandatory, covering `C1`; protected test
   identity bound in the policy.
7. Verification — real `git archive` disposable copy; protected `scripts/check`
   restored; synthetic runtime runs the real runner boundary; check passes.
8. Manifest — task-scope manifest published and admission consumed:
   `vman_4tcvv0786fs8mc03dnsg`, hash
   `87c197176b18bc69abcdd9f41de4a81ba908cbd1899529887b1d40269ee0e975`.
9. Current identity attestation recorded after the manifest.
10. Task approval — gate result + architect review + applicable manifest; **approved**.
11. Fresh final verification — run-scope admission after approval; run-scope manifest
    `vman_7698rhqacz5k77arg2w0`, hash
    `d39a96ad4d00b305b48619ebd383f2deadd312228cfd37bf535f7df6e51002b0`; attestation
    refreshed.
12. Completion — `ApplyRunCompletion` with an **empty legacy FinalGate** succeeds for
    the hardened run: no host fallback gate was executed. Run `completed`.
13. Mission Control read-only — board status `completed`, quarantine clean, no
    attention; evidence applicability `full`, `C1` fulfilled; Changes available and
    bound to candidate `22e0d7ab…`.

## Negative scenarios

Using the same harness/authority suite:

| Scenario | Result |
|---|---|
| Second authority/file for the same domain | Rejected (`ErrExists`/`ErrContained`). |
| Stale generation after fence request | `ValidateGuest`/`AuthorityRuntime` rejected. |
| Unresolved continuity | `Create`/guest/activation rejected. |
| Conflicting active owner | Rejected; only the current journal+token accepted. |
| Incomplete grant revocation | Fence stays `grant_revocation=pending` and returns error; retry settles only after the effect. |
| Real gateway stale grant | Pre-fence token accepted at gateway boundary; post-fence token `401`, grant removed. |
| Red protected verification | Existing `TestTaskApprovalRequiresVerificationManifest`: approval blocked despite APPROVE review. |
| Stale manifest | Existing `TestRunCompletionRequiresApplicableVerification`: completion blocked. |
| Legacy host gate on hardened run | Not executed (empty FinalGate completion passes). |
| Second writer | Authority single-create + exclusive intent/result lifecycle. |
| In-flight provider effects | Never assumed cancelled: remain accounted/uncertain; revocation test does not claim cancellation. |

## Gate, coverage and invariants

`make check` → **GATE GREEN**, coverage **79.1%** (floor 79), zero unexecuted
production functions, invariant I56 (S3=56). Full output in
`M2-FENCING-IMPLEMENTATION-REPORT.md` §3.

## Remaining production blockers

- Cross-VM host→guest transport is still a documented owner-invoked SSH/stdin design,
  not implemented/tested.
- Production host observer/backend adapter is only an injected contract; no real
  libkrun observation is wired.
- Production reconciliation verifier/evidence source is absent; reconciliation is
  **disabled** in production.
- Real gateway epoch enforcement in the production serving path is checked by the
  synthetic gateway test, but no live provider/Podman verification.
- Historical journals remain unresolved; admissions closed.
- Live protected verification, live final gate and hostile-worker isolation remain
  not demonstrated (M3 pending).

## Minimal next live-validation procedure

1. Owner authorizes a VM maintenance/validation window; no operational journals.
2. Build Linux/arm64 controller; create a **temporary clean** domain and continuity
   fixture; deliver the guest token over the trusted SSH session stdin.
3. Run the same `TestHardenedEndToEndSyntheticBoundaries` logic with the real
   controller-in-VM runtime observer and synthetic provider.
4. Add live checks: real backend state/process/socket observation; stale generation;
   gateway revocation with synthetic provider; protected verification; no host gate.
5. Only after these pass, run the historical fencing/reconciliation procedure on
   copies, never the original journals, and request owner approval before reopening.

No M2 acceptance is claimed. M2 acceptance NOT GRANTED; live gate execution NOT
DEMONSTRATED; M3 full acceptance PENDING LIVE VALIDATION.
