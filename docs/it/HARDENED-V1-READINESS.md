# Hardened V1 — readiness di release (2026-12-09)

Stato: **NON ANCORA FIRMATA.** Questa pagina è l'indice delle evidenze per la
decisione dell'owner; nulla qui sostituisce il sign-off.

## Gate

| Gate | Stato | Evidenza |
|---|---|---|
| `make check` (lint, deadcode, docs contract, eval corpus, test, coverage ≥ 79, segreti, vulns) | **VERDE** | log del gate; S3 = 110 invarianti |
| Matrice failure ermetica | PASS (insieme dichiarato) | report M3/M4 |
| Matrice failure live | FM-08, FM-09, FM-10-L, FM-12-L PASS; FM-22 PASS (integrazione host); FM-06/07 live in M2 §22 | `docs/en/evidence/` |
| H.2–H.5 live | **PARZIALE** — solo i sottoinsiemi eseguiti, limiti in ogni card | `H-2-L`, `H-3-L`, `H-4-L`, `H-4B-L`, `H-5-L` |
| SMOKE con agente reale (`docs/en/SMOKE.md`) | **PENDING OWNER** — richiede un modello reale autenticato (pagato); non autorizzato in questa sessione | — |
| M3.5 real provider (FM-14–17, 23, 24) | **PENDING INPUT OWNER** (key file, evidenza budget 0 USD) | `docs/it/M3-5-REAL-PROVIDER-RUNBOOK.md` |
| Pilota FreeHand (≤ 50 USD) | **PREPARATO, NON ESEGUITO** — harness + adapter + runbook; attende il percorso provider | `docs/it/FREEHAND-PILOT-RUNBOOK.md` |
| Distribuzione | `make dist` produce sei target con SHA256SUMS | `dist/` (non committato) |
| Documentazione | bilingue; contatori invarianti e contratto aggiornati | repo |

## Limiti noti portati al sign-off

- H.2–H.5 sono state completate live il 2026-12-09 (card `H-2-L…H-5-L`); i
  limiti residui sono dichiarati per card: immagini runtime-incompatibili
  irraggiungibili per policy del digest pinnato, matrice ingress Web completa e
  saturazione CPU restano ermetiche/attestate, e una tool call negata va in
  quarantena `launch_uncertain` per design (ADR 0026).
- Run real-provider eseguite entro i cap owner (baseline M3.5 e pilota
  FreeHand); nessun traffico provider illimitato è rivendicato.

## Blocco di sign-off (owner)

```
registrato: GO, owner, 2026-12-09 - per l'insieme di evidenze M2-M4 e le
  campagne live elencate sopra
scope: quell'insieme di evidenze; residui indicati sotto
perimetro: NON è accettazione della release hardened v1. Le caselle in
  docs/en/grill/RELEASE-ACCEPTANCE.md restano aperte, M5 non è dimostrata, e la
  release hardened non è valutata né dichiarata accettata qui.
residui: limiti H.2-H.5 come dichiarati per card; SMOKE via baseline reale
  M3.5; pilota FreeHand eseguito con NO-GO sullo switch di ruoli.
```
