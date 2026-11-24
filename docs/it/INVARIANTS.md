# Invarianti (contratto v1)

Ogni invariante qui sotto è imposto nel codice **e** fissato da almeno
un test che fallisce in modo esplicito quando si rompe. Una modifica che
ne viola uno è un bug, non un tradeoff. Se il comportamento deve
cambiare, l'invariante si rinegozia esplicitamente (ADR) prima del
codice.

`make check` esegue tutta la suite; i nomi dei test sono il contratto.

| ID | Categoria | Invariante | Imposto da (codice) | Fissato da (test) |
|---|---|---|---|---|
| I1 | state | Al massimo un engine lavora una run: `run`, `plan`, `replan` e `recover` sono mutuamente esclusivi per run, rientranti solo nello stesso processo. | `orchestrator/runlock.go` | `TestAcquireRunLockReentrantSameProcess`, `TestAcquireRunLockExclusiveAcrossProcesses` |
| I2 | authz | Nessun task è approvato senza gate verde, verdetto `APPROVE` del supervisore ed evidence per ogni requisito mappato; un task con una decisione di skip pendente non viene mai schedulato. | `orchestrator/approval.go` (`CanApproveTask`), `orchestrator/transitions.go` (`ApplyTaskApproval`) | `TestCanApproveTask`, `TestApplyTaskApprovalRequiresSupervisorEvidence`, `TestApplyTaskApprovalEndToEnd`, `TestApplyTaskApprovalRejects`, `TestLoopDefersTaskWithPendingSkip` |
| I3 | gate | Il diff del worktree è sottoinsieme di `expected_files`, non contiene path riservati o in fuga, e non è vuoto quando sono dichiarati expected files. | `gates/diff.go` (`ValidateDiff`) | `TestValidateDiff`, `TestValidateDiffRequiresRealChange`, `TestCollectChangesReportsRenameBothSides` |
| I4 | secrets | Nessun segreto raggiunge eventi, log o estratti dei gate: chiavi e valori sono redatti sia dal path regex sia da quello riflessivo. | `logging/logging.go` (`Redact`, `RedactValue`) | `TestRedactSecrets`, `TestRedactValueNested`, `TestRedactValueTyped`, `TestRedactAuthorizationCode`, `TestRedactValueNestedTypedStrings`, `TestRedactValueArrayKeepsType`, `TestRedactValueNilAndZero` |
| I5 | recovery | Un crash in qualunque stato è recuperabile con la CLI: gli attempt `running` diventano `unknown`, le run pulite si parcheggiano, il planning interrotto si resetta. | `orchestrator/engine.go` (`RecoverRun`) | `TestRecoverRunMarksUnknown`, `TestRecoverRunStaleRunningStates`, `TestRecoverRunPreservesNewerLease`, `TestRecoverParksCleanRunAsPaused`, `TestRecoverPlanningRunWithoutVersionsResetsCreated`, `TestRecoverPlanningRunWithVersionsBlocks`, `TestLoopBlocksReplanWithoutPRDSnapshot`, `TestMigrateRefusesNewerDatabase` |
| I6 | gate | `completed` è irraggiungibile senza tutti i task del piano attivo approvati/skippati e un gate finale verde; i gate dei task e quello finale eseguono `scripts/check` senza argomenti, incluso il race detector. | `orchestrator/status.go` (`CompleteRunTransition`), `orchestrator/transitions.go` (`ApplyRunCompletion`), `gates/gates.go` (`ValidateMandatoryGateCommand`), `contracts/config.go` (`hasScriptsCheck`) | `TestCompleteRunTransitionGuarded`, `TestApplyRunCompletion`, `TestLoopBlocksWhenFinalGateFails`, `TestValidateMandatoryGateCommand`, `TestLoadConfigRejects` |
| I7 | coverage | Ogni ID requisito del PRD è coperto dal piano, oppure la run è rifiutata; gli schemi di ID misti sono rifiutati prima di qualsiasi agente. | `contracts/prd.go`, `contracts/validate.go` (`CheckCoverage`), `orchestrator/planner.go` | `TestCheckCoverage`, `TestPlanRunRequiresRequirementIDs`, `TestPlanRunRejectsMixedIDScheme`, `TestFindStrayRequirementIDs`, `TestExtractIgnoresTechnicalTokens` |
| I8 | recovery | Il recovery è idempotente: eseguirlo due volte non cambia nulla e non aggiunge attempt. | `orchestrator/engine.go` (`RecoverRun`) | `TestRecoverRunIdempotent` |
| I9 | budget | I budget crescono soltanto e non bloccano mai la chiusura: il cap attempt run-level è alzato dai replan, mai abbassato, e il completamento non è mai gated da esso. | `storage/budget.go` (`BumpAttemptCap`), `orchestrator/engine.go` (`CheckRunBudget`) | `TestBumpAttemptCap`, `TestRequestReplanRaisesAttemptCap`, `TestBudgetEnforceAndRecord`, `TestLoopEnforcesAttemptBudget`, `TestApplyTaskTransitionRejectsCountRegression` |
| I10 | isolation | Nulla viene scritto fuori dal workspace e nessun path fugge o tocca directory riservate. | `fsx/fsx.go` (`Contain`, `RunDir`), `contracts/paths.go` | `TestContainAllowsInside`, `TestContainRejectsTraversal`, `TestRunDir*`, `TestValidateWorkspacePath`, `TestValidateWorkspacePathWindows`, `TestPlanRejectsEscapingRunID` |
| I11 | isolation | Ogni path assoluto passato all’agente (prompt, schemi, snapshot PRD) deve esistere ed essere leggibile; i prompt non puntano mai a file che l’agente non può aprire. | `orchestrator/planner.go`, `orchestrator/reviewer.go`, `orchestrator/developer.go` (costruttori di prompt), `opencode/prompt.go` (`WritePromptFile`), `contracts/schema.go` (`MaterializeSchemas`) | `TestPromptAbsolutePathsResolve` |
| I12 | recovery | Il recover gira sotto il lock di run: rifiuta un engine vivo, tiene il lock per l’intera operazione e lo rilascia alla fine. | `orchestrator/engine.go` (`RecoverRun`), `orchestrator/runlock.go` | `TestRecoverRunAcquiresAndReleasesLock`, `TestAcquireRunLockExclusiveAcrossProcesses`, `TestRecoverRunMarksUnknown` |
| I13 | recovery | Il resume non riesegue mai una review già registrata: un task verifying riusa le review persistite di quell’attempt per ciascun reviewer, e solo i reviewer mancanti spawnano. | `orchestrator/reviewer.go` (`RunTaskReviews`) | `TestRunTaskReviewsReusesPersistedReviews`, `TestRunTaskReviewsReusesPersistedRework`, `TestRunTaskReviewsOnlyRunsMissingSupervisor` |
| I14 | isolation | `prd check` è read-only e senza modello di default: valida gli ID dei requisiti senza scrivere nel workspace e senza invocare alcun modello; solo un `--suggest` esplicito spende una chiamata architect, eseguita in una directory temporanea fuori dal workspace. | `cli/prdcheck.go` (`cmdPRDCheck`) | `TestPRDCheckRejects`, `TestPRDCheckSuggest`, `TestPRDCheckSuggestSkippedWhenValid` |
| I15 | state | La dashboard avvia al massimo un loop del motore per run: un secondo avvio finché uno è attivo viene rifiutato, e `vibe serve` cancella e drena ogni loop prima di tornare, anche se il listener si chiude inaspettatamente, così il database resta aperto finché i worker non terminano. | `web/runloop.go` (`loopManager`), `web/server.go` (`Serve`) | `TestLoopManagerStartsOnce`, `TestLoopManagerDrainsOnStop`, `TestHandleStartRunRejectsSecondStart`, `TestServeDrainsLoopWhenListenerCloses` |
| I16 | isolation | La conversione del PRD non sovrascrive mai l'input e non scrive mai un PRD che fallisce la regola degli ID; la chiamata al modello gira in una directory temporanea fuori dal workspace. | `orchestrator/prdconvert.go` (`ConvertPRD`), `cli/prdconvert.go` (`cmdPRDConvert`) | `TestPRDConvertRefusesInvalid`, `TestPRDConvertNeverOverwritesInput` |
| I17 | recovery | Una conversione PRD che crasha diventa un job fallito, mai una connessione HTTP troncata né una morte silenziosa: il worker in background recupera i panic con stack, il job resta interrogabile, e il server logga gli errori HTTP su stderr. | `web/prdconvert.go` (`runConvertJob`), `web/server.go` (`Serve`) | `TestConvertJobPanicBecomesFailed` |
| I18 | state | Una run non viene mai eliminata mentre un engine la lavora (loop della dashboard o lock tenuto), e l'eliminazione rimuove solo la riga e `.vibe/runs/<id>`, mai il worktree; l'event log append-only sopravvive. | `orchestrator/rundelete.go` (`DeleteRun`), `web/api.go` (`handleDeleteRun`) | `TestDeleteRunRefusesBusyEngine`, `TestDeleteRunRemovesRowAndArtifacts`, `TestHandleDeleteRunRejectsActiveLoop` |
| I19 | gate | Il gate obbligatorio locale rifiuta una soglia di copertura abbassata rispetto al commit corrente, mentre la CI rifiuta una diminuzione già committata rispetto alla revisione di base. | `scripts/check`, `scripts/coverage-ratchet` | `TestCoverageRatchet`, `TestCheckRejectsLoweredCoverageFloor` |

## Ratchet della copertura

`make check` impone anche, sulla stessa run strumentata `-race`:

- copertura totale delle istruzioni **>= 79%** (soglia minima; alzala
  quando il numero migliora, non abbassarla mai per far passare una
  modifica);
- **nessuna funzione di produzione a 0%** — una funzione mai eseguita è
  un invariante che nessuno verifica.

## Come si usa questa lista

- Un finding di review è **azionabile** solo se nomina l'invariante
  violato e il test che dovrebbe intercettarlo. Tutto il resto è una
  preferenza, e le preferenze non riaprono un round chiuso.
- Aggiungere un invariante richiede prima un test che fallisce, poi il
  codice.
- Rimuovere un invariante richiede un ADR che lo dica.
