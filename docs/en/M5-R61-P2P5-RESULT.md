# M5 R61 targeted C-only P2-P5 result

Date: 2026-12-23 (UTC). Status: **R61 FAIL overall** (P2, P3, P4 completed with
public checks green and zero unknown/incidents/pending; P5 blocked only by the
1.00 USD campaign reservation cap). Campaign preserved, never resumed; release
**NO-GO**.

- Campaign `m5-measured-r61-p2p5`, root
  `~/AIorchestrator/m5-measured-r61-p2p5/20261223T160000Z`, candidate
  `bf6bf1438b7fbcca384ac97b4a0afe771327b161`; probes v3 ok both models;
  preflight PASS; VMs cleaned; DB open.
- Accounting 418 calls, all 418 observed, 0 unknown, 0.459377 USD, input/output
  7,563,688/395,034; zero pending intents; zero incidents.
- Slot 1 P2 `r61-s01-p2-r1-c`: **completed**, 160 calls / 0.182271 USD,
  run-scope p2-go-test green; imports/plan fixes worked.
- Slot 2 P3 `r61-s02-p3-r1-c`: **completed**, 66 calls / 0.062614 USD,
  run-scope p3-go-test green; bounded staged planning and CLI tests worked.
- Slot 3 P4 `r61-s03-p4-r1-c`: **completed**, 110 calls / 0.110000? report
  0.095932 USD, run-scope p4-go-test green.
- Slot 4 P5 `r61-s04-p5-r1-c`: `failed/blocked`; task 1 approved, task 2
  gates passed and review requested; reviewer call was denied because campaign
  budget reservation 0.557056 exceeded remaining 1.00 cap after 0.459377
  observed (campaign reserve denied: budget exhausted), read-only review
  returned 502/attach failed and task blocked. No unknown, no incident, no
  pending intent. This is a campaign-cap configuration failure, not a product
  or candidate defect.
- R62 runs only P5-R1-C on the same candidate `bf6bf14` with campaign/per-run
  cap 1.00 so P2-P4 R61 completed plus P5 R62 can establish the targeted
  P2-P5 proof; no code/candidate change. Then final 15-slot qualification only
  after positive targeted proof.
