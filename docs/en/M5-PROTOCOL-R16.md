# M5 R16 C-only two-slot I169 validation protocol

Status: prospective R16 protocol prepared for owner review on 2026-12-20.
**No measured run is authorized by this file alone. Release remains NO-GO /
withheld regardless of whether the two-slot validation is later authorized;
release acceptance still requires complete independent D65 evaluation and
separate owner sign-off.** R16 is a targeted C-only live check of I169 after
the R15 outcome was evaluated from existing artifacts (R15 remains closed and
immutable; A/B are never rerun; no R15 fixture or root is reused).

## Owner decisions to ratify

| Field | Frozen value |
|---|---|
| Purpose | Live-verify I169 container-retention scoping across two consecutive C slots in disposable per-slot runtime domains on fresh fixtures. Not a functional A/B/C campaign and not a release acceptance result. |
| Campaign identity | New campaign `m5-measured-r16` with new run IDs `r16-s<slot>-<project>-r<repetition>-<arm>`; historical R1–R15 IDs and roots are never reused. |
| Scope | **2 slots, arm C only**, in immutable order: slot 1 `P1-R1` P1 repetition 1 position 1 C; slot 2 `P2-R1` P2 repetition 1 position 1 C. No arm A or B slot exists in this campaign. |
| Run order | `tests/benchmark/m5/run-order-r16-c-only.csv` SHA-256 `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407`; runner validates exact two C rows before initialization. |
| Code candidate | Commit `a4c29af2495e750de6c7005f24caf59f8e146d9b` (`a4c29af`) built from a clean checkout: includes I169 (`92767a3`) scoped campaign container audit, R15 outcome record, and R16 C-only caps/order/stop policy with tests. Clean gate GREEN, coverage `79.8%` (floor `79%`), `make check-live` PASS with pinned OpenCode 1.18.34 mock provider, `make dist` six-target checksums and canary oracle 8/8 DETECTED recorded. Previous GOs do not authorize R16; exact R16 protocol/freeze/GO digests are required. |
| Campaign ceiling | **1.00 USD**, shared by both C slots. |
| Per-run ceiling | **1.00 USD** for each C run. `campaign.Start` requires per-run cap <= global cap; the static arm C provider budget `100` requests / `3.21 USD` and `max_cost_usd` config remains unchanged, but the campaign guard enforces the effective `1.00 USD` global and per-run ceilings before every call. |
| Provider / model settings | Unchanged OpenCode CLI `1.18.34`, Podman `6.2.0`, Go `1.27.5`; Y developer `opencode-go/deepseek-v4.1-flash`; X planner and R reviewer `opencode-go/claude-haiku-5-5`; output cap 8192; C normalized ceiling 1 MiB (I162), raw 64 MiB; provider-default treatment and model list prices unchanged. |
| Configs / relay | New per-project static configs for `m5-measured-r16` rendered by `scripts/m5/render_arm_c_configs.py` with `relay_hash` derived from the frozen relay binary `be031bd7db32c176fc7e8349a46fd36203d00babf53422cc7bf10c30970fe5fb`; runner validates all P1–P5 configs against the actual relay digest and `campaign_id` before any slot or provider call. |
| Capacity / fixture preservation | [M5-CAPACITY-PLAN-R16](M5-CAPACITY-PLAN-R16.md): live preflight >= `80 GiB`; hard slot floor `48 GiB` (`--min-free-bytes 51539607552`); retained evidence <= `31 GiB`; one transient `20 GiB` per-slot VM at a time removed only after its slot; SQLite/system reserve >= `10 GiB`; fresh fixture roots and fresh VM `vibe-m5r16-s<NN>` per slot; R12 VM and helper are untouched; any capacity/VM/SQLite failure stops before the next slot. |
| Deadline | Twelve-hour campaign timeout, measured by the campaign coordinator. |

## Cap and preventive-reservation verification

The configured arm C models' per-request worst-case reservations under the
frozen C ceilings (320 KiB request, 1 MiB normalized response, 8192 output
tokens) are:

| Model | Pinned per-request reservation |
|---|---:|
| `claude-haiku-5-5` | `0.557056 USD` |
| `deepseek-v4.1-flash` | `0.1081344 USD` |

The R15 C ledger observed 274 calls with maximum reservation `0.557056 USD`,
maximum concurrent reservation `1` per run, and maximum observed slot cost
`0.207849 USD`. At global cap `1.00 USD`, after that worst R15 slot cost
`0.792151 USD` remains, covering the Haiku reservation with `0.235095 USD`
margin. Two simultaneous Haiku reservations (`1.114112 USD`) do not fit under
`1.00 USD`; the protocol therefore relies on the observed serialization of C
model calls (maximum one outstanding reservation per run). The runner
preflight validates that every configured model reservation is <= both caps
and that per-run <= global. `admission`/gateway reservation refusal at the cap
is a controlled budget stop, never auto-extended or retried. No reservation
or cost from R15 is reused.

## Stop/continue rule (mandatory)

After slot 1, the runner records the slot result and evaluates the R16 policy
(`scripts/m5/c_only_policy.py`):

- **Continue to slot 2** only when slot 1 finishes with a product-level outcome
  (`completed`, or a recognized product failure marker such as plan-contract
  rejection/blocked product loop) and has at least one intent settled with an
  observed container effect in slot 1's own runtime domain, with VM teardown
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
- Slot 2 is admitted only after a recorded `continue` decision. It always
  uses a fresh fixture root, fresh fixture identity and fresh VM; slot 1's VM
  is already disposed. After slot 2 the trial ends regardless of outcome:
  there is no slot 3 and no A/B follow-up.

I169 is **live-verified only if** slot 2 completes `--plan`, receives owner
approval and passes the historical admission audit in `--run`, evidenced by
at least one execution-repository lifecycle intent (`workspace` ending in
`/run/execution-repo`) for slot 2's run and no historical-audit failure in
its log. If a later planner invalid path, relay 502 or product failure occurs
after that admission, I169 remains live-verified for the cross-domain
transition and the later defect is recorded separately; no A/B campaign is
started. If slot 2 fails before historical admission (for example invalid
plan output in `--plan` or an audit failure), I169 is not live-verified and
the trial is recorded as inconclusive/stopped; no A/B is started.

## Operational driver and preflight

The prospective runner is `scripts/m5/run-measured-r16.py`, with policy
`scripts/m5/c_only_policy.py`, capacity guard `scripts/m5/disk_guard_d65.py`,
Podman policy `scripts/m5/r14_preflight.py`, arm C config preflight
`scripts/m5/arm_c_preflight.py`, config renderer
`scripts/m5/render_arm_c_configs.py`, and protected helper
`~/AIorchestrator/m5-freeze-inputs/m5-init-authority` (SHA-256
`8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049`). The
runner verifies the frozen code candidate, binaries, configs, run order,
helper, evaluator seal, baselines and capacity before initializing
`m5-measured-r16` with `--global-cap 1.00 --run-cap 1.00 --timeout 12h` and
persisted `--min-free-bytes 51539607552`. It stops the loop before the next
slot on policy stop and leaves that slot pending. Evaluation uses the same
sealed protected evaluator as R15; signed results are stored in the protected
store and preservation copies. Any audit, unknown cost, incident,
integrity/preflight or capacity failure blocks slots and leaves evidence
untouched.

## Ratification and pre-GO checks

Before any measured run, the owner must review [M5-FREEZE-R16](M5-FREEZE-R16.md)
and record a new explicit GO referencing this exact protocol body digest,
freeze record, candidate commit, clean binaries, helper digest, configs, run
order, evaluator manifest/signature, baselines and capacity plan. Preparation
checks recorded on 2026-12-20:

- clean candidate clone `a4c29af...` clean before/after build;
  clean-checkout `make check` GREEN (coverage `79.8%`); pinned-OpenCode
  mock-provider `check-live` PASS; `make dist` six target checksums; canary
  oracle 8/8 critical mutants DETECTED;
- R16 C-only run order has exactly two C slots (P1-R1 then P2-R1) and passes
  the stop/cap policy tests; model reservation bounds `0.557056` and
  `0.1081344 USD` are pinned by Go tests and fit `1.00 USD` caps;
- R16 arm C configs render from the frozen relay binary with manifest and
  preflight PASS; P1–P5 baselines and trees match [M5-BASELINE-LOCK](grill/M5-BASELINE-LOCK.md),
  all clean; evaluator seal/signature unchanged; R12 VM remains stopped and
  untouched;
- no real provider call was made; a non-counted provider USD probe for both
  models after a future GO remains mandatory; any probe/preflight failure
  blocks both slots.

Protocol digest (SHA-256, digest line omitted): 6cc4612873886a93137eb8a1fc64371a92c0da54d2ef56496c451eb89ca98741
