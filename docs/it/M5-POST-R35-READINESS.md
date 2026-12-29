# Readiness M5 post-R35 e consolidamento evidenze

Registrato il 2026-12-29. Questo documento consolida le evidenze preservate
R8–R35 e dichiara la readiness offline; nessuna campagna live o chiamata
provider è autorizzata qui. I report storici come
`M5-CONSOLIDATION-FINAL-REPORT.md` e `M5-RELEASE-STATUS.md` restano preservati;
questo è un riferimento aggiuntivo.

## Verifica manifest

- Tutte le 28 campagne R8–R35 hanno un package manifest il cui sidecar
  SHA-256 memorizzato coincide con il `package-manifest.json` reale:
  **28/28 verificati**.
- Il manifest evidenze R35 è stato ricalcolato: `d87aa737…f767bd5` coincide
  con il sidecar memorizzato e con il binding del runner result.
- La matrice evidenze di sviluppo è
  `tests/benchmark/m5/development-evidence-matrix.json` (28 righe, candidato,
  progetti, stato/verdetto originali, costo, durata, classe evidenza, note
  supplementari, esplicito `diagnostic_score_transferred_to_t21=false`).

## Sintesi esiti

- I verdetti originali restano immutabili: R15/R16/R17/R25/R30/R31/R32/R33/R34
  mantengono i risultati NO_GO/STOPPED registrati anche dove esistono
  diagnostiche supplementari.
- R35 è registrata `COMPLETED` / `GO_DIAGNOSTIC` solo su P5, preservata con
  pacchetto/root/lock/owner GO.
- Costo osservato aggregato sulle righe che espongono chiamate: circa
  `4.161941 USD`; costi/durate assenti dalle root preservate restano null,
  senza inferenze.
- Nessun punteggio diagnostico è trasferito a T21 o T22.

## Contraddizioni e confini

- I documenti storici di rilascio (es. `M5-RELEASE-STATUS.md`, datato prima)
  descrivono candidati precedenti e il requisito D65; non vengono riscritti
  retroattivamente. ADR 0053 aggiunge T21 su candidato congelato e T22 su
  repository sconosciuti. Il rilascio resta **NO-GO**.
- R35 prova una catena diagnostica P5; non prova ripetibilità P1–P5 su un solo
  candidato, T21 ≥135/150, generalizzazione T22 o integrazione produttiva di
  traceability/recovery (verificata in F1/F2).
- L'esposizione incerta R69 resta separata sotto ADR 0051.

## Decisione readiness

`GO_DIAGNOSTIC` solo per R35 P5; `READY_FOR_OFFLINE_F1_F4_AND_R36_PREPARATION`;
rilascio **NO-GO** e nessuna promozione T21/T22.
