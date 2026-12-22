# M5 R46 P5-only result — targeted C-only P5 quality and reliable completion

Date: 2026-12-22 (UTC). Status: **R46 P5-only FAIL (NO PASS)** overall. The
staged planner path worked live end-to-end: the complete-plan call hit 8192,
the outline succeeded with the pretty-printed artifact, two detail chunks
assembled a valid four-task plan awaiting owner approval, and tasks 1 and 2
were implemented, verified and approved on first attempt. Task 3
(`Reservation service with validation and idempotency`) then exhausted the
productive attempt budget: all three developer attempts ended with contained
worker failure `finish reason length` (DeepSeek consumed 8192 reasoning tokens
with zero visible output before editing) and were requeued fail-closed with
preservation evidence; the run blocked with task 4 pending. Root cause: the
staged detail prompt produced overly verbose task details (description
~870-1082 chars, 5-7 long criteria, ~1.5-2.1 KB per task) unlike the concise
R37 plan that completed P5 (descriptions ~220-303 chars, 3-6 short criteria,
~440-740 bytes), making the developer prompt too large for one bounded turn.
Fixed in the next candidate by enforcing a bounded concise detail contract
(description <=400 chars, 1..6 criteria, each <=160 chars, total <=900 chars)
in schema/validation and prompt, with bounded retry on a phaseb role-contract
rejection; the hermetic P5 staged test still passes within these bounds.
Zero unknown calls, zero open incidents, zero pending intents, clean teardown;
release remains **NO-GO / withheld**.

## Recorded run

- Campaign `m5-measured-r46`, root
  `~/AIorchestrator/m5-measured-r46/20261222T230000Z`, DB `open`; frozen code
  `332f7e7bb2721b725bc4a5aa918f33791c81364a`; freeze `9183543`; owner GO
  `205d8e3`; probe v3 ok both models; live preflight PASS.
- Slot `r46-s01-p5-r1-c`: run status `failed`/`blocked`; calls **98 observed,
  0 unknown**, cost **0.155046 USD** (within 1.00 USD caps), input/output
  tokens 2316565/138122; zero pending intents; zero open incidents; teardown
  ok; VM `vibe-m5r46-s01` removed.
- Staged planner: 1 complete-plan cap failure, 1 successful outline (output
  3548 tokens), 2 successful detail chunks (tasks 1-2 and 3-4), valid complete
  4-task plan version 1 awaiting owner approval.
- Tasks 1 and 2: approved first attempt with task-scope gates and reviewer/
  supervisor APPROVE. Task 3: attempts 1-3 status `unknown` contained aborts
  (`finish reason length`, reasoning 8194/8196/8192 tokens, output 0), each
  requeued by I185 until productive budget exhausted, then task/run blocked;
  task 4 remained pending.

## Root cause and fix

1. R46 staged detail output was verbose: per task description 870-1082 chars,
   5-7 criteria each up to 229 chars (task 3 description 1082 + 7 criteria =
   2065 chars). The worker prompt carried all of it plus PRD constraints; on
   task 3 the developer model spent its entire 8192 output budget in reasoning
   before editing and hit `length` three times consecutively.
2. R37 successful P5 plan was concise (descriptions 222-303 chars, criteria
   totals 215-436 chars, total per task 439-739 chars). The fix imposes a
   bounded detail contract: schema `maxLength` 400 on description, `maxItems`
   6 criteria each `maxLength` 160, and validation total description+criteria
   <=900; the detail prompt states these exact limits and forbids restating
   the PRD. Phaseb role-contract rejection now carries the underlying decode
   reason and each staged stage retries such a rejection at most once.
3. The hermetic P5 staged proof remains green within the bounded contract and
   checks pretty-printed outline line limits, exact requested detail IDs, one
   outline + three detail chunks, complete five-task valid plan and no partial
   persistence. R46 is closed FAIL and preserved (never resumed/reused).
   P1/P2/P3/P4 results remain diagnostic only and return in the final C-only
   15-slot qualification.
