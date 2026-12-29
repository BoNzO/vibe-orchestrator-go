# Generalization benchmark strategy

Status: prepared offline; no live campaign is authorized by this document.
Draft strategy ADR: `docs/en/adr/0053-t20-t21-t22-generalization-qualification.md`.

## Populations

The validated manifest is `tests/benchmark/m5/populations.json` and is
checked by `internal/benchmark` tests.

1. **Development (P1–P5, frozen):** regression and diagnosis only. Their
   recipes are frozen benchmark artifacts and never preventive guidance for
   other projects. P5-specific optimization stops here.
2. **Validation:** new Go projects reusing analogous capabilities —
   invoicing, permissions, ticketing, CSV importer, async worker — without
   project-specific recipes.
3. **Blind test:** unused repositories — document management, backup CLI,
   DB migrations, rules engine, refactoring — with no recipes, hints or
   capabilities. Blind identities and domains are disjoint from development
   and validation.

Go is the first measured language; TypeScript and Python are planned phases.
The general layer (`go-general` recipe and global planner/developer/reviewer
prompts) carries only transferable capabilities. Domain terms from benchmark
projects are excluded by tests in `internal/generalization` and
`internal/orchestrator`.

## Qualification strategy

- T20: diagnostic/regression on known projects only.
- T21: frozen-candidate qualification (≥135/150 signed plus release gates).
- T22: independent generalization test on unseen projects is an additional
  production-GO condition; 135/150 alone is insufficient.

## Comparative design

A OpenCode direct, B OpenCode assisted, C0 Vibe general capabilities only,
C1 Vibe current recipes, C2 Vibe general rules plus repository-derived
context. Same model, requirements, baselines and independent evaluator.
Metrics: completed runs, satisfied requirements, full success, critical
regressions, false blocks, false positives, cost/time per valid delivery,
successful recoveries, human interventions. No provider calls or campaign
launches until separate owner GO.

## Anti-overfitting verification (F3)

`internal/generalization/isolation_extended_test.go` extends hermetic
invariance checks across renamed repository/package/domain, endpoints, JSON
fields, directory layout, file count, fixture IDs, requirement order and the
absence of a dedicated recipe. It also scans general production packages for
benchmark-domain branches. Frozen P1–P5 recipes are not modified; generic
projects receive `go-general` only. Hermetic invariance is not a generative
performance claim.
