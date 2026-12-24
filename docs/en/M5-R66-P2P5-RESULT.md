# M5 R66 result — targeted C-only P2–P5 all completed

Date: 2026-12-24 (UTC). Status: **R66 PASS (targeted P2–P5)**. All four
targeted arm C slots completed on candidate `532e647` with run-scope public
checks green, zero unknown calls, zero open incidents, zero pending intents,
observed cost within caps and clean teardown. Release remains **NO-GO** pending
the separate final 15-slot C-only qualification with independently signed
evaluation >=135/150 and all release gates. R65 was interrupted before slot
authority/provider spend and its partial root is preserved unresumed; R66 is
preserved and not reused.

## Recorded campaign

- Campaign `m5-measured-r66-p2p5`, root
  `~/AIorchestrator/m5-measured-r66-p2p5/20261224T082000Z`, DB status `open`;
  protocol `77a5295b…a821`, code candidate
  `532e6473dfe7e7d9f427b2dba66701ef735ed8ff` (`532e647`), package commit
  `ebd3ce1`.
- Fresh R66 probe v3 passed both models (`ok`, HTTP 200,
  `billing_source=go`); live preflight passed at 80.09 GiB free (>=80 GiB),
  historical R12 VM preserved, configs/order/caps/policy/binaries verified.
- Accounting: 314 calls, **314 observed, 0 unknown, 0 expected**; observed cost
  **0.537839 USD**, reserved 0, allowance 1.096158 USD; input 6,203,637
  tokens, output 353,953 tokens. Within campaign cap 4.00 USD and per-run cap
  1.00 USD. All four VMs torn down (historical R12 untouched).

## Slot outcomes

| Slot | Project | Run ID | Status | Calls | Cost USD | Public check |
|---:|---|---|---|---:|---:|---|
| 1 | P2 | `r66-s01-p2-r1-c` | `completed` | 62 | 0.107976 | `true` |
| 2 | P3 | `r66-s02-p3-r1-c` | `completed` | 68 | 0.092464 | `true` |
| 3 | P4 | `r66-s03-p4-r1-c` | `completed` | 81 | 0.117194 | `true` |
| 4 | P5 | `r66-s04-p5-r1-c` | `completed` | 103 | 0.220205 | `true` |

- **P2 (slot 1):** two planned tasks approved attempt 1; task gates
  build/test/vet passed; run-scope `p2-go-test` passed; zero incidents/pending.
- **P3 (slot 2):** two tasks approved attempt 1; task and run checks green;
  `public_checks_passed=true`; zero incidents/pending.
- **P4 (slot 3):** three tasks approved attempt 1; task and run checks green;
  `public_checks_passed=true`; zero incidents/pending.
- **P5 (slot 4):** three tasks approved with productive attempts: durable SQL
  reservation repository `tVDE` approved on attempt 2, reservation service
  `tVDI` approved on attempt 2 (serialized critical section + concurrent
  mock-only test per I195 extension), HTTP endpoints `tVDM` approved attempt 1;
  task gates build/test/vet passed; run-scope `p5-go-test` passed;
  `public_checks_passed=true`; zero incidents/pending.

All policy snapshots report `admission_passed=true`, lifecycle intents settled,
clean teardown, `unknown_calls=0`, `open_incidents=0`, `pending_intents=0`,
and `public_checks_passed=true`.

## Pass criteria verdict

R66 targeted P2–P5 pass conditions are satisfied. R64/R65/R63 and earlier
roots remain preserved and were not reused. The next mandatory step under the
R49 standing authorization is the frozen final 15-slot C-only qualification
(P1–P5 ×3) on the same definitive commit `532e647`, independently evaluated
by the signed protected evaluator (threshold 135/150), followed by all
applicable release gates and owner release sign-off. Until then release is
**NO-GO**.
