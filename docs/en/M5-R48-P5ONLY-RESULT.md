# M5 R48 P5-only result — targeted C-only P5 quality and reliable completion

Date: 2026-12-22 (UTC). Status: **R48 P5-only FAIL (NO PASS)** overall. The
tasks-only staged planner worked live end-to-end: the complete-plan call hit
8192 as expected, the outline retry succeeded at 2733 output tokens, two
bounded detail chunks produced concise task details (803 and 961 tokens), and
a valid four-task plan awaited owner approval. Task 1 (domain/schema/migration/
ports/mocks) was implemented, verified and approved on first attempt. Task 2
(`Implement durable atomic reservation repository`) then exhausted the
productive attempt budget: all three developer attempts ended with contained
worker failure `finish reason length` (DeepSeek consumed 8192 reasoning tokens
with zero visible output before editing) and were requeued fail-closed with
preservation evidence; the run blocked with tasks 3-4 pending. Root cause: the
DeepSeek reasoning phase can consume the entire 8192-token per-response budget
before the first action on complex coding tasks; retrying the same task prompt
reproduced the budget exhaustion three times. Fixed in the next candidate by
pinning the low reasoning variant for DeepSeek in the generated OpenCode
provider config (`variants.low.reasoningEffort=low`) and passing `--variant
low` in the worker/read-only launcher argv only for that model, so a bounded
turn reaches a tool action; verified hermetically by config/argv tests and a
local OpenCode request-body check (`reasoning_effort: low`). Zero unknown
calls, zero open incidents, zero pending intents, clean teardown; release
remains **NO-GO / withheld**.

## Recorded run

- Campaign `m5-measured-r48`, root
  `~/AIorchestrator/m5-measured-r48/20261223T030000Z`, DB `open`; frozen code
  `bb77fc828d3a6e721c4371a4f341a80a41a6a121`; freeze `38866c7`; owner GO
  `70b6750`; probe v3 ok both models; live preflight PASS.
- Slot `r48-s01-p5-r1-c`: run status `failed`/`blocked`; calls **68 observed,
  0 unknown**, cost **0.103082 USD** (within 1.00 USD caps), input/output
  tokens 1413644/92469; zero pending intents; zero open incidents; teardown
  ok; VM `vibe-m5r48-s01` removed.
- Staged planner: 1 complete-plan cap failure, 1 successful outline retry
  (output 2733 tokens), 2 successful concise detail chunks, valid complete
  4-task plan version 1 awaiting owner approval.
- Task 1: approved first attempt. Task 2: attempts 1-3 status `unknown`
  contained aborts (`finish reason length`, reasoning ~8192 tokens, output 0),
  requeued by I185 until productive budget exhausted, then task/run blocked;
  tasks 3-4 remained pending.

## Root cause and fix

1. The concise task-detail contract removed planner verbosity, but DeepSeek
   still spent its whole 8192 output budget in reasoning on the repository
   task before emitting any tool call, three times consecutively.
2. OpenCode 1.18.34 supports model variants and `--variant low`; the gateway
   strictly admits `reasoning_effort` with value `low`. The generated provider
   config now declares `variants.low.reasoningEffort=low` for
   `deepseek-v4.1-flash`, and both worker and read-only launcher argv append
   `--variant low` only for that model (Claude and mock models unchanged).
3. The fix is pinned by `TestM2DeepSeekUsesLowReasoningVariant` (config
   variant + worker argv + read-only argv + Claude has no variant) and
   updated `TestWorkerTailKeepsOpenCodeAndConstrainsFreeHand`; a local
   OpenCode probe against a capture server confirmed the request body carries
   `reasoning_effort: "low"` with the variant and omits it by default.
   R48 is closed FAIL and preserved (never resumed/reused). P1/P2/P3/P4
   results remain diagnostic only and return in the final C-only 15-slot
   qualification.
