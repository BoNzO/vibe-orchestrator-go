# FreeHand Integration — Decision Report

**Status: PROPOSED — owner decision required. Not an ADR. No code changes.**
Date: 2026-12-09. Inputs: technical assessment and two specifications in this
folder; Vibe repository at commit `38eeb15` (M4 complete, S3 = 102).

## 1. Executive summary

FreeHand (Microsoft Research, MIT, alpha, commit `5b1136d`) is a minimal agent
harness: one bash tool, ~200-word prompt, model-managed context, verifiable
JSONL event stream, typed exit codes, OpenAI-compatible chat provider support.
It is **not** an orchestrator and not a Vibe competitor: it has no durable
state, planning from PRD, effect ledger, fencing, trusted verification, budget
governance or delivery. The layer hypothesis is confirmed.

Its immediate strategic value to Vibe is (a) a second concrete harness that
makes a harness contract worth defining, and (b) evidence-backed pressure to
reduce prompt prescriptiveness for frontier models. Its risks are alpha
stability, absent roles, absence of sandbox (irrelevant only inside Vibe's
execution plane) and non-authoritative telemetry.

**Recommendation: DEFER integration until Hardened V1 is released; GO now on
three zero-risk idea adoptions and a bounded, post-V1 PoC.** No production
change is authorized by this report.

## 2. Vibe's residual and differentiating value (evidence)

| Capability | Vibe | FreeHand | Evidence |
|---|---|---|---|
| Single-writer, lease, CAS transitions | yes | no | `storage/lease.go`, `intents.go`; I1–I4 |
| Durable intents, effect ledger, quarantine | yes | no | `storage/effects.go`; I95/I98/I102; ADR 0026 |
| Fencing, verified stop, restart prevention | yes | no | ADR 0027; I97/I99; M2 §22 |
| Trusted verification and evidence manifests | yes | no | `verification/`; H04; I100 |
| Budget enforced outside the agent | yes | local meter only | `gateway/`; OB-10 |
| Delivery/acceptance separation | yes | no | I100; ADR 0043 |
| Frontier-model efficiency thesis | partial (X/Y/R prompts) | **yes (measured)** | paper; prompts |

Vibe's value is exactly the part FreeHand leaves out. Nothing in FreeHand
replaces an invariant; nothing justifies weakening one.

## 3. Alternatives

**A. OpenCode only (status quo).** Benefits: zero risk, known behaviour.
Costs: single-engine dependency; no harness contract; prompt prescriptiveness
untested. Evidence: M2 live proofs. Risk: low. Recommendation: baseline.

**B. Adopt FreeHand ideas without its code.** Benefits: immediate, no
dependency; directly actionable (de-prescribed prompts as policy variants;
resource meter mapped into existing events; harness-agnostic telemetry
dictionary). Costs: negligible; experiments need budget authorization. Risk:
low. **Recommended now.**

**C. FreeHand as optional harness (behind a contract).** Benefits: second
implementation justifies the abstraction; model-conditional selection (frontier
→ FreeHand, weaker → OpenCode); potential cost/quality gains measured by the
pilot. Costs: adapter, contract tests, PoC (weeks, not days); alpha churn.
Risk: medium. **Recommended after Hardened V1, gated by PoC.**

**D. Replace OpenCode with FreeHand.** Benefits: simpler stack in theory.
Costs: loses agent roles (`--agent build/plan`) that X/R isolation relies on;
alpha; no evidence it preserves Vibe's guarantees. Risk: high. **Rejected for
now** (no evidence, role gap, stability).

**E. Shrink Vibe's scope because FreeHand covers part of it.** Benefits: less
surface. Costs: FreeHand covers *none* of the governance/verification layers;
shrinking would remove exactly Vibe's differentiator. Evidence: layer analysis.
Risk: unacceptable. **Rejected.**

## 4. Risks and dependencies

- Alpha interface churn → pin commit; contract tests; schema version check.
- Hidden retries → must be bounded/counted (RT-T4, I98).
- Cost double-counting → gateway ledger stays authoritative (OB-10/OB-11).
- Role semantics → Vibe must carry role intent in prompt/policy, not rely on
  engine agents.
- Isolation must remain Vibe's mount/network policy, never the harness's
  container recipe.
- Budget for the pilot is owner-authorised only; the M5 benchmark stays intact.

## 5. Complexity (motivated estimate)

| Item | Estimate |
|---|---|
| Idea adoption B (prompt variants + meter mapping + telemetry dictionary) | 1–2 sessions, no dependency |
| Harness contract + shared contract tests | 1 session (already specified) |
| FreeHand adapter (PoC quality, no production path) | 2–3 sessions |
| Pilot A–D (24 runs, one model) | 1–2 sessions + ≤ 50 USD |
| Production decision and, if GO, per-role rollout | new mission |

## 6. Minimal roadmap (post-Hardened V1)

1. Adopt B now (no dependency) — prompt variants as experiments, meter fields
   mapped into existing events, telemetry dictionary updated.
2. Approve the PoC mission; build adapter behind a flag; contract suite green on
   both engines.
3. Run the pilot (2 PRDs × 3 × 4 arms, ≤ 50 USD).
4. Decide per role and per model class; production switch only with parity
   evidence on X/Y/R and zero invariant violations.

## 7. Decisions requested from the owner

1. Approve **B now** (ideas only, no FreeHand code, no dependencies).
2. Approve the **PoC mission post-V1** (adapter behind flag, contract tests).
3. Authorize the **pilot budget** (≤ 50 USD) as a separate, explicit
   authorization before any paid run.
4. Keep the harness abstraction **PROPOSED** until the PoC provides the second
   implementation.
5. Confirm that **D and E stay rejected** and that M5 remains unchanged.

## 8. Recommendation

**DEFER integration; GO on ideas.** FreeHand is worth watching, not adopting
now: its thesis is real and cheap to test through prompt policy, while its code
is alpha and its interface lacks the role semantics Vibe's X/R isolation relies
on. A bounded PoC after Hardened V1, with an explicit pilot budget, is the
cheapest way to obtain the evidence needed for a later GO/NO-GO.
