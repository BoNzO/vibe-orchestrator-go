# M5 T20 R3 — T20_R3_INTERRUPTED_EXTERNAL_HARNESS_TIMEOUT

Data: 2026-12-27. Classificazione: **T20_R3_INTERRUPTED_EXTERNAL_HARNESS_TIMEOUT**.
Stato: **CHIUSO — NESSUNA RIPRESA, NESSUN REPLAY, NESSUNA RICONCILIAZIONE ARTIFICIALE.**

## Evidenza preservata (immutabile)

- Campaign ID: `m5-t20-diagnostic-r3`
- Root: `~/AIorchestrator/m5-t20-diagnostic-r3-20261227T081908Z`
- DB SQLite, WAL e SHM: `state.db`, `state.db-wal`, `state.db-shm` preservati invariati.
- Fixture/candidate ref/output: `slots/t20-s01-p1-r1-c/fixture`, candidato
  `b23440545da3f25ace33584c05e8aabf581fb00a`, output hash
  `386d71312c4f44a9a8812bdada539a8ea760dc875f3ad57dbb79d70a7175302f`.
- GO: `~/AIorchestrator/m5-t20-diagnostic-r3-owner-go-20261227.json`
  (SHA-256 `3d83c742297b6d17e7b2480f50ca05d0076e009c9a17f2f522ac604ed7e2fe59`).
- Lock: `~/AIorchestrator/m5-t20-diagnostic-r3-attempt.lock` (0600, consumato, preservato).
- Package: `~/AIorchestrator/m5-t20-package-r3` (manifest
  `60f16dc4d0b016014ba163fad27c07ce90bb42975f144daae85899d23c2322cb`).
- Quota prima/dopo:
  `m5-t20-diagnostic-r3-quota-before-20261227T081902Z.json`,
  `m5-t20-diagnostic-r3-quota-after-20261227T082946Z.json`.
- Incident record: `~/AIorchestrator/m5-t20-diagnostic-r3-incident-20261227T082918Z.json`
  (SHA-256 `c49df707290e74f2eafbb14ced33aec1a6cb46d2493920c14fd3d2d8a7f1e9c4`).
- R69 storico e campagne precedenti non sono stati modificati.

Lo stato DB (`campaigns=open`, slot 1 `running`, run `running`, task `verifying`)
non è stato modificato manualmente, ripreso, replicato o riconciliato.

## Cosa ha dimostrato R3

- Il planner P1 ha completato.
- Il blocco R2 `mandatory prompt exceeds context budget` è stato superato: il
  prompt developer è stato composto entro il budget R3.
- Il developer attempt 1 ha prodotto il candidato
  `b23440545da3f25ace33584c05e8aabf581fb00a` (attempt
  `att_gkttt9mxkh51g4gbq9zg`, stato `succeeded`, 52 chiamate observed, costo
  osservato `0.06611161 USD`, zero unknown/expected/pending).
- Verifica, review e delivery sono incomplete; non esistono gate result, review,
  verification manifest o delivery manifest.
- Il runner è stato terminato esternamente dal timeout dell'harness di
  esecuzione (SIGTERM dopo 600 s), durante la verifica del task P1.
- Non è quindi possibile alcuna conclusione funzionale definitiva su T20 R3 o
  sulla correzione; è dimostrato solo il progresso limitato precedente alla
  verifica.
