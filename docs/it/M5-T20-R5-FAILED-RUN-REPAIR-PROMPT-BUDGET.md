# M5 T20 R5 — T20_R5_FAILED_RUN_REPAIR_PROMPT_BUDGET

Data: 2026-12-27. Classificazione: **T20_R5_FAILED_RUN_REPAIR_PROMPT_BUDGET**.
Stato: **CHIUSO — NESSUNA RIPRESA, NESSUN REPLAY, NESSUNA MODIFICA STORICA.**

## Evidenza preservata

- Campaign ID: `m5-t20-diagnostic-r5`
- Root: `~/AIorchestrator/m5-t20-diagnostic-r5-20261227T122353Z`
- DB, WAL, SHM, candidate ref/output, manifest, log, telemetria verifier, GO,
  lock ed evidenze preservati invariati.
- GO: `~/AIorchestrator/m5-t20-diagnostic-r5-owner-go-20261227.json`
  (SHA-256 `d7f0b4376a4f8133f45eded81dcd99412eb3aaccb4b5002f4ef528fe7a5f5b9d`).
- Lock: `~/AIorchestrator/m5-t20-diagnostic-r5-attempt.lock` (0600, consumato).
- Runner result SHA-256: `103611e2bc0439df4c1ce9953d9775eed31f55dc2ddfc3a03c8bdc079a6c3fe5`.
- Evidence manifest SHA-256: `05762b85f4e89000cd90716fe36995f4e31648bc0bfa95850b85241a0c069f5f`.
- Root/DB/journal/lock/package R69, R2, R3 e R4 preservati invariati.

## Esito osservato

- Task P1 `rdDIwLXMwMS1wMS1yMS1j.v1.tdGFzay0wMQ` **approvato**; attempt 1
  `att_hgbzr0wew4yyknxm7y3g` riuscito, candidato
  `cfdb83c65dad85f0e161d2fe4f0ea8201a99be7a`.
- Tre check task-scope passed: `p1-task-build` 295.991 s, `p1-task-vet`
  266.421 s, `p1-task-test` 394.484 s; manifest verifica task passed.
- Review `plan` APPROVE e `build` APPROVE.
- Run-scope `p1-go-test` fallito exit 1 dopo 458.078 s (test
  `TestTelemetryHeartbeatUsesWallClockCadence`, `engine/reconcile/telemetry_test.go:184`,
  `expected heartbeat event`); manifest run failed.
- Task repair `run-repair-t20-s01-p1-r1-c-1` creato ma **non avviato**
  (`ready`, 0 tentativi, nessuna riga attempt) perché la composizione prompt
  developer è fallita deterministicamente prima di `BeginTaskAttempt`:
  `mandatory prompt exceeds context budget (utf8_bytes): actual_bytes=11299 overflow_bytes=1299 budget_bytes=10000 responsible_section=project_instructions`.
- Causa ridotta a duplicazione deterministica della descrizione/finding repair
  da 1719 byte: inclusa una volta come `task_description` e di nuovo come
  `repair_context`; rimuovendo il duplicato si ottengono 9579 byte (entro 10000).
- Zero unknown, zero reservation aperte, zero incidenti; P2–P5
  **NOT_EXECUTED / NOT_EVALUABLE**.

## Nota di scope

R5 non è un verdetto di regressione funzionale del prodotto: il candidato ha
modificato solo `internal/cli/reconcile.go`,
`internal/cli/reconcile_strict_duplicates.go` e il relativo test CLI; il test
heartbeat fallito è un test baseline non modificato. Lo scope repair comprendeva
solo quei file CLI mentre il fallimento osservato è in `engine/reconcile`; il
disallineamento di scope e la flakiness heartbeat sono documentati separatamente
nell'evidenza di remediation R6.
