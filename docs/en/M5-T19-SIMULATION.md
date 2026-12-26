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

## A03 — Credibility hardening and negative controls

- Slot plans/reviews are derived from productive `contracts` decoders and
  validators; prompts use the productive `orchestrator.Build*Project` builders
  with the embedded recipe library (P1–P5 marker isolation checked per slot).
- Settlement cost is read from the specific observed call (fixing a
  simulation-only bug that returned cumulative campaign cost) and compared to
  the bound call cost before delivery.
- Audio: nominal run exercises one deterministic rework slot (slot 2) and one
  run-scope repair slot (slot 4); delivery requires matching candidate/output
  digests, APPROVE review and applied recipe.
- Eight negative controls pass: missing candidate blocks delivery, altered
  binding rejected, REWORK review not approval, failed verification blocks
  delivery, unknown cost blocks completion (real ledger), unresolved incident
  keeps admission blocked (real ledger), wrong project recipe detected, and an
  incomplete/failed slot yields `SIMULATION_NO_GO`.
- Fidelity is explicitly declared:
  `SIMULATED_EXTERNAL_DEPENDENCIES_PARTIAL_ORCHESTRATOR`. The scheduler,
  guest/Podman/VM lifecycle, rework counter and run-scope repair sequence are
  not a full real orchestrator Loop execution; they are deterministic
  simulation state. `SIMULATION_GO` is simulation-level only and is not T20/T21
  or release evidence.

## A09 — Final credibility corrections

Four residual issues reported for the previous version were verified and fixed:

1. **Run-scope repair:** no `runScopeRepairs = 1` assignment. `runScopeVerification`
   writes candidate-v1, records initial failed verification, repair request,
   repair execution, new repaired candidate and repair output with distinct
   digests, re-verifies, writes an observable event log and returns repair count
   only from completed events. Missing/failed repair yields PASS=false and
   negative controls `negative_repair_failed`/`negative_repair_missing` pass.
2. **Candidate/output binding:** candidate JSON, output text and evidence are
   distinct files with distinct SHA-256 digests. The execution intent is settled,
   `storage.BindExecutionResult` and `CompleteVerifiedExecutionResult` bind the
   verified result; `verifyDeliveryBinding` independently re-hashes files,
   checks result/artifact digests, candidate≠output and productive
   `orchestrator.VerifyDeliveryApplicability`; a delivery manifest with digest
   is written. Negative controls cover missing/altered candidate, missing/altered
   output and non-matching binding.
3. **Approval:** `PlanApproved` derives from productive `contracts.ValidatePlan`
   plus an observable simulated-owner plan/approval artifact; review approval
   uses productive `orchestrator.CanApproveTask`; negative plan decision and
   approval without requirement evidence fail (`negative_plan_decision_rejected`,
   `negative_approval_without_evidence`, `negative_review_rework`).
4. **Lifecycle/ledger coherence:** `CompleteRun` receives `RunCompleted` only
   when plan approval, review approval, run-scope verification, recipe
   application and artifact/result binding all succeed; otherwise the ledger run
   is recorded `RunFailed` and slot status `failed_delivery` (negative control
   `negative_failed_delivery_not_completed`). Unknown/incident paths keep
   reservation/quarantine blocks (`negative_unknown_cost_completion`,
   `negative_unresolved_incident`).
5. **Quota:** `quota_headroom_admission_and_replica` exercises real
   `gateway.EvaluateQuota` (available/insufficient/429 probe error),
   `HeadroomOK`, campaign policy evidence, admission blocked
   without/insufficient/stale evidence, subsequent slot blocked when stale and
   replica admission blocked stale then allowed after refresh.

Updated result: 15/15 slots completed, 16 negative controls passed, 9 positive/
fault scenarios + 16 negative controls = 25 fault-map entries, cost 0.75 USD
(0.05 per observed slot call), zero provider calls. Fidelity remains
`SIMULATED_EXTERNAL_DEPENDENCIES_PARTIAL_ORCHESTRATOR`: external provider/VM/
runtime/transport and scheduler state transitions are simulated; properties
that rely on simulated scheduler/VM behavior remain SIMULATED_ONLY and are
excluded from live verification claims. `SIMULATION_GO` is still simulation-only.
