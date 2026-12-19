# M5 D65 complete A/B/C benchmark protocol (R13 candidate)

Status: prospective R13 protocol prepared for owner review on 2026-12-19.
**No measured run is authorized by this file alone. Release remains NO-GO /
withheld regardless of whether a campaign is later authorized; release
acceptance depends on complete independent D65 results and separate owner
sign-off.** This version schedules the complete 45-slot A/B/C campaign on code
candidate `7df7bb198e14decc65810e33b3888c5d623b2d5f` (D46/D53–D64 acceptance
evidence and I161–I168 included, clean-candidate gate/check-live/dist recorded).
Historical `m5-measured`, `m5-measured-r2`, `m5-measured-r3`,
preparation-aborted `m5-measured-r4`, C-blocked `m5-measured-r5`,
`m5-measured-r6`, preparation-aborted `m5-measured-r7`, blocked
`m5-measured-r8`, `m5-measured-r9`, `m5-measured-r10`, `m5-measured-r11` and
closed/partial `m5-measured-r12` remain closed and immutable. No historical
result, pending slot, unknown reservation, fixture or signed verdict is
replaced, rescored or reused. Recovery live R1 remains a separate 4/4 PASS.

This is the canonical prospective owner protocol for candidate campaign
`m5-measured-r13`; historical protocols remain unchanged.

## Owner decisions to ratify

| Field | Frozen value |
|---|---|
| Consumption metric | Model consumption is monitored in **USD**, independent of account balance or OpenCode allowance. The allowance is recorded separately and is never a substitute for the USD measure. |
| Campaign ceiling | **10.70 USD**, shared by every arm and every run. |
| Per-run ceiling | **3.21 USD** for each run. |
| Campaign identity | New campaign `m5-measured-r13` with new run IDs `r13-s<slot>-<project>-r<repetition>-<arm>`; historical R1–R12 IDs are never reused. |
| Scope | **45 slots**, P1–P5 × three repetitions × arms A/B/C, in the frozen order `tests/benchmark/m5/run-order.csv` SHA-256 `c5df1c8475cdb4e1bcca07a158dd6d1dea152463f9b60feda51524a3238bf800` (45 unique slots: 15 A, 15 B, 15 C; 9 per project; 15 per repetition). |
| Code candidate | Commit `7df7bb198e14decc65810e33b3888c5d623b2d5f` built from a clean checkout; includes D46/D53–D64 acceptance controls I163–I168 and canary oracle, plus I161 rework feedback, I162 1 MiB C stream ceiling, I153–I160 remediation. Previous GOs do not authorize R13; exact R13 protocol/freeze/GO digests are required. Clean gate GREEN, coverage 80.0% (floor 79%), `make check-live` PASS with pinned OpenCode 1.18.34 mock provider, `make dist` six-target checksums recorded. |
| Campaign timeout | **Twelve hours** for the entire campaign, measured by the campaign coordinator. |
| Developer model (Y) | `opencode-go/deepseek-v4.1-flash` |
| Planner model (X) | `opencode-go/claude-haiku-5-5` |
| Reviewer model (R) | `opencode-go/claude-haiku-5-5` |
| Evaluator | Francesco owns and protects the hidden tests, verifies their validity against the criteria, keeps the signed results outside every worker context and independently judges outcomes. Sealed host-side Go test package in `~/AIorchestrator/m5-protected` with pinned Go `1.27.5`; protected manifest/signature re-verified unchanged (`Good "m5-protected" signature for francesco`; all manifest entries OK). |
| Provider / CLI measured | OpenCode CLI `1.18.34`; Podman `6.2.0`; host Go `1.27.5` (darwin/arm64). Host default OpenCode `v2.6.0` is outside the tested matrix and must not be substituted. |
| Model settings | Provider-default treatment unchanged for all non-exposed settings; a material provider-side change is an external confounder and requires a new protocol version and new run IDs. |
| Model pricing basis | Unchanged: Claude Haiku 5.5 at 0.10 USD/M input characters and 0.50 USD/M output characters; other allowlisted models use their per-token schedule. |
| Model output safety cap | Claude Haiku 5.5 and DeepSeek V4.1 Flash capped at 8192 output tokens; other approved models keep existing caps. |
| Provider stream normalization | A/B retain the 2 MiB normalized chat ceiling (I152); C uses the prospective **1 MiB** normalized ceiling (I162; 2 MiB rejected because Claude Haiku 5.5 worst-case per-request reservation `1.081344 USD` exceeds the `1 USD` gateway/storage bound, while 1 MiB yields `0.557056 USD` within it and `3.21 USD` per run). Raw provider stream stays capped at 64 MiB in all arms. |
| Arm C static configs | New per-project static configs for `m5-measured-r13`; only `campaign_id` changes from the R12 static configs. Manifest SHA-256 `2745dbde6589074da3f7cb64864a7bc65ab3da0cb6c174633f818cf28f593c98`, `manifest.sha256` SHA-256 `c5ab8a7fa45c256c547d72a9a615d68fc46a2e1f74b410ae1e218d65193d1921`; per-project hashes in [M5-FREEZE-R13](M5-FREEZE-R13.md). |
| B-arm script | `scripts/m5/arm-b-visible-check.sh` SHA-256 `31c74499aa3586f87db937784d43bd01ff05f2bfcc0d7dcc0efed1327ad9bca3`, unchanged from R6. |
| Corpus / baselines | P1–P5 pinned baselines unchanged from [M5-BASELINE-LOCK](grill/M5-BASELINE-LOCK.md); baseline commits/trees re-verified at freeze preparation. External P1–P5 reference fixes are not benchmark baselines. |
| Recovery injection roster | Unchanged separate completed record: `m5-recovery-r1` M5-R1–M5-R4 4/4 PASS on approved repair/recovery criteria; no new recovery injection is part of R13. |
| Capacity / fixture preservation | [M5-CAPACITY-PLAN-D65](M5-CAPACITY-PLAN-D65.md): preflight >= `80 GiB` free; hard slot floor `48 GiB` (`--min-free-bytes 51539607552`); retained evidence budget <= `31 GiB`; one transient `20 GiB` C-slot VM at a time removed only after its slot; SQLite/system reserve >= `10 GiB`; no improvised cleanup during campaign; controlled stop leaves next slot pending and report preserved. **Current host free space at freeze preparation is 27 GiB, so preflight is BLOCKED (~53 GiB short); even a later GO cannot start until capacity is available without deleting historical evidence.** |

## Cost accounting in USD

1. Every model call, including planner X, developer Y and reviewer R, records a per-call USD cost together with model, arm, run and call ID.
2. The provider response field `usage.opencode.list_cost` is the measured model-consumption USD source. `usage.cost` is the amount charged to balance and is zero under the Go allowance; `usage.opencode.allowance`, `usage.cost` and `billing_source` are recorded separately and never replace `list_cost`.
3. The amount includes retries and failed or aborted runs. A failed run does not erase its observed cost.
4. A missing, malformed or unverifiable cost is recorded as `unknown`, never as zero. An unknown cost remains observable in per-run and campaign totals and fails closed for further budget admission.
5. Costs aggregate at call, run, arm and campaign levels. The campaign total is the sum across all 45 slots.
6. Before any measured run, one non-counted provider USD probe call for each model must demonstrate that `usage.opencode.list_cost` is present and positive when the account uses OpenCode allowance. A missing `list_cost` under `go` or `go-plus` is fail-closed, never zero. If the provider does not expose a reliable per-call USD value, the campaign is blocked. No provider call is made during freeze preparation.
7. A zero monetary consumption is recorded as zero only when the provider explicitly reports `list_cost` zero; otherwise the value is unknown. The 2026-12-15 live probe evidence remains in `docs/en/evidence/M5-USD-PROBE-L.yaml` and does not authorize new traffic.

## Shared campaign controls

The campaign coordinator is shared by all arms:

- It enforces the global **10.70 USD** ceiling across A, B and C, not only C.
- It enforces the **3.21 USD** per-run ceiling before every call.
- It reserves a trusted per-call bound before dispatch and checks observed cost plus outstanding reservations atomically, so concurrent runs and retries cannot overshoot the ceiling.
- It stops new calls when the per-run ceiling, the campaign ceiling, or the campaign deadline is reached.
- The campaign timeout is **twelve hours for the entire campaign**. At the deadline, in-flight work is interrupted or stopped as far as the runtime permits, and every not-yet-completed slot is recorded with an explicit timeout status; no result is invented for an uncompleted slot.
- The fixed order in [run-order.csv](../../tests/benchmark/m5/run-order.csv) is immutable. Slots cannot be reordered or duplicated; a failure, timeout or budget stop remains in the report and the schedule continues only as allowed by the protocol.
- A and B use the external accounting shim with campaign-only gateway/run guard; C uses the durable Vibe lifecycle and gateway accounting. All three write the same measured/unknown cost fields and are subject to the same global coordinator. In arm C, the Phase B configuration field `campaign_id` binds the product gateway to the campaign ledger; a C run is admitted only when the campaign exists and the run has an admitted slot.
- Historical-effect trust is campaign-scoped (I149); each C fixture is fresh from its pinned baseline and never reuses a historical fixture root.
- A reviewer read-only intent for a retry pins the latest candidate's recorded parent baseline (I150); candidate parent verification is never weakened.
- Planner X verification steps are single allowlisted shell-free commands (I151); plan expected files use the portable candidate-path predicate before approval/worker (I153); candidate changes are validated before any intent/effect (I154); the free-disk guard and write-failure accounting rollback remain enforced (I155); confirmed post-termination failure containment preserves raw stdout and settles aborted without opening launch_uncertain (I156, I160); plan acceptance sizes run-level attempt cap from owner per-task allowance (I157); disposable verification containers are removed after durable observation (I159); reworked attempts receive bounded persisted R/X feedback (I161).
- Context manifest, executable task contract, failure-aware/no-progress repair, improvement proposals, immutable configuration snapshot and capability registry controls are pinned hermetically by I163–I168; they do not substitute for independent D65 outcomes.

## Operational driver and runner

The product binary exposes the campaign control plane as `vibe m5`:
`vibe m5 init`, `vibe m5 run --arm A|B|C`, and `vibe m5 report`.
The prospective runner is `scripts/m5/run-measured-r13.py`, with capacity guard
`scripts/m5/disk_guard_d65.py`. It initializes the 45-slot campaign with
`--global-cap 10.70`, `--run-cap 3.21`, `--timeout 12h` and persisted
`--min-free-bytes 51539607552`, verifies the frozen code candidate, clean
binaries, configs, run order, baselines, protected signature/manifest and
capacity thresholds, then executes slots in immutable order. Any capacity,
integrity, teardown or SQLite failure stops the loop before admitting the next
slot, leaves it `pending`, writes the report and preserves all evidence.

## Evaluation, records and limits

- Population, assignments, independent acceptance, timing, intervention accounting, failures, recovery, critical approval and evidence rules remain those of the prior protocols, with arm C evaluated on 15 scheduled runs (150 project criteria) and the **90% functional acceptance threshold** applied to C outcomes; A/B are diagnostic, with no new B-vs-C numeric threshold.
- Each run starts from a fresh isolated copy of the exact baseline commit and tree in its own fixture directory, with the same visible PRD version and initial data.
- Workers never see protected cases, expected answers or evaluator code. A waiver, skip or unobserved result is not fulfilled.
- The report retains all 45 scheduled slots, including failures, timeouts, budget exhaustion, aborts and unknowns. Unknown cost or outcome is never reported as zero or success.
- The final report includes USD consumption per call summary, run, arm and whole campaign, together with version/settings, timings, interventions, failures, unknowns, evidence digests and independently evaluated per-run results.
- This protocol does not change release policy: **release remains NO-GO / withheld** until the complete campaign is independently evaluated and the owner separately records acceptance. Any failed threshold keeps release withheld.

## Ratification and pre-GO checks

Before any measured run, the owner must verify the package in [M5-FREEZE-R13](M5-FREEZE-R13.md) and record a new explicit GO referencing this exact protocol body digest, freeze digest, code commit, clean binaries, configs, run order, evaluator manifest/signature, baselines and capacity plan. Preparation checks recorded on 2026-12-19:

- clean candidate clone `7df7bb1...` clean before/after build; clean-checkout `make check` GREEN; pinned-OpenCode mock-provider `check-live` PASS; `make dist` six targets + checksums;
- P1–P5 baseline commits and trees match [M5-BASELINE-LOCK](grill/M5-BASELINE-LOCK.md), all clean;
- sealed evaluator signature and manifest verify, unchanged from [M5-EVALUATOR-FREEZE](M5-EVALUATOR-FREEZE.md);
- R13 arm C config manifest verifies; only `campaign_id` differs from R12 static configs; budgets `100` requests / `3.21 USD`, `max_attempts` 2, `max_wall_seconds` 43200 and model IDs match;
- run order has 45 unique slots, 15 per arm, 9 per project, 15 per repetition, digest `c5df1c…`;
- capacity preflight is currently **BLOCKED**: free space 27 GiB < required 80 GiB; the owner must make capacity available before execution and re-run the preflight without deleting historical evidence.
- No real provider call was made; a non-counted provider USD probe remains a separate mandatory pre-run check after a future GO and sufficient capacity.

Protocol digest (SHA-256, digest line omitted): 61da0d9f4965bc9139dbbc3d3a91bb2039341e57cd1c8a19c84240fcd53de939
