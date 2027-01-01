# M5 T20 R4 — T20_R4_FAILED_VERIFICATION_RUNTIME_TIMEOUT

Date: 2026-12-27. Classification: **T20_R4_FAILED_VERIFICATION_RUNTIME_TIMEOUT**.
Status: **CLOSED — NO RESUME, NO REPLAY, NO ARTIFICIAL RECONCILIATION.**

## Preserved evidence

- Campaign ID: `m5-t20-diagnostic-r4`
- Root: `~/AIorchestrator/m5-t20-diagnostic-r4-20261227T091856Z`
- Preserved DB/WAL/SHM, fixture, candidate refs/output, incidents, uncertain
  runtime effects, manifest and logs.
- GO: `~/AIorchestrator/m5-t20-diagnostic-r4-owner-go-20261227.json`
  (SHA-256 `18418886bf4c5c6600e7101085836def378d64752b59cc655cee9392e1cd7da6`).
- Acceptance: `~/AIorchestrator/m5-t20-diagnostic-r4-owner-acceptance-20261227.json`.
- Lock: `~/AIorchestrator/m5-t20-diagnostic-r4-attempt.lock` (0600, consumed;
  never deleted or reused).
- Launcher state: `~/AIorchestrator/m5-t20-diagnostic-r4-20261227T091856Z-launcher`
  (`state=failed`, `exit_code=1`, `reason=child_exit_nonzero`).
- Runner result SHA-256: `8ff82f2317485a1227677534237582864ade36c286a89a1d29fd399f3efa5fc5`.
- Evidence manifest SHA-256: `77510f57a799fc77b106db6fa9469f7fae65912f5ddda9f021e7f0715b77984c`.
- R69, R2 and R3 historical roots/DB/journal/locks/packages are preserved
  unchanged.

No historical state was manually edited, resumed, replayed or reconciled.

## Observed failure and timeline (UTC)

- Campaign init `09:19:13Z`; slot 1 P1 started `09:31:08Z`.
- Planner completed, task plan persisted; task 1 (`…tVDE`) attempt
  `att_d0rh5xd4dkxj9s3cc5tg` succeeded `09:45:30Z` with candidate product commit
  `b8ad6c60db9ddcc973ad1625d62f4e574359533c` (output hash
  `51eac94ccae3378d165fe1f4676bf9e698b525984f7ad1a7bca0220cd7e40595`).
- Verification admission `vadm_jdmxn5tpr7456ywg2qv0` at `09:45:30Z`.
- Policy checks (all mandatory, task scope): `go build ./...`, `go vet ./...`,
  `go test ./...`, each `timeout_seconds=600`.
- Runtime effects: build container created `09:45:38Z`; vet container created
  `09:52:39Z`; test container created `10:00:42Z`.
- At `10:10:36Z` the `p1-task-test` check exceeded its 600 s deadline:
  `verification: check p1-task-test runtime failure: verification: Podman runtime: context deadline exceeded`.
- `QuarantineEffect` opened domain incident `verification_vadm_jdmxn5tpr7456ywg2qv0`
  with code `verification_runtime_uncertain` and the campaign stopped by frozen
  stop policy; slots 2–5 never started.
- Runner finished `10:10:50Z` with `status=STOPPED`, `verdict=NO_GO`, exit 1.
- Launcher ran continuously `09:19:03Z → 10:10:50Z` (~51m47s), well beyond
  600 s; job unloaded; no residual process; VM `vibe-m5t20-r4-s01` teardown
  verified; Podman inventory final has only pre-existing VMs.

## Three uncertain runtime effects

`RuntimeLedger.QuarantineEffect` updates **all** effects of the same admission
that are not already `uncertain` (`WHERE admission_id=? AND state<>'uncertain'`)
and increments revision. Therefore:
- `verify:vibe-verify-2df388b81112e514` (observed identity, revision 2) became
  `uncertain` revision 3 via aggregate admission quarantine;
- `verify:vibe-verify-96dfaca25c9981a3` (observed identity, revision 2) became
  `uncertain` revision 3 via aggregate admission quarantine;
- `verify:vibe-verify-68ec73cb43682498` (still expected, no identity, revision 1)
  became `uncertain` revision 2 via the same aggregate quarantine.
This behavior is preserved and not weakened.

## Scope

R4 is not a definitive functional verdict; the developer attempt produced a
candidate, but no task approval, verification manifest, review, delivery or
signed diagnostic evaluation exists. No changes to historical evidence.
