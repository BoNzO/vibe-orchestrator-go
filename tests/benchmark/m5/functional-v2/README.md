# Functional verification policy v2 (P1-P5)

This directory is the new package identity `m5-functional-v2` for the versioned
requirement-to-check functional binding contract.

- `manifest.json` pins package identity, contract version and per-project
  policy/test digests.
- `P1.json`..`P5.json` are new `verification.Policy` v2 templates derived only
  from the public PRDs in `docs/en/grill/M5-PRD-CORPUS.md`.
- `FR-01` and `FR-02` are bound explicitly to run-scope checks that run named
  public behavioral tests from `tests/benchmark/m5/public-v2/`.
  Each target belongs to both `protected_paths` and `run_only_protected_paths`.
  Task gates hash the protected source and leave it out of the task checkout.
  Delivery requires observed named tests on the integrated candidate.
- P4 includes the previously missing `config:upgrade` behavioral material.

These are new versioned files; frozen recipes, original baselines, the sealed
evaluator, rubrics, thresholds, historical R8-R41 evidence and frozen packages
are unchanged. The preflight is `scripts/m5/functional_preflight.py` and rejects
incomplete bindings or stale digests before any campaign package is used.
