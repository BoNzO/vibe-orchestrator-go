# M5 C-only benchmark protocol

Status: R12 prospective protocol for owner ratification, 2026-12-18. **No measured run is authorized by this file alone.** This R12 version closes R6 prospectively and runs only arm C for the 15 scheduled C slots (P1–P5 × three repetitions), keeping the P1–P5 corpus, 50-criterion rubric, evaluator, models, settings, caps and twelve-hour deadline identical to R3/R5/R6. The historical `m5-measured`, partial `m5-measured-r2`, blocked/partial `m5-measured-r3`, preparation-aborted `m5-measured-r4`, complete-but-C-blocked `m5-measured-r5`, `m5-measured-r6`, preparation-aborted `m5-measured-r7` (zero calls/cost; mis-built relay binary) blocked `m5-measured-r8` (slot 1 completed with 0.178806 USD; slots 2-15 failed preflight on the retained disposable verification container; 0.253105 USD total, never scored) blocked `m5-measured-r9` (slots 1-3 ran; slot 3 upstream timeout produced one unknown call and launch_uncertain; 197 calls, 0.226897 USD measured + 0.108134 USD reserved, 12 pending, never scored) blocked `m5-measured-r10` (slot 1 output-token budget exhaustion produced a deterministic non-zero worker exit then launch_uncertain; slots 2-15 domain-quarantined; 178 calls, 0.225040 USD, never scored) and blocked `m5-measured-r11` (I160 containment left the start runtime effect expected, so recovery fail-closed quarantined the domain after slot 3; 242 calls, 0.276752 USD, never scored) campaigns remain closed and immutable; no result, pending slot or expected reservation from them is replaced. R6 A/B slots were evaluated separately as 30 signed results (A 100/150 and B 111/150 fulfilled criteria) and never count for R12 C scoring.

This is the canonical owner protocol for R12. Historical protocols remain unchanged.

## Owner decisions

| Field | Frozen value |
|---|---|
| Consumption metric | Model consumption is monitored in **USD**, independent of account balance or OpenCode allowance. The allowance is recorded separately and is never a substitute for the USD measure. |
| Campaign ceiling | **10.70 USD** for the 15 C slots. |
| Per-run ceiling | **3.21 USD** for each run. |
| Campaign identity | New campaign `m5-measured-r12` with new run IDs `r12-s<slot>-<project>-r<repetition>-c`; historical R1–R6 IDs are never reused. |
| Scope | **Arm C only**, 15 slots in the frozen C-only order `tests/benchmark/m5/run-order-c-r7.csv` (SHA-256 `3349f88b977d0e8562d35306b7c2922a6efd9fa1bca9c1159e5753f656ff1027`). No A or B slot is scheduled or rerun. |
| Code candidate | Commit `1cc15f4e5928d1e0edd0bd7af58fb95c071d181c` (I153–I156 remediation plus I157 plan-scale attempt cap, I158 shared-root persistent C domain and I159 disposable verification container removal and confirmed non-zero worker-exit containment) built from a clean checkout; previous GOs do not authorize R12; exact R12 protocol/freeze/GO digests are required. |
| Campaign timeout | **Twelve hours** for the entire campaign, measured by the campaign coordinator. |
| Developer model (Y) | `opencode-go/deepseek-v4.1-flash` |
| Planner model (X) | `opencode-go/claude-haiku-5-5` |
| Reviewer model (R) | `opencode-go/claude-haiku-5-5` |
| Evaluator | Francesco owns and protects the hidden tests, verifies their validity against the criteria, keeps the signed results outside every worker context and independently judges outcomes. |
| Provider / CLI measured | OpenCode CLI `1.18.34`; Podman `6.2.0`; host Go `1.27.5` (darwin/arm64). Provider catalogue unchanged from the 2026-12-15 verification. |
| Model settings | Provider-default treatment unchanged for all non-exposed settings; a material provider-side change is an external confounder and requires a new protocol version and new run IDs. |
| Model pricing basis | Unchanged: Claude Haiku 5.5 at 0.10 USD/M input characters and 0.50 USD/M output characters; other allowlisted models use their per-token schedule. |
| Model output safety cap | Claude Haiku 5.5 and DeepSeek V4.1 Flash capped at 8192 output tokens; other approved models keep existing caps. |
| Provider stream normalization | Unchanged: repeated intermediate `usage` with `finish_reason: null` stripped before the normalized 2 MiB ceiling; raw provider stream capped at 64 MiB. |
| Arm C static configs | New per-project static configs for `m5-measured-r12`, manifest SHA-256 `7df6e0843d8fbf5c3f535cf70b71284ddcc04988b234e8508e640b7d92739de0`, `manifest.sha256` SHA-256 `dac0a6a36fb0503c15dee13336d4adf24349a67397f90e4f1f01811cce530cf0`; same PRDs/rubric/models/caps/deadline, campaign identity `m5-measured-r12` and R12 relay digest `4a45a62548681241630422ea9903beb5938f9393aed2e6019f79626e73aaa83d`. |
| Evaluator runtime | Same sealed host-side Go test package in `~/AIorchestrator/m5-protected` with pinned Go `1.27.5`; protected manifest/signature unchanged. |
| Recovery injection roster | Unchanged separate completed record: `m5-recovery-r1` M5-R1–M5-R4 4/4 PASS on approved recovery criteria; no new recovery injection is part of R12. |
| Capacity / fixture preservation | [M5-CAPACITY-PLAN](M5-CAPACITY-PLAN.md): preflight >= `45 GiB` free; hard slot floor `15 GiB` (`--min-free-bytes 16106127360`); retained evidence budget <= `18 GiB`; one persistent `20 GiB` C-domain VM reused across all 15 C slots (not deleted between slots; preserved at campaign end); SQLite/system reserve >= `10 GiB`; no improvised cleanup during campaign; controlled stop leaves the next slot pending and report preserved. |

## Cost accounting in USD

1. Every model call, including planner X, developer Y and reviewer R, records a per-call USD cost together with the model, arm, run and call ID.
2. The provider response field `usage.opencode.list_cost` is the measured model-consumption USD source. `usage.cost` is the amount charged to balance and is zero under the Go allowance; `usage.opencode.allowance`, `usage.cost` and `billing_source` are recorded separately and never replace `list_cost`.
3. The amount includes retries and failed or aborted runs. A failed run does not erase its observed cost.
4. A missing, malformed or unverifiable cost is recorded as `unknown`, never as zero. An unknown cost remains observable in per-run and campaign totals and fails closed for further budget admission.
5. Costs aggregate at call, run, arm and campaign levels. The campaign total is the sum across all 15 C slots.
6. Before any measured run, one non-counted probe call for each model must demonstrate that `usage.opencode.list_cost` is present and positive when the account uses OpenCode allowance. A missing `list_cost` under `go` or `go-plus` is fail-closed, never zero. If the provider does not expose a reliable per-call USD value, the campaign is blocked.
7. A zero monetary consumption is recorded as zero only when the provider explicitly reports `list_cost` zero; otherwise the value is unknown. The 2026-12-15 live probe evidence remains in `docs/en/evidence/M5-USD-PROBE-L.yaml`.

## Shared campaign controls

The campaign coordinator enforces the global **10.70 USD** ceiling across all 15 C slots and the **3.21 USD** per-run ceiling before every call, reserves a trusted per-call bound before dispatch, and checks observed cost plus outstanding reservations atomically. It stops new calls at either ceiling or the twelve-hour deadline. At the deadline, in-flight work is interrupted or stopped as far as the runtime permits, and every not-yet-completed slot is recorded with an explicit timeout status; no result is invented.

The fixed order in [run-order-c-r7.csv](../../tests/benchmark/m5/run-order-c-r7.csv) is immutable. Slots cannot be reordered or duplicated; a failure, timeout or budget stop remains in the report and the schedule continues only as allowed by the protocol.

Arm C uses the durable Vibe lifecycle and gateway accounting and writes the same measured/unknown cost fields; the Phase B configuration `campaign_id` binds the product gateway to the campaign ledger; a C run is admitted only when the campaign exists and the run has an admitted slot.

## Operational driver and persistent runtime domain

The product binary exposes the campaign control plane as `vibe m5`:

- `vibe m5 init --db F --campaign ID --protocol SHA256 --run-order CSV --min-free-bytes 16106127360` creates the campaign with owner caps, twelve-hour deadline and persisted hard slot floor.
- `vibe m5 run --db F --campaign ID --slot N --run-id ID --arm C --phaseb-config CFG` admits one slot in immutable order, runs `--check`, `--plan`, ordinary owner plan approval and `--run` on the same durable run, and records completion/failure.
- `vibe m5 report --db F --campaign ID [--out FILE]` renders the Markdown report.

The runner `scripts/m5/run-measured-r12.py` initializes one persistent dedicated Podman VM (`vibe-m5r12-<stamp>`, `--disk-size 20`) once before slot 1 and reuses it for all 15 C slots. The host campaign fixture root `slots` under the campaign root (the canonical `root` in every C config) is mounted once at guest `/fence`. Within it, each slot has isolated `source`, `control`, `records`, `proofs`, `protected`, `run` and `bin` subdirectories, while `stages` (and `stages/.outputs`) is shared across slots and retained so historical stages/containers remain auditable. Historical containers stay in the single VM across slots; the VM is not stopped/removed between slots and is preserved at campaign end. C slot admission records the canonical shared root and fixture identity in `campaign_authorized_roots` (I149); guest and host path mapping preserve per-run subpaths below the shared root (I158).

## Existing evaluation and record rules

The population, assignments, independent acceptance, timing, intervention accounting, failures, recovery, critical approval and evidence rules remain those of the earlier protocol, with arm C evaluated on its 15 scheduled runs (150 project criteria) and the same **90% functional acceptance threshold** applied to C outcomes. In particular:

- Each C run starts from a fresh isolated copy of the exact baseline commit and tree in its own fixture subdirectory, with the same visible PRD version and initial data.
- A reviewer read-only intent for a retry pins the latest candidate's recorded parent baseline (I150); candidate parent verification is never weakened.
- Planner X verification steps are single allowlisted shell-free commands; prompt and validation forbid shell metacharacters including `=` and flags such as `-count=1`, and invalid plans are refused before execution (I151).
- The measured stream ceilings, raw 64 MiB cap, preventive reservation and unknown-on-unobservable-stream behavior remain in force (I152).
- Plan acceptance validates expected files with the portable candidate-path predicate before approval/worker (I153); candidate changes are validated before any intent/effect and the post-plan wall pause remains database-global (I154); the free-disk guard and write-failure accounting rollback remain enforced (I155); a deterministic post-termination invalid worker stream preserves raw stdout, tears down M2 resources and settles aborted without opening launch_uncertain (I156); plan acceptance sizes the run-level attempt cap from the owner per-task allowance (`max_attempts × tasks`, I157); persistent C-domain shared-root/shared-stages history audits fail closed if a historical container is missing (I158); disposable verification containers are removed after durable observation, with removal failure quarantined, so persistent C preflight/host audit retain only journaled workers (I159). Confirmed terminated non-zero worker exits are contained after independent proof of exited/inactive state, recording the start runtime effect observed and preserving raw stdout; unproven termination remains launch_uncertain (I160).
- The report retains all 15 scheduled slots, including failures, timeouts, budget exhaustion, aborts and unknowns. Unknown cost or unknown outcome is never reported as zero or success.
- The final report includes USD consumption per call summary, run, arm and campaign, together with version/settings, timings, interventions, failures, unknowns, evidence digests and the evaluated per-run results.

## Ratification

Before any measured run, the owner must:

1. record the effective model settings or approved provider-default treatment, runtime image digest, evaluator runtime manifest/signature digest and recovery roster;
2. verify the non-counted provider USD probe;
3. run the campaign-accounting, cap/timeout, attempt-cap and shared-root persistent C-domain test gates and `GOTOOLCHAIN=go1.27.5 make check` from a clean checkout at exact candidate commit `1cc15f4e5928d1e0edd0bd7af58fb95c071d181c`;
4. verify C-only capacity/fixture-preservation thresholds (`>=45 GiB` preflight, `15 GiB` slot floor, `<=18 GiB` retained, clean Podman inventory) before initialization;
5. freeze the final protocol text and record its SHA-256 digest in the signed owner decision.

The digest is computed over this document with the digest line itself omitted. A material change requires a new protocol version and new run IDs; historical criteria are never revised.

## Limits

- This protocol does not by itself demonstrate the full hardened lifecycle, release acceptance or universal safety. The hermetic lifecycle test and the live/release gates remain separate prerequisites.
- Recovery live evidence is 4/4 PASS on recovery criteria only and does not establish the 90% arm C functional acceptance threshold.
- R6 completed 30 A/B slots and 15 failed C slots; A/B were evaluated into 30 signed results (A 100/150, B 111/150 fulfilled), C was not scored, and R6 evidence remains immutable and not reused for R12.
- R7 preparation aborted with zero provider calls/cost: its relay binary was built for the host instead of Linux ARM64, so slots 1-5 failed before planning and the coordinator stopped with slots 6-15 pending; R7 remains closed, preserved and never scored.
- R8 blocked after slot 1 completed: the persistent VM retained a disposable verification container whose unlabeled identity failed guest preflight/host audit on slot 2; I159 removes verification containers after durable observation and fails closed on removal failure. R8 remains closed, preserved and never scored.
- R9 blocked after slot 3: I157-I159 worked across slots, but an upstream gateway stream copy timeout left one unknown call/reservation and a fail-closed launch_uncertain incident; the coordinator left slots 4-15 pending and stopped. R9 remains closed, preserved and never scored.
- R10 blocked after slot 1: configured output-token budget exhaustion made a worker exit non-zero; pre-I160 launcher attach opened launch_uncertain and quarantined slots 2-15. I160 contains only independently confirmed terminated/inactive non-zero worker exits with stdout preserved; unproven termination stays uncertain. R10 remains closed, preserved and never scored.
- R11 blocked after slot 3: the non-zero worker exit was contained but its start runtime effect remained expected, so recovery Pending failed closed with the domain incident; 1cc15f4 records the start effect observed before contained abort settlement. R11 remains closed, preserved and never scored.
- R12 is C-only: it does not rerun or replace historical A/B results; release designation remains separate and withheld until evaluation of complete measurement.
- a9/a10 remain contained; multi-root discovery does not resolve foreign private refs in their shared source.
Protocol digest (SHA-256, digest line omitted): 5505fe1f626873cbd3ac9621c1e1aa4695368b5ff7b606b1f459345a6ac0d95f
