# Revisione evidenza FR-01 M5 (R9 attempt 1)

Stato: causa radice confermata e corretta con una modifica deterministica dei
prompt dei reviewer e un test ermetico di regressione, 2026-12-17. Nessun
rerun live è stato eseguito; R9 resta l'ultimo dry run e il NO-GO per i 45 run
misurati resta in vigore finché non sono registrati i restanti prerequisiti del
protocollo e una nuova decisione owner.

## Evidenza osservata

Fixture R9: `phaseb-r9-20261217T083932Z` (dry run non conteggiato, arm C). Il
task pianificato `rZHJ5LWM.v1.tVDE` mappa `requirement_ids: ["FR-01"]`.
L'attempt 1 (`att_01400wyr7dg94amgbvmg`) ha superato il manifest di verifica
task-scope attendibile `vman_45xtkwc2d8r4w3t85ywg`, ha prodotto il candidato
`d51d76c1c000eae53a6489a4fd9a75b6b2f670bf` e ha raggiunto la review R/X.

| Review | Verdetto | `requirement_evidence` persistito | Osservazione |
|---|---|---|---|
| R `rev_cnqpsexgc76273ja04pg` (`plan`) | `APPROVE` | `{"detection": "...", "error_code": "...", "flag": "...", "no_output_before_failure": "..."}` | Le chiavi sono etichette dei criteri di accettazione, non l'ID requisito mappato `FR-01`. |
| X `rev_8ced09e6hnz8xkg24cg0` (`build`) | `APPROVE` | `{}` | La rationale afferma: `The task supplied no requirement IDs, so requirement_evidence is an empty object.` |

Il gate di approvazione ha poi registrato `task.rework` con
`approval gate failed: orchestrator: missing evidence for requirement FR-01`.
Nessuna approvazione o delivery è stata emessa.

## Causa radice

I prompt R9 effettivamente persistiti
`run/prompts/review-rZHJ5LWM.v1.tVDE-1-plan.md` e
`...-1-build.md` contenevano solo task ID/titolo, file attesi del task e
riepilogo gate. Mancavano descrizione del task, criteri di accettazione,
requirement ID mappati e contesto PRD.

In `internal/orchestrator/reviewer.go` alla revisione R9:

- `BuildReviewPrompt` non elencava mai i requirement ID e non istruiva il
  reviewer a mappare `requirement_evidence` sugli ID requisito;
- `BuildSupervisorPrompt` chiedeva di mappare l'evidenza per ogni requirement ID
  mappato senza mai nominare gli ID mappati.

Il modello non poteva quindi sapere che `FR-01` era la chiave richiesta. Si
tratta di una omissione deterministica del prompt dell'harness, non di un
rifiuto del modello e non di una mappatura mancante nel piano. L'invariante I2
del gate di approvazione ha funzionato come previsto: `CanApproveTask` ha
rifiutato l'approvazione perché l'evidenza persistita non conteneva `FR-01`,
attivando il rework. L'attempt 2 ha ricevuto lo stesso prompt incompleto; R/X
hanno restituito REWORK fondato e il task è stato bloccato prima del confine di
15 minuti, quindi non c'è stato timeout.

## Fix e test di fissaggio

- Entrambi i prompt dei reviewer includono ora il contratto autorizzato
  condiviso del task (`writeReviewTaskContract`): descrizione, criteri di
  accettazione e requirement ID mappati.
- Entrambi i prompt richiedono che `requirement_evidence` usi ogni requirement
  ID mappato come chiave con evidenza non vuota. Esclusione dallo scope,
  framing untrusted-data e validazione dello schema restano invariati.
- `TestReviewPromptsCarryRequirementEvidenceMapping` falliva prima del fix e
  passa dopo; `TestReviewPromptScopeIsTheTask` mantiene fissato il guardrail
  fuori scope.
- L'invariante `I148` registra il contratto dei prompt.

R9 non è stato modificato. Il fix è verificato solo ermeticamente; nessuna
chiamata provider o dry run live è stato eseguito per osservare una
approvazione post-fix.
