# ADR 0004 — Reviewer, supervisione, rework limitato e replan versionato

**Stato:** accettato · **Data:** 2026-11-19

## Contesto

Dopo che un tentativo dello sviluppatore supera i gate, una review
indipendente (R) e il supervisore (X) devono decidere l’esito del task
senza reintrodurre auto-approvazione, loop infiniti o modifiche silenziose
al piano.

## Decisioni

- **Due review per tentativo, entrambe persistite.** R (opzionale, sola
  lettura) segnala problemi concreti; X (obbligatorio, sola lettura)
  riceve i finding di R ed emette un verdetto tipizzato. R e X hanno nomi
  agente distinti; una modifica del worktree da parte di un reviewer
  blocca il task. Output delle review ed evidenze dei gate
  non sono mai fidati “a memoria”: `BuildApprovalInput` deriva requirement,
  esiti dei gate, verdetto ed evidenze solo dalle righe persistite, e il
  verdetto X deve provenire da una review registrata sotto il nome
  dell’agente supervisore. Anche le evidenze richieste per approvare
  devono provenire da X, non da R.
- **Approvazione solo se derivata e verde.** `ApplyTaskApproval` rifiuta
  se un gate è rosso, se X non ha detto APPROVE, se mancano evidenze per
  un requirement mappato o se esiste un finding critico. Un tentativo
  fallito lascia il task aperto per un rework limitato.
- **Rework limitato ed esplicito.** I tentativi sono contingentati per
  task. Lo stesso exit code di un gate non dimostra assenza di progresso
  e non riduce il budget di retry configurato. Il ritorno a `ready` è auditato.
- **Replan versionati, mai silenziosi.** Solo una run bloccata può fare
  replan (`RequestReplanTransition`: blocked → planning, non disponibile
  sulla macchina generica), lo snapshot PRD deve essere identico, i
  replan sono contingentati, ogni versione del piano salva il testo
  canonico e gli ID dei task sono namespaced per run e versione. La
  chiusura considera solo il piano attivo; i vecchi task bloccati restano
  nello storico.
- **`expected_files` come allowlist, applicata due volte.** Uno snapshot
  dei contenuti prima dell’agente separa le sue modifiche dal lavoro già
  approvato e non committato. `ValidateDiff` rifiuta modifiche fuori dagli
  `expected_files`; uno snapshot dopo i gate rifiuta anche la riscrittura
  di un file già dichiarato dal task.
- **Gate finale eseguito nella chiusura.** `ApplyRunCompletion` esegue il
  comando e registra l’hash reale dell’output. Il chiamante non può
  dichiarare un exit code o un hash positivo.
- **Gate con env filtrato e kill del process group più drain limitato.**
  Un nipote che sopravvive al figlio può ritardare il verdetto ma non
  bloccarlo mai; un drain incompleto fa fallire il gate invece di
  produrre evidenze parziali.

## Conseguenze

- Loop E7: review → (approve | rework → retry | block | replan).
- Skip di lavoro in scope e planning senza approvazione restano
  impossibili via transizioni generiche; richiedono i percorsi protetti.
