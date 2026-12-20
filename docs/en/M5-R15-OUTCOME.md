# M5 R15 outcome, failure classification and C-only remediation

Date: 2026-12-20. Status: `m5-measured-r15` is **closed for measurement
purposes** as a C-failed campaign; all 45 signed slot results are preserved and
the historical artifacts/DB/VM remain untouched. Release remains **NO-GO**
pending independent D65 evaluation and separate owner sign-off.

## Campaign facts (read from existing artifacts, not rerun)

- Root: `~/AIorchestrator/m5-measured-r15/20261219T132623Z`
- Protocol body SHA-256: `3612f21d8bcd622c1b72a4ac682c9da28834ea753e44482b2da8948552297e7c`
- Frozen code candidate: `47b17db7a4785d16b68720d09f1944be47de5312` (`47b17db`)
- Slots: 45 terminal — A `15/15` completed; B `14/15` completed and slot 36
  failed (`gateway: deny request_cap`, 100-call per-run cap reached); C `15/15`
  failed.
- Calls: `1084` observed, `0` expected, `0` unknown, `0` reserved; observed cost
  `1.386321 USD` (A `0.500827`, B `0.583756`, C `0.301738`) under the
  `10.70 USD` campaign cap. Per-slot ledger stopped at the report deadline
  state; the campaign DB was not mutated and still says `open` because the
  loop ended without a status transition. No runner process remains.
- Frozen runner/preflight/relay fix from `47b17db` executed all slots; R15's
  config preflight passed and no R14-style relay digest mismatch recurred.

## Independent signed evaluation (existing R15 artifacts only)

The sealed protected evaluator (`~/AIorchestrator/m5-protected/runner/run.sh`)
evaluated 45 existing slot workspaces/candidates into
`evaluation/artifacts`, `evaluation/raw` and 45 signed JSON results in
`evaluation/results/` and `~/AIorchestrator/m5-protected/results/r15-*`
(45 `.json` + 45 `.json.sig`). A and B were not rerun.

| Arm | Runs | Evaluation status | Fulfilled criteria | Notes |
|---|---:|---|---:|---|
| A | 15 | 15 completed | 76 / 150 | workspace artifacts |
| B | 15 | 14 completed, 1 failed | 106 / 150 | slot 36 failed B |
| C | 15 | 15 failed | 46 / 150 | 14 evaluated baseline fallback + 1 candidate; **C is failed and not a C score** |

The C `46/150` figure comes from the evaluator's baseline fallback when no
candidate artifact existed (14 slots); only slot 3 produced a candidate
(`b19461946bf2c5cf0c24d3f7e8dabc9f957dd58c`). It is recorded for completeness
only and must not be reported as arm C achieving `46/150`.

## Classification of the 15 C failures

| Cause | Slots | Count | Evidence / diagnosis |
|---|---|---:|---|
| Historical container audit across disposable per-slot VMs | 5, 7, 12, 18, 20, 26, 28, 33, 34, 39, 41, 43 | 12 | `lifecycle --run` failed after shared plan approval: `phaseb: guest authority session: exit status 1: admission historical effects: offline remote journal audit_idle: runtimeauthority: guest is not authorized: discovery: expected or observed container missing`. Slot 3's VM was disposed after its slot, but its settled intents' observed container effects remained in the shared campaign journal; the next fresh per-slot VM could not see them. First reproducible blocker, fixed by I169. |
| Planner output rejected by plan contract | 14, 22 | 2 | `lifecycle --plan` failed: `DAG rejected: orchestrator: task T1 has unsafe expected_files[0] "internal/database/migrations/<timestamp>_reservations.up.sql": unsupported candidate path`. Model produced a placeholder path; I153 plan validation refused before worker. No worker intent was created. |
| Review read-only attach/gateway failure | 3 | 1 | After 4 iterations and 4 manifests, a `review` read-only launch failed: `read-only launcher: attach failed` with OpenCode `APIError 502 Bad Gateway: gateway relay: invalid response` (`config_env=present`), followed by `gateway: deny intent_failed` 403; run ended `blocked`, task blocked, one task pending. Distinct runtime/relay failure; not the cross-domain audit blocker fixed here. |

## First reproduced blocker and fix

- Failing regression test first: `TestCampaignPerSlotRuntimeDomainAuditsOwnHistoryOnly`
  failed with `second slot admission audit after fresh VM: discovery: expected
  or observed container missing` before the fix.
- Behavioural fix commit `92767a3`: discovery container-retention checks are
  scoped to the current canonical runtime domain root supplied by the host
  audit (`hostAuditJournal.RuntimeDomainRoot`); historical checkpoints,
  stages, outputs and results from other registered campaign roots remain
  audited via `campaign_authorized_roots`, while containers from a disposed
  domain are not expected in a fresh VM. A retained container belonging to a
  foreign-domain intent is rejected, and missing containers inside the current
  domain still fail closed (`TestCampaignSharedRootSharedStagesSecondSlotAuditsHistory`).
- Invariant I169 added in EN/IT; `docs/en/PROJECT-CONTRACT.md` /
  `docs/it/PROJECT-CONTRACT.md` invariant count updated; clean
  `GOTOOLCHAIN=go1.27.5 make check` GREEN (coverage `79.8%`, floor `79%`).

## Next C-only prospective verification (not authorized to start)

No new campaign starts without a fresh owner GO. Per the owner decision, the
next validation is **arm C only**, on **fresh fixtures** in a new campaign
DB/root (no reuse of R15 fixtures or campaign roots, no new A/B campaign):

- Fresh per-slot fixture root and fresh slot VM; separate campaign DB.
- Arm C only, exactly two consecutive slots (`P1-R1-C` then `P2-R1-C`) in the
  prospective R16 order; stop immediately before slot 2 on historical audit,
  unknown cost, incident/quarantine, budget denial or infrastructure failure.
  A product-level failure of slot 1 is recorded and continues to slot 2 when a
  settled slot-1 intent observed a container in its own domain.
- I169 is live-verified only if slot 2 passes the historical admission audit
  and reaches the execution-repository lifecycle; a later invalid planner
  path, relay 502 or product failure is recorded as a distinct defect without
  starting A/B.
- Explicit caps fixed prospectively: campaign `1.00 USD` and per-run
  `1.00 USD` (the static arm C provider budget `3.21 USD` remains unchanged
  and does not increase the global cap). Model reservations are pinned:
  Haiku `0.557056 USD`, DeepSeek `0.1081344 USD`, within `1.00 USD` with the
  observed one-outstanding-call serialization.
- Prospective package: [M5-PROTOCOL-R16](M5-PROTOCOL-R16.md) and
  [M5-FREEZE-R16](M5-FREEZE-R16.md); a separate owner GO is still required.
- The R15 cross-domain fix is validated only by the new C run/gate; R15
  evidence is never overwritten or reused.

Release checkboxes remain unticked; independent D65 evaluation and separate
owner sign-off are still required.
