# M5 R60 targeted C-only P2-P5 result

Date: 2026-12-23 (UTC). Status: **R60 FAIL overall** (P4 completed; P2/P3/P5
failed functionally with zero unknown/incidents/pending). Campaign preserved,
never resumed; release **NO-GO**.

- Campaign `m5-measured-r60-p2p5`, root
  `~/AIorchestrator/m5-measured-r60-p2p5/20261223T150000Z`, candidate
  `09f8f13fbae5793b2de97923d2a9b0875dfa2d2f`; probes v3 ok both models;
  preflight PASS.
- Accounting 244 calls, all 244 observed, 0 unknown, 0.283496 USD, input/
  output 5,084,801/290,092; all VMs torn down; DB open.
- Slot 1 P2 `r60-s01-p2-r1-c`: `failed/blocked`; task 1 blocked after 2
  attempts due test compile errors only (`time` undefined then unused import);
  no unknown/incidents/pending.
- Slot 2 P3 `r60-s02-p3-r1-c`: `failed/blocked`; task 1 attempt 1 failed
  flaky performance budget TestBigNote 2.246s >2s; attempt 2 failed newly
  added CLI test invoking nonexistent `gote search` subcommand; no unknown/
  incidents/pending.
- Slot 3 P4 `r60-s03-p4-r1-c`: **completed**, 3 plan tasks all approved first
  attempt, run-scope p4-go-test green, 86 observed calls / 0.086948 USD,
  manifest `c872a683…f986a`, delivery `a62cfbb4…396f5`; bounded complete-plan
  fallback triggered and planner included router/app/cmd tests.
- Slot 4 P5 `r60-s04-p5-r1-c`: `failed/blocked`; task 1 attempts: unknown
  (DeepSeek length reasoning exhausted output), productive gate failure
  (`UNIQUE constraint failed: products.id` fixture reuse), unknown (length
  again); requeue guard blocked despite one productive attempt remaining.
- Fix `bf6bf14` (gate GREEN 80.0%, 191 invariants): I197 contained requeue
  honors productive budget (`productive<MaxAttempts` and contained rows
  `<=MaxAttempts`); I195 developer prompt requires imports present/used, real
  CLI subcommand verification and unique UUID fixture IDs. R61 repeats
  targeted P2-P5 on `bf6bf14`.
