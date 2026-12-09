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

- H.2–H.5 parziali: symlink/hardlink/device, registry allow/deny, DNS/proxy,
  CPU/RAM/PID/OOM, immagini runtime-incompatibili e l'intera matrice ingress
  CLI/Web sono pinnate ermeticamente (I88–I97), non eseguite live.
- Una tool call negata va in quarantena `launch_uncertain` per design (ADR 0026).
- Nessuna chiamata real-provider o a peer-agent reale è stata fatta; tutte le
  campagne live usano l'upstream sintetico in-process.

## Blocco di sign-off (owner)

```
decisione: GO | NO-GO | DEFER
scope: Hardened V1 (isolamento + verifica + maturità operativa)
rif. evidenze: docs/en/evidence/*.yaml, M2-FINAL-REPORT.md, report M3/M4
residui accettati: H.2-H.5 parziali, SMOKE reale, M3.5, pilota FreeHand
data / firma:
```
