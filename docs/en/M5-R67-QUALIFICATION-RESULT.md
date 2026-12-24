# M5 R67 final C-only 15-slot qualification result — stopped at slot 6

Date: 2026-12-24 (UTC). Status: **R67 FAIL / stopped closed, not a release
qualification**. Four of the first five slots completed (P2, P3, P4, P5);
slot 1 P1 failed product gates after two attempts, and slot 6 P3-R2 failed
with one unknown provider call, one open `launch_uncertain` incident and one
pending intent after a gateway upstream stream reset. Policy stopped the
campaign; slots 7–15 were never started and are preserved pending. Release
remains **NO-GO**. R67 is preserved and never resumed/reused.

## Campaign facts

- Campaign `m5-measured-r67-qualification`, root
  `~/AIorchestrator/m5-measured-r67-qualification/20261224T124000Z`, DB
  status `open`; code candidate `532e6473dfe7e7d9f427b2dba66701ef735ed8ff`
  (`532e647`), freeze commit `fe3c7b7`; probe v3 both models `ok/200/go`;
  live preflight PASS.
- Accounting: **544 calls: 543 observed, 1 unknown**, observed cost
  **0.623891 USD**, reserved **0.108134 USD** (unknown call), allowance
  1.458972 USD; input 13,014,787 tokens, output 545,749 tokens. Within the
  10.70 USD global / 1.00 per-run caps; all six executed VMs torn down.
- Slots:
  - slot 1 P1 `r67-s01-p1-r1-c`: `failed` (blocked after 2 gate failures);
    107 calls, 0.105422 USD, zero unknown/incident/pending;
  - slot 2 P2 `r67-s02-p2-r1-c`: `completed`; 72 calls, 0.093437 USD,
    `public_checks_passed=true`;
  - slot 3 P3 `r67-s03-p3-r1-c`: `completed`; 103 calls, 0.107313 USD,
    `public_checks_passed=true` (attempt 1 hit existing `TestBigNote` wall
    timing 2.20s > 2s budget, approved attempt 2);
  - slot 4 P4 `r67-s04-p4-r1-c`: `completed`; 110 calls, 0.111535 USD,
    `public_checks_passed=true` (task tVDI attempt 1 REWORK for missing
    zero-DB-call mock seam; attempt 2 added hook/count and approved);
  - slot 5 P5 `r67-s05-p5-r1-c`: `completed`; 107 calls, 0.149891 USD,
    `public_checks_passed=true` (all tasks approved attempt 1);
  - slot 6 P3-R2 `r67-s06-p3-r2-c`: `failed`; 45 calls, 44 observed +
    1 unknown (0.056292 + 0.108134 reserved), 1 open incident, 1 pending
    intent.

## Slot 1 P1 product failure

Task `tVC0wMQ` (`reconcile --fail-on-duplicates`) was blocked after two
attempts:

1. Attempt 1 implemented strict duplicate detection but its returned error
   message was `duplicate input grouping key ...` without the literal
   `DUPLICATE_INPUT`; the public P1 test and task test require that literal
   in `err.Error()` (structured diagnostic code alone is insufficient). Gate
   `go test ./...` failed.
2. Attempt 2 added the `DUPLICATE_INPUT` literal but its new test failed:
   `parse source "left": open "left": no such file or directory` for both
   duplicate and parity cases. The candidate's `rejectDuplicateInputs`
   called `inputPath(i, left, source, rightPaths)` passing the logical source
   name `left` where the resolved `leftPath` is required, so file paths were
   replaced by source identifiers. Gate `go test ./...` failed again; task
   blocked with no review approval and `public_checks_passed=false`.

This is a product-quality gap in prompt rules for exact observable diagnostic
literals and for matching existing helper parameter meanings; no unknown or
incident occurred.

## Slot 6 infrastructure failure

At `2026-12-24T16:18:07` local log (UTC 15:18:07) the gateway logged
`stream copy failed: read tcp 172.20.10.7:56631->104.18.10.66:443: read:
connection reset by peer` on a streaming provider request for intent
`intent_wry6qphhaxdg0gc0s1cg`. The stream had no terminal marker/usage; the
gateway request stayed expected/unknown, the campaign call was recorded
`unknown` with its 0.108134 USD reservation, the authorization uncertain,
and replay was refused. The worker/launcher reported attach failure and the
run failed; one `launch_uncertain` incident and one pending intent stopped
the campaign. This is an upstream network/transport reset, not a product
failure; fail-closed accounting preserved it.

## Pass criteria verdict

R67 fails: only 5 of 15 slots were executed (4 completed, 1 product-failed),
slot 6 carried an unknown call/incident/pending, and slots 7–15 were never
started. No signed qualification score is claimed.

## Corrective actions

1. Extend I195 prompt rules: a required observable diagnostic/error literal
   must appear in the actual returned error text/JSON as well as structured
   fields, with a real-router assertion; existing helper calls must respect
   declared parameter order/meaning (never pass a source name where a
   resolved path is required) and tests must compile and execute against
   t.TempDir fixtures.
2. After the fix, run a fresh final 15-slot C-only qualification campaign on
   the new definitive commit with fresh root/VMs/probe/preflight; complete all
   15 slots, then run independent signed protected evaluation (threshold
   >=135/150) and release gates. R67 and all prior roots remain untouched.
