# M5 R59 targeted C-only P2-P5 result

Date: 2026-12-23 (UTC). Status: **R59 FAIL overall** (P2 completed; P3/P4
failed functionally; P5 stopped by provider HTTP/2 transport error). Campaign
preserved, never resumed; release remains **NO-GO**.

- Campaign `m5-measured-r59-p2p5`, root
  `~/AIorchestrator/m5-measured-r59-p2p5/20261223T120000Z`, candidate
  `a0a544943aaba0fe33778bf0613e73315e415c70`, probes v3 `ok/200/go` both
  models, preflight PASS.
- Accounting: 241 calls, 240 observed, 1 unknown (Claude reviewer reservation
  0.557056 USD), observed cost 0.371869 USD, input/output tokens 4,747,409 /
  280,589. 4 slots reached; all VMs torn down; campaign DB open.
- Slot 1 P2 `r59-s01-p2-r1-c`: **completed**, 3 plan tasks + 1 run-repair
  approved, run-scope `p2-go-test` green, 89 observed calls / 0.170914 USD,
  manifest `6206b63a…a64e8`, delivery `75b619e2…cba93`.
- Slot 2 P3 `r59-s02-p3-r1-c`: `failed/blocked`; task `Make reindex in-place,
  atomic, and report updates` blocked after 2 gate failures because complete
  plan omitted stale `cmd/gote/main_test.go` and `internal/cli/cli_test.go`
  while changing reindex counts/output; no unknown/incidents/pending.
- Slot 3 P4 `r59-s03-p4-r1-c`: `failed/blocked`; task `Wire config:upgrade
  command through the router and app` blocked after 2 gate failures: attempt
  1 help test expected double-dash flags although Go flag prints `-flag`;
  attempt 2 introduced a test import cycle (`pkg/cli/commands` test importing
  `pkg/cli`). Planner now included router/app files; no unknown/incidents/
  pending.
- Slot 4 P5 `r59-s04-p5-r1-c`: `failed`; task 1 attempt 1 was contained
  unknown/retry, attempt 2 passed gates but review returned REWORK (caller
  supplied `PayloadHash` override could reject identical replay). During the
  second reviewer, gateway provider transport failed with HTTP/2
  `stream error: stream ID 11; PROTOCOL_ERROR; received from peer`, read-only
  reviewer attach failed and left 1 unknown call/reservation, 1 pending intent
  and policy stop. No incident row; policy stopped on unknown/pending/attach.
- Fixes in `09f8f13` (gate GREEN, 190 invariants): I196 complete-plan bounded
  contract fallback to staged outline/details; I194 production gateway uses
  HTTP/1.1 (plus existing wall-clock deadline); I195 prompt refinements for
  repository stale-test search, cycle-free tests and real Go flag assertions.
- R60 repeats targeted C-only P2-P5 on `09f8f13`; R59 is preserved and not
  scored as release qualification.
