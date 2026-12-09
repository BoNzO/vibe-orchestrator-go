# PRD Readiness and Discovery — Specification

**Status: PROPOSED — owner approval required. No code, no new scheduler.**
Date: 2026-12-09. Covers gap-analysis areas 1–4. Target: M5 readiness prep.

## 1. Readiness gate (area 1)

A PRD may start a run only when three checks pass against the **existing**
pipeline (`internal/web/prdconvert.go`, `internal/contracts/prd.go`):

| Check | Refusal reason (typed) | Reuse |
|---|---|---|
| R1 Task contract valid | `readiness:invalid-contract` | `contracts.Validate*` |
| R2 Acceptance criteria present and not agent-writable | `readiness:no-acceptance` | approval flow, H04 |
| R3 Entitlements/scope declared | `readiness:no-scope` | existing config fields |

Rules:

- Additive only: legacy PRDs that already pass the contract remain valid; the
  gate never tightens silently — a new reason code is an explicit change.
- The gate runs at admission, before any container starts, and its verdict is
  recorded in the run record (single writer, no parallel state).
- No AI judgement: readiness is deterministic code, consistent with area 3.

Acceptance tests: missing acceptance → typed refusal, zero runs started;
existing golden PRD → accepted byte-for-byte; refused run appears in events with
the reason and consumes no budget.

## 2. Optional ARD enrichment (area 2)

Recommended template, **never a mandatory format** (constraint). Additive
sections in the PRD, ignored by old parsers:

```markdown
## Guardrails
- human-only actions: ...
## Error tolerance
- irreversible actions: never / require approval
## Entitlements
- read: ...   write: ...   human-only: ...
## Baseline metrics
- volume: ...  cycle time: ...  error rate: ...
```

Mapping: guardrails → tool policy boundary (ADR 0030); entitlements → mounts and
role capability (I88, X/R read-only); error tolerance → criticality weights
(area 7); baseline metrics → M5 measurement inputs only.

Acceptance tests: PRD without sections still converts and runs; sections appear
in the task context but change no transition.

## 3. Deterministic vs agentic separation (area 3)

Written rule, applied by the planner and reviewed by the owner:

| Work type | Owner | Rule |
|---|---|---|
| Fixed-rule transformations, schema/format checks, math | **code** | never an agent |
| Gate, acceptance, release decision | **trusted verification** | already deterministic |
| Interpretation, ambiguity, multi-step repair | **agent (Y)** | inside isolation |
| Residual judgement after code | agent, with human checkpoint for irreversible actions | guardrails |

The planner marks each requirement `deterministic | agentic`; a requirement
marked `deterministic` must be satisfiable by code, otherwise the plan is
rejected at review. No new field forces legacy PRDs to change.

Acceptance tests: plan with a deterministic requirement implemented by an agent
fails review; the reverse (agentic marked deterministic) surfaces as a review
finding, not a runtime failure.

## 4. Acceptance criteria before execution (area 4)

Already enforced by the approval gate and delivery separation (I100/ADR 0043).
This spec adds only:

- an explicit freeze point: criteria are copied into the run record at approval,
  so later edits cannot move the bar (the article's "moving bar" failure);
- a checksum of the frozen criteria in the delivery manifest.

Acceptance tests: editing criteria after approval does not affect the running
task; the manifest carries the frozen checksum; a mismatch fails acceptance.

## 5. What is explicitly not built

- No new PRD format, no ARD requirement, no second state machine, no scheduler.
- No agent-writable criteria or graders (H04 preserved).
- No paid experiment: evaluation is hermetic (see the evaluation spec).

## Implementation status

- R1/R2 readiness: `internal/contracts/readiness.go`, enforced by
  `PlanRun`/`ReplanRun`, exposed by `vibe prd check [--strict]` (I103).
- Criteria checksum: `criteria_digest` in the delivery manifest (I104).
- ARD sections: optional template in `docs/en/ARD-TEMPLATE.md`.
- Prompt policy: `execution.prompt_variant: standard|concise` (I107) is the
  first de-prescription experiment, guardrails preserved in every variant.
