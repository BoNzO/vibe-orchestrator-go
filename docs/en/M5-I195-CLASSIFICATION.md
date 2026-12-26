# M5 I195 classification and versioned recipe design (T12–T15)

Last updated: 2026-12-26. Offline work only; no model generation, provider
call or protected test material was used. Recipes derive from public PRD
contracts, documentation and source surfaces described in the consolidation
plan; they contain contract reminders, not implementation hints or protected
test contents.

## T12 — I195 rule inventory and classification

| I195 clause (current global prompt) | Classification | Regression / check |
|---|---|---|
| expected_files exact repository-relative paths, no dirs/globs/absolute/`..`/reserved | deterministic check (also planner rule) | `ValidateWorkspacePath`, `TestPlanRunRejectsTrailingSlashExpectedFile`, `TestPlannerPromptRequiresCanonicalFilePathScope` |
| inspect repository and list generated artifacts explicitly | transversal | planner/developer prompt pin tests |
| include every caller/stale test affected by shared store/API/CLI/counter/default/flag changes | repository-specific | `TestPlannerPromptsRequireTaskGreenCompatibilityAndCLIRouter` |
| keep full build/tests green using only own expected_files; preserve legacy until caller task | transversal + repository-specific | same + eval family `compatibility` |
| new/changed CLI: inspect real router and global flag parser; never reuse pre-dispatch flag; include router files; test real router | repository-specific | eval family `generated_tests`, I195 test |
| multi-call read-check-write capacity/ownership/idempotency critical section serialized + concurrent mock test | transversal | developer prompt pin tests, eval families `fixtures`/`review` |
| observable diagnostic/flag/JSON literal in error/output + real-router assertion | transversal | eval family `contract_observable` |
| existing helpers parameter order/meaning and resolved paths (not logical names) | transversal | eval family `api_semantics` |
| stricter shared validation preserves legacy inputs until caller update | repository-specific | eval family `compatibility` |
| primary-identifier update/delete/release, no OR-match; close resource once; imports/cycles; flag help dash; verify subcommand; UUID SQLite fixtures; service-layer ownership/capacity; serialization | transversal/repository-specific | eval families `fixtures`, `review`, `generated_tests`; developer prompt pin tests |
| untrusted-data framing, scope, acceptance criteria, no self-approval, schema output | transversal/security | orchestrator prompt tests |

**Decision for this consolidation:** the I195 global prompt text stays
unchanged so existing pinned prompt invariants and R58–R68 regressions remain
intact. Project-specific contracts live in additive versioned recipes loaded
by `internal/recipe`; adding a recipe changes only data files, never the
global prompt builder. Deterministic checks remain enforced by gates/tests,
not merely prose.

## T13/T14 — Declarative recipe schema and P1–P5 recipes

`verification-recipes/` contains:

- `schema.json`: schema version, current baseline `repo-public-v1`, allowed
  roles (`planner`, `developer`, `reviewer`), max context chars and the only
  allowed check identifiers mapped to fixed host commands/kinds
  (`snapshot` vs `run_only`). Shell metacharacters/arbitrary commands are
  refused.
- `manifest.json`: recipe id, version, project, relative path, SHA-256.
- `go-general/recipe.json` and `p1..p5/recipe.json`: id, version, baseline,
  public contract requirements, per-role instructions, approved checks, scope
  and context budget. Digests are verified on load; unknown fields, external
  paths, digest mismatch, incompatible baseline, unknown role/check or invalid
  schema are refused. Recipes never extend tool permissions.

P1 covers observable diagnostics, logical name vs resolved path, CLI parity
and no partial output; P2 covers shared API/store compatibility, validation,
conflict, idempotency and deletion; P3 covers incremental indexing, counts,
real CLI and E2E expectations; P4 covers real router, global/local flags and
config migration compatibility; P5 covers ownership, capacity, transitions,
atomicity, idempotency and SQLite fixtures.

## T15 — Selective loading, traceability and measured prompt sizes

`internal/recipe.Compose` builds prompts in stable order: global contract,
role instructions, mapped requirements, pertinent recipe constraints, scope,
approved checks, bounded verified feedback. Mandatory data is never truncated:
missing role/project/requirements/scope or an oversized mandatory prompt blocks
with an explicit error. Feedback is bounded and any truncation is recorded.
Each composition records recipe IDs/versions/digests, config digest, prompt
digest, requirements provided, scope, context chars/budget, truncations,
feedback counts, available vs delivered material (model reading is never
inferred) and exposes a JSON trace without the prompt body.

Measured with `TestRecipePromptBeforeAfterSizesAndPreservation` on P1 with the
existing role prompts as global contract and a representative task:

| Role | Before (chars) | After + recipe (chars) | Added | Budget |
|---|---:|---:|---:|---:|
| planner | 3766 | 4746 | 980 | 6000 |
| developer | 3982 | 5058 | 1076 | 6000 |
| reviewer | 2729 | 3694 | 965 | 6000 |

Role isolation, project isolation (P1 prompt has no P2/P3 markers),
deterministic composition, new-recipe-without-global-change and invalid-input
refusal are pinned by `internal/recipe/recipe_test.go` and
`TestRecipePromptBeforeAfterSizesAndPreservation`.

## A04 — Production integration of recipes

`internal/recipe` is now wired into every productive prompt path through the
embedded, checksum-verified recipe library (`verification-recipes/embed.go`,
`recipe.Default`):

- planner complete/staged (outline and detail) prompts;
- developer standard/concise and offline developer prompts with rework/repair
  feedback and mapped requirements preserved;
- reviewer and supervisor prompts;
- local loop, offline hardened execution, Phase B host and guest loop configs
  (`Project` propagated through `LoopConfig`, `PlanRequest`, `ReplanRequest`,
  `TaskAttemptRequest`, `ReviewRequest`, controller protocol payloads, Phase B
  config/env `VIBE_PROJECT`, plan-material binding and `m5 run` slot
  environment).

`ExtendPrompt` applies `go-general` plus the exact project recipe once, keeps
the existing global contract/requirements/scope/feedback, rejects unknown roles
or missing M5 recipes, fails closed on oversized context, is idempotent on a
prompt already carrying the same recipe marker, and records recipe ids,
versions, checksums and prompt digest in the marker plus `RecipeMeta`. Generic
projects outside M5 receive `go-general` only. The global I195 prompt stays
intact; only additive project-specific contract reminders live in recipes.

Measured productive prompt sizes (chars) with the same representative task:

| Project | Planner before→after | Developer before→after | Reviewer before→after | Supervisor before→after |
|---|---:|---:|---:|---:|
| P1 | 3764→4589 | 4274→5187 | 2644→3446 | 2678→3480 |
| P2 | 3764→4593 | 4274→5165 | 2644→3472 | 2678→3506 |
| P3 | 3764→4578 | 4274→5169 | 2644→3429 | 2678→3463 |
| P4 | 3764→4549 | 4274→5145 | 2644→3438 | 2678→3472 |
| P5 | 3764→4572 | 4274→5179 | 2644→3439 | 2678→3473 |

Increases (+225..+925 chars) are the project-specific public contract
reminders/checks required for recipe isolation; every prompt stays within the
6000-char recipe budget and no duplicate global I195 text is added.
