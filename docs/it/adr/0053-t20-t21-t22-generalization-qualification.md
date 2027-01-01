# ADR 0053 — Strategia T20/T21/T22 e qualificazione della generalizzazione

Stato: **ACCETTATA (2026-12-29)** — approvazione owner registrata in
`docs/en/M5-OWNER-APPROVAL-T20-T21-T22-STRATEGY.md`. Ogni campagna live,
inclusi T20 diagnostico, T21 di qualificazione e T22 di generalizzazione,
richiede comunque un proprio GO esplicito separato dell'owner e pacchetto/root
congelati.

## Contesto

R8–R30 sono evidenze diagnostiche storiche preservate. La crescita ripetuta
di ricette specifiche P5 (5.808 byte per P5 contro 1.030–1.280 per P1–P4)
ha ridotto il rischio di overfitting sulla dimensione dei prompt ma non ha
dimostrato resilienza generale. La soglia firmata ≥135/150 misura solo
criteri di progetti noti: da sola non prova la generalizzazione a
repository mai visti, e le ricette di progetto non devono diventare guida
preventiva per nuovi progetti.

## Decisione

1. **T20 — diagnosi e regressione su progetti noti.** T20 resta solo
   diagnostico/regressione sui cinque progetti di sviluppo P1–P5 con ricette
   congelate; i risultati non si trasferiscono a punteggi T21 o T22.
   L'ottimizzazione della ricetta P5 è congelata; nessun ulteriore
   micro-fix specifico P5. Nuove campagne T20 richiedono pacchetto, root,
   GO e lock dedicati.
2. **T21 — qualificazione di candidato congelato.** Un candidato è
   qualificato solo sullo stesso commit congelato con valutazione
   indipendente firmata ≥135/150 su tutti i criteri applicabili, tutti i
   gate di rilascio/sicurezza verdi ed evidenze storiche preservate. T21 non
   sostituisce una misura di generalizzazione e non autorizza da solo la
   produzione.
3. **T22 — test indipendente di generalizzazione come condizione
   aggiuntiva.** Oltre a T21, il candidato congelato deve superare un test
   indipendente di generalizzazione su repository mai usati per sviluppo o
   authoring delle ricette. T22 usa una popolazione tenuta fuori dallo
   sviluppo senza ricette preventive specifiche; il fallimento su progetti
   mai visti blocca la qualificazione di produzione anche con T21 ≥135/150.
   La soglia 135/150 da sola è quindi insufficiente per il GO di produzione.
4. **Popolazioni di benchmark e isolamento.** Sviluppo (P1–P5, congelate),
   validazione (nuovi progetti con capacità analoghe: fatturazione, permessi,
   ticketing, importatore CSV, worker asincrono) e blind test (repository
   inutilizzati: gestione documenti, CLI di backup, migrazioni DB, motore di
   regole, refactoring) restano disgiunte. Go è il primo linguaggio misurato;
   TypeScript e Python seguono in una fase successiva. Le ricette specifiche
   di progetto sono artefatti di regressione per lo sviluppo, mai input
   preventivo per validazione o blind.
5. **Disegno comparativo (solo preparazione offline fino a GO).** Stesso
   modello, requisiti, baseline del repository e valutatore indipendente per:
   - **A** OpenCode diretto;
   - **B** OpenCode assistito;
   - **C0** Vibe solo capacità generali;
   - **C1** Vibe ricette correnti di progetto;
   - **C2** Vibe regole generali più contesto derivato dal repository.
   Metriche: run completati, requisiti soddisfatti, successo pieno,
   regressioni critiche, falsi blocchi, falsi positivi, costo/tempo per
   consegna valida, recuperi riusciti, interventi umani. Indipendenza del
   valutatore e baseline identiche sono obbligatorie; nessuna chiamata al
   provider né lancio di campagna senza GO separato dell'owner.

## Conseguenze

- Verdetti storici, pacchetti, esposizioni incerte ed evidenze R8–R30
  restano intatti e in sola lettura.
- Pulizia contaminazione P1, tracciabilità copertura funzionale, recupero
  differenziato e manifest popolazioni sono prerequisiti preparati offline
  prima di qualsiasi nuova richiesta di GO.
- Questa bozza non cambia policy live, punteggi, budget o stato di
  qualificazione.
