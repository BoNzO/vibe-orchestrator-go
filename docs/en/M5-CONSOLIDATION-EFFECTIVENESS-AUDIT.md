# M5 consolidation effectiveness audit (A01–A08)

Date: 2026-12-26. Starting commit: `7df5f19`. Worktree:
`~/AIorchestrator/vibe-rc3-integration`. Scope: offline audit only; no provider
call/probe/spend, no live campaign, no historical campaign change, no signed
verdict change, no protected corpus access, no threshold policy change,
T20/T21/T22 suspended. R69 remains preserved with its unknown call, 0.557056
USD reservation and pending intent. **Release remains NO-GO.**

## Executive findings

Real defects confirmed and fixed: artifact graders returned verdicts from
scenario/variant/embedded expectations instead of artifact inputs (A01);
recipes were only used by tests/simulation, not productive prompts (A04);
HeadroomOK was test-only and admission ignored provider quota evidence (A05);
unknown→observed reconciliation trusted any 64-hex caller digest/cost with no
authoritative verifier or binding (A06); T19 returned cumulative campaign cost
for each slot, assigned positive status fields synthetically, lacked rework/
run-scope repair and negative controls (A03); generalization lacked explicit
name/path/layout invariance and distinguished evidence classes only in prose
(A07). Initial concern about production availability of reconciliation was
confirmed: there is no provider API, so production remains fail-closed and
unavailable.

Rilievi smentiti/ridimensionati: the 73-case corpus is not wholly synthetic —
transcript/decision/lifecycle cases are honest L1/L2 replay fixtures, and 12
artifact scenarios now exercise real temp filesystem/SQLite/campaign ledger/
contracts decoders; T19 did exercise real campaign ledger/gateway/contracts/
recipes even before A03 (what was synthetic was status/binding/rework/repair/
cost-per-slot accounting). T09/T10/T11 isolation/accounting/fault mechanisms
were already real and retained.

## A01–A08 matrix

| Task | Requirement | Prior status | Verified finding | Productive path | Fix | Positive test | Negative test | Evidence | Residual limit | Commit | Final status |
|---|---|---|---|---|---|---|---|---|---|---|---|
| A01 | Input-driven hermetic graders, no id/variant answers | DONE | Confirmed: artifact verdicts hardcoded by scenario/variant; case payloads lacked artifact data | `internal/evaluation/graders.go` + contracts/ledger/SQLite/fs | Artifact payload graded by independent oracles and productive decoders/validators; evidence classes added | `TestArtifactGraderIsInputDrivenNotNameDriven`, `TestArtifactGraderRejectsAlteredInputsAndAcceptsCorrectVariants` | altered/missing artifacts rejected with reasons; renamed id/variant unchanged | `evals/report.json` evidence classes 36 L1, 10 L2, 12 L3-contract, 12 L3-executable + 3 legacy | decision/lifecycle remain L2 replay; no generative proof | `1095c24` | VERIFIED |
| A02 | Targeted mutation suite and deterministic report | DONE | Confirmed: no mutation suite; negative controls absent | evaluation grader corpus | 15 mutations in memory; report separates detected/survived/equivalent/not-applicable/not-covered | 13 detected with positive+negative controls | 0 survived; 2 not applicable cross-referenced | `evals/grader-mutation-report.json`/`.md` | 2 families outside corpus covered by campaign/recipe suites, not this grader | `1095c24` | VERIFIED |
| A03 | Credible T19 E2E simulation | DONE | Confirmed: synthetic status/binding/rework/repair and cumulative per-slot cost bug; scheduler/runtime not real orchestrator loop | `internal/m5sim` + productive prompts/contracts/ledger/gateway/recipes | Specific observed call cost, productive prompt/review/plan/recipe derivation, rework+repair paths, 8 negative controls, explicit fidelity | `TestHermeticFifteenSlotSimulationAndFaultMatrix` (15/15, 8+8 controls) | missing candidate/altered binding/REWORK/failed verification/unknown/incident/wrong recipe/failure prevent GO | `docs/en/M5-T19-SIMULATION.md` | scheduler/guest/Podman/VM/remote are simulated; not full real Loop | `d9d1e11` | PARTIALLY_VERIFIED / SIMULATED_ONLY |
| A04 | Recipes in productive prompts | DONE (claim) | Confirmed: `internal/recipe` used only by tests/sim; prompts built global-only | planner complete/staged, developer standard/offline/rework/repair, reviewer/supervisor, local/offline/guest/host/remote protocol, Phase B config/plan material, m5 env | Embedded checksum-verified library; single deterministic `ExtendPrompt`; project propagation; idempotent/fail-closed | 20 project×role prompts + feedback preserved + sizes; guest/host project propagation | missing/altered recipe, wrong role, oversized base, wrong-project marker, generic project isolation | `docs/en/M5-I195-CLASSIFICATION.md` size table | global I195 rules not reduced (kept for pinned compatibility); project inferred from explicit config/env/slot | `13fecb6` | VERIFIED |
| A05 | Operational HeadroomOK/quota admission | DONE (claim) | Confirmed: HeadroomOK only tests; admission had no quota policy/evidence | gateway quota decision, campaign admission/replica admission, phaseb real preflight, m5 arm C pre-admission probe | Classified ProbeError/EvaluateQuota; migration 0029 immutable policy/checks; fail-closed admission; HeadroomOK(10) preflight; CLI flags `--require-provider-quota` etc. | sufficient/insufficient/missing/stale/reservation/cap/replica/429/timeout/reset/refused-before-send tests; refusal before inference send | no quota send; insufficient sends 0 inference requests; stale blocks; cap separate | `docs/en/M5-PROVIDER-QUOTA-READINESS.md` | evidence is point-in-time preflight, not certified quota reservation; provider observability remains limited | `907ff6f` | VERIFIED |
| A06 | Authoritative reconciliation | DONE (claim) | Confirmed: any caller digest+cost could convert unknown→observed | campaign ledger reconciliation | Production unavailable without verifier; bound original fingerprint/ids/provider/authority/usage/cost/timestamp; single-use immutable evidence; atomic rollback | simulated-authority success on original+execution; crash rollback/retry | production unavailable, forged proof/digest, altered cost, wrong identity/provider/authority, reuse rejected | `docs/en/M5-RECONCILIATION-AUTHORITY.md` | no provider reconciliation API exists; production remains unavailable by design | `51b6dce` | VERIFIED (fail-closed unavailable) |
| A07 | Generalization/no overfitting evidence | DONE (claim) | Confirmed: metrics hermetic only, project-name dependence not explicitly tested | generalization grader + recipe composition | Name/path/layout/literal/CLI/order invariance test; generic ledger-service project uses go-general only; five evidence levels distinguished | invariance positive across all 15 cases; generic project preserves its contract | renamed/restructured cases never change verdict; generic project has no P1–P5 markers | `docs/en/M5-GENERALIZATION.md` | generative generalization **not demonstrated**; offline-authored small sample; human curator independence not proven | `8d8f784` | PARTIALLY_VERIFIED |
| A08 | Final audit, contradictions, T20 readiness | TODO | Real gaps found and corrected above | docs/register | Audit matrix, EN/IT consistency, register/final-report corrections, T20–T22 document-only plan | `make check` gate green, 203 invariants | contradictions resolved explicitly | this document | T20/T21/T22 remain suspended/no live evidence | (this commit) | VERIFIED (doc) |

## Contradictions resolved

1. **T20 slot count:** T20 diagnostic is **5 slots**, P1–P5 once each; T21 is
   **15 slots**, P1–P5 ×3. Prior wording mixing “15 slots” into T20 is corrected
   in register/final report.
2. **T20 vs T21:** T20 is diagnostic artifact evaluation only; T21 is the
   independent signed qualification ≥135/150 with zero unknown/incident/pending
   and all gates. Neither is authorized here.
3. **R69 unknown:** preserved untouched (0.557056 USD reservation, pending
   intent). No production reconciliation exists; new campaign cannot inherit,
   clear or infer it. Owner decision `M5-OWNER-DECISION-R69-GOVERNANCE.md` and
   ADR 0051 now record R69 as permanently excluded historical exposure (not
   blocking an independently isolated future campaign once ADR 0050 conditions
   are demonstrated and separate GO granted).
4. **Quota prerequisites:** T20 must use `--require-provider-quota` with a
   frozen TTL/min-free margin, verify weekly window reset and `HeadroomOK`,
   record `/v1/usage` evidence before admission; probes/spend remain forbidden
   during consolidation. Point-in-time probe is not a certified reservation.
5. **SIMULATION_GO:** means only the hermetic T19 simulation contract passed
   (15 slots + fault/negative controls, partial-orchestrator fidelity). It is
   not qualification score, not signed evidence, not T20/T21 GO, not release GO.
6. **Reconciliation availability:** production fail-closed/unavailable; only
   hermetic tests use a simulated authority. No owner/model statement can
   substitute authoritative evidence.
7. **Recipe production integration:** recipes now apply once in planner/
   developer/reviewer/supervisor/offline/guest/host paths via embedded
   checksum-verified library; generic projects use go-general only; global I195
   text remains unchanged (reduction not performed).

## Document-only sequence after this audit (not started)

- **T20 — Diagnostica live C-only:** 5 slots (P1–P5 once), frozen single
  candidate, proposed cap 5 USD global / 1 USD per run, no A/B, ADR 0050
  policies, quota policy/evidence, independent accounting/incident check,
  diagnostic artifact evaluation, separate explicit owner GO.
- **T21 — Qualificazione finale C-only:** 15 slots (P1–P5 ×3) on unique final
  candidate, frozen prospective protocol, signed independent evaluation,
  functional threshold at least 135/150, zero unresolved unknown/incident/
  pending, all contractual gates, separate explicit owner GO.
- **T22 — Release:** production/security/recovery/operability/rollback/docs
  verification and separate final owner decision.

## Recommendation for T20

**NOT READY** to start T20 now: consolidation audit is green offline but no
live diagnostic/qualification exists, R69 governance is recorded (ADR 0051),
quota policy/headroom must be frozen and verified after weekly reset,
and T20/T21/T22 require separate owner GO. Release is NO-GO.

## Closing block A09–A11 outcome

- A09 fixed the four residual T19 issues: observed repair events (no direct
  repair counter assignment), distinct candidate/output/evidence artifacts
  bound through real storage result protocol and independent rehash, productive
  plan/review approval validation, ledger RunFailed on failed delivery, and a
  real quota admission/replica scenario; 16 negative controls pass. Scheduler/
  VM/runtime remain SIMULATED_ONLY.
- A10 owner decision and ADR 0051 preserve R69 untouched and define independent
  future campaign isolation; no permanent block from R69 on a proven isolated
  future campaign, only exclusion of R69 from qualification/score.
- A11 freeze package prepared offline; clean-tree preflight PASS; live T20
  still requires separate approved owner GO (see
  `M5-PROTOCOL-T20-DIAGNOSTIC.md`, `M5-FREEZE-T20-DIAGNOSTIC.md`,
  `M5-OWNER-DECISION-T20-GO.md`, `M5-T20-OFFLINE-PREFLIGHT-EVIDENCE.md`).

## A11 completion addendum

T20 runner live path is implemented (strict structured GO binding, quota
pre-init/per-slot via production probe helper, capacity/historical isolation,
fixture/VM/arm C/teardown/evidence/evaluator) and exercised through the same
`execute_campaign` path with hermetic fake dependencies (positive + 18
negative scenarios). Frozen package preflight PASS; GO remains DRAFT and no
live action was authorized or performed. I211 added (205 invariants).
