# M5 R17 C-only two-slot I169 validation protocol

Status: prospective R17 protocol prepared for owner review on 2026-12-20.
**No measured run is authorized by this file alone. Release remains NO-GO /
withheld regardless of whether the two-slot validation is later authorized;
release acceptance still requires complete independent D65 evaluation and
separate owner sign-off.** R16 remains closed as a preflight failure with zero
slots and zero `state.db`; R16 IDs, fixtures and the R16 probe are not reused.
R17 is the replacement C-only live check of I169 after replacing ephemeral
`/private/tmp` baselines with a frozen persistent baseline root and after
local no-provider checks pass before a new GO. No A/B campaign is authorized.

## Owner decisions to ratify

| Field | Frozen value |
|---|---|
| Purpose | Live-verify I169 container-retention scoping across two consecutive C slots in fresh per-slot runtime domains on fresh fixtures, now using persistent pinned baselines. Not a functional A/B/C campaign and not a release acceptance result. |
| Campaign identity | New campaign `m5-measured-r17` with new run IDs `r17-s<slot>-<project>-r<repetition>-<arm>`; R16 and all historical R1–R16 IDs, roots, fixtures, probes and results are never reused. |
| Scope | **2 slots, arm C only**, immutable order: slot 1 `P1-R1` P1 repetition 1 position 1 C; slot 2 `P2-R1` P2 repetition 1 position 1 C. No arm A or B slot exists in this campaign. |
| Run order | `tests/benchmark/m5/run-order-r17-c-only.csv` SHA-256 `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407`; runner validates exact two C rows before initialization. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (freshly reconstructed from the pinned public commits; not `/private/tmp`), with exact commits/trees and locked `go.mod`/`go.sum`/`LICENSE` digests from [M5-BASELINE-LOCK](grill/M5-BASELINE-LOCK.md). `scripts/m5/baseline_preflight.py` rejects missing, incomplete, dirty, wrong-path or ephemeral `/tmp` baseline inputs before any output, campaign initialization or provider call; a complete valid pinned baseline passes (I170). |
| Renderer / configs | `scripts/m5/render_arm_c_configs.py` records `baseline_root` in the rendered manifest and validates baseline pins; R17 per-project configs are rendered for `m5-measured-r17` using the persistent root and frozen relay hash `be031bd7…5fb`. |
| Code candidate | Commit `4849345c24efd87acd8e59565997483fda05c869` (`4849345`) built from a clean checkout: includes I169 `92767a3`, R16 stop/cap policy, persistent baseline preflight/renderer and regression tests I170 (`2cab312`), plus the frozen R17 C-only run order. Clean gate GREEN, coverage `79.8%` (floor `79%`), `make check-live` PASS with pinned OpenCode 1.18.34 mock provider, `make dist` six-target checksums and canary oracle 8/8 DETECTED recorded. Previous GOs do not authorize R17; exact R17 protocol/freeze/GO digests are required. |
| Campaign ceiling | **1.00 USD**, shared by both C slots. |
| Per-run ceiling | **1.00 USD** for each C run. `campaign.Start` requires per-run cap <= global cap; static arm C provider budget `100` requests / `3.21 USD` and `max_cost_usd` remain unchanged, but campaign guard enforces effective `1.00 USD` global/per-run ceilings before every call. |
| Provider / models | Unchanged OpenCode CLI `1.18.34`, Podman `6.2.0`, Go `1.27.5`; Y developer `opencode-go/deepseek-v4.1-flash`; X planner and R reviewer `opencode-go/claude-haiku-5-5`; output cap 8192; C normalized ceiling 1 MiB (I162), raw 64 MiB; provider-default treatment and list prices unchanged. |
| Capacity / fixtures | [M5-CAPACITY-PLAN-R17](M5-CAPACITY-PLAN-R17.md): live preflight >= `80 GiB`; hard slot floor `48 GiB` (`--min-free-bytes 51539607552`); retained evidence <= `31 GiB`; one transient `20 GiB` per-slot VM at a time removed after its slot; SQLite/system reserve >= `10 GiB`; fresh fixture roots and fresh VM `vibe-m5r17-s<NN>` per slot; R12 and historical evidence untouched; any capacity/VM/SQLite failure stops before next slot. |
| Deadline | Twelve-hour campaign timeout, measured by the campaign coordinator. |

## Cap and preventive-reservation verification

Pinned per-request worst-case reservations under the frozen C ceilings (320 KiB
request, 1 MiB normalized response, 8192 output tokens): Claude Haiku
`0.557056 USD`, DeepSeek `0.1081344 USD`. R15 C observed maximum reservation
`0.557056 USD`, maximum concurrent reservation `1` per run and maximum observed
slot cost `0.207849 USD`; after that worst R15 slot cost, global cap `1.00 USD`
leaves `0.792151 USD`, covering the Haiku reservation with `0.235095 USD`
margin. Two simultaneous Haiku reservations (`1.114112 USD`) do not fit under
`1.00 USD`; the protocol relies on the observed serialization of C model calls
(maximum one outstanding reservation per run). Runner preflight validates every
model reservation <= both caps and per-run <= global. Reservation/budget
refusal at the cap is a controlled budget stop, never auto-extended or retried.
No R15/R16 cost or reservation is reused.

## Stop/continue rule (mandatory)

After slot 1, the runner records the slot result and evaluates the frozen
policy (`scripts/m5/c_only_policy.py`):

- **Continue to slot 2** only when slot 1 finishes with a product-level outcome
  (`completed`, or a recognized product failure marker such as plan-contract
  rejection or blocked product loop) and has at least one intent settled with
  an observed container effect in slot 1's own runtime domain, with VM teardown
  successful, terminal run status, no unknown cost, no open execution/domain
  incident, no unsettled intent, and no audit/infrastructure/budget stop
  marker. The product result is recorded and never rerun.
- **Stop before slot 2** (leaving slot 2 `pending`, writing the report and
  preserving evidence; no automatic resume without a new owner decision) for:
  historical audit/admission failure (`admission historical effects`,
  `expected or observed container missing`, `container outside current runtime
  domain`, `discovery:`); unknown/missing cost; open incident/quarantine or
  `launch_uncertain`; unsettled intent; gateway/relay/attach failure including
  `Bad Gateway: gateway relay: invalid response` or `gateway: deny` (including
  request/budget denial), VM teardown, capacity, preflight or SQLite failure;
  missing observed slot-1 container (cross-domain precondition absent); or an
  unrecognized failed outcome (fail closed).
- Slot 2 is admitted only after a recorded `continue` decision, always with a
  fresh fixture root, fresh fixture identity and fresh VM; slot 1's VM is
  already disposed. After slot 2 the trial ends regardless of outcome: no
  slot 3 and no A/B follow-up.

I169 is **live-verified only if** slot 2 completes `--plan`, receives owner
approval and passes the historical admission audit in `--run`, evidenced by at
least one execution-repository lifecycle intent (`workspace` ending in
`/run/execution-repo`) for slot 2's run and no historical-audit failure in its
log. If a later planner invalid path, relay 502 or product failure occurs after
that admission, I169 remains live-verified for the cross-domain transition and
the later defect is recorded separately; no A/B campaign starts. If slot 2
fails before historical admission (for example invalid plan output in
`--plan` or an audit failure), I169 is not live-verified and the trial is
recorded as inconclusive/stopped; no A/B starts.

## Operational driver and preflight

The prospective runner is `scripts/m5/run-measured-r17.py`, with baseline
preflight `scripts/m5/baseline_preflight.py`, policy
`scripts/m5/c_only_policy.py`, capacity guard `scripts/m5/disk_guard_d65.py`,
Podman policy `scripts/m5/r14_preflight.py`, arm C config preflight
`scripts/m5/arm_c_preflight.py`, config renderer
`scripts/m5/render_arm_c_configs.py`, and protected helper
`~/AIorchestrator/m5-freeze-inputs/m5-init-authority` (SHA-256
`8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049`). Before
initialization the runner verifies the frozen candidate, binaries, configs,
manifest `baseline_root`, persistent baseline commits/trees/locked files/clean
worktrees, run order, caps, helper, evaluator seal and capacity; it initializes
`m5-measured-r17` with `--global-cap 1.00 --run-cap 1.00 --timeout 12h` and
persisted `--min-free-bytes 51539607552`. It stops before the next slot on
policy stop and leaves that slot pending; an existing campaign DB is never
resumed. Evaluation uses the same sealed protected evaluator as R15/R16;
signed results are stored in the protected store and preservation copies.

## Ratification and pre-GO checks

All local no-provider checks must pass before a new R17 owner GO; no provider
USD probe is made during preparation or before that GO. The owner must review
[M5-FREEZE-R17](M5-FREEZE-R17.md) and record a new explicit GO referencing this
exact protocol body digest, freeze record, candidate commit, clean binaries,
helper, persistent baseline root and lock digests, configs, run order,
evaluator manifest/signature, baselines and capacity plan. Preparation checks
on 2026-12-20:

- P1–P5 freshly cloned into persistent `~/AIorchestrator/m5-baselines-20261220`
  at the exact pinned commits/trees, locked `go.mod`/`go.sum`/`LICENSE`
  digests match and worktrees are clean; all five original baseline suites
  PASS outside `/private/tmp`;
- clean candidate clone `4849345...` clean before/after build;
  clean-checkout `make check` GREEN (coverage `79.8%`);
  pinned-OpenCode mock-provider `check-live` PASS; `make dist` six target
  checksums; canary oracle 8/8 critical mutants DETECTED;
- baseline regression tests pass (missing/incomplete/dirty/wrong-path/ephemeral
  inputs rejected before output/call; valid pinned baseline passes); R17
  renderer and config preflight PASS with persistent `baseline_root` recorded
  in the manifest; order/cap/policy tests pass; no real provider call was made;
- after the new GO, a fresh non-counted provider USD probe for both models
  (new R17 evidence, not R16) and live capacity/Podman/config/baseline/order/
  cap/preflight gates remain mandatory before slot 1; any failure blocks both
  slots.

Protocol digest (SHA-256, digest line omitted): bfe85108dd4cb98c70fee6ad81417b189e721cd63ef12fa7443ec325d86cfef3
