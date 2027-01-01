# M5 R22 targeted C-only two-domain settlement result

Date: 2026-12-20. Status: executed and formally closed **documentally** under
the frozen R22 policy. The campaign DB still reports `open`; this closure does
not transition the DB or turn R22 into a release result. Release remains
**NO-GO**; no A/B or new trial is required to classify R22. R21/R20/R19 remain
failed/untouched; R18 and all earlier evidence remain preserved.

## Campaign facts

- Campaign `m5-measured-r22`, code candidate `cebfc7a`, owner GO `7876107`,
  package `d7b552b`; root `~/AIorchestrator/m5-measured-r22/20261220T190000Z`.
- Probe before slot 1 passed for both models via `usd_probe_v3.py`:
  DeepSeek `list_cost=1.065e-05`, Haiku `list_cost=3.8e-06`, both `cost=0`,
  `billing_source=go`, sanitized diagnostics in `probe/`.
- Live preflight passed (capacity, configs, order, caps, policy, Podman
  inventory: stopped default + exact stopped R12 preserved). Two transient VMs
  `vibe-m5r22-s01`/`s02` were created and removed; neither remains.
- Calls: `185` total (`184` observed, `1` unknown, `0` expected/reserved
  calls). Observed cost **`0.204372 USD`** (slot 1 `0.097637`, slot 2
  `0.106736`) under the `1.00 USD` global/per-run caps. The single unknown
  call `call-7270fe8efcc9b35c` keeps **`0.108134 USD` reserved** and is not
  attributed an observed cost. Deadline `2026-12-20T18:36:46Z` was not
  reached. DB campaign status remains **`open`**.

## I169/I172 progress

- Slot 1 `r22-s01-p1-r1-c`: **6/6** lifecycle execution-repo intents settled
  completed with **6 bound results**; candidate `d109ea4300aa754faadbe874e32c4002286a43b9`.
- Slot 2 `r22-s02-p2-r1-c`: **21/22** lifecycle intents settled completed with
  **21 bound results**; one lifecycle intent `intent_krn9gc9bxxgddz1qzygg`
  remains authorized/pending. Candidate evaluated:
  `26a51fa1cda96d5fa43846a261b1d458ab8390b0` (partial artifact from the last
  settled lifecycle result).
- `policy-slot2.json` records `admission_passed: true`, `lifecycle_intents:
  22`, `settled_lifecycle_intents: 21`, `bound_lifecycle_results: 21` and
  decision `i169_verified: true`.
- No `settlement_unverified` incident appears. The R18 cross-domain settlement
  regression was overcome in the exercised live path (authorized roots,
  historical verification and durable result binding).

## Final block classification

The final slot-2 failure is precisely:

1. upstream stream copy timeout (`gateway: stream copy failed: context deadline
   exceeded` at `18:03:57`) with the gateway request outcome recorded
   **uncertain** (`storage: gateway request outcome uncertain` /
   `runtimeauthority: m2 uncertain: gateway: upstream request outcome
   uncertain`), leaving one call unknown and its `0.108134 USD` reserved;
2. followed by failed attach (`admission launch: offline launcher: attach
   failed ... config_env=present: exit status 1`) and open incident
   `launch_uncertain` on `intent_krn9gc9bxxgddz1qzygg` (pending);
3. the `podman recovery: unknown container in dedicated domain` message
   appears later during failure preservation (`offline: contained failure
   preservation: recovery inventory`). From these logs it is not proven to be
   the initial cause.

This is a distinct later runtime/gateway attach-preservation defect, not the
R18 historical-result settlement defect. No A/B or new trial is needed to
classify R22.

## Signed evaluation of existing artifacts

Sealed protected evaluator `~/AIorchestrator/m5-protected/runner/run.sh` was
run on candidate archives extracted from the recorded refs; both signed
results are verified with the unchanged protected signer and stored under
`~/AIorchestrator/m5-measured-r22/20261220T190000Z/evaluation/` and
`~/AIorchestrator/m5-protected/results/`:

- **Slot 1 P1 (`failed`, candidate `d109ea43...`)**: **5 fulfilled / 5
  failed**; failures are the same observable `DUPLICATE_INPUT` diagnostic-code
  mismatch family (refusal text `source "left" has 2 rows sharing grouping key
  "REF-000"` lacks the required code). Artifact SHA-256
  `5eb60e193e55a9fe...`, raw SHA-256 `da541089cc8d7ef5...`.
- **Slot 2 P2 (`failed`, partial candidate `26a51fa1...`)**: **9 fulfilled /
  1 failed**; only P2.09 fails (second cancel returns `204`, want refusal),
  while room/stylist conflicts, unknown room, concurrency, idempotency,
  changed-payload rejection and SQLite restart now pass. Artifact SHA-256
  `0c0db94ddaba126c...`, raw SHA-256 `f62cfeddb5f236ca...`.
- Signed files: `r22-s01-p1-r1-c.json(.sig)` and
  `r22-s02-p2-r1-c.json(.sig)` under the protected results store and the R22
  evaluation result copy. These describe available artifacts only: both runs
  are `failed` and P2's candidate is partial; they are not a release score.
  R18 remains untouched and release remains **NO-GO**.
