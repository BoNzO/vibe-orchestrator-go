# Evaluation and Golden Dataset — Specification

**Status: PROPOSED — owner approval required. Hermetic only; zero budget.**
Date: 2026-12-09. Covers gap-analysis areas 5–7 and 13. Consolidates, never
duplicates, `docs/en/freehand/ADAPTIVE-ORCHESTRATION-AND-BENCHMARK-SPEC.md`.

## 1. Corpus layout (area 5)

```text
testdata/evals/
  manifest.json          # version, checksum per case, weights, split
  dev/<case-id>/         # input, expected, rationale, grader ref
  heldout/<case-id>/     # never referenced by agent-visible prompts
```

Manifest fields: `corpus_version`, `case_id`, `split` (dev|heldout), `weight`
(low|medium|critical), `grader`, `expected`, `rationale`, `checksum`.

Rules from the article, adopted literally:

- freeze inputs as the agent sees them (no pre-cleaning);
- cover common, edge and hard cases in production-like proportions;
- keep the rationale, not just the label;
- version and lock: tunings target one version, new cases land in the next;
- agents and prompts never see the held-out set; protected by the same
  read-only treatment as graders (H04).

## 2. Dev and held-out sets (area 6)

- Hillclimbing/prompt variants use **dev only**.
- Every release candidate is scored on **heldout**; a delta on dev without a
  delta on heldout is not evidence of improvement.
- The heldout set is checksummed in the release record; its edit requires an
  explicit owner-approved change (same rule as coverage floor: never lowered
  to pass).

## 3. Criticality-weighted scoring (area 7)

Score per case ∈ {pass, fail}; the run score is computed over weights:

- `critical` failure ⇒ sign-off blocked regardless of average (`must never
  happen` class, mapped from I98 failure classes);
- `medium`/`low` enter the weighted average with 3/1 weights;
- ties are broken conservatively (worse outcome wins), never optimistically.

Maps to existing taxonomy: `internal/orchestrator/failureclass.go` (I98) supplies
classes; this spec only assigns severity. No runtime behaviour changes.

## 4. Regression evaluation (area 13)

Additive step in `scripts/check` (new step; no existing step removed):

1. run dev corpus hermetic (synthetic provider, zero cost);
2. run heldout corpus;
3. compare against the recorded baseline for the same config fingerprint;
4. fail on: critical failure, heldout regression, or manifest checksum drift.

The coverage floor and all current steps stay untouched. Model upgrades are
"just another change": new config fingerprint, same corpus, evidence recorded.

## 5. What is not included

- No live/paid evaluation in this spec: any real-provider run is a separate,
  explicitly authorized experiment with its own budget.
- No new service: the corpus is files; the report is a CLI artifact.
- No change to M5: M5 keeps 5 PRDs × 3 repetitions, Vibe vs OpenCode direct.
  This corpus is complementary (hermetic, engineering-level), not a substitute.

## 6. Acceptance tests

- tampered fixture ⇒ checksum failure in the gate;
- critical failure + high average ⇒ sign-off blocked;
- heldout regression with dev improvement ⇒ sign-off blocked;
- zero live calls: the eval step runs with the network unavailable.

## Implementation status

- Corpus: `evals/` with `manifest.json`, `baseline.json`, `dev/`, `heldout/`;
  loader and grader in `internal/evaluation` (I105).
- Gate: dedicated `eval corpus` step in `scripts/check`.
- Live/paid evaluation remains deferred and unauthorized by design.
