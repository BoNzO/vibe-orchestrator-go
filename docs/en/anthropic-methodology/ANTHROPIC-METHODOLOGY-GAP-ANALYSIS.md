# Anthropic Agent Lifecycle Methodology — Gap Analysis

**Status: PROPOSED — owner approval required. Not an ADR. No production change.**
Date: 2026-12-09. Source: "How Anthropic's engineers turn ideas into AI agents",
A. Sticha / Anthropic FDE, 2026-12-07 (5 phases, 13 steps).
Repo baseline: `master` `58a107b`, M2 accepted, M4 complete, S3 = 102.

## 0. How to read this document

Each of the 14 areas is assessed on the fields the mission requires: article
evidence, applicability, what exists, what is reusable, effective gap, ADR
compatibility, expected benefit, complexity, regression risk, target milestone,
acceptance test, owner decision. Classification scale:

- **MUST HAVE** — required to preserve the value/risk posture already accepted.
- **SHOULD HAVE** — clear benefit, low risk, no architecture change.
- **COULD HAVE** — optional, retro-compatible, owner-opt-in.
- **DEFERRED** — sound, but outside Hardened V1 or needs evidence/budget first.
- **REJECTED** — conflicts with constraints or duplicates closed decisions.

Article anchors used throughout: *agent-shaped checklist*, *ready-to-build
checkpoint*, *ARD*, *acceptance criteria agreed before the build*, *golden
dataset from production snapshots*, *dev + held-out sets*, *graders weighted by
error cost*, *hillclimb loop (run, read traces, cluster failures, patch
primitives)*, *shadow mode*, *versioned releases*, *mechanical go/no-go on
evidence*, *sustain: owner, regression evals, SOP in step*.

## 1. PRD Readiness Gate — **SHOULD HAVE** — verdict **GO**

- Evidence: Phase 1 checkpoints; "ready to build" list (systems, process
  knowledge, data access, people, security/compliance); "most schedule risk
  sits in this list".
- Applicability: prevents starting runs that cannot finish (missing entitlements,
  no acceptance criteria), which in Vibe wastes budget and produces noise.
- Exists: PRD check/convert pipeline (`internal/web/prdconvert.go`,
  `internal/contracts/prd.go`), config validation (`internal/contracts`), gate
  runner (`internal/gates`, `scripts/check`).
- Reusable: the existing validation surface and its error taxonomy; conversion
  job streaming and truncation precedent (I101).
- Gap: no explicit readiness checklist before a run may start; readiness is
  implicit in config validity.
- ADRs: compatible with 0029 (context/task contract), 0034 (configuration
  capabilities), 0037 (planning); does not touch 0040–0044.
- Benefit: fewer wasted runs, earlier failure, clearer owner decision.
- Complexity: low (one validation function + tests, no new service).
- Regression risk: low; must be additive and never block valid legacy PRDs.
- Milestone: M5 readiness prep (before the benchmark).
- Acceptance test: a PRD missing entitlements/criteria is refused with a typed
  reason; an existing valid PRD is accepted unchanged (golden fixture).
- Decision: approve the gate; requirements field is additive/optional.

## 2. PRD enrichment with ARD elements — **COULD HAVE** — verdict **GO (optional)**

- Evidence: ARD sections (business problem, current state, scope, guardrails,
  evaluation criteria, security, roles/risks).
- Applicability: Vibe already carries a task contract; the useful ARD parts are
  guardrails, error tolerance, entitlements, baseline metrics.
- Exists: contracts (`internal/contracts/types.go`, `prd.go`), approval flow
  (`CheckTaskApprovalTx`), prompts (`BuildTaskPrompt`).
- Gap: none blocking; ARD is a discovery artifact, not a runtime requirement.
- ADRs: compatible; must not become a mandatory format (constraint).
- Benefit: better context and fewer ambiguous tasks; optional quality lever.
- Complexity: low (documentation + optional PRD sections).
- Risk: low if purely optional and legacy PRDs remain valid.
- Milestone: documentation now, adoption when the owner wants it.
- Acceptance test: a PRD without ARD sections still passes; with sections they
  appear in the task context without changing state transitions.
- Decision: publish ARD as a recommended template, never enforced.

## 3. Deterministic vs agentic separation — **SHOULD HAVE** — verdict **GO (documented)**

- Evidence: "where deterministic rules are enough, write code"; the deterministic
  workflow vs high-judgment comparison.
- Applicability: Vibe already separates gates/verification (deterministic) from
  agent work; the gap is policy: it is not written down which steps must be code.
- Exists: `internal/gates`, trusted verification (H04/ADR 0032), delivery
  manifest (I100) are deterministic by construction.
- Gap: no explicit rule-of-thumb in docs for classifying a requirement.
- ADRs: compatible; this is documentation of existing design.
- Benefit: avoids agent runs for deterministic work (cost, risk).
- Complexity: trivial (a section in the PRD spec).
- Risk: none.
- Milestone: with the PRD spec deliverable.
- Acceptance test: n/a (documentation) — review criterion in the spec.
- Decision: accept as documentation.

## 4. Acceptance criteria before execution — **MUST HAVE (already implemented)** — verdict **NO-GO for rewrite / GO on evidence**

- Evidence: "agree criteria in writing before the build starts"; "a moving bar
  is a common reason a go-live is delayed".
- Exists: approval gate (`CheckTaskApprovalTx`, `internal/verification`), task
  contract, delivery/acceptance separation (I100/ADR 0043), invariant set.
- Gap: none on the mechanism; the article's "accuracy targets" are benchmark
  metrics, which belong to M5, not to every run.
- ADRs: 0032, 0043; no change needed.
- Decision: **document the evidence**, do not build a parallel criteria engine.

## 5. Versioned golden dataset — **SHOULD HAVE (hermetic)** — verdict **GO (hermetic) / DEFER (live)**

- Evidence: golden dataset, freeze inputs as the agent sees them, version and
  lock the set, match production proportions, keep rationale not just labels.
- Applicability: Vibe's hermetic suite is already a frozen fixture set; the gap
  is an explicit, versioned evaluation corpus separate from unit tests.
- Exists: hermetic tests, `tests/live` evidence cards, synthetic provider.
- Gap: no versioned eval corpus with a manifest (case ids, versions, rationale).
- ADRs: compatible with 0029/0032; does not alter M5.
- Benefit: regression safety for prompt/skill/config changes.
- Complexity: medium-low (fixtures + manifest file, no service).
- Risk: low; must not be touched by agents (protected inputs).
- Milestone: with the evaluation spec; live runs deferred.
- Acceptance test: the corpus manifest is checksummed; a tampered fixture fails
  the gate; agents have read-only access.
- Budget: zero (synthetic/hermetic only, per owner confirmation).

## 6. Development and held-out sets — **SHOULD HAVE** — verdict **GO (hermetic)**

- Evidence: held-out set to detect overfitting to the eval set; check before
  every release.
- Applicability: directly portable; held-out = fixtures not used for tuning.
- Exists: nothing explicit; tests do not distinguish tuning vs held-out.
- Gap: split convention + protection from agent edits.
- ADRs: compatible.
- Benefit: prevents prompt/config overfitting; supports sign-off evidence.
- Complexity: low (directory convention + manifest field).
- Risk: low.
- Milestone: with the evaluation spec.
- Acceptance test: CI runs both sets; the held-out set is never referenced by
  agent-visible prompts.

## 7. Error-criticality-based evaluation — **SHOULD HAVE** — verdict **GO (hermetic)**

- Evidence: weight graders by what an error costs; tiered risk; "a missed error
  matters far more than a false alarm".
- Applicability: Vibe's failure classifier (I98) and risk tiers can carry
  severity; the gap is scoring, not classification.
- Exists: `internal/orchestrator/failureclass.go` (I98), ACCEPTED-RISKS tiers,
  invariant categories.
- Gap: no weighted acceptance score for eval runs.
- ADRs: compatible with 0041; no change to runtime behaviour.
- Benefit: priorities reflect real risk; aligns with owner acceptance.
- Complexity: low (weights in the eval manifest).
- Risk: low.
- Milestone: with the evaluation spec.
- Acceptance test: a critical-class failure blocks sign-off even with high
  average score (unit test on the scorer).

## 8. Hillclimbing — **DEFERRED** — verdict **DEFER**

- Evidence: run full set, read traces, cluster failures, patch primitives,
  rerun; budget and stop rule.
- Applicability: valid, but it is a process over the eval corpus, not a Vibe
  component; needs 5–7 first, and any live run needs budget.
- Exists: failure classifier (I98), retry policy (ADR 0041), traces/events.
- Gap: the loop itself and its budget guard.
- ADRs: must not create a parallel scheduler; runs through the normal pipeline.
- Benefit: systematic improvement instead of ad-hoc prompt edits.
- Complexity: medium; process + scripts, no new state machine.
- Risk: medium (budget, overfitting) — mitigated by held-out set and stop rule.
- Milestone: post-Hardened V1, consolidated with the FreeHand pilot design.
- Acceptance test: a dry run on the synthetic provider completes under a fixed
  budget and produces a cluster report; no live spend without authorization.
- Decision: defer; reuse `docs/en/freehand/ADAPTIVE-ORCHESTRATION-AND-BENCHMARK-SPEC.md`.

## 9. Failure-pattern clustering — **SHOULD HAVE** — verdict **GO (hermetic analysis only)**

- Evidence: cluster before patching; fix the most common mode, not the most
  recent case.
- Applicability: the event stream already carries enough structure to cluster
  deterministically by failure class; no model call needed.
- Exists: I98 classifier, structured events, chronicle projections.
- Gap: an aggregation report over per-class counts.
- ADRs: compatible.
- Benefit: repair priorities justified by evidence.
- Complexity: low (a report over existing events).
- Risk: none (read-only).
- Milestone: with the hillclimbing spec.
- Acceptance test: a fixture run with two classes produces a deterministic
  cluster report.

## 10. Shadow mode without automatic integration — **DEFERRED** — verdict **DEFER**

- Evidence: run on live cases alongside the current process, outputs not acted
  on; grader comparison; feeds the golden dataset.
- Applicability: Vibe already distinguishes execution from acceptance; shadow =
  run without delivery, never a state transition.
- Exists: isolation plane, effect ledger, delivery manifest, replay/offline.
- Gap: a first-class "shadow" flag that forbids delivery and integration
  (today only real runs exist).
- ADRs: must preserve single writer and fencing (0026/0027); no automatic merge.
- Benefit: confidence before promotion; surfaces integration problems.
- Complexity: medium (policy flag + guarantees + tests).
- Risk: medium — must prove no write can escape.
- Milestone: post-V1; before any production promotion of a new harness.
- Acceptance test: in shadow mode, any delivery/integration attempt fails with
  a typed refusal; the ledger records the run but nothing is accepted.
- Decision: defer, keep the design constraint (no auto-integration).

## 11. Versioning of agentic configurations — **SHOULD HAVE (partially implemented)** — verdict **GO (complete evidence)**

- Evidence: versioned releases; clear record of which version produced which result.
- Exists: `internal/phaseb` Config (agents, models, attempts, replans), pinned
  toolchain, gate script, ADR-driven change log.
- Gap: no single config fingerprint attached to each run result.
- ADRs: compatible; additive field only.
- Benefit: reproducible runs; attributable regressions.
- Complexity: low (hash of effective config in the run record/events).
- Risk: low.
- Milestone: with the lifecycle spec.
- Acceptance test: two runs with different configs carry different fingerprints;
  the same config is stable.

## 12. Evidence-based release sign-off — **MUST HAVE (already implemented)** — verdict **NO-GO for rewrite / GO on evidence**

- Evidence: go/no-go should be mechanical; record decision with evidence.
- Exists: delivery manifest (I100/ADR 0043), trusted verification, M2 §21/§22,
  gate `make check`, ACCEPTED-RISKS.
- Gap: none; the article's sign-off maps to the owner acceptance step.
- Decision: document the mapping; do not invent a second sign-off system.

## 13. Regression evaluation and maintenance — **SHOULD HAVE** — verdict **GO (hermetic)**

- Evidence: regression evals on every change, including model upgrades; add
  failures to the golden set; drift and cost alerts.
- Exists: `make check` with coverage ratchet, invariant tests, OB-10/OB-11 cost
  rules.
- Gap: eval-corpus regression is separate from unit-test regression; alerts exist
  as metrics, not thresholds.
- ADRs: compatible; no change to the gate's mandate.
- Benefit: routine model upgrades become safe changes.
- Complexity: low-medium (eval suite wired into the gate as a new step, never
  replacing one).
- Risk: low.
- Milestone: with the evaluation spec.
- Acceptance test: an injected prompt regression fails the eval step; the floor
  is untouched.

## 14. Evaluation Center in Mission Control — **DEFERRED** — verdict **DEFER/REJECT as a new service**

- Evidence: review UI for SMEs, one-command harness, score comparison.
- Applicability: useful for humans, but it is a new surface; constraint forbids
  new services without demonstrated need.
- Exists: web Mission Control (projections, chronicle, changes), evidence cards.
- Gap: no eval dashboard.
- ADRs: compatible if it is a read-only projection.
- Benefit: visibility; not decision-critical.
- Complexity: medium-high.
- Risk: medium (new surface, auth, drift).
- Milestone: only after the eval corpus and the shadow mode exist and are used.
- Acceptance test: read-only projection over existing tables; no new state.
- Decision: defer; prefer a CLI report first (area 9).

## Summary verdict table

| # | Area | Class | Verdict |
|---|---|---|---|
| 1 | PRD readiness gate | SHOULD HAVE | GO |
| 2 | ARD enrichment (optional) | COULD HAVE | GO |
| 3 | Deterministic vs agentic | SHOULD HAVE | GO (docs) |
| 4 | Acceptance criteria first | MUST HAVE (exists) | GO on evidence |
| 5 | Versioned golden dataset | SHOULD HAVE (hermetic) | GO / live DEFER |
| 6 | Dev + held-out sets | SHOULD HAVE | GO |
| 7 | Error-criticality scoring | SHOULD HAVE | GO |
| 8 | Hillclimbing | DEFERRED | DEFER |
| 9 | Failure clustering | SHOULD HAVE | GO |
| 10 | Shadow mode | DEFERRED | DEFER |
| 11 | Config versioning | SHOULD HAVE (partial) | GO |
| 12 | Evidence-based sign-off | MUST HAVE (exists) | GO on evidence |
| 13 | Regression evaluation | SHOULD HAVE | GO |
| 14 | Evaluation Center | DEFERRED | DEFER |

**Incremental proposal**: 1–7, 9, 11, 13 ship as hermetic, additive changes in
M5/6; 8, 10, 14 stay DEFERRED; 4 and 12 are documented, not rebuilt. No
mandatory ARD, no new service, no M5 change, no paid run.

## Implementation status (2026-12-09, after owner approval of the GO set)

| # | Area | Status |
|---|---|---|
| 1 | PRD readiness gate | **Implemented** — `vibe prd check --strict`, `execution.require_acceptance_criteria`, planner-enforced (I103) |
| 2 | ARD enrichment | **Template published**, optional only (`docs/en/ARD-TEMPLATE.md`, `docs/it/ARD-TEMPLATE.md`) |
| 3 | Deterministic vs agentic | **Documented** in the ARD template (decision rule, no code) |
| 4 | Acceptance criteria first | **Implemented** — frozen criteria digest in the delivery manifest (I104); approval gate pre-existing |
| 5 | Versioned golden dataset | **Implemented** — `evals/` corpus, checksummed manifest, `internal/evaluation` (I105) |
| 6 | Dev + held-out sets | **Implemented** — `dev/` and `heldout/` splits, tamper refusal (I105) |
| 7 | Error-criticality scoring | **Implemented** — weights with critical blocking (I105) |
| 8 | Hillclimbing (live) | **Deferred** — hermetic loop only; live spend needs a separate budget authorization |
| 9 | Failure clustering | **Implemented** — `vibe failures --run ID` (I106) |
| 10 | Shadow mode | **Deferred** — five constraints frozen |
| 11 | Config versioning | **Implemented** — config fingerprint on every run and in the manifest (I104) |
| 12 | Evidence-based sign-off | **Pre-existing**, now citing config + criteria digests |
| 13 | Regression evaluation | **Implemented** — hermetic eval step in `scripts/check` |
| 14 | Evaluation Center | **Deferred** — CLI report is the interface for now |
