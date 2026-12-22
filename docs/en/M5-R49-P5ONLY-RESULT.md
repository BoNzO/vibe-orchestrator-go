# M5 R49 P5-only result — targeted C-only P5 quality and reliable completion

Date: 2026-12-22 (UTC). Status: **R49 P5-only FAIL (NO PASS)** overall. The
tasks-only staged planner worked live again: complete-plan cap, successful
outline retry (2888 tokens), two concise detail chunks, valid four-task plan
approved. Task 1 then started with the new DeepSeek low reasoning variant;
OpenCode sent `reasoning_effort:"low"` as intended, but the real gateway
strict allowlist rejected the body before forwarding (`gateway: invalid
request engine="opencode" ... model="deepseek-v4.1-flash" ... reasoning_effort`),
so the agent process received deny/403 and the task/run blocked fail-closed.
Zero unknown calls, zero open incidents, zero pending intents, clean teardown;
release remains **NO-GO / withheld**. Fixed in the next candidate by ADR 0049:
the real gateway admits only the exact JSON string `reasoning_effort:"low"`
(all other reasoning controls and unknown fields still refused, max_tokens
output bound unchanged).

## Recorded run

- Campaign `m5-measured-r49`, root
  `~/AIorchestrator/m5-measured-r49/20261223T050000Z`, DB `open`; frozen code
  `3265d2843b4c805aefb1921bf1c2bf86b309bbff`; freeze `d09d890`; owner GO
  `e0df724`; probe v3 ok both models; live preflight PASS.
- Slot `r49-s01-p5-r1-c`: run status `failed`/`blocked`; calls **19 observed,
  0 unknown**, cost **0.037479 USD** (within 1.00 USD caps), input/output
  tokens 460414/36809; zero pending intents; zero open incidents; teardown
  ok; VM `vibe-m5r49-s01` removed.
- Staged planner: complete-plan cap failure, 1 outline retry success (2888
  tokens), 2 concise detail chunks, plan ready with 4 tasks; task 1 blocked
  after gateway rejected `reasoning_effort:low` with invalid request/403 deny.
  Policy detected `gateway: deny` and stopped cleanly.

## Root cause and fix

1. Candidate `3265d28` correctly configured and passed `--variant low` for
   DeepSeek only, and OpenCode emitted `reasoning_effort:"low"`; however the
   real gateway strict allowlist (`realAllowedFields` + `strictCostField`)
   rejected every reasoning control including `low`, so no worker request
   reached the provider.
2. ADR 0049 amends the closed real allowlist to admit only the exact string
   `reasoning_effort:"low"`; all other values (`high`, `medium`, `LOW`, object,
   number) and `reasoning`/`thinking`/`enable_thinking`/multi-generation
   fields remain refused; `max_tokens`/output and cost caps are unchanged.
   Pinned by `TestStrictAllowlistAllowsOnlyLowReasoningEffort` plus updated
   strict allowlist tests and I191 (185 invariants).
3. R49 is closed FAIL and preserved (never resumed/reused). P1/P2/P3/P4
   results remain diagnostic only and return in the final C-only 15-slot
   qualification.
