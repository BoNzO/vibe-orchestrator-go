# ADR 0012 — Hardening del lock, esclusioni snapshot, diff non vuoti

**Stato:** accettato · **Data:** 2026-11-20

## Contesto

L'hardening del run lock per la review ha evidenziato tre seguiti:

1. Il lock era esclusivo di processo, ma `Loop -> replan` rientra in
   `RequestReplan` dallo stesso processo: un lock ingenuo mette in
   deadlock l'engine sulla sua stessa run.
2. Rilasciare con la sola `close()` non è deterministico: un figlio
   forkato ma non ancora `exec`'d (`go build`, `git`, gli helper dei
   test forkcano di continuo) può ancora referenziare la descrizione
   del file aperto, così una ri-acquisizione immediata può riportare
   il lock come occupato. Osservato come flaky "already running under
   another engine" nella suite parallela.
3. Lo snapshot dell'attempt calcola l'hash di ogni file git-ignored,
   incluse le dipendenze vendored (misurato: 3656 file / 62 MB di
   `node_modules` in questo repo), e un gate che scrive legittimamente
   un path ignorato (report di coverage, cache) fallisce l'attempt
   come "gate changed the worktree".
4. `ValidateDiff` accettava un diff vuoto, quindi un attempt no-op con
   `changed_files` vuoto poteva arrivare in verifying.

## Decisione

- **Il grant del lock è rientrante nello stesso processo** (contatore
  per-run) e resta esclusivo tra processi. I rilasci fanno un
  `LOCK_UN` esplicito prima di `close()`; l'acquisizione riprova
  brevemente un lock occupato: un engine vivo fallisce comunque, una
  contesa transitoria non abortisce la run. Il retry preserva la
  semantica fail-closed: non trasforma mai un lock occupato in un
  permesso. `PlanRun` e `RequestReplan` tengono lo stesso lock, così
  `vibe plan` / `vibe replan` / `vibe run` / `vibe recover` sono
  mutuamente esclusivi per run.
- **Le directory di dipendenze e cache di build sono escluse
  dall'impronta dello snapshot** (`node_modules`, `.venv`, `vendor`,
  `target`, `dist`, `coverage` e simili; match esatto del segmento,
  così i file utente con nomi simili restano hashati). Non sono mai
  lavoro dell'agente: l'hashing costa solo tempo, e le scritture dei
  gate lì non devono invalidare gli attempt. I piani non devono
  elencarle come expected files.
- **`ValidateDiff` rifiuta un diff vuoto quando sono dichiarati
  expected files.** Una task che nomina `expected_files` deve lasciare
  almeno una modifica al worktree; un attempt no-op fallisce prima di
  verifying invece di finire in review con un claim inventato.
- **PRD aggiornato** (`docs/en|it/PRD.md` §9/§10): stato fuori dal
  worktree di default.

## Conseguenze

- Nessun flake osservato in ripetute run complete parallele della
  suite; il test di esclusività cross-process continua a presidiare
  il caso reale.
- Gli snapshot degli attempt saltano decine di migliaia di file di
  dipendenze ma continuano a fingerprintare ogni altro path ignorato
  (`.env`, stato del servizio).
- Gli attempt no-op vuoti sono respinti al gate, non dibattuti in
  review.
