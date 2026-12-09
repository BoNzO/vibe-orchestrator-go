# Anthropic Methodology — Decision Summary (PROPOSED)

**Status: proposal for owner review. Not an ADR; no implementation authorized.**
Date: 2026-12-09. Full documents: `docs/en/anthropic-methodology/`.

## What was assessed

Anthropic FDE's 5-phase / 13-step lifecycle (2026-12-07): prioritization
checkpoints, ARD-based discovery, acceptance criteria agreed before the build,
golden dataset from production snapshots, dev + held-out sets, error-cost
weighted grading, hillclimbing with failure clustering, production shadow mode,
versioned releases, mechanical go/no-go, sustain with a named owner.

## Already implemented in Vibe (documented, not rebuilt)

- Acceptance before execution: approval gate + frozen criteria (I95, H04).
- Independent trusted verification (ADR 0032) and delivery manifest with
  acceptance separation (I100/ADR 0043).
- Deterministic gates vs agent work (I1–I102); single gate `make check`.
- Failure classification (I98) and cost rules (OB-10/OB-11).
- PRD check/convert pipeline (`internal/web/prdconvert.go`, `contracts/prd.go`).

## Proposed, additive and hermetic

- Readiness gate at admission with typed refusals (no new format).
- Optional ARD sections (never mandatory; legacy PRDs unchanged).
- Deterministic/agentic classification rule documented in the PRD spec.
- Frozen criteria checksum + config fingerprint in the run/manifest.
- Versioned eval corpus (dev + heldout, criticality weights), checksummed,
  wired into `make check` as an added step; zero-cost (synthetic provider).
- Deterministic failure-cluster report over existing events.

## Deferred / rejected

- Hillclimbing with live runs: DEFERRED (hermetic loop approved; live spend
  needs a separate budget authorization).
- Shadow mode: DEFERRED with five frozen constraints (no delivery, no
  acceptance, owner promotion, same isolation, visible cost).
- Evaluation Center: DEFERRED (CLI report first; only a read-only projection
  if ever built).
- New scheduler/state machine, mandatory ARD, M5 changes: REJECTED.

## Verdicts

GO: readiness, criteria-first (evidence), deterministic split, dataset,
dev/heldout, criticality scoring, clustering, config versioning, regression
eval. DEFER: hillclimbing-live, shadow, evaluation center. NO-GO: anything that
adds a parallel scheduler, forces an ARD format, or alters M5 or the gate.

## Implementation status (2026-12-09)

Implemented after owner approval: readiness gate (I103), config fingerprint +
criteria digest (I104), hermetic eval corpus with dev/heldout (I105), failure
cluster report (I106), opt-in concise prompt variant (I107), ARD template.
Still deferred: live hillclimbing, shadow mode, Evaluation Center.

## Decisions requested

1. Approve the hermetic, additive set (areas 1–7, 9, 11, 13) for M5/6.
2. Approve documenting areas 4 and 12 instead of building new systems.
3. Keep 8, 10, 14 DEFERRED with their constraints frozen.
4. Confirm M5, the single gate and the coverage floor stay untouched.
