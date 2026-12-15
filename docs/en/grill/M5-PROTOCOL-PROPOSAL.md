# M5 A/B/C benchmark protocol proposal

Status: proposed, 2026-12-15. **No measured run is authorized by this file.** The owner must approve the completed protocol, independent rubric, protected evaluator and limits before the first run. Source commits and original-suite evidence are in [M5-BASELINE-LOCK](M5-BASELINE-LOCK.md). The six release thresholds in [RELEASE-ACCEPTANCE](RELEASE-ACCEPTANCE.md) are unchanged.

## Population and assignments

Five real public projects P1–P5, three independent repetitions per project, three arms per repetition: 45 runs. Each project/repetition is one block. The [fixed run order](../../../tests/benchmark/m5/run-order.csv) lists every slot; it balances A/B/C across first, second and third positions (15 each) and rotates project order across rounds. Do not reorder after seeing results. If a scheduled slot cannot run, record its failure or preregistered infrastructure exclusion, then continue the schedule. Each arm starts from a fresh isolated copy of the exact source commit and tree, with the same visible PRD version, initial data, tools allowed by its arm, model/settings and resource ceilings. No arm sees another arm's transcripts, artifacts, tests or feedback.

| Arm | Operation | Additional controls |
|---|---|---|
| A | Direct OpenCode implementation | Same model and source; no Vibe planner, Reviewer or orchestration. The owner gives the same PRD and initial authorization. |
| B | Competent guarded OpenCode diagnostic | Owner-approved scripts, Git checkpoints and visible tests, without Vibe orchestration; describe the exact scripts before runs. No B-versus-C release threshold. |
| C | Vibe product lifecycle | `--check`, `--plan`, ordinary owner plan approval, then `--run` on the same durable run with bounded active-v2 budget. No fixture authorization or host fallback. |

Equivalent budget ceilings are imposed externally on A and B and through durable Vibe limits on C. Record operational differences rather than claiming the arms have identical controls. The model-provider access, tool registry and network policy are the same where possible; any unavoidable difference is recorded as a confounder before execution.

## Fields to settle before owner ratification

| Field | Required recorded value | Current state |
|---|---|---|
| Provider and exact model IDs for implementation, planning and review | OpenCode Go: `opencode-go/deepseek-v4.1-flash` for developer Y in all arms; `opencode-go/claude-haiku-5-5` for planner X and reviewer in C | Supplied by Francesco; exact IDs verified against the installed provider catalogue on 2026-12-15 |
| Model settings | Temperature, reasoning effort, context limit, seed if supported, tool permissions | No overrides supplied; defaults and effective settings must be recorded before ratification |
| Per-run ceiling and whole-campaign ceiling | €3 per run, €10 for the campaign, one-hour time limit | Supplied by Francesco; cost basis, currency conversion and whether the hour applies per run remain open |
| Evaluator | Francesco owns the protected tests and independently judges results | Supplied by Francesco; protected cases and evaluator code must stay outside all worker contexts |
| Runtime image | Immutable image digest, Go/OpenCode/Podman versions and capability probe | To be measured on selected host |
| Evaluator image | Immutable digest, independent hidden-test store and access policy | To be built after evaluator is named |
| B-arm scripts | Exact versioned scripts and allowed workflow | To be reviewed |
| Recovery injection roster | Case IDs, timing and expected safe outcomes | To be approved prospectively |

Credentials are supplied at runtime through approved secret handling, never written in this document, manifests, logs or agent workspaces. Record provider usage and price source with timestamp; missing cost is `unknown`, not zero. Freeze the completed values and their SHA-256 digest in a signed owner decision before any measured run. A material change requires a new protocol version and new run IDs; never revise historical criteria.

OpenCode Go reports included allowance separately from monetary cost. Before ratification, specify whether the €10 includes an existing subscription, whether the €3 and €10 count allowance consumption or only additional charges, and the exchange-rate rule used for the USD-denominated provider figures. A zero monetary charge is not proof of zero allowance consumption. The campaign-wide ceiling requires a separate aggregate stop across A, B and C; a per-run Vibe limit alone does not enforce it. No measured call starts until these controls are specified and tested.

## Independent acceptance

The [public rubric proposal](M5-EVALUATOR-RUBRIC-DRAFT.md) has ten binary criteria per project. The evaluator writes protected data and tests separately, verifies they exercise each criterion on a known-good reference or by manual review, and confirms at least one test for each new feature fails on the locked baseline for the expected reason. Workers may see criterion descriptions, but never protected cases, expected answers or evaluator code. The evaluator is not allowed to use Vibe's internal PASS or an agent's self-assessment as ground truth. Record both raw protected test results and a signed criterion verdict with reason and artifact digest. A waiver, skip or unobserved result is not fulfilled.

For the functional acceptance metric, use all 10 criteria per run, including failed, aborted and timed-out runs: 15 C runs × 10 = 150 C criterion opportunities. A and B use the same denominator for descriptive comparison. A criterion counts only if independently fulfilled. Also report whole-project acceptance per run and each project's score. The threshold is C ≥90% as already agreed; this denominator proposal needs owner approval before measurement.

## Timing, cost and interventions

Start elapsed time when the authorized PRD and fresh baseline become available to the arm; stop at final submission, recorded refusal, failure or ceiling. Include time spent in planning, approvals, retries, recovery and verification in C; include corresponding owner and scripted steps in A/B. The externally imposed elapsed timeout is the stop for hung runs. Record active agent time and active owner time separately. Time saved uses `1 - sum(C elapsed)/sum(A elapsed)` over all 15 matched blocks; an unknown or zero A denominator is indeterminate. The agreed threshold remains ≥30%.

Provider cost per accepted requirement uses total observed provider cost, including failed runs, divided by independently fulfilled criteria. Report it per arm and paired block as well as aggregate. The C aggregate must be no greater than A; an unknown cost or zero accepted denominator is indeterminate. Record provider bill/usage evidence and the pricing schedule used. B is diagnostic. Count an unplanned human intervention when a person changes a run's execution after initial PRD/plan authorization; record actor, reason, duration and effect. Initial authorization and final acceptance are reported separately. Use the median of the 15 C run counts; agreed threshold ≤2.

## Failures, recovery and critical approval

All 45 scheduled runs remain in the report. Product failure, model failure, timeout, budget exhaustion and abort remain in the functional/time/cost denominators. An infrastructure or evaluator failure may be marked `INCONCLUSIVE` only with independent evidence that it occurred before or outside the arm's product behavior, a preregistered rule, and a replacement run with a new ID; report both original and replacement. No retrospective exclusion based on poor performance. A protected-test harness error is repaired and the affected evaluation rerun for all comparable arms, with both verdict versions retained.

Recovery success is calculated only over preregistered injected cases, each with a specified safe outcome. A block counts as success only when that case named refusal/containment as its expected outcome. Record injection point, run, evidence, observed effects and evaluator verdict; unknown outcome is not success. The agreed threshold is 100% of tested cases. A critical false approval is an internal or final approval that independently accepted a critically incorrect artifact under the frozen severity rubric. Count every observed such event, including later reversals; the agreed threshold is zero observed. This is an observed-sample result, not a universal safety guarantee.

## Evidence and decision

For every slot, retain a record conforming to the [proposed run-record schema](../../../tests/benchmark/m5/run-record.schema.json): run ID, arm, block, source/tree and protocol digests, model/settings, runtime image, immutable output snapshot, trace, start/stop timestamps, cost usage, interventions, fault injections, protected test verdicts and owner decisions. Protect hidden tests and credentials from all worker contexts. Include aggregate and per-run A/B/C results, all failures, unknowns, confounders and diagnostic ablations in the report. The evaluator computes metrics from raw records; the owner reviews technical blockers and M1–M5 evidence and separately approves or withholds hardened release designation. No benchmark result automatically merges or publishes a candidate.
