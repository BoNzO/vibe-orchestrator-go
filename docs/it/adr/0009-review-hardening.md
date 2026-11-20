# ADR 0009 — Hardening da review: snapshot, skip, resume, hold

**Stato:** accettato · **Data:** 2026-11-20

## Contesto

Una review senior del codebase E0–E11 ha trovato quattro difetti reali
e path di controllo morti. Il più grave: l'audit dei file ignorati faceva
fallire gli attempt in corso a ogni lettore SQLite concorrente
(dashboard aperta, `vibe status`), perché i sidecar WAL/SHM venivano
fingerprintati come modifiche del worktree.

## Decisione

- **Gli snapshot escludono i sidecar WAL/SHM (e journal) di SQLite,
  mai il file del database.** Ogni connessione riscrive i sidecar —
  incluso il polling in sola lettura del dashboard — quindi il
  loro fingerprinting invalida gli attempt per attività non correlate.
  Il file principale resta hash-ato: la manomissione diretta dello
  state da parte dell'agente viene comunque rilevata, e i regression
  test `ignored service state` continuano a passare.
- **Una dipendenza skippata soddisfa i dipendenti.** Skippare lavoro
  in-scope deve far proseguire la run; il completamento considerava
  già gli skip come done, e ora lo scheduler è d'accordo invece di
  andare in deadlock.
- **Il resume è blindato dal lavoro stranded, non dallo stato.**
  Una run bloccata (o in verifying) riparte solo se nessun task del
  piano attivo è in running e nessun lease è aperto; altrimenti serve
  prima `vibe recover`. `RecoverRun` parcheggia come `paused` le run
  senza nulla da riconciliare, invece di bloccarle senza via d'uscita.
- **Il loop riprende le review cadute.** Un task rimasto `verifying`
  con un attempt riuscito rientra in review invece di bloccare la
  run; qualsiasi altro stato bloccato lì dentro blocca esplicitamente.
- **I budget attempt a livello run sono enforceati.** `StartRun`
  persiste un cap derivato da allowance per-task × task del piano
  attivo, e il loop lo controlla prima di schedulare nuovo lavoro —
  ma mai come precondizione per completare lavoro già approvato. Il
  budget replan resta enforceato solo al momento del replan, così un
  allowance esaurito non può arenare una run completabile.
- **`awaiting_human` è raggiungibile.** `vibe hold` e `POST
  .../hold` parcheggiano una run in attesa di giudizio umano,
  distinto dalla pausa operatore; `resume` e il loop gestiscono già
  lo stato in entrata e in uscita.

## Conseguenze

- Una dashboard aperta non fa più fallire gli attempt; gli skip
  sbloccano i dipendenti; le run bloccate ripartono se pulite e
  chiedono il recovery se stranded; review e verifiche interrotte
  da un crash si completano invece di andare in deadlock.
- Rimosso codice morto: `internal/health`, `IsTerminalTask`,
  `opencode.Result.UnknownTypes`, `EnsureBudget`, `RunUsage`,
  `RecordUsage`, `CheckRunWallBudget` (sostituito da
  `CheckRunBudget`).
