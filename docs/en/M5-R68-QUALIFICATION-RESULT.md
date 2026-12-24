# M5 R68 final C-only 15-slot qualification result — stopped at slot 4

Date: 2026-12-24/25 (UTC). Status: **R68 FAIL / stopped closed, not a release
qualification**. Slots 1 (P1) and 3 (P3) completed with public checks green;
slot 2 (P2) failed product gates after two attempts; slot 4 (P4) failed with
one unknown provider call, one open `launch_uncertain` incident and one pending
intent after an upstream transport `connection reset by peer`. Policy stopped
the campaign; slots 5–15 were never started and are preserved pending. Release
remains **NO-GO**. R68 is preserved and never resumed/reused.

## Campaign facts

- Campaign `m5-measured-r68-qualification`, root
  `~/AIorchestrator/m5-measured-r68-qualification/20261224T205000Z`, DB
  status `open`; code candidate `4c4367d7ecab5855be0d84a9ea3a695984729659`
  (`4c4367d`), freeze commit `53970a5`; probe v3 both models `ok/200/go`;
  live preflight PASS.
- Accounting: **289 calls: 288 observed, 1 unknown**; observed cost
  **0.325264 USD**, reserved **0.108134 USD** (unknown call), allowance
  1.511098 USD; within 10.70 USD global / 1.00 per-run caps; all four executed
  VMs torn down (historical R12 preserved).
- Runs:
  - slot 1 P1 `r68-s01-p1-r1-c`: `completed`; 90 calls, 0.107463 USD,
    `public_checks_passed=true`; task `tVC0wMQ` approved attempt 1;
  - slot 2 P2 `r68-s02-p2-r1-c`: `failed` (blocked after 2 gate failures);
    66 calls, 0.078856 USD, `public_checks_passed=false`, zero unknown/incident;
  - slot 3 P3 `r68-s03-p3-r1-c`: `completed`; 103 calls, 0.110898 USD,
    `public_checks_passed=true` (task tVDI attempt 1 gate fixture called
    unknown `gote search`; attempt 2 approved);
  - slot 4 P4 `r68-s04-p4-r1-c`: `failed`; 30 calls (29 observed + 1 unknown,
    0.028047 + 0.108134 reserved), 1 open incident, 1 pending intent.

## Slot 2 P2 product failure

Task `tVDE` (`Add room catalog, required room field on bookings, and room
exclusivity to both stores with restart persistence`) was blocked after two
productive attempts. Both attempts changed the booking store so missing/empty
`room_id` was rejected (`{"error":"could not create booking"}` 500) while
existing `internal/api/handlers_test.go` fixtures (outside the task's
expected_files and unchanged) still omit `room_id`; `go test ./...` failed
`TestCreateBooking_HappyPath` and `TestCreateBooking_ConflictOnDoubleBooking`
on both attempts. The plan split room enforcement into an earlier store task
before the API task that updates callers, violating task-local full-repo-green
compatibility. No reviewer stage was reached; no unknown/incident.

## Slot 4 infrastructure failure

At `2026-12-24T23:03:41` local log the gateway logged
`upstream transport unavailable: Post "https://opencode.ai/inference/go/openai/v1/chat/completions": read tcp 172.20.10.7:64768->104.18.11.66:443: read: connection reset by peer`.
No response headers/usage were received; the request stayed expected/unknown,
the campaign call was recorded unknown with its 0.108134 USD reservation, the
authorization uncertain, replay refused, the worker errored with
`Bad Gateway: gateway relay: invalid response`, and the launcher/worker failed
with an open `launch_uncertain` incident and one pending intent. This is an
upstream network/transport reset, not a product failure; fail-closed
accounting preserved it.

## Pass criteria verdict

R68 fails: only four of 15 slots executed (2 completed, 1 product-failed, 1
infrastructure-failed with unknown/incident/pending), remaining 11 never
started. No signed qualification score is claimed.

## Corrective actions

1. Strengthen planner/developer compatibility prompts with the concrete
   shared-store/caller rule: an earlier store task must preserve legacy inputs
   used by existing callers/tests outside its expected_files (e.g. accept
   omitted room_id until the API task updates fixtures) or include those
   caller/test files in the same task; never split strict validation ahead of
   caller updates.
2. After the prompt fix, run a fresh final 15-slot C-only qualification on the
   new definitive commit with fresh root/VMs/probe/preflight; if all 15 slots
   complete, run independent signed protected evaluation (>=135/150) and all
   release gates.
