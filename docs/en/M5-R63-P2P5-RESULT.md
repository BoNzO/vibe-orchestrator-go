# M5 R63 result — targeted C-only P2–P5 after service invariant fix

Date: 2026-12-23. Status: **R63 FAIL (NO PASS)**. Only slot 2 (`P3`) reached
`completed` with run-scope public checks green. Slot 1 (`P2`) failed the
mandatory public PRD check because the candidate seeded `room-a`/`room-b`
while the visible public test requires `room-1`; the developer prompt never
received the public check source appended to the config message. Slot 3 (`P4`)
stopped on one unknown gateway call after an upstream streaming read timed out
at 204 s, leaving the authorization uncertain and one intent pending; the
fail-closed policy stopped the campaign before slot 4 (`P5`). Release remains
**NO-GO / withheld**. R58–R62 and all historical roots/evidence remain
preserved and were never resumed or reused. R63 is preserved untouched.

## Recorded campaign

- Campaign `m5-measured-r63-p2p5`, root
  `~/AIorchestrator/m5-measured-r63-p2p5/20261223T210000Z`, DB status `open`;
  protocol `5f9f1772…c2eb5`, code candidate
  `b733400a93a545f4fad9b446de6b8a425d7fb8d1` (`b733400`), package commit
  `08552be`.
- Fresh R63 probe v3 passed both models (`ok`, HTTP 200, `billing_source=go`);
  live preflight passed (capacity 95.14 GiB free at start ≥ 80 GiB threshold,
  Podman policy preserved historical stopped R12, configs/order/caps/policy/
  binaries verified).
- Accounting: 254 calls, 253 observed, **1 unknown**, 0 expected; observed
  cost **0.317129 USD**, reserved **0.557056 USD** (unknown slot-3 attempt),
  allowance 0.874165 USD; input 4,830,900 tokens, output 302,377 tokens.
  Within campaign cap 4.00 USD and per-run cap 1.00 USD; slot teardown
  succeeded for all three executed slots (historical R12 VM preserved).

## Slot outcomes

| Slot | Project | Run ID | Status | Observed / unknown | Cost USD | Public check |
|---:|---|---|---|---:|---:|---|
| 1 | P2 | `r63-s01-p2-r1-c` | `failed` (blocked after run repair) | 130 / 0 | 0.159442 | `false` (`p2-go-test`: `create = 400 {"error":"unknown room_id"}`) |
| 2 | P3 | `r63-s02-p3-r1-c` | `completed` | 67 / 0 | 0.088387 | `true` |
| 3 | P4 | `r63-s03-p4-r1-c` | `failed` (unknown call policy stop) | 56 / 1 | 0.069300 | `false` (run never verified) |
| 4 | P5 | `r63-s04-p5-r1-c` | not run (preserved pending) | 0 / 0 | 0.000000 | — |

### Slot 1 P2 — public check not visible in the developer prompt

The planner only receives the PRD snapshot (`prd.md`), whose P2 text says
"preconfigured rooms" without naming room identifiers. The renderer appends
the public test source to `config.message` (`Visible public PRD check`), and
the runner verifies that string is present in the config. However the hardened
offline task prompt replaces `cfg.Offline.Invocation.Message` with
`buildOfflineTaskPrompt(...)`, so the appended public check never reaches the
developer or repair attempts. The candidate therefore seeded `room-a` and
`room-b`; every task gate and both reviewers passed, while run-scope
`p2-go-test` failed because the public check posts `room_id:"room-1"` and the
API rejects it as unknown. Repair reviewers correctly reported that the
protected public file was absent and that they could not verify the literal
`room_id`; two repair tasks were approved without a repair, and the run ended
blocked after the attempt budget.

This is a harness regression of the `Visible public PRD check` mechanism, not
a public-test defect. The latent failure became visible only when the model
chose room identifiers other than the test's literal fixture.

### Slot 2 P3 — completed

All planned tasks approved within attempt budget, task and run verification
green (`public_checks_passed=true`), zero unknown, zero incidents, zero
pending intents, clean teardown.

### Slot 3 P4 — upstream stream timeout and fail-closed unknown

At `2026-12-23T21:18:47Z` (local log `22:18:47`) the gateway logged
`stream copy failed: read tcp 172.20.10.7:52092->104.18.10.66:443: read:
operation timed out` on an authorized `claude-haiku-5-5` review call
(intent `intent_h7z0wqyvvmbakhey721g`, authorization `timeout_ms=300000`,
started `21:15:23Z`). No terminal stream marker/usage was received, so the
gateway request stayed `expected` (unknown), the campaign call was recorded
`unknown` with its `0.557056 USD` reservation, the authorization stayed
`uncertain`, and no replay was admitted. The worker exited because later
attempts were denied `intent_failed`; the read-only launcher reported
`attach failed`, the task blocked, and the campaign policy stopped with one
pending intent. Slot 4 was not started. This is an infrastructure/network
stream stall, not a product review failure.

## Pass criteria verdict

R63 fails: only P3 completed; P2 failed public acceptance; P4 carried one
unknown call and pending intent; P5 was not run. The fail-closed handling
preserved the unknown reservation and stopped further spend; no data was
fabricated and no root was resumed.

## Corrective actions

1. Fix the hardened offline developer prompt so the original trusted
   `message` context (including the appended visible public check source) is
   retained alongside the task-scoped instructions; add a regression test and
   invariant.
2. Prepare a new frozen targeted P2–P5 campaign on a new commit/candidate,
   fresh root/VMs, probe/preflight, preserving R63 evidence. No A/B; release
   remains NO-GO until positive targeted proof, final signed 15-slot C-only
   qualification ≥135/150 and all release gates.
