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
| T03 | Importatore sanificato | P0 | T02 | IN PROGRESS | — | Import R56–R69 evidence as sanitized dev fixtures with preview, schema and deterministic output |
| T04 | Grader comportamentale | P0 | T02 | TODO | — | Replay recorded transcripts/events through current approval/rework/block/quarantine logic |
| T05 | Grader degli artefatti | P0 | T04 | TODO | — | Deterministic isolated fixture tests, path-vs-source negative case and bounded execution |
| T06 | Corpus positivo e negativo | P0 | T03–T05 | TODO | — | 60–80 unique cases across planner/developer/reviewer/verification/recovery/gateway/lifecycle; no quota gaming |
| T07 | Baseline e regressioni nel gate | P0 | T06 | TODO | — | Wire baseline comparison, drift/removal/heldout/critical checks into `scripts/check`; never auto-update baseline after red |
| T08 | ADR recovery e repliche | P0 | T02 | DONE (ratified) | `docs/en/M5-OWNER-DECISION-ADR0050.md`; ADR 0050 EN/IT ACCEPTED | Owner ratified 2026-12-26 with binding conditions; default fail-closed/zero-unknown remains in force |
| T09 | Isolamento dei journal | P0 | T08 approvato | IN PROGRESS | — | Implement simplest coordinator-centric isolation/journal-domain mapping with immutable slot/replica links, double-admission protection and recovery across interrupted writes |
| T10 | Accounting globale | P0 | T08 approvato, T09 | TODO | — | Implement global budget/reservation mapping including replicas/all physical costs, no double charge/settlement, explicit refusal classification, quota readiness analysis |
| T11 | Fault injection multi-slot | P0 | T09–T10 | TODO | — | Hermetic faults: pre-send, post-reserve, pre-header, mid-stream, post-terminal, post-settlement, attach active/exited, disk/inventory/artifact tamper |
| T12 | Contratto generale I195 | P0 | T02, regressioni pertinenti | TODO | — | Classify I195 rules global/repo-specific/deterministic; link each move to regression and context budget |
| T13 | Schema delle ricette | P0 | T12 | TODO | — | Versioned declarative recipe schema, manifest/digests, invalid path/digest/policy/baseline refusal; no permission extension |
| T14 | Ricette P1–P5 | P0 | T13 | TODO | — | Five public-derived recipes without protected rubric/implementation bias; test good and defective controls |
| T15 | Caricamento e fingerprint | P0 | T14 | TODO | — | Stable prompt composition and traceability of recipe version/digest, context sizes/truncation, missing-data refusal |
| T16 | Dataset di generalizzazione | P1 | T02, T07 | TODO | — | Separate dev/heldout/qualification/generalization; independent curator; not yet authorized for new generation |
| T17 | Valutazione heldout | P1 | T15–T16 | TODO | — | Frozen criteria/budget/failure policy before measure; report limits and no overfitting claims |
| T18 | Reviewer consultivo facoltativo | P2 | T11 | TODO | — | Shadow-only simulated incidents; no credentials/write/close/admit/replay/cost mutation; non-blocking |
| T19 | Simulazione di 15 slot | P0 | T07, T11, T15, T17 offline | TODO | — | Nominal 15-slot plus fault scenarios using real orchestrator, simulated external deps; no real provider |
| T20 | Diagnostica live P1–P5 | P0 | T19, freeze, GO applicabile | TODO | — | Suspended during consolidation; after F5 select clean candidate, freeze, fresh probe/preflight, 5/5 completed |
| T21 | Qualificazione firmata | P0 | T20 PASS, new freeze, GO applicabile | TODO | — | 15 logical C-only slots P1–P5 ×3 on validated commit; signed independent >=135/150; document recovery/replicas/caps; no score transfer |
| T22 | Release e rollout | P0 | T21 PASS, release gates | TODO | — | GO only with signed >=135/150, zero critical/open/unknown/pending, make check/check-live/dist, recovery revalidation, backup/rollback, monitoring, release decision |
| Q01 | Provider quota readiness | P0 | T10, T19 | TODO | — | Analyze OpenCode Go weekly quota R69, official documentation/API observability, distinguish monetary/run/reservation/quota/rate/token/deadline; design conservative preflight or record observability gap |

## Current consolidation constraints

- No live qualification during consolidation; no provider spend from F0–F4.
- F2 policy changes (slot isolation, replicas, explicit-refusal settlement) need
  the T08 ADR and owner decision before implementation; until then current
  fail-closed rules stay in force.
- T18 is optional and does not block T19–T22.
- New generalization generation/review experiments need separate explicit
  budget; none authorized here.
- Every code/behaviour change requires red test first, minimal fix, positive
  and negative coverage, docs/invariants EN/IT update, and `make check` with
  `GOTOOLCHAIN=go1.27.5`.
- Preserve all historical roots and protected evaluator inputs; never mix
  protected rubric/results with agent-visible data.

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
- T08 follow-up: ADR 0050 is drafted as PROPOSED; owner decision is required
  before T09/T10/T11 policy changes. No live qualification or provider spend
  was started during F0/T08 drafting.
