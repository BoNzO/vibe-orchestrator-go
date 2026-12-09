# Adaptive Orchestration and Benchmark — Specification

**Status: PROPOSED — for owner review. Not an ADR. Not an authorization.**
Date: 2026-12-09.

## 1. Adaptive orchestration: three modes on existing policy

The hypothesis to test is that one workflow (X plans, Y writes, R reviews,
trusted verification) is not optimal for every model class and task. Modes are
**policy configurations**, never new schedulers or state machines:

| Mode | Shape | Existing knobs |
|---|---|---|
| **Structured** (today) | explicit plan, scoped write, independent review, final gate | `Phase B Config.Plan`/planner agent, `ReviewerAgent`, `MaxAttempts`, `MaxReplans`, prompts (`BuildTaskPrompt`, `BuildReviewPrompt`) |
| **Autonomous** | one agent works the objective inside the same isolation; acceptance still external | agentic planner allowed, `ReviewerEnabled=false` (supervisor-only), same gate and verification |
| **Deep Assurance** | structured + extra independent review iterations and stricter evidence | `MaxAttempts`/review rounds, protected inputs, deep verification policy |

Constraints:

- No new states, no parallel containers, no second journal. The state machine,
  ledger, admission and verification are untouched (I1–I102 unchanged).
- **Less control over reasoning never means less control over effects**:
  mounts, network, credentials, budget, ledger, verification and fencing are
  identical in all modes.
- Mode selection is configuration per run (already possible in `phaseb.Config`);
  automatic selection remains an experiment, not a default.

## 2. Prompt de-prescription experiment (independent of FreeHand)

FreeHand's evidence suggests prescriptive prompts help weaker models and hinder
frontier ones. This is testable inside Vibe without adopting FreeHand:

- Variant P0 (today): current prompts.
- Variant P1: same guardrails, fewer procedural instructions (what, not how),
  acceptance criteria and file scope preserved verbatim.
- Variant P2: P1 + model-managed context (only where the harness supports it).

Measurement is the M5 pilot below; the *infrastructure* controls are identical
by construction. Any prompt variant is a configuration, approved per experiment.

## 3. Benchmark design: separating harness from orchestration

Arms:

| Arm | Description | Purpose |
|---|---|---|
| A | OpenCode direct (no Vibe) | harness baseline |
| B | FreeHand direct (no Vibe) | harness challenger |
| C | Vibe + OpenCode | orchestration delta |
| D | Vibe + FreeHand | interaction term |

Fairness rules: same model+version and endpoint; same initial repository and
PRD set; same acceptance criteria frozen by the owner beforehand; comparable
budgets; equivalent isolation (Vibe arms use the existing execution plane,
direct arms run in the same-class dedicated container/VM); independent verifier
for acceptance; multiple repetitions; versions of every component recorded;
actual costs collected from the provider/relay, not from the agent.

Metrics (per accepted requirement and per run): functional acceptance, cost per
accepted requirement, time per accepted requirement, tokens, model calls,
human interventions, retries/replans, recovery events, false approvals,
invariant violations, orchestration overhead (C−A and D−B).

Pitfalls to control: harness/orchestration confound (the four arms), provider
variance (fixed endpoint, recorded version, repetitions), prompt-cache effects
(warm/cold runs recorded), hidden retries (count all), unknown cost never
treated as zero (OB-10/OB-11), and alpha-churn of FreeHand (pin the analysed
commit).

## 4. Pilot budget (explicit, to authorize separately)

- Scope: **2 PRDs × 3 repetitions × 4 arms = 24 runs**, one frontier model.
- Budget cap: **≤ 50 USD total**, hard stop at the cap; each run capped by the
  Vibe budget guard (Vibe arms) and by provider-side budget (direct arms).
- Any extension (more PRDs, second model, 15-run M5 shape) requires a new owner
  authorization with its own budget line.
- No paid run happens without that authorization; the pilot can start with a
  dry-run on the synthetic provider to validate the harness plumbing at zero
  provider cost.

## 5. Acceptance of the experiment

- The pilot answers one question: does orchestration add measurable value on top
  of a harness (C vs A, D vs B), and does the harness choice change that value
  (interaction term)?
- False approvals must be zero in every Vibe arm; any invariant violation stops
  the experiment and is reported, not waived.
- Results are recorded as evidence cards (harness in `tests/live`), never as
  marketing numbers; INCONCLUSIVE is a legitimate outcome.

## 6. Relationship to M5

The approved M5 benchmark stays unchanged: 5 PRDs × 3 repetitions for Vibe vs
OpenCode direct. The A–D design is an **extension experiment** that must not
alter M5 thresholds, and its results never substitute an M5 measurement.
