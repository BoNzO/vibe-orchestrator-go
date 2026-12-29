# Politica di recupero differenziata

Stato: implementata offline e collegata al recupero produttivo degli abort
contenuti; non implica campagne live né chiamate al provider.

`internal/orchestrator/recovery_policy.go` classifica errori tipizzati in
dieci classi di recupero e associa a ciascuna una sola azione circoscritta
con traccia deterministica:

1. schema planner → correzione mirata limitata dello schema;
2. output lungo → retry limitato con output compatto;
3. errore di compilazione → riparazione mirata entro gli expected files;
4. test funzionali falliti → riparazione mirata con prova osservata richiesta;
5. review ambigua → escalation all'owner, nessun replan automatico;
6. task troppo grande → replan controllato con split solo entro il budget
   persistito di replan;
7. violazione di scope → rework mirato entro gli expected files;
8. infrastruttura → retry limitato sullo stesso scope;
9. chiamata provider incerta → stop/quarantena, mai retry o replan;
10. requisiti ambigui → escalation all'owner, nessun replan automatico.

## Integrazione produttiva (F2)

- `finishOfflineAbort` classifica gli abort contenuti per lunghezza worker
  tramite `RecoveryDecisionFor`/`ClassifyRecovery` e persiste la decisione come
  evento `execution.recovery_decision` con classe, azione, vincoli e traccia
  prima di scegliere rework o blocco. I cap di tentativi esistenti restano
  invariati; a budget esaurito si escalation e blocca senza requeue.
- La contabilità degli abort resta idempotente: una chiamata ripetuta per lo
  stesso tentativo non scrive eventi di recovery duplicati e non riprova due
  volte.
- `RecordRecoveryDecision` espone la stessa classificazione tipizzata e
  l'evento audit durevole a qualsiasi chiamante produttivo senza eseguire
  l'azione.
- I controlli equivalenti esistenti restano autoritativi: retry planner,
  batching per lunghezza worker, rifiuto diff fuori scope, verdetti review,
  stop/quarantena provider unknown e controlli di readiness remediation.
  Nessun budget, max-attempt, quarantena o autorità di esecuzione è stato
  allentato.
