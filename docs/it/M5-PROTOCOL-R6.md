# Protocollo benchmark M5 A/B/C (IT)

Status: R6 prospective protocol for owner ratification, 2026-12-18. **No measured run is authorized by this file alone.** This R6 version keeps the P1–P5 corpus, rubric, evaluator, models, settings, arm order, caps and twelve-hour deadline identical to R3/R5 and applies only to a new campaign identity after R5 exposed the contained worker-stream failure defect fixed by I156. The historical `m5-measured`, partial `m5-measured-r2`, blocked/partial `m5-measured-r3`, preparation-aborted `m5-measured-r4` and complete-but-C-blocked `m5-measured-r5` campaigns remain closed and immutable; no result, pending slot or expected reservation from them is replaced. R6 replaces R5 prospectively with contained-failure remediation and a corrected runner/campaign identity.

This is the canonical owner protocol. The historical proposal remains in [M5-PROTOCOL-PROPOSAL](grill/M5-PROTOCOL-PROPOSAL.md); where they differ, this file wins.

## Owner decisions

| Field | Frozen value |
|---|---|
| Consumption metric | Model consumption is monitored in **USD**, independent of account balance or OpenCode allowance. The allowance is recorded separately and is never a substitute for the USD measure. |
| Campaign ceiling | **10.70 USD**, shared by every arm and every run. |
| Per-run ceiling | **3.21 USD** for each run. |
| Campaign identity | New campaign `m5-measured-r6` with new run IDs `r6-s<slot>-<project>-r<repetition>-<arm>`; historical R5/R4/R3/R2/R1 IDs are never reused. |
| Code candidate | Commit `a67587962f5b48deb24585057e34f39f857fe9ea` (I153–I155 plus I156 contained post-termination invalid-stream failure with raw stdout preserved, M2 teardown and automatic aborted settlement; R5 remediation) built from a clean checkout; R6 replaces R5 and prior campaigns only prospectively. Previous GOs for `fc43c3c`/`d5f917b`, aborted R4, and R5 do not authorize R6; exact R6 protocol/freeze/GO digests are required. |
| Campaign timeout | **Twelve hours** for the entire campaign, measured by the campaign coordinator (owner amendment 2026-12-17; supersedes one hour prospectively). |
| Developer model (Y) | `opencode-go/deepseek-v4.1-flash` |
| Planner model (X) | `opencode-go/claude-haiku-5-5` |
| Reviewer model (R) | `opencode-go/claude-haiku-5-5` |
| Evaluator | Francesco owns and protects the hidden tests, verifies their validity against the criteria, keeps the signed results outside every worker context and independently judges outcomes. |
| Provider / CLI measured | OpenCode CLI `1.18.34`; Podman `6.2.0`; host Go `1.27.5` (darwin/arm64). The provider catalogue is verified against the installed catalogue on 2026-12-15 for the exact model IDs above. |
| Model settings | No unapproved overrides; provider defaults apply. OpenCode 1.18.34 with a clean config exposes no model override for temperature, reasoning effort, context limit, seed or tool permissions, and dry-run telemetry did not expose separate effective provider values; those fields are frozen as **provider-default, not independently measured**, identically for all arms. A material provider-side change is an external confounder; changing these settings requires a new protocol version and new run IDs (owner amendment 2026-12-17). |
| Model pricing basis | Claude Haiku 5.5 is priced at 0.10 USD per 1,000,000 input characters and 0.50 USD per 1,000,000 output characters; the other approved models use their allowlisted per-token schedule. Local worst-case bounds use request and response byte ceilings as conservative upper bounds on characters. |
| Model output safety cap | Claude Haiku 5.5 and DeepSeek V4.1 Flash are capped at 8192 output tokens by the M5 real-profile policy (owner amendment 2026-12-16); the other approved models keep their existing allowlisted output caps. |
| Provider stream normalization | Chat completion SSE streams strip repeated intermediate `usage` objects with `finish_reason: null` before the response byte ceiling is applied; finish-reason and final usage chunks remain. Raw provider stream bytes are separately capped at 64 MiB. The normalized response byte ceiling remains the conservative character bound. |
| Runtime image | To be measured on the selected fixture host and frozen as an immutable digest before ratification. |
| Arm C static configs | New per-project static configs for `m5-measured-r6`, manifest SHA-256 `ad7429bbeb63d53fbf57803c1f2731e3a8641a61af22a74d2e7b487eeef04952`, `manifest.sha256` SHA-256 `6981d442f06c45536635d68b31b9efebf0a5e398f3651c5e7d22e179e896beb4`; same PRD/rubric/models/caps/deadline and updated campaign identity/relay digest. |
| Evaluator runtime | Sealed host-side Go test package in `~/AIorchestrator/m5-protected`, executed by `runner/run.sh` with pinned Go `1.27.5`; manifest SHA-256 `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` and `m5-protected` Ed25519 signature verified for evaluator Francesco Marconi. No separate OCI evaluator image is required; see [M5-EVALUATOR-FREEZE](M5-EVALUATOR-FREEZE.md) (owner amendment 2026-12-17). |
| B-arm scripts | Exact versioned scripts and allowed workflow must be reviewed and frozen before ratification. |
| Recovery injection roster | Separate completed record: `m5-recovery-r1` M5-R1–M5-R4 4/4 PASS on approved criteria (actual recovery spend 0.00 USD; R2 synthetic/mock cost only); no new recovery injection is part of R6. |
| Capacity / fixture preservation | [M5-CAPACITY-PLAN](M5-CAPACITY-PLAN.md): preflight >= 80 GiB free; hard slot floor 48 GiB checked before VM preparation and admission; retained fixture/cache/log/DB budget <= 31 GiB preserved for the entire campaign; one 20 GiB transient VM per C slot removed only as its own teardown; SQLite/system reserve >= 10 GiB; no improvised cleanup during campaign; controlled stop leaves next slot pending and report preserved. |

## Cost accounting in USD

1. Every model call, including planner X, developer Y and reviewer R, records a per-call USD cost together with the model, arm, run and call ID.
2. The provider response field `usage.opencode.list_cost` is the measured model-consumption USD source. `usage.cost` is the amount charged to balance and is zero under the Go allowance; `usage.opencode.allowance`, `usage.cost` and `billing_source` are recorded separately and never replace `list_cost`.
3. The amount includes retries and failed or aborted runs. A failed run does not erase its observed cost.
4. A missing, malformed or unverifiable cost is recorded as `unknown`, never as zero. An unknown cost remains observable in per-run and campaign totals and fails closed for further budget admission.
5. Costs aggregate at call, run, arm and campaign levels. The campaign total is the sum across A, B and C and across all 45 slots.
6. Before any measured run, one non-counted probe call for each model must demonstrate that `usage.opencode.list_cost` is present and positive when the account uses OpenCode allowance. A missing `list_cost` under `go` or `go-plus` is fail-closed, never zero. If the provider does not expose a reliable per-call USD value, the campaign is blocked.
7. A zero monetary consumption is recorded as zero only when the provider explicitly reports `list_cost` zero; otherwise the value is unknown. The 2026-12-15 live probe evidence is recorded in `docs/en/evidence/M5-USD-PROBE-L.yaml` with sanitized raw responses and hashes.

## Shared campaign controls

The campaign coordinator is shared by all arms:

- It enforces the global **10.70 USD** ceiling across A, B and C, not only C.
- It enforces the **3.21 USD** per-run ceiling before every call.
- It reserves a trusted per-call bound before dispatch and checks observed cost plus outstanding reservations atomically, so parallel runs and retries cannot overshoot the ceiling.
- It stops new calls when the per-run ceiling, the campaign ceiling, or the campaign deadline is reached.
- The campaign timeout is **twelve hours for the entire campaign**. At the deadline, in-flight work is interrupted or stopped as far as the runtime permits, and every not-yet-completed slot is recorded with an explicit timeout status according to the protocol. No result is invented for an uncompleted slot.
- The fixed order in [run-order.csv](../../tests/benchmark/m5/run-order.csv) is immutable. Slots cannot be reordered or duplicated; a failure, timeout or budget stop remains in the report and the schedule continues only as allowed by the protocol.
- A and B use the external accounting shim; C uses the durable Vibe lifecycle and gateway accounting. All three write the same measured/unknown cost fields and are subject to the same global coordinator. In arm C, the Phase B configuration field `campaign_id` binds the product gateway to the campaign ledger; an M5 C run is admitted only when the campaign exists and the run has an admitted slot.

## Operational driver

The product binary exposes the campaign control plane as `vibe m5`:

- `vibe m5 init --db F --campaign ID --protocol SHA256 --run-order CSV --min-free-bytes 51539607552`
  creates the campaign with the owner caps, the twelve-hour deadline and the
  persisted 48 GiB hard slot floor checked at start and before every slot admission.
- `vibe m5 run --db F --campaign ID --slot N --run-id ID -- <arm command>`
  admits one slot in immutable order, runs the arm command with the campaign
  environment, and records completion or failure. `--dry-run` executes the
  command without admitting or mutating the campaign.
- `vibe m5 report --db F --campaign ID [--out FILE]` renders the Markdown
  report with summary, arm, run and per-call tables.

The command environment includes `VIBE_M5_DB`, `VIBE_M5_CAMPAIGN`,
`VIBE_M5_RUN_ID`, `VIBE_M5_SLOT`, `VIBE_M5_ARM` and, for dry runs,
`VIBE_M5_DRY_RUN=1`.

## Existing evaluation and record rules

The population, assignments, independent acceptance, timing, intervention accounting, failures, recovery, critical approval and evidence rules remain those of the proposal, with the owner decisions above replacing the earlier currency and timeout open questions. In particular:

- Five public projects P1–P5, three repetitions, three arms: 45 runs, in the fixed order.
- Each arm starts from a fresh isolated copy of the exact source commit and tree, with the same visible PRD version and initial data and the same model/settings where possible.
- Arm A is direct OpenCode implementation; Arm B is a competent guarded OpenCode diagnostic with frozen scripts; Arm C is the Vibe product lifecycle through `--check`, `--plan`, ordinary owner plan approval and `--run` on the same durable run.
- Francesco owns protected cases and the independent rubric. Workers never see protected cases, expected answers or evaluator code. A waiver, skip or unobserved result is not fulfilled.
- A reviewer read-only intent for a retry pins the latest candidate's recorded parent baseline (I150); candidate parent verification is never weakened.
- Planner X verification steps are single allowlisted shell-free commands; prompt and validation forbid shell metacharacters including `=` and flags such as `-count=1`, and invalid plans are refused before execution (I151).
- The measured A/B stream cap change is an environment change frozen for R3/R4/R5/R6; raw 64 MiB cap, preventive reservation and unknown-on-unobservable-stream behavior remain in force (I152).
- Plan acceptance validates expected files with the portable candidate-path predicate before approval/worker (I153); candidate changes are validated before any intent/effect and the post-plan wall pause remains database-global (I154); the free-disk guard and write-failure accounting rollback remain enforced (I155); a deterministic post-termination invalid worker stream preserves raw stdout, tears down M2 resources and settles aborted without opening launch_uncertain, so subsequent C slots in the same DB proceed (I156).
- The report retains all 45 scheduled slots, including failures, timeouts, budget exhaustion, aborts and unknowns. Unknown cost or unknown outcome is never reported as zero or success.
- The final report includes USD consumption per call summary, run, arm and whole campaign, together with version/settings, timings, interventions, failures, unknowns, evidence digests and the evaluated per-run results.

## Ratification

Before any measured run, the owner must:

1. record the effective model settings or their approved provider-default treatment, runtime image digest, evaluator runtime manifest/signature digest, B-arm scripts, baseline/PRD hashes and recovery roster;
2. verify the non-counted provider USD probe;
3. run the campaign-accounting, cap/timeout and two-slot historical-root test gates and `make check` from a clean checkout at the exact candidate commit `a67587962f5b48deb24585057e34f39f857fe9ea`;
4. verify 45-slot capacity/fixture-preservation thresholds (`>=80 GiB` preflight, `48 GiB` slot floor, `<=31 GiB` retained, clean Podman inventory) before initialization;
5. freeze the final protocol text and record its SHA-256 digest in the signed owner decision.

The digest is computed over this document with the digest line itself omitted. A material change requires a new protocol version and new run IDs; historical criteria are never revised.

## Limits

- This protocol does not by itself demonstrate the full hardened lifecycle, release acceptance or universal safety. The hermetic lifecycle test and the live/release gates remain separate prerequisites.
- Recovery live evidence is 4/4 PASS on recovery criteria only and does not establish the 90% arm C functional acceptance threshold.
- R5 completed 30 A/B slots but all 15 C slots failed (slot 3 invalid event stream opened launch_uncertain; later C slots blocked by execution domain quarantine); R5 evidence is immutable and not scored as R6.
- a9/a10 remain contained; multi-root discovery does not resolve foreign private refs in their shared source.
Protocol digest (SHA-256, digest line omitted): 526c02ace0d34e75873a1896b4a4a4193caf8bfa7798ddd53635a6b1025567b5
