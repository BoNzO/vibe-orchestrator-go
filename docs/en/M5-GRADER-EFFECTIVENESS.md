# M5 grader effectiveness and mutation audit (A01–A02)

Last updated: 2026-12-26. Hermetic; no provider, no protected data.

## A01 — What each grader actually measures

| Grader | Inputs | Independent oracle / productive path | Evidence class | Limit |
|---|---|---|---|---|
| transcript | normalized transcript lines in case dir | required/forbidden substrings, result status, tool pairing from `Expect` | L1 transcript replay diagnostic | recorded text replay; not generative quality |
| decision | normalized decision events | deterministic approval/rework/block/quarantine policy over events | L2 policy decision replay diagnostic | simplified policy replay, not live model review |
| lifecycle | normalized lifecycle events | deterministic transition checks incl. false-completion detection | L2 policy decision replay diagnostic | replay of recorded transitions, not durable run execution |
| artifact: diagnostic_literal | artifact payload output/persisted/partial flags | output must contain the required observable literal from case contract, be persisted, no partial output, no logical-name path | L3 artifact contract fixture | not a full P1 product CLI |
| artifact: path_resolution | mode/filename/content | temp filesystem: resolved absolute path written/read; logical identifier rejected | L3 executable productive component fixture | filesystem contract, not P1 service |
| artifact: legacy_caller | input JSON | productive `contracts.DecodePlan` + `ValidatePlan` | L3 executable productive component fixture | uses plan decoder as legacy API proxy |
| artifact: plan_scope | expected/required file lists | productive `contracts.ValidateWorkspacePath` + required coverage | L3 artifact contract fixture | scope list check, not full planner |
| artifact: stale_tests | expected/observed counts | positive counts must match | L3 artifact contract fixture | counter oracle |
| artifact: cli_router | registration/router/flag fields | real-router parse, no consumed global flag | L3 artifact contract fixture | simulated CLI fixture, not full CLI process |
| artifact: sqlite_fixture | id list | real temp SQLite PK insert; duplicate ID rejected | L3 executable productive component fixture | schema minimal |
| artifact: staged_plan | output/cap, outline/details JSON | productive `DecodePlanOutline`, `DecodePlanTaskDetails`, `ValidatePlan` merged plan | L3 executable productive component fixture | bounded staged contract only |
| artifact: provider_state | outcome, cost, bound, replay fields | real temp `campaign.Ledger`: reserve/observe/unknown/replay refusal/snapshot binding | L3 executable productive component fixture | simulated provider outcome; not live provider |
| artifact: runtime_cleanup | contained/relay/worker/attach/digest fields | containment, cleanup and digest oracle | L3 artifact contract fixture | runtime flags simulated; Podman covered by existing recovery tests |
| artifact: accounting | steps/snapshot fields | real temp `campaign.Ledger` duplicate settlement refusal + snapshot oracle | L3 executable productive component fixture | ledger contract only |
| artifact: review_scope | task files + review JSON | productive `contracts.DecodeReview` + `ValidateReview` + scope/evidence policy | L3 executable productive component fixture | review contract only |

Case IDs and variants never determine a verdict: artifact verdicts derive from
`artifact` payload fields and independent checks; renaming a case/variant leaves
the result unchanged (pinned by `TestArtifactGraderIsInputDrivenNotNameDriven`).
Altered artifacts are rejected with recorded reasons and correct variants are
accepted (`TestArtifactGraderRejectsAlteredInputsAndAcceptsCorrectVariants`).

## A02 — Mutation suite and report

`go run ./cmd/m5-eval mutations --corpus evals --json evals/grader-mutation-report.json --markdown evals/grader-mutation-report.md`
runs 15 targeted mutations in memory only. Results: 13 **detected** (positive
control passes, negative mutation fails with a recorded reason), 0 survived,
0 equivalent, 2 **not applicable** to this corpus and cross-referenced to
their hermetic suites (execution-domain contamination in campaign tests;
wrong-project recipe in recipe tests), 0 not covered. The report distinguishes
those categories and does not claim complete coverage from this suite alone.
