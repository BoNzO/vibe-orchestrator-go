# M5 R47 P5-only result — targeted C-only P5 quality and reliable completion

Date: 2026-12-22 (UTC). Status: **R47 P5-only FAIL (NO PASS)** overall. The
complete-plan request again hit the 8192 output cap as expected and reset to
created; the staged outline stage then hit the same cap on both bounded
attempts (output tokens 8192 in each attempt), so planning failed closed with
no tasks or plan versions. Root cause: the outline schema still asked the
model to emit requirements text, risks, open questions and task metadata in a
single stage; the model expanded the output to the cap, and repeating the
same outline prompt did not structurally shrink it. Zero unknown calls, zero
open incidents, zero pending intents, clean teardown; release remains
**NO-GO / withheld**.

## Recorded run

- Campaign `m5-measured-r47`, root
  `~/AIorchestrator/m5-measured-r47/20261223T010000Z`, DB `open`; frozen code
  `aa103e23ef6e86238dfb93b94caf20c5c3107ff0`; freeze `2a83f42`; owner GO
  `55708dd`; probe v3 ok both models; live preflight PASS.
- Slot `r47-s01-p5-r1-c`: run status `failed`/`created`; calls **20 observed,
  0 unknown**, cost **0.046651 USD** (within 1.00 USD caps), input/output
  tokens 538286/44886; zero pending intents; zero open incidents; teardown
  ok; VM `vibe-m5r47-s01` removed.
- Planner intents: complete-plan attempt hit 8192 (6 calls); outline attempt 1
  hit 8192 (6 calls); outline retry hit 8192 (8 calls); run failed before any
  plan/task persistence.

## Root cause and fix

1. The R47 outline prompt/schema required the model to emit requirements
   (`text` + `acceptance_criteria`), tasks (metadata), risks and open
   questions; in R47 the model produced an over-cap outline on both attempts
   (whereas R46's first outline happened to fit at 3548 output tokens). The
   orchestrator already has canonical requirements extracted deterministically
   from the PRD, so model-generated requirement prose is unnecessary.
2. Next candidate makes the outline contract tasks-only: schema requires only
   `schema_version` and `tasks` (id/title/depends_on/requirement_ids/
   expected_files/verification); the model is explicitly told not to emit
   requirements, risks or open questions; staged planning injects canonical
   PRD requirements (text + acceptance from the PRD snapshot, never model
   paraphrases) and empty risks/open questions, then assembles and validates
   the normal complete plan. Each bounded stage allows at most two retries
   (three attempts) on the contained read-stream or phaseb role-contract
   failure, any other error is not retried. The hermetic P5 proof is updated
   to the tasks-only outline, asserts canonical requirements are injected, and
   still enforces pretty-print line limits, bounded concise detail contract,
   exact requested detail IDs, one outline + three detail chunks and no
   partial persistence.
3. R47 is closed FAIL and preserved (never resumed/reused). P1/P2/P3/P4
   results remain diagnostic only and return only in the final C-only 15-slot
   qualification.
