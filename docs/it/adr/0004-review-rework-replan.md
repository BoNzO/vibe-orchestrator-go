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
  emette un verdetto tipizzato. Output delle review ed evidenze dei gate
  non sono mai fidati “a memoria”: `BuildApprovalInput` deriva requirement,
  esiti dei gate, verdetto ed evidenze solo dalle righe persistite, e il
  verdetto X deve provenire da una review registrata sotto il nome
  dell’agente supervisore.
- **Approvazione solo se derivata e verde.** `ApplyTaskApproval` rifiuta
  se un gate è rosso, se X non ha detto APPROVE, se mancano evidenze per
  un requirement mappato o se esiste un finding critico. Un tentativo
  fallito lascia il task aperto per un rework limitato.
- **Rework limitato ed esplicito.** I tentativi sono contingentati per
  task con un detector di assenza di progresso (lo stesso gate che
  fallisce due volte di fila blocca il task invece di bruciare il
  budget); tornare a `ready` richiede un passo esplicito e auditato
  (`ReadyForRetry`).
- **Replan versionati, mai silenziosi.** Solo una run bloccata può fare
  replan (`RequestReplanTransition`: blocked → planning, non disponibile
  sulla macchina generica), lo snapshot PRD deve essere identico, i
  replan sono contingentati, ogni versione del piano salva il testo
  canonico e gli ID dei task sono namespaced per versione così la storia
  è preservata e le collisioni impossibili.
- **`expected_files` come allowlist, applicata due volte.**
  `ValidateDiff` rifiuta ogni modifica fuori dagli `expected_files` del
  task, e una seconda validazione gira dopo i gate, così uno step di
  verifica che scrive file non può far arrivare modifiche non revisionate
  in `verifying`.
- **Gate con env filtrato e kill del process group più drain limitato.**
  Un nipote che sopravvive al figlio può ritardare il verdetto ma non
  bloccarlo mai; un drain incompleto fa fallire il gate invece di
  produrre evidenze parziali.

## Conseguenze

- Loop E7: review → (approve | rework → retry | block | replan).
- Skip di lavoro in scope e planning senza approvazione restano
  impossibili via transizioni generiche; richiedono i percorsi protetti.
