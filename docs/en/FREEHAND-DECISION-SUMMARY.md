# FreeHand — Decision Summary (PROPOSED)

**Status: proposal for owner review. Not an ADR; no implementation authorized.**
Date: 2026-12-09. Full documents: `docs/en/freehand/`.

## What was analysed

`microsoft/FreeHand` at commit `5b1136d` (2026-12-09), MIT, Python (alpha,
~16k lines), plus arXiv:2612.02442v1. One bash tool, 202-word prompt,
model-managed context, versioned JSONL, typed exit codes, OpenAI-compatible
chat provider.

## Layering finding

FreeHand is an agent harness, not an orchestrator: no PRD planning, durable
state, effect ledger, fencing, trusted verification, external budget or delivery.
The mission's layer hypothesis is confirmed; nothing in FreeHand replaces a Vibe
invariant.

## Relevance to Vibe

- Compatible invocation and event shape (JSONL normalisable; exit 0/1/2/130).
- `--provider openai-chat --api-base <relay>` targets Vibe's provider relay.
- Local meter is a claim, never the ledger (OB-10/OB-11, RT-T4).
- No sandbox, no agent roles: isolation must remain Vibe's execution plane.

## Recommendation

DEFER integration until Hardened V1; GO now on ideas only: de-prescribed prompt
variants as policy, resource meter mapped into existing events,
harness-agnostic telemetry dictionary. A bounded PoC after V1 (adapter behind a
flag, shared contract tests) with an explicit pilot budget (2 PRDs × 3 × 4 arms,
≤ 50 USD, separately authorized). Replacing OpenCode (D) and shrinking Vibe (E)
are rejected on current evidence; M5 unchanged.

## Decisions requested

1. Approve ideas-only adoption now (no FreeHand code, no dependency).
2. Approve the post-V1 PoC mission (flagged adapter + contract tests).
3. Authorize the pilot budget separately before any paid run.
4. Keep the harness abstraction PROPOSED until the PoC provides a second
   implementation.
5. Confirm D and E stay rejected and M5 unchanged.
