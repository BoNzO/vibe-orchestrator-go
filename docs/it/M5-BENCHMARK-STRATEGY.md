# Strategia di benchmark per la generalizzazione

Stato: preparata offline; nessuna campagna live è autorizzata da questo
documento. Bozza ADR: `docs/it/adr/0053-t20-t21-t22-generalization-qualification.md`.

## Popolazioni

Il manifest validato è `tests/benchmark/m5/populations.json` ed è verificato
dai test di `internal/benchmark`.

1. **Sviluppo (P1–P5, congelate):** solo regressione e diagnosi. Le loro
   ricette sono artefatti di benchmark congelati e non diventano guida
   preventiva per altri progetti. L'ottimizzazione specifica di P5 si ferma
   qui.
2. **Validazione:** nuovi progetti Go con capacità analoghe — fatturazione,
   permessi, ticketing, importatore CSV, worker asincrono — senza ricette
   specifiche di progetto.
3. **Blind test:** repository mai usati — gestione documenti, CLI di backup,
   migrazioni DB, motore di regole, refactoring — senza ricette, suggerimenti
   o capacità. Identità e domini blind sono disgiunti da sviluppo e
   validazione.

Go è il primo linguaggio misurato; TypeScript e Python sono fasi pianificate.
Il livello generale (ricetta `go-general` e prompt globali planner/developer/
reviewer) contiene solo capacità trasferibili. I termini di dominio dei
progetti benchmark sono esclusi da test in `internal/generalization` e
`internal/orchestrator`.

## Strategia di qualificazione

- T20: solo diagnosi/regressione su progetti noti.
- T21: qualificazione di candidato congelato (≥135/150 firmato più gate di
  rilascio).
- T22: test indipendente di generalizzazione su progetti mai visti come
  condizione aggiuntiva per il GO di produzione; 135/150 da solo non basta.

## Disegno comparativo

A OpenCode diretto, B OpenCode assistito, C0 Vibe solo capacità generali,
C1 Vibe ricette correnti di progetto, C2 Vibe regole generali più contesto
derivato dal repository. Stessi modello, requisiti, baseline e valutatore
indipendente. Metriche: run completati, requisiti soddisfatti, successo
pieno, regressioni critiche, falsi blocchi, falsi positivi, costo/tempo per
consegna valida, recuperi riusciti, interventi umani. Nessuna chiamata al
provider o lancio di campagna senza GO separato dell'owner.

## Verifica anti-overfitting (F3)

`internal/generalization/isolation_extended_test.go` estende i controlli
ermetici di invarianza a repository/package/dominio rinominati, endpoint,
campi JSON, layout directory, numero file, ID fixture, ordine requisiti e
assenza di ricetta dedicata. Scansiona inoltre i package produttivi generali
per branch di dominio benchmark. Le ricette congelate P1–P5 non sono
modificate; i progetti generici ricevono solo `go-general`. L'invarianza
ermetica non è una dichiarazione di prestazione generativa.
