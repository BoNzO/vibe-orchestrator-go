# Hillclimbing and Shadow Mode — Specification

**Status: PROPOSED — owner approval required. DEFERRED beyond Hardened V1.**
Date: 2026-12-09. Covers gap-analysis areas 8–10. Reuses, does not duplicate,
`docs/en/freehand/ADAPTIVE-ORCHESTRATION-AND-BENCHMARK-SPEC.md`.

## 1. Hillclimb loop (area 8) — process, not a component

The loop the article describes is a human-driven process over the hermetic
corpus; Vibe only needs to make each iteration cheap and attributable:

```text
plan change (prompt/skill/config)
  -> run dev corpus (hermetic, synthetic provider, zero cost)
  -> deterministic cluster report over recorded outcomes (area 9)
  -> owner/engineer patches primitives (prompt, skill, config, tools)
  -> rerun dev; score on heldout before any release candidate
  -> record config fingerprint + corpus version + scores
```

Guards (from the article): fixed budget per iteration, a stop rule (max
iterations, no improvement in N), full set only for changes worth confirming,
subset for quick checks. **No live spend without a separate authorization.**

Explicitly not built: no scheduler, no autonomous rewrite loop, no agent-writable
graders/criteria (H04), no parallel state machine. The loop is a script and a
documented procedure on top of the existing pipeline.

## 2. Failure clustering (area 9) — deterministic report

Input: recorded outcomes for a run (events already persisted). Output: counts by
`failure_class` (I98), by requirement, by first-failing tool/step, sorted by
weighted criticality. Rules:

- cluster **before** patching; fix the most common class, not the most recent case;
- no model call required for the report (deterministic code over events);
- the report is an artifact attached to the iteration, not a transition.

Acceptance tests: fixture with two classes yields a stable, sorted report;
unknown classes are grouped as `unclassified`, never dropped.

## 3. Shadow mode (area 10) — DEFERRED design, hard constraints now

Purpose: run on real cases alongside the current process, act on nothing, feed
the corpus. Design constraints (binding when it is built):

1. **No delivery, no integration.** Shadow runs may write only inside their
   isolated stage; every delivery/integration attempt is a typed refusal.
2. **No acceptance.** A shadow run never transitions intent state to accepted;
   the ledger records the attempt, acceptance stays with trusted verification.
3. **Owner-managed promotion.** Nothing is promoted automatically; the owner
   decides, with evidence.
4. **Same isolation and fencing** as real runs (0026/0027, I97/I99); no bypass.
5. **Cost visible**: shadow spend is measured like any run (OB-11), never hidden.

Acceptance tests (when built): a shadow run that tries to deliver fails closed;
the state machine shows no accepted intent; ledger shows the run with cost;
restart during a shadow run leaves no orphan (I97).

## 4. Sequencing and budget

- Hillclimb and clustering run **hermetically now** after approval (zero cost).
- Shadow mode is **DEFERRED** until after Hardened V1 and only with an explicit
  authorization; it shares the pilot harness with the FreeHand A–D design
  (budget cap ≤ 50 USD, recorded separately, M5 untouched).
- Evaluation Center (area 14) is **DEFERRED**; until then the cluster report is
  a CLI artifact, not a new UI service.

## 5. Decision requests

1. Approve the hermetic loop + deterministic cluster report.
2. Keep shadow mode DEFERRED with the five constraints above frozen.
3. Keep the Evaluation Center DEFERRED (CLI first).

## Implementation status

- Deterministic cluster report: `vibe failures --run ID [--json]` over
  `execution.failure_class` events (I106).
- Hillclimb loop: runs hermetically against the `evals/` corpus; no live spend.
- Shadow mode and Evaluation Center: still deferred, constraints unchanged.
