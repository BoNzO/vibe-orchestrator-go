# M5 T19 hermetic 15-slot C-only simulation

Last updated: 2026-12-26. Command/test:
`GOTOOLCHAIN=go1.27.5 go test ./internal/m5sim -run TestHermeticFifteenSlotSimulationAndFaultMatrix -v`
(no provider key, no network outside loopback `httptest` simulated upstream,
no VM/container launch, zero real provider calls, cost only simulated ledger
entries).

## Real components used

- `internal/campaign.Ledger` + SQLite migrations 0023–0028: campaign order,
  admission, roots, execution domains, replica limits, reservations, global
  and per-run caps, unknown handling, deadline, quarantine, snapshot.
- `internal/gateway.Gateway` (`NewDurable`) against a loopback simulated
  provider response: authorization/reservation/observe/unknown and real
  gateway request/authorization state.
- `internal/orchestrator` prompt builders and `internal/contracts` decoders/
  validators (`DecodePlan`, `DecodePlanOutline`, `DecodePlanTaskDetails`,
  `ValidatePlan`, `DecodeReview`, `ValidateReview`) for planning, staged
  fallback, incomplete scope and review approval.
- `internal/recipe` composition for all 15 slots/projects/roles.
- Real SHA-256 artifact digest check and real ledger quarantine consequences.

## Simulated dependencies (explicit)

- Provider upstream: local `httptest` JSON/SSE server returning scripted
  usage or failure; no real OpenCode Go call.
- Developer/reviewer runtime, Podman guest loop, relay/VM lifecycle, attach
  and delivery transport: simulated deterministic dependency/state, with
  failures mapped onto real ledger/quarantine/gateway consequences. Attach
  active/terminated, inventory incoherence and relay/VM cleanup behavior are
  also pinned by existing real hermetic recovery tests mapped in
  `docs/en/M5-FAULT-INJECTION.md`; T19 does not re-run Podman.

## Nominal result

- 15/15 C-only slots admitted, executed, approved, reviewed APPROVE, delivered
  and completed; 3/5th slots exercised staged planner fallback (`P5` at slots
  5, 10, 15).
- 15 physical executions, 15 calls, 0 unknown, 0 expected, 0 quarantine,
  0 open incidents, simulated cost 0.75 USD under 5.00 global / 1.00 per-run.
- DB counts/cost/executions match the summary; manifest deterministic;
  verdict `SIMULATION_GO` (simulation only, not release GO).

## Fault scenarios (each in its own DB/campaign so a stop cannot mask later ones)

| Scenario | Expected | Result |
|---|---|---|
| `planner_oversized_staged` | staged outline+details merge passes normal plan validation | PASS |
| `incomplete_scope_and_rework_exhausted` | missing expected_files rejected; red gate rework consumes 2 productive attempts then blocks | PASS |
| `positive_review_repair_binding_delivery` | review approve, run-scope repair, candidate/output digest binding, delivery | PASS |
| `stream_reset_timeout_attach_restart` | mid-stream reset stays unknown with reservation, revoke uncertain, coordinator restart preserved, no replay/extra send, no completion | PASS |
| `cross_domain_relay_history_vm` | distinct slot roots, altered artifact detected, leftover relay/VM quarantines domain and blocks admission | PASS |
| `cap_concurrency_disk_rollback` | disk preflight refused, concurrent near-cap 2/8 succeed, observe write failure rolls back preserving reservation, near-cap enforced | PASS |
| `eligible_and_unauthorized_replicas` | one bounded replica allowed; active/proof-incomplete/second rejected; replica reservation global cap; unknown blocks completion | PASS |
| `manifest_verdict_coherent` | deterministic manifest and simulation verdict | PASS |

## Limits

- Simulated provider/runtime/VM/guest loop are not live evidence; T20 live
  diagnostic remains suspended and requires separate owner GO.
- T19 verdict is not a release qualification (release still requires fresh
  signed C-only >=135/150 and all gates).
