# M5 T20 R4 — T20_R4_FAILED_VERIFICATION_RUNTIME_TIMEOUT

Data: 2026-12-27. Classificazione: **T20_R4_FAILED_VERIFICATION_RUNTIME_TIMEOUT**.
Stato: **CHIUSO — NESSUNA RIPRESA, NESSUN REPLAY, NESSUNA RICONCILIAZIONE ARTIFICIALE.**

## Evidenza preservata

- Campaign ID: `m5-t20-diagnostic-r4`
- Root: `~/AIorchestrator/m5-t20-diagnostic-r4-20261227T091856Z`
- DB/WAL/SHM, fixture, candidate ref/output, incidenti, effetti runtime
  uncertain, manifest e log preservati.
- GO: `~/AIorchestrator/m5-t20-diagnostic-r4-owner-go-20261227.json`
  (SHA-256 `18418886bf4c5c6600e7101085836def378d64752b59cc655cee9392e1cd7da6`).
- Acceptance: `~/AIorchestrator/m5-t20-diagnostic-r4-owner-acceptance-20261227.json`.
- Lock: `~/AIorchestrator/m5-t20-diagnostic-r4-attempt.lock` (0600, consumato;
  mai cancellato o riutilizzato).
- Launcher state: `~/AIorchestrator/m5-t20-diagnostic-r4-20261227T091856Z-launcher`
  (`state=failed`, `exit_code=1`, `reason=child_exit_nonzero`).
- Runner result SHA-256: `8ff82f2317485a1227677534237582864ade36c286a89a1d29fd399f3efa5fc5`.
- Evidence manifest SHA-256: `77510f57a799fc77b106db6fa9469f7fae65912f5ddda9f021e7f0715b77984c`.
- Root/DB/journal/lock/package storici R69, R2 e R3 preservati invariati.

Nessuno stato storico è stato modificato manualmente, ripreso, replicato o
riconciliato.

## Fallimento e timeline osservati (UTC)

- Init campagna `09:19:13Z`; slot 1 P1 avviato `09:31:08Z`.
- Planner completato; task 1 (`…tVDE`) attempt
  `att_d0rh5xd4dkxj9s3cc5tg` riuscito `09:45:30Z` con candidato prodotto
  `b8ad6c60db9ddcc973ad1625d62f4e574359533c` (output hash
  `51eac94ccae3378d165fe1f4676bf9e698b525984f7ad1a7bca0220cd7e40595`).
- Admission verifica `vadm_jdmxn5tpr7456ywg2qv0` alle `09:45:30Z`.
- Check di policy (tutti mandatory, task scope): `go build ./...`,
  `go vet ./...`, `go test ./...`, ciascuno `timeout_seconds=600`.
- Effetti runtime: container build creato `09:45:38Z`; vet `09:52:39Z`;
  test `10:00:42Z`.
- Alle `10:10:36Z` il check `p1-task-test` ha superato il deadline di 600 s:
  `verification: check p1-task-test runtime failure: verification: Podman runtime: context deadline exceeded`.
- `QuarantineEffect` ha aperto l'incidente di dominio
  `verification_vadm_jdmxn5tpr7456ywg2qv0` con codice
  `verification_runtime_uncertain`; stop policy congelata; slot 2–5 mai avviati.
- Runner terminato `10:10:50Z` con `status=STOPPED`, `verdict=NO_GO`, exit 1.
- Launcher attivo `09:19:03Z → 10:10:50Z` (~51m47s), ben oltre 600 s; job
  scaricato; nessun processo residuo; VM `vibe-m5t20-r4-s01` teardown
  verificato; inventario Podman finale con sole VM preesistenti.

## Tre effetti runtime uncertain

`RuntimeLedger.QuarantineEffect` aggiorna **tutti** gli effetti della stessa
admission non ancora `uncertain` (`WHERE admission_id=? AND state<>'uncertain'`)
e incrementa revision. Quindi:
- `verify:vibe-verify-2df388b81112e514` (identità osservata, revision 2) è
  diventato `uncertain` revision 3 per quarantena aggregata della admission;
- `verify:vibe-verify-96dfaca25c9981a3` (identità osservata, revision 2) è
  diventato `uncertain` revision 3 per la stessa quarantena aggregata;
- `verify:vibe-verify-68ec73cb43682498` (ancora expected, senza identità,
  revision 1) è diventato `uncertain` revision 2 per la stessa quarantena.
Comportamento preservato e non indebolito.

## Ambito

R4 non è un verdetto funzionale definitivo: l'attempt developer ha prodotto un
candidato, ma non esistono task approvato, verification manifest, review,
delivery o valutazione diagnostica firmata. Nessuna modifica all'evidenza
storica.
