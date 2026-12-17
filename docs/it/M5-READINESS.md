# Matrice di chiusura prerequisiti M5

Stato: evidenza tecnica di chiusura assemblata, 2026-12-17. **Approvazione
owner e GO/NO-GO finale pendenti; nessun run misurato è autorizzato.** Questa
matrice tiene separata la prova ermetica dall'osservazione live e non trasforma
un dry run in un risultato misurato.

## Matrice fase e requisito

| Requisito / fase | Evidenza | Esito / limite |
|---|---|---|
| 1. Fattibilità | [M5-FEASIBILITY](../en/M5-FEASIBILITY.md) calcolata dai timestamp coordinatore R2–R9; decisione owner 2026-12-17 | La deadline congelata di un'ora non contiene 15 blocchi (osservato 3h13m–8h18m; mediana 6h01m). L'owner ha scelto una nuova versione prospettica del protocollo con **deadline di 12 ore**; R2–R9 invariati. GO finale pendente. |
| 2. Evidenza FR-01 | [M5-FR-01-EVIDENCE-REVIEW](../en/M5-FR-01-EVIDENCE-REVIEW.md); commit `2d41585`; invariante `I148`; `TestReviewPromptsCarryRequirementEvidenceMapping`, `TestReviewPromptScopeIsTheTask` | L'attempt 1 R9 non aveva `FR-01` in `requirement_evidence` perché i prompt R/X omettevano i requirement ID mappati; `CanApproveTask` ha bloccato correttamente l'approvazione. Prompt corretti e test ermetico verde dopo rosso. **Limite:** nessun rerun live post-fix; R9 resta l'ultimo dry run. |
| 3. Sorgente riproducibile | Commit `2d41585a25d2990597c281efc0c00d1548dec243`; clone pulito `~/AIorchestrator/m5-runtime/clean-2d41585`; log gate `clean-2d41585-check.log`; evidenza `~/AIorchestrator/m5-dry-run/evidence-runtime-consolidation-2d41585` | Gate verde su checkout pulito: `GOTOOLCHAIN=go1.27.5 make check`, coverage 79,7% (floor 79%), status pulito. Host `vibe` `vcs.revision=2d41585...`, `vcs.modified=false`; controller guest e relay costruiti dallo stesso clone pulito. Il commit finale documenti/protocollo viene ri-gated da checkout pulito e registrato nell'evidenza locale. |
| 4. Corpus | [M5-PRD-CORPUS](../en/grill/M5-PRD-CORPUS.md), [M5-CORPUS-REGISTER](../en/grill/M5-CORPUS-REGISTER.md), [M5-BASELINE-LOCK](../en/grill/M5-BASELINE-LOCK.md) | Cinque PRD finalizzati come candidati; tutti i baseline pinned con hash commit/tree/file e gap test. **Approvazione owner pendente.** |
| 4. Evaluator / roster protetto | [M5-EVALUATOR-FREEZE](../en/M5-EVALUATOR-FREEZE.md), [M5-EVALUATOR-RUBRIC](../en/grill/M5-EVALUATOR-RUBRIC.md), pacchetto sigillato `~/AIorchestrator/m5-protected` | Identità evaluator Francesco; rubrica 50 criteri binari; manifest `7baffd...` e firma verificati. Tutte le 50 funzioni di test eseguite sui baseline senza skip; difetti harness P3/P5 corretti prima del nuovo seal. **Approvazione owner pendente.** |
| 5. Ambiente | [M5-ENVIRONMENT](../en/M5-ENVIRONMENT.md); log baseline `~/AIorchestrator/m5-runtime/phase5-clean-baselines` | Cinque suite baseline pinned passano offline con `go1.27.5` congelato (`GOPROXY=off`, GOCACHE fresca), pulite prima/dopo; OpenCode `1.18.34` digest `7b63...`, digest immagini, ordine run, script arm B e cap registrati. **Limiti:** impostazioni di default provider effettive e config C per-progetto da confermare owner/ratifica finale; nessuna immagine OCI evaluator separata. |
| 6. Contabilità USD e cap | `TestCampaignPerCallAccountingAndCaps`, `TestCampaignGlobalCapAndConcurrency`, `TestCampaignAdmissionGlobalCapAndClosedStatus`, `TestGatewayCampaignGuardReservesAndObserves`, `TestGatewayCampaignGuardRecordsUnknownWhenUsageUnavailable`, `TestRunGuardReservesObservesAndReleasesForFixedRun`, `TestPhaseBExplicitProviderBudgetValidation`, `TestExplicitRealBudgetRequiresFundedWorstCase`, `TestMigration0024OutputCap` | Test ermetici fissano reservation, cap e comportamento fail-closed unknown. R9 live: 201 chiamate observed/measured, 0 unknown, `0,428299 USD` campagna; cap e budget provider rispettati. |
| 6. Deadline / M5-R4 | `TestCommandDeadlinePolicy`, `TestComposeGuestCommandCarriesCoordinatorDeadline`, `TestGuestMainHonorsSuppliedDeadline`, `TestCampaignDeadlineTransition`, `TestCampaignDeadlineDuringSecondReviewRecordsUnknownAndPreservesCandidate`, `TestM5ArmCPropagatesCoordinatorDeadline` | Test ermetici fissano deadline ereditata dal coordinatore, precedenza deadline più vicina, interruzione durante seconda review, reservation unknown e nessun completamento falso. **Limite live:** C non ha mai completato; nessuna osservazione oltre 15 minuti (R9 terminato a 13m17s per rework fondato). La nuova deadline di 12 ore è prospettica e non testata live; nessun R10 previsto. |
| 6. M5-R1 | `TestProductPlanContinuityIsHermetic`, `TestOwnerApprovalLifecycleUnblocksPendingAgenticPlan`, `TestSeedAgenticWithoutFixtureRecordsNoApproval` | Ermetico: materiale piano/config binding durevoli, `awaiting_plan_approval` preservato, retry richiede approvazione owner. Non iniettato live in R2–R9. |
| 6. M5-R2 | `TestGatewayReservationSurvivesRestartAndBlocksReplay`, `TestGatewayRevocationWithPendingRequestKeepsAdmissionBlocked`, `TestCampaignObserveValidationAndCompletePending`, `TestGatewayCampaignGuardRecordsUnknownWhenUsageUnavailable` | Ermetico: reservation/contabilità unknown durevole, nessun replay cieco, containment fail-closed. R3/R5/R8 live registrano unknown/reserved esplicitamente; nessun USD inventato. |
| 6. M5-R3 | `TestHermeticPositiveReviewApprovalDeliveryCompletion`, `TestOfflineSchedulerRecoversBookkeepingWithoutReplay`, `TestApprovalCrashChild`, `TestApprovalCommitCrashConsistency`, `TestCompletionCommitCrashConsistency`, `TestDiscoveryDeduplicatesSharedCandidateCheckpointAfterRework` | Ermetico: candidato settled riusato, verifica/delivery riprendono, nessun completamento falso. **Limite live:** delivery C mai osservata; R9 bloccato prima della delivery. |
| 7. Decisione finale | Questa matrice più digest candidati protocollo/freeze/ratifica | L'owner deve approvare corpus/evaluator/ambiente e registrare GO o NO-GO contro l'esatto commit finale di codice e la nuova versione del protocollo. Nessuna campagna misurata prima di quel record. |

## Limiti live espliciti (non convertiti in prova)

- Completamento e delivery C non sono stati osservati live; l'attempt 2 R9 è
  terminato in REWORK fondato/bloccato.
- L'esecuzione C oltre 15 minuti non è stata osservata live; C R9 è durato
  13m17s e non ha raggiunto il confine storico di timeout.
- Gli esiti sicuri M5-R1, M5-R2, M5-R3 e M5-R4 sono supportati da test ermetici e
  da record live di fallimento/unknown, non da una campagna completa di iniezioni
  live.
- R2–R9 sono dry run non conteggiati, non risultati misurati di 45 slot; nessuna
  soglia benchmark o criterio release è dichiarato.
- Nessuna nuova chiamata provider live è stata fatta per questa chiusura.

## Decisione owner richiesta

L'owner deve ora esaminare decisione fattibilità, corpus/rubrica finalizzati,
pacchetto evaluator sigillato, manifest ambiente e limiti sopra, quindi:

1. approvare corpus, identità evaluator/rubrica/roster protetto e ambiente
   (incluse conferma impostazioni modelli/config per-progetto/runtime evaluator);
2. registrare **GO o NO-GO** contro l'esatto commit finale e i nuovi digest
   protocollo/freeze.

Finché quel record non esiste, la campagna misurata di 45 slot resta **NO-GO**.
