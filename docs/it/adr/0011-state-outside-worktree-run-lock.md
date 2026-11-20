# ADR 0011 — Stato fuori dal worktree, lock di run, recovery del planning

**Stato:** accettato · **Data:** 2026-11-20

## Contesto

Una review senior successiva ha trovato tre difetti strutturali con un
tema comune: l'engine si fida dell'operatore dove potrebbe verificare.

1. Lo state database vive in `.vibe/state.db`, dentro il worktree
   hashato. Checkpoint WAL o un writer concorrente possono riscrivere
   il file principale durante un attempt, e `ValidateDiff` fallisce
   l'attempt come manomissione vietata. Le esclusioni coprono solo i
   sidecar WAL/SHM.
2. Nulla impedisce due processi `vibe run` sulla stessa run: non
   esiste alcun controllo di ownership, i lease sono per-task, quindi
   due engine eseguono task diversi in parallelo sullo stesso
   worktree, violando l'esecuzione seriale. Anche `vibe recover`
   contro un engine vivo non è impedito; il fencing token non può
   provare la liveness perché i lease non vengono mai rinnovati
   durante un attempt.
3. Un crash durante il planning lascia la run in `planning` per
   sempre: `plan` richiede `created`, `replan` richiede `blocked`,
   `resume` richiede una run parcheggiata, `run` rifiuta il resto e
   `recover` lascia `planning` intatto.

## Decisione

- **Stato di default fuori dal worktree.**
  `contracts.DefaultStatePath` risolve uno `storage.path` vuoto in
  `<XDG_STATE_HOME>/vibe/<workspace>-<hash>/state.db`
  (`%LOCALAPPDATA%/vibe` su Windows). Un path esplicito resta relativo
  al workspace per compatibilità; i path assoluti restano rifiutati
  così la config non può dirottare lo stato su percorsi di sistema.
  Se è selezionato il default ma esiste un legacy `.vibe/state.db`,
  viene riusato il legacy con un warning su stderr invece di
  biforcare silenziosamente lo stato. I test fissano
  `XDG_STATE_HOME` su una temp dir.
- **Un solo engine per run, imposto da un file lock.**
  `Loop`, `PlanRun` e `RequestReplan` tengono un `flock` esclusivo non
  bloccante su `.vibe/runs/<id>/.engine.lock` per l'intera operazione
  (`LockFileEx` su Windows); un secondo engine fallisce subito con un
  messaggio chiaro. Il file di lock ha contenuto stabile, quindi gli
  snapshot non lo vedono mai cambiare. Il grant è rientrante nello
  stesso processo (così funziona `Loop -> replan`) ed esclusivo tra
  processi. Il rilascio usa un `LOCK_UN` esplicito prima di `close`:
  la sola `close()` non è un rilascio affidabile quando un figlio
  forkato ma non ancora `exec`'d trattiene ancora la descrizione del
  file aperto. L'acquisizione riprova brevemente un lock occupato (un
  engine vivo fallisce comunque). `RecoverRun` verifica lo stesso
  lock e rifiuta un engine vivo, imponendo la precondizione finora
  solo documentata ("assicurati che il motore precedente sia fermo").
- **Il recovery resetta il planning interrotto.**
  `RecoverRun` riporta una run in `planning` a `created` quando non
  esiste alcuna versione di piano (così `vibe plan` riprova) o a
  `blocked` altrimenti (così `vibe replan` o resume procedono), con
  audit `run.planning_reset` / `run.blocked`. L'edge
  `planning → created` è aggiunto alla tabella delle transizioni.

## Conseguenze

- Lo stato dell'engine non può più invalidare i diff del worktree;
  engine concorrenti e race recover-vs-live falliscono chiusi con
  errori espliciti.
- Le finestre di crash durante il planning sono recuperabili con i
  comandi esistenti; niente più modifiche manuali al DB.
- I workspace esistenti continuano a funzionare (path legacy +
  warning); quelli nuovi ottengono il default esterno in automatico.
- Il comando `vibe replan` resta rinviato a una milestone separata,
  come deciso.
