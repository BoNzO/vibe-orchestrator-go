# M5 R69 final C-only 15-slot qualification result — stopped at slot 2

Date: 2026-12-24/25 (UTC). Status: **R69 FAIL / stopped closed, not a release
qualification**. Slot 1 P1 completed with public checks green. Slot 2 P2
reached task `tVDQ` but its review call was refused by the provider with HTTP
429 `GoUsageLimitError` (weekly Go allowance exhausted); the gateway recorded
one unknown call/reservation and one pending intent, the read-only launcher
reported attach failure, and policy stopped the campaign before slot 3. Slots
3–15 were never started and are preserved pending. Release remains **NO-GO**.

## Campaign facts

- Campaign `m5-measured-r69-qualification`, root
  `~/AIorchestrator/m5-measured-r69-qualification/20261224T222000Z`, DB
  status `open`; code candidate `dc22e461b300146057fd765798e78afc0ce3c6e7`
  (`dc22e46`), freeze commit `0a284c9`; probe v3 both models `ok/200/go`;
  live preflight PASS.
- Accounting: **176 calls: 175 observed, 1 unknown**; observed cost
  **0.182853 USD**, reserved **0.557056 USD** (unknown `claude-haiku-5-5`
  review call), allowance 0.491421 USD; input 3,496,111 tokens, output
  143,819 tokens. Within 10.70 USD global / 1.00 per-run caps; both VMs torn
  down (historical R12 preserved).
- Runs:
  - slot 1 P1 `r69-s01-p1-r1-c`: `completed`; 64 observed calls, 0.063831
    USD, `public_checks_passed=true`; task `tVDE` approved attempt 1;
  - slot 2 P2 `r69-s02-p2-r1-c`: `failed/blocked`; 112 calls (111 observed,
    1 unknown), 0.119022 USD observed + 0.557056 USD reserved;
    `public_checks_passed=false`; 15 lifecycle intents, 14 settled, 1 pending.

## Slot 2 P2 chain

Plan tasks `tVDE` (room model/seeded rooms/store fields), `tVDI` (half-open
room/stylist exclusivity with legacy empty-room behavior; approved attempt 2
after a test-helper signature compile failure), `tVDM` (idempotency keyed
create; approved attempt 2 after one reviewer REWORK on sub-second timestamp
rounding), and `tVDQ` (API/front-end wiring) were approved or in progress.
At `2026-12-25T00:06:15Z` (log local `00:06:15`) the gateway received
`status=429 type="GoUsageLimitError" message="OpenCode Go usage limit reached
(weekly, resets in 3d)"` for the review call on `intent_1j1amwj7f9sadfv04wcg`
(`claude-haiku-5-5`, `max_tokens=8192`, `tools=4`). The gateway logged the
upstream refusal, denied subsequent attempts `intent_failed`, and the worker
exited with `Bad Gateway: gateway relay: invalid response`; the read-only
launcher reported `attach failed`. The gateway request remained unknown with
its 0.557056 USD reservation, the intent stayed `authorized`, and policy
stopped the campaign on unknown cost, unsettled intent and attach failure. No
execution incident row was written; `open_incidents` snapshot field was 0.

This is a provider quota/availability event combined with fail-closed unknown
accounting after an explicit non-200 upstream refusal; it is not a product
failure. The exact accounting behavior for an explicit HTTP 429 refusal after
reservation (whether it must remain unknown or can be settled deterministically
without usage) is recorded as an open recovery/accounting design gap for the
F2 ADR, not changed during this consolidation inventory.

## Pass criteria verdict

R69 fails: only two of 15 slots executed (1 completed, 1 failed with unknown
cost and pending intent), remaining 13 never started. No signed qualification
score is claimed.
