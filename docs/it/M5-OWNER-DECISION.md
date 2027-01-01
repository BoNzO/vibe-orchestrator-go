# Decisione finale owner M5 — GO

Stato: decisione finale owner registrata il 2026-12-17. Questo è un record di
decisione post-approvazione; non modifica i digest congelati di
protocollo/freeze/ratifica né il commit candidato approvato
`b332a0b7bcf58095c2a52da71a21e710de723d7d`. Nessun run misurato è stato avviato
durante la registrazione di questa decisione.

## Approvazioni e condizioni chiuse

Il 2026-12-17 l'owner ha registrato le seguenti decisioni:

1. **Fattibilità / versione protocollo:** nuova versione prospettica del
   protocollo con **deadline di campagna di 12 ore**, che sostituisce
   prospetticamente quella di un'ora. R2–R9 restano evidenza storica invariata
   dei dry-run.
2. **Corpus, rubrica ed evaluator:** approvati i cinque PRD P1–P5, la rubrica a
   50 criteri, l'identità evaluator **Francesco Marconi** e il roster protetto
   sigillato, subordinatamente alla verifica di manifest/firma. Verifica passata:
   manifest `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592`,
   `Good "m5-protected" signature for francesco`.
3. **Ambiente e protocollo:** approvati il manifest ambiente, le configurazioni
   statiche C P1–P5 congelate (`manifest.json` SHA-256
   `6a03e105ef877b078d52b6db7e18b93df119ff8a55c59590892bd49a9b9edfcb`), il
   trattamento esplicito **provider-default, non misurato indipendentemente**, per
   le impostazioni modello non esposte, il runtime evaluator host-side sigillato
   senza immagine OCI separata, e i digest aggiornati di protocollo/freeze/ratifica.
4. **Decisione finale:** **GO** per i 45 run misurati contro il commit di codice
   esatto `b332a0b7bcf58095c2a52da71a21e710de723d7d` e il digest corpo protocollo
   `dfa46887f337a67be948bdbb7371d712229c3a53ac80e8bb903d361f4bf42020`.

## Candidato e digest approvati

| Artefatto | Valore |
|---|---|
| Candidato codice/commit approvato | `b332a0b7bcf58095c2a52da71a21e710de723d7d` |
| SHA-256 file protocollo | `c8a83bfde5d769a0562f4723d55274f1214b202b36ff81f0b33b20d15a354a3c` |
| SHA-256 corpo protocollo (riga digest omessa) | `dfa46887f337a67be948bdbb7371d712229c3a53ac80e8bb903d361f4bf42020` |
| SHA-256 record freeze | `3ecc61f17f0c83d5ea9890e4e651142e0b802c93acd22c83471dff2de550cb93` |
| SHA-256 record ratifica | `de17a1254d08d45074a24fcc44eeedae59da3232fcac7dc8eab6d0be8464a176` |
| SHA-256 corpus PRD | `24fb2935278a6d33e4eaba5bf8f98c088e7f3919d60226d37374272ac6692fea` |
| SHA-256 baseline lock | `3fcd283fa7e7d9ba4b1980b8076b994476cd59762007e428bb3fca818747f61e` |
| SHA-256 rubrica evaluator JSON | `e9a12e76505d1e19a74711bc08dbdded88d6cbb5b52aadbbfc535dbb1d703fe5` |
| SHA-256 manifest evaluator protetto | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` |
| SHA-256 manifest config statiche arm C | `6a03e105ef877b078d52b6db7e18b93df119ff8a55c59590892bd49a9b9edfcb` |
| Gate checkout pulito | `GOTOOLCHAIN=go1.27.5 make check` → GATE GREEN, coverage 79,7% (floor 79%) |
| Host `vibe` SHA-256 / VCS | `926cc62b87b1b493798720d765f838415a0eb9f03f1dd9c3393cde27adaf2693`; `vcs.revision=b332a0b...`, `vcs.modified=false` |
| SHA-256 controller guest | `1965839d340cfc18e702654a49d6e5b376754460dd2599d250d43cc0e4001da7` |
| SHA-256 relay | `83b35b5f844f8398d5460e48a23b2c6ec295e7a737abcde2414b4dbae21ec612` |
| Digest OpenCode `1.18.34` | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |

## Confini mantenuti

- La fase dry-run resta chiusa; R9 è l'ultimo dry run e nessun R10 è previsto.
- I limiti live restano espliciti: l'arm C non ha mai completato né consegnato;
  non esiste osservazione live oltre 15 minuti (R9 terminato a 13m17s per rework
  fondato).
- I test ermetici non sono rappresentati come prova live; R2–R9 non sono
  risultati misurati.
- Questo GO autorizza a pianificare i 45 slot misurati e la valutazione
  indipendente; nessuno slot misurato è stato eseguito durante la registrazione
  di questa decisione.
- I limiti dichiarati nel manifest ambiente restano registrati (default provider
  non misurati indipendentemente; config statiche arm C congelano il wall budget
  di 12 ore; evaluator è il runner host-side sigillato).
