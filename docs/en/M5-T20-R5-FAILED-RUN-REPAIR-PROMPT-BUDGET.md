# M5 T20 R5 — T20_R5_FAILED_RUN_REPAIR_PROMPT_BUDGET

Date: 2026-12-27. Classification: **T20_R5_FAILED_RUN_REPAIR_PROMPT_BUDGET**.
Status: **CLOSED — NO RESUME, NO REPLAY, NO HISTORICAL EDITS.**

## Preserved evidence

- Campaign ID: `m5-t20-diagnostic-r5`
- Root: `~/AIorchestrator/m5-t20-diagnostic-r5-20261227T122353Z`
- DB, WAL and SHM preserved unmodified; candidate ref/output, manifests, logs,
  verification telemetry, GO, lock and incident evidence preserved.
- GO: `~/AIorchestrator/m5-t20-diagnostic-r5-owner-go-20261227.json`
  (SHA-256 `d7f0b4376a4f8133f45eded81dcd99412eb3aaccb4b5002f4ef528fe7a5f5b9d`).
- Lock: `~/AIorchestrator/m5-t20-diagnostic-r5-attempt.lock` (0600, consumed).
- Runner result SHA-256: `103611e2bc0439df4c1ce9953d9775eed31f55dc2ddfc3a03c8bdc079a6c3fe5`.
- Evidence manifest SHA-256: `05762b85f4e89000cd90716fe36995f4e31648bc0bfa95850b85241a0c069f5f`.
- R69, R2, R3 and R4 roots/DB/journal/locks/packages preserved unchanged.

## Observed outcome

- P1 task `rdDIwLXMwMS1wMS1yMS1j.v1.tdGFzay0wMQ` **approved**; attempt 1
  `att_hgbzr0wew4yyknxm7y3g` succeeded, candidate
  `cfdb83c65dad85f0e161d2fe4f0ea8201a99be7a`.
- Three task-scope checks passed: `p1-task-build` 295.991 s, `p1-task-vet`
  266.421 s, `p1-task-test` 394.484 s; task verification manifest passed.
- Review `plan` APPROVE and `build` APPROVE.
- Run-scope `p1-go-test` failed exit 1 after 458.078 s (test
  `TestTelemetryHeartbeatUsesWallClockCadence`, `engine/reconcile/telemetry_test.go:184`,
  `expected heartbeat event`); run manifest failed.
- Repair task `run-repair-t20-s01-p1-r1-c-1` was created but **never started**
  (`ready`, 0 attempts, 0 attempts rows) because developer prompt composition
  failed deterministically before `BeginTaskAttempt`:
  `mandatory prompt exceeds context budget (utf8_bytes): actual_bytes=11299 overflow_bytes=1299 budget_bytes=10000 responsible_section=project_instructions`.
- Root cause reduced to deterministic duplication of the 1719-byte repair
  description/finding: included once as `task_description` and again as
  `repair_context`; removing the duplicate yields 9579 bytes (fits 10000).
- Zero unknown calls, zero open reservation, zero incidents; P2–P5
  **NOT_EXECUTED / NOT_EVALUABLE**.

## Scope note

R5 is not a functional product regression verdict: the candidate only changed
`internal/cli/reconcile.go`, `internal/cli/reconcile_strict_duplicates.go` and
its CLI test; the failed heartbeat test is an unmodified baseline test. The
repair scope was only those CLI files, while the observed failure is in
`engine/reconcile`; this scope mismatch and the heartbeat flakiness are
documented separately in the R6 remediation evidence.
