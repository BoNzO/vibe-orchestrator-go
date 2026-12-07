# ADR 0037 — Pianificazione agentica con scope di esecuzione offline

**Status:** ACCETTATO (2026-12-07). L'implementazione del launcher isolato X/R è pendente.
**Decisioni collegate:** D3, D8, D15–16, D34, D36–37, D50; ADR 0021, 0022, 0026, 0027, 0036.

## Contesto

Phase B autorizza uno scope di esecuzione offline (workspace e baseline) e una
invocazione offline, poi forza il piano a essere input deterministico del
proprietario (`planner.go` rifiutava ogni scope offline senza
`DeterministicPlan`). Quel guard rendeva H.1 impossibile: l'architetto X non
pianificava mai e il reviewer R restava disabilitato dietro un oracolo
sintetico.

Lo scope delimita *dove e contro cosa* una run può eseguire. Non decide chi
produce il piano. L'approvazione del proprietario resta il confine di
autorizzazione ed era già obbligatoria per i piani deterministici.

## Decisione

1. Uno scope offline può accompagnare entrambe le fonti del piano:
   - input deterministico del proprietario, oppure
   - un planner agentico isolato (X) configurato con `Executable` e `Agent`.
2. Uno scope offline senza alcuna fonte fallisce ancora chiuso.
3. Una invocazione offline richiede uno scope offline; non richiede più un
   piano deterministico, perché configura l'esecuzione, non la pianificazione.
4. L'approvazione del proprietario resta obbligatoria. I piani agentici passano
   gli stessi controlli di copertura e DAG dei piani deterministici.
5. X e R devono girare isolati (permessi di container separati da Y e dal
   gate), con X/R in sola lettura. Finché quel launcher non è cablato, Phase B
   mantiene il piano deterministico e `ReviewerEnabled=false`; questo ADR non
   indebolisce l'isolamento da solo.

## Conseguenze

- Il guard del planner non blocca più il wiring di H.1.
- Il launcher isolato X/R nei container, il wiring di produzione di Phase B e
  la prova live di H.1 restano necessari prima di attestare H.1.
- Nessun comportamento esistente dei piani deterministici cambia: approvazione,
  validazione e persistenza sono condivise.

## Addendum: chiusura verificata degli intent read-only

X e R non introducono una seconda API di chiusura. L'output è decodificato sul contratto del ruolo (`contracts.DecodePlan`, `contracts.DecodeReview`) dal controller host fidato, chiuso come `reconciled` con l'hash dell'output come evidence, legato come execution result (candidate ref = checkpoint stagato, candidate commit = snapshot esportato) e infine completato con `CompleteVerifiedExecutionResult`. Il completamento è auditato (`execution.result.verified`) e, come per il worker, un intent read-only reconciled ma non completato blocca la successiva ammissione. L'invariante di quarantena resta intatta.
