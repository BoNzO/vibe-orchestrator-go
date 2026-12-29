# ADR 0053 — T20/T21/T22 strategy and generalization qualification

Status: **ACCEPTED (2026-12-29)** — owner approval recorded in
`docs/en/M5-OWNER-APPROVAL-T20-T21-T22-STRATEGY.md`. Each live campaign,
including T20 diagnostics, T21 qualification and T22 generalization, still
requires its own separate explicit owner GO and frozen package/root.

## Context

R8–R30 are preserved historical diagnostic evidence. Repeated P5-specific
recipe growth (5,808 bytes for P5 against 1,030–1,280 bytes for P1–P4)
reduced prompt-size overfitting risk but did not establish general tool
resilience. The existing ≥135/150 signed threshold measures known-project
criteria only; it cannot by itself prove generalization to unseen
repositories, and project-specific recipes must not be used as preventive
guidance for new projects.

## Decision

1. **T20 — diagnostic and regression on known projects.** T20 remains
   diagnostic/regression only on the five development projects P1–P5 with
   frozen recipes; its results never transfer to T21 or T22 scores. P5
   recipe optimization is frozen; no further P5-specific micro-fixes are
   made. New T20 campaigns require dedicated package, root, GO and lock.
2. **T21 — frozen-candidate qualification.** A candidate commit is qualified
   only on the same frozen candidate with independent signed evaluation
   ≥135/150 on all applicable criteria, all release/security gates green and
   preserved historical evidence. T21 never substitutes for a
   generalization measure and does not authorize production by itself.
3. **T22 — independent generalization test as an additional condition.** In
   addition to T21, the frozen candidate must pass an independent
   generalization test on repositories never used for development or recipe
   authoring. T22 uses a held-out population with no preventive
   project-specific recipes; failure on unseen projects blocks production
   qualification even when T21 is ≥135/150. The 135/150 threshold alone is
   therefore insufficient for production GO.
4. **Benchmark populations and isolation.** Development (P1–P5, frozen),
   validation (new projects with analogous capabilities: invoicing,
   permissions, ticketing, CSV importer, async worker) and blind test
   (unused repositories: document management, backup CLI, DB migrations,
   rules engine, refactoring) remain disjoint. Go is the first measured
   language; TypeScript and Python follow in a later phase. Project-specific
   recipes are regression artifacts for development, never preventive input
   for validation or blind projects.
5. **Comparative experiment design (offline preparation only until GO).**
   The same model, requirements, repository baseline and independent
   evaluator compare:
   - **A** OpenCode direct;
   - **B** OpenCode assisted;
   - **C0** Vibe general capabilities only;
   - **C1** Vibe current project recipes;
   - **C2** Vibe general rules plus repository-derived context.
   Metrics: completed runs, satisfied requirements, full success, critical
   regressions, false blocks, false positives, cost/time per valid delivery,
   successful recoveries, human interventions. Evaluator independence and
   identical baselines are mandatory; no provider calls or campaign launch
   occur without separate owner GO.

## Consequences

- Historical verdicts, packages, unknown exposures and R8–R30 evidence stay
  intact and read-only.
- P1 contamination cleanup, functional coverage traceability, differentiated
  recovery and benchmark population manifests are prerequisites prepared
  offline before any new GO request.
- This accepted strategy alone starts no live campaign and changes no score,
budget or qualification status without separate owner GO.
