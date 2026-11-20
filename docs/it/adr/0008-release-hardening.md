# ADR 0008 — Hardening di release: versioni, segnali, path portabili

**Stato:** accettato · **Data:** 2026-11-20

## Contesto

E11 chiude la v1 con la readiness di release: binari riproducibili,
versione stampata, interruzione graceful, validazione path sicura su
Windows e CI sia su Ubuntu che Windows. Nessun cambio di comportamento
per l'engine.

## Decisione

- **Versioni stampate.** `vibe version` stampa il `CORE_VERSION`
  passato via `ldflags` (`dev` senza stamp). `make dist`
  cross-compila linux/darwin/windows × amd64/arm64 con lo stamp e
  scrive `SHA256SUMS.txt`; il tag resta manuale e firmato.
- **SIGINT/SIGTERM fermano tra un task e l'altro.** Il loop `run`
  usa un context signal-aware; ogni attempt committa atomicamente,
  così l'interruzione non lascia mai stato semi-scritto.
- **Validazione path host-independent.** Lo storage path rifiuta
  drive letter, prefissi UNC e `..` su entrambi i separatori su
  qualsiasi host, così una config validata su Unix resta sicura su
  Windows.
- **La CI Windows esegue build, vet e l'intera suite.** I test che
  richiedono lo stub sh del quality gate skippano esplicitamente
  su Windows invece di fallire; il gate obbligatorio resta invariato.
- **Il processo di release è documentato in bilingue** (`RELEASE.md`,
  coperto dal contratto di pairing docs) con la checklist §14
  mappata su test e comandi esatti.

## Conseguenze

- E11: `make dist` + `RELEASE.md` + ADR-0008 completano la roadmap v1
  (E0–E11). La distribuzione resta un passo umano separato ed
  esplicito.
