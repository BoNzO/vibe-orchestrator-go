# M5 consolidation task register

Date: 2026-12-26. Source plan: `M5-PIANO-CONSOLIDAMENTO-C.md` (user-provided
working document, version 1.0). This register is the operational tracking file
for the consolidation; release remains **NO-GO** until a fresh signed
qualification reaches >=135/150 and all release gates pass. All live
qualifications are suspended during consolidation; no historical campaign is
reopened, modified, cleaned or replayed; no A/B is rerun.

Worktree: `~/AIorchestrator/vibe-rc3-integration`, branch `rc3-integration`,
starting commit `0a284c9b72c094c220073df39411ae7f9bd7b4db`. Historical facts
R56–R69 are in `evals/failures/catalog.json` and
`docs/en/M5-FAILURE-CATALOG.md`; R69 is recorded in
`docs/en/M5-R69-QUALIFICATION-RESULT.md`. Specifications in
`docs/en/anthropic-methodology/EVALUATION-AND-GOLDEN-DATASET-SPEC.md` and
`HILLCLIMBING-AND-SHADOW-MODE-SPEC.md` are still **PROPOSED — owner approval
required**; their hermetic parts are being implemented only as recorded in
this register, while any policy/budget/generalization change remains gated by
the required owner decision/ADR.

| ID | Deliverable | Priority | Depends on | Status | Commit / evidence | Next step / limits |
|---|---|---|---|---|---|---|
| T01 | Catalogo R56–R69 | P0 | Storico | DONE | commit `e70d456`; `docs/en/M5-FAILURE-CATALOG.md`, `evals/failures/catalog.json`; test `tests/evals/failures_catalog_test.go` | 29 causal-chain events, 14 campaigns; R1–R55 out of v1 scope; attempt-level details folded into slot chains |
| T02 | Tassonomia e fingerprint | P0 | T01 | DONE | commit `e70d456`; catalog `families`/`taxonomy`/`gaps`; doc matrix | 12 families counted by primary family, recurrences after fix flagged; 8 explicit gaps |
| T03 | Importatore sanificato | P0 | T02 | DONE | commit `2190867`; `internal/evaluation/importer.go`, `cmd/m5-eval`, `evals/failures/import-source.json` | 70 sanitized synthetic cases imported from 12 families/catalog events; preview/schema/digest; rejects secrets, protected paths, absolute paths, unknown fields, duplicates and existing destinations; source read-only |
| T04 | Grader comportamentale | P0 | T02 | PARTIALLY_VERIFIED | `internal/evaluation/corpus.go`, `graders.go`; tests `TestFailureImporter*`, `TestReportDetects*` | transcript, orchestrator decision, artifact-fixture and lifecycle grader; positive/negative/edge cases; per-file sha256 checks |
| T05 | Grader degli artefatti | P0 | T04 | DONE | `tests/evals/failure_corpus_test.go`; `evals/baseline.json` | baseline covers all 73 cases, held-out regression and false-approval detection; baseline never auto-updated |
| T06 | Corpus positivo e negativo | P0 | T03–T05 | PARTIALLY_VERIFIED | `evals/failures/import-source.json` (`synthetic=true`, provenance) | 70 new cases across 12 families: 36 transcript, 24 artifact, 5 decision, 5 lifecycle; 56 dev / 17 heldout incl. legacy |
| T07 | Baseline e regressioni nel gate | P0 | T06 | DONE | `internal/evaluation/report.go`, `evals/report.json`, `evals/report.md`, `scripts/check` eval step | machine + human reports drift-checked in `make check`; critical/heldout/false-approval/provider_calls fields; docs updated |
| T08 | ADR recovery e repliche | P0 | T02 | DONE (ratified) | `docs/en/M5-OWNER-DECISION-ADR0050.md`; ADR 0050 EN/IT ACCEPTED | Owner ratified 2026-12-26 with binding conditions; default fail-closed/zero-unknown remains in force |
| T09 | Isolamento dei journal | P0 | T08 approvato | DONE | `internal/storage/migrations/0027_campaign_execution_domains.sql`, `internal/campaign/isolation.go`; tests `TestExecutionDomain*`, `TestReplicaRequires*`, `TestInvalidationRefuses*`, `TestMigration0027*` | Immutable execution-domain registry per logical slot (original + bounded replica), replica proof conditions all mandatory with max 1/slot and 2/campaign, new execution/run/root/fixture link, no deadline reset, preserved domain quarantine blocking all admission/reservation (no per-run bypass), storage incident stop; no new DB |
| T10 | Accounting globale | P0 | T08 approvato, T09 | DONE | `internal/storage/migrations/0028_campaign_execution_calls.sql`, `internal/campaign/execution_ledger.go`, `internal/gateway/refusal.go`; tests `TestExecutionCalls*`, `TestExecutionUnknown*`, `TestRefusal*`, `TestUsageHeadroom*`, `TestMigration0028*` | Replica calls included in global/per-run caps and snapshot, observed immutable, duplicate settlement refused, unknown blocks admission/completion and requires single-use authoritative evidence reconciliation, observed calls cannot be deleted; distinct diagnostic refusal classes and quota headroom with no replay/accounting change |
| T11 | Fault injection multi-slot | P0 | T09–T10 | DONE | `docs/en/M5-FAULT-INJECTION.md`, `internal/campaign/fault_injection_internal_test.go`; tests `TestFaultInjection*` plus existing recovery/runtime/offline fault tests | Hermetic matrix covers before send, after reservation, before headers, mid-stream, terminal usage, after settlement/before binding, attach active/terminated, lost journal response, disk full, incoherent inventory, artifact tamper, relay removal; restart idempotence and zero replay/extra sends asserted; no provider calls |
| T12 | Contratto generale I195 | P0 | T02, regressioni pertinenti | PARTIALLY_VERIFIED | `docs/en/M5-I195-CLASSIFICATION.md` | Classified every I195 clause as transversal/repo-specific/deterministic with regression links; global prompt kept intact to preserve pinned invariants; recipes additive only; measured baseline role sizes |
| T13 | Schema delle ricette | P0 | T12 | DONE | `verification-recipes/schema.json`, `manifest.json`, `internal/recipe/recipe.go`; tests `TestInvalidRecipeInputsRefused`, `TestLoadVersionedRecipesAndChecks` | Schema v1, baseline compatibility, role whitelist, approved check IDs only (no shell metacharacters), safe relative paths, SHA-256 manifest, digest/unknown-field/external-path/invalid-schema refusal; no permission widening |
| T14 | Ricette P1–P5 | P0 | T13 | DONE | `verification-recipes/go-general`, `p1`–`p5`; tests `TestComposeStableOrderRoleAndProjectIsolation` | Five project recipes plus go-general derived from public contracts; isolated by role/project, no protected hints or fixed implementation; checks snapshot/run-only distinguished |
| T15 | Caricamento e fingerprint | P0 | T14 | DONE | `internal/recipe/recipe.go` (`Compose`, `Trace`), `internal/orchestrator/recipe_prompt_test.go` | Stable order global→role→requirements→recipe→scope→feedback, mandatory data blocks/never truncates, feedback bounded+truncations, trace records recipe/prompt/config digests, requirements, context size, truncations, available/delivered material; before/after sizes measured; new recipe leaves existing prompts unchanged |
| T16 | Dataset di generalizzazione | P1 | T02, T07 | PARTIALLY_VERIFIED | `evals/generalization/manifest.json`, `cases/*`, `docs/en/M5-GENERALIZATION.md`, `internal/generalization` | Versioned/frozen v1 manifest with digest, roles (optimizer denied hidden payload), history/next-version exposure policy, 15 structural variants across 5 families/domains (not renames); separation pinned by tests |
| T17 | Valutazione heldout | P1 | T15–T16 | PARTIALLY_VERIFIED | `internal/generalization/generalization.go`, `cmd/m5-generalization`, `evals/generalization/report.json`/`.md`, tests `TestGeneralizationReportMatchesCheckedArtifacts`, `TestGradeAndReportDetectFalseApprovalAndPositive` | Frozen criteria digest, pass by class, known-vs-unseen gap (1.0 vs 1.0, gap 0), false positives/approvals, cost 0/provider calls 0, variability 0; general vs recipe composition comparison per project/role; drift checked; limits documented (no generative claim) |
| T18 | Reviewer consultivo facoltativo | P2 | T11 | DEFERRED | — | Optional; not implemented in this consolidation (no real model calls/spend). Deterministic decision remains unchanged and T18 does not block T19–T22 |
| T19 | Simulazione di 15 slot | P0 | T07, T11, T15, T17 offline | PARTIALLY_VERIFIED (SIMULATED_ONLY) | `internal/m5sim/sim.go`, `internal/m5sim/sim_test.go`, `docs/en/M5-T19-SIMULATION.md`; test `TestHermeticFifteenSlotSimulationAndFaultMatrix` | 15/15 C-only nominal completed with real ledger/gateway/contracts/recipes prompts and loopback simulated provider; 3 staged fallback; all 8 fault scenarios A–H pass in isolated DBs; zero unknown, zero real provider calls, cost 0.75 simulated USD, coherent counts/manifest, SIMULATION_GO; limits: guest/runtime/VM simulated, release NO-GO |
| T20 | Diagnostica live P1–P5 | P0 | T19, freeze e GO applicabile | BLOCKED | — | 5 slot diagnostici C-only P1–P5 una volta ciascuno; cap proposto 5 USD globale/1 USD per run; nessun A/B; policy ADR 0050, quota policy/headroom, accounting/incidenti, valutazione diagnostica artefatti; GO owner separato obbligatorio; non autorizzato |
| T21 | Qualificazione firmata | P0 | T20 PASS, new freeze, GO applicabile | TODO | — | 15 slot logici C-only P1–P5 ×3 su unico candidato definitivo; protocollo prospettico congelato; valutazione indipendente firmata ≥135/150; zero unknown/incidenti/pending irrisolti; ulteriori gate contrattuali; GO owner separato obbligatorio |
| T22 | Release e rollout | P0 | T21 PASS, release gates | BLOCKED | — | Verifica produzione/sicurezza/recovery/operabilità/rollback/documentazione; decisione finale owner separata; release NO-GO |
| Q01 | Provider quota readiness | P0 | T10, T19 | DONE | `docs/en/M5-PROVIDER-QUOTA-READINESS.md`, `UsageStatus.HeadroomOK`, `ClassifyProviderRefusal` | Offline analysis of R69 weekly Go quota and existing `/v1/usage` probe; distinguishes monetary cap/run cap/reservation/observed/plan quota/rate/token/deadline; records point-in-time observability gap (no quota reservation/reconciliation API), conservative headroom preflight, no automatic replay; live continuation stays suspended |

## Current consolidation constraints

- Consolidation F0–F4/F5 offline complete; final report:
  `docs/en/M5-CONSOLIDATION-FINAL-REPORT.md`.
- No live qualification/provider spend authorized during consolidation; T20 is
  BLOCKED awaiting owner GO, freeze, quota readiness. R69 governance decided:
  preserved historical exposure/unknown, excluded from score; ADR 0051 allows
  independent future campaign only with proven ADR 0050 isolation and separate GO.
- ADR 0050 is ACCEPTED and T09–T11 are implemented under its binding
  conditions (bounded replacement proof, fail-closed accounting, explicit
  refusal classification, preserved quarantine, no per-run bypass).
- T18 is optional and deferred; it does not block T19–T22.
- New generalization generation/review experiments need separate explicit
  budget; none authorized here.
- Every code/behaviour change requires red test first, minimal fix, positive
  and negative coverage, docs/invariants EN/IT update, and `make check` with
  `GOTOOLCHAIN=go1.27.5`.
- Preserve all historical roots and protected evaluator inputs; never mix
  protected rubric/results with agent-visible data.
- Release remains NO-GO until fresh signed C-only >=135/150 and all gates.

## F0 report (T01–T02)

- State and starting commit: `0a284c9`, clean worktree, active worktree
  `vibe-rc3-integration`.
- Evidence: 13 result docs R56–R69 plus R65 interrupted progress/state and R69
  root report/policy/state digests are pinned in `catalog.json`.
- Inventory: 29 failure events across 12 families; 14 campaigns; 45 executed
  slots (23 completed, 22 failed), 60 pending/unstarted slots summed across
  campaign packages; 3,612 provider calls (3,605 observed, 7 unknown =
  0.194%).
- Recurrences after fix: R58→R68 compatibility split store validation;
  R60→R68 nonexistent CLI subcommand; R60→R62 DeepSeek length exhaustion.
- Key open gaps: transport resets/timeouts/reconciliation, explicit 429
  accounting/pending intent, model length recurrence, generated-test and
  compatibility prompt-only limits, zero-call mock seam, R59 payload hash
  review gap, R60 flaky performance budget, provider weekly quota preflight.
- Limits: descriptive/correlated counts; R1–R55 not re-catalogued in v1;
  transport root cause is not claimed beyond observed reset/timeout/quota;
  contract/eval methodologies are PROPOSED specs; no live score claimed.
- Next executable task: T03 sanitized importer (depends T02), then T04/T05 and
  T06/T07; F1/F2 design/F3 analysis can proceed in parallel after F0, with F2
  policy changes blocked on T08 owner-approved ADR.
- T08 follow-up: ADR 0050 was ratified by owner decision on 2026-12-26
  (`docs/en/M5-OWNER-DECISION-ADR0050.md`); T09–T11 implemented offline.
  No live qualification or provider spend was started during consolidation.
## Audit efficacia A01–A08 (2026-12-26)

Audit completo: `docs/en/M5-CONSOLIDATION-EFFECTIVENESS-AUDIT.md` (IT:
`docs/it/M5-CONSOLIDATION-EFFECTIVENESS-AUDIT.md`). Stati finali:
T04/T06/T12/T16/T17/T19 PARTIALLY_VERIFIED (T19 SIMULATED_ONLY); A01/A02/A04/
A05/A06/A08 VERIFIED; T18 DEFERRED; T20 BLOCKED; T21/T22 non avviati.
Commit audit: `1095c24` (A01/A02), `13fecb6` (A04), `907ff6f` (A05),
`51b6dce` (A06), `d9d1e11` (A03), `8d8f784` (A07), commit audit A08.
Raccomandazione T20: **NOT READY**; release **NO-GO**.

## Closing block A09–A11 (2026-12-26)

- A09 T19 corrections: commit `be0aa2b`; artifacts/result binding via real
  storage protocol, observable run-scope repair events, productive approval
  validation, ledger RunFailed on failed delivery, quota admission/replica
  scenario, 15/15 slots, 16 negative controls, 25 fault-map entries;
  fidelity SIMULATED_EXTERNAL_DEPENDENCIES_PARTIAL_ORCHESTRATOR (SIMULATED_ONLY
  properties excluded from live claims). I210 added; 204 invariants.
- A10 R69 owner governance: commit `797e331`; owner decision + ADR 0051 EN/IT;
  R69 preserved untouched (unknown/0.557056 USD reservation/pending intent);
  historical exposure separate; R69 excluded from qualification/score; future
  independent diagnostic campaign only with proven ADR 0050 isolation and
  separate owner GO; quota-readiness/audit/final-report contradictions fixed.
- A11 T20 package: commit `d555743`; protocol/capacity/freeze/GO draft/IT
  summary, run order, frozen policy, renderer/prepare/preflight/guarded runner/
  status observability, offline package prepared at
  `~/AIorchestrator/m5-t20-package`, clean-tree offline preflight PASS
  (`docs/en/M5-T20-OFFLINE-PREFLIGHT-EVIDENCE.md`). T20 live remains NOT
  authorized; owner GO draft remains DRAFT. T20/T21/T22 not started.
- Blocking status: none for package preparation; live T20 requires separate
  explicit owner GO (and live preflight/probe after GO). Release remains NO-GO.

## A11 final operational completion (2026-12-26)

- Runner `scripts/m5/run_t20_diagnostic.py` completed with strict structured
  GO validation bound to actual digests, full `execute_campaign` orchestration,
  LiveDependencies (quota probe helper, historical isolation, capacity,
  fixtures/VM/arm C, teardown, evidence, evaluator) and hermetic fake-dependency
  tests (positive + 18 negative scenarios).
- Strict diagnostic criteria (no bool("false") coercion) derived from observed
  evidence; `t20_capacity.py` (2/24/16/10/12/2 GiB hardlink-aware) and
  `t20_isolation.py` (ADR 0050/0051, R69 read-only preservation) added.
- Candidate product commit `93ceb4b` (adds read-only `m5-quota-probe` helper);
  executable packaging commit `4805ab4`; freeze digest refresh `c3a5584`;
  final offline preflight PASS (`M5-T20-OFFLINE-PREFLIGHT-EVIDENCE.md`).
- GO document remains DRAFT; no live probe/campaign/VM/spend executed. T20
  requires separate explicit owner GO. I211 added (205 invariants).
