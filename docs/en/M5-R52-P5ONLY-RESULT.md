# M5 R52 P5-only result — targeted C-only P5 quality and reliable completion

Date: 2026-12-23 (UTC). Status: **R52 P5-only FAIL (NO PASS)** overall. The
complete-plan request hit the 8192 cap as expected and reset to created; the
tasks-only outline succeeded (2246 output tokens) and planning moved to the
first bounded detail stage for requested IDs `T1, T2`. The model returned a
valid detail JSON containing `T1`, `T2` and an extra `T3`, and the orchestrator
rejected the chunk because its exact-ID check required only the requested
group, failing planning fail-closed before any plan/task persistence. Zero
unknown calls, zero open incidents, zero pending intents, clean teardown;
release remains **NO-GO**. Fixed in the next candidate: detail chunks only need
to contain every requested task ID; extra well-formed detail entries are
ignored and only requested IDs are merged (bounded retry if a requested ID is
missing).

## Recorded run

- Campaign `m5-measured-r52`, root
  `~/AIorchestrator/m5-measured-r52/20261223T110000Z`, DB `open`; frozen code
  `da0c835d1924477c1030606341c06d99b929180b`; freeze `df77e3b`; covered by R49
  standing owner authorization `e0df724`; probe v3 ok both models; live
  preflight PASS.
- Slot `r52-s01-p5-r1-c`: run status `failed`/`created`; calls **17 observed,
  0 unknown**, cost **0.035802 USD** (within 1.00 USD caps), input/output
  tokens 450695/33846; zero pending intents; zero open incidents; teardown
  ok; VM `vibe-m5r52-s01` removed.
- Planning intents: complete-plan cap failure (79s), outline success (2246
  output tokens), first detail chunk returned valid JSON with T1/T2/T3 while
  requested T1/T2; rejected with `task IDs do not match requested group T1, T2`.

## Root cause and fix

1. The detail chunk contract/validator expected exact set equality with the
   requested group; the model included an extra outline task detail (`T3`)
   even though the prompt asked only for requested IDs. Returning valid details
   for extra outline tasks is harmless if only requested IDs are merged.
2. `runStagedPlanning` now accepts a chunk when all requested IDs are present,
   merges only those requested IDs, ignores extra well-formed details, and
   retries the chunk up to the bounded staged retry count if a requested ID is
   missing; pinned by the new superset subtest in
   `TestPlanRunStagedFallbackOnInvalidStreamBounded` and updated I190.
3. R52 is closed FAIL and preserved (never resumed/reused). P1/P2/P3/P4
   results remain diagnostic only and return in the final C-only 15-slot
   qualification.
