# M5 R18 short C-only two-slot validation protocol (R17/I171 remediation)

Status: prospective R18 protocol prepared for owner review on 2026-12-20.
**No measured run is authorized by this file alone. Release remains NO-GO /
withheld regardless of whether this short validation is later authorized;
release acceptance still requires complete independent D65 evaluation and
separate owner sign-off.** R17 is preserved as stopped at slot 1 with slot 2
pending and zero release effect; R16 remains a preflight failure with zero
slots. R18 is a new short C-only trial on the demonstrated permission/stream
fix and explicit-cause policy; R16/R17 IDs, roots, fixtures, verdicts and
probes are never reused, and no A/B campaign is authorized.

## Owner decisions to ratify

| Field | Frozen value |
|---|---|
| Purpose | Verify the demonstrated R17 worker stream fix live (frozen CLI, config, launcher and policy) and live-verify I169 across two consecutive C slots on fresh fixtures. Not a functional A/B/C campaign and not a release acceptance result. |
| Campaign identity | New campaign `m5-measured-r18` with new run IDs `r18-s<slot>-<project>-r<repetition>-<arm>`; all historical R1–R17 IDs, roots, fixtures, probes and results are never reused. |
| Scope | **2 slots, arm C only**, immutable order: slot 1 `P1-R1` P1 repetition 1 position 1 C; slot 2 `P2-R1` P2 repetition 1 position 1 C. No A/B slot exists in this campaign. |
| Run order | `tests/benchmark/m5/run-order-r18-c-only.csv` SHA-256 `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407`; runner validates exact two C rows. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170; not `/private/tmp`), exact pinned commits/trees/locked digests from [M5-BASELINE-LOCK](grill/M5-BASELINE-LOCK.md); missing/incomplete/dirty/wrong-path/ephemeral baselines fail closed before campaign initialization or provider call. |
| Code candidate | Commit `9bf06567be10b4081f0ede33f1e3d174162a5271` (`9bf0656`) built from a clean checkout: includes I171 worker permission explicit-deny fix (no non-interactive auto-reject exit 0 with last step tool-calls), precise invalid-stream cause/diagnostic reporting, explicit-cause policy v2, and the real R17 stream hermetic regression; inherited I169/I170 and R16/R17 C-only policy/runner baseline. Clean gate GREEN, coverage `79.8%`, `make check-live` PASS with the frozen OpenCode 1.18.34 mock provider (including permission ask/deny reproduction), `make dist` six-target checksums and canary oracle 8/8 DETECTED recorded. Previous GOs do not authorize R18; exact R18 protocol/freeze/GO digests are required. |
| Campaign ceiling | **1.00 USD**, shared by both C slots. |
| Per-run ceiling | **1.00 USD** for each C run; `campaign.Start` requires per-run <= global; static arm C provider budget `100` requests / `3.21 USD` remains unchanged but campaign guard enforces effective `1.00 USD` global/per-run ceilings. |
| Deadline | **2 hours** (short campaign; less than the twelve-hour historical full-campaign deadline) measured by the campaign coordinator. |
| Provider / models | Frozen OpenCode CLI `1.18.34`, Podman `6.2.0`, Go `1.27.5`; Y developer `opencode-go/deepseek-v4.1-flash`; X planner and R reviewer `opencode-go/claude-haiku-5-5`; output cap 8192; C normalized ceiling 1 MiB (I162), raw 64 MiB; unchanged pricing. |
| Configs / relay | New R18 configs rendered with campaign `m5-measured-r18`, protocol version `M5-R18`, persistent `baseline_root`, relay hash `be031bd7db32c176fc7e8349a46fd36203d00babf53422cc7bf10c30970fe5fb`; runner validates all configs and manifest baseline pins before any slot/provider call. |
| Capacity / fixtures | [M5-CAPACITY-PLAN-R18](M5-CAPACITY-PLAN-R18.md): live preflight >= `80 GiB`; slot floor `48 GiB`; retained <= `31 GiB`; one transient `20 GiB` VM at a time; SQLite/system reserve >= `10 GiB`; fresh fixture roots and per-slot VMs `vibe-m5r18-s<NN>`; R12 and historical evidence untouched. |

## Demonstrated defect and fix (I171)

R17 slot 1 reproduced the frozen OpenCode CLI defect with a simulated
provider: the production worker permission config left the built-in
`external_directory` / `doom_loop` rules at `ask`; in non-interactive
`opencode run` an `ask` permission is auto-rejected, and the CLI treats the
rejected tool call as a loop break, exiting 0 with last `step_finish` reason
`tool-calls` and a mid-loop incomplete stream. R18 uses the fixed worker
config that explicitly denies `external_directory` and `doom_loop`, so a
rejected call is a normal tool error and the CLI continues to terminal
`stop`. The launcher still rejects an exit-0 stream whose last step is not
`stop`, preserves the exact raw diagnostic stdout, and reports the precise
cause (`exit 0 with last step tool-calls`, parser terminal/malformed detail
and bounded stderr); policy v2 uses the inner cause, never the
`guest authority session` wrapper alone.

## Cap and preventive-reservation verification

Pinned per-request worst-case reservations: Claude Haiku `0.557056 USD`,
DeepSeek `0.1081344 USD`; R15 C observed maximum single reservation
`0.557056 USD`, max concurrent reservation `1`, max observed slot cost
`0.207849 USD`; after that worst cost, global cap `1.00 USD` leaves
`0.792151 USD`, covering the Haiku reservation with `0.235095 USD` margin.
Two simultaneous Haiku reservations (`1.114112 USD`) do not fit; the C model
calls are serialized in the observed trajectory (one outstanding reservation
per run). Runner preflight validates model reservations <= global and per-run
caps. Reservation/budget denial is a controlled stop, never auto-extended or
retried.

## Stop/continue policy v2

Policy `scripts/m5/c_only_policy_v2.py` is the frozen R18 decision rule:

- **Continue to slot 2** only after a product-level outcome or a contained
  stream failure (explicit `exit 0 with last step tool-calls` / `offline
  launcher: invalid event stream`) from slot 1 with at least one settled
  intent observing a container in slot 1's own domain, VM teardown success,
  terminal status, no unknown cost, no open incident, no unsettled intent,
  and no actual historical-audit/infrastructure/budget stop cause.
- **Stop before slot 2**, leaving it pending and never auto-resuming, for:
  historical audit failure (`admission historical effects`, missing container,
  domain mismatch), unknown/missing cost, open incident/quarantine or
  `launch_uncertain`, unsettled intent, gateway/relay/attach failure
  (`Bad Gateway: gateway relay: invalid response`, `offline launcher: attach
  failed`, `gateway: deny`/budget denial), VM teardown, capacity, preflight or
  SQLite failure, missing slot-1 observed container, or any unrecognized
  failed outcome (fail closed). The transport wrapper string `guest authority
  session` is not, by itself, a diagnosis or stop cause.
- Slot 2 always uses fresh fixture/root identity and fresh VM; after slot 2
  the trial ends regardless of outcome. I169 is live-verified only if slot 2
  completes `--plan`, owner approval and passes historical admission in
  `--run`, evidenced by an execution-repository lifecycle intent for slot 2's
  run with no historical-audit failure; a later planner/relay/product defect
  is recorded separately without starting A/B.

## Operational driver and preflight

Runner `scripts/m5/run-measured-r18.py`, policy
`scripts/m5/c_only_policy_v2.py`, baseline preflight
`scripts/m5/baseline_preflight.py`, capacity guard
`scripts/m5/disk_guard_d65.py`, Podman policy `scripts/m5/r14_preflight.py`,
config preflight `scripts/m5/arm_c_preflight.py`, renderer
`scripts/m5/render_arm_c_configs.py`, protected helper
`~/AIorchestrator/m5-freeze-inputs/m5-init-authority` SHA-256
`8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049`. The runner
verifies clone/candidate, binaries, configs, manifest persistent
`baseline_root`, baseline pins/clean worktrees/locked files, order, caps,
policy, helper, evaluator seal and capacity before initializing
`m5-measured-r18` with `--global-cap 1.00 --run-cap 1.00 --timeout 2h` and
persisted `--min-free-bytes 51539607552`; existing campaign DB is never
resumed. Sealed protected evaluator results are preserved.

## Ratification and pre-GO checks

Local no-provider checks must pass before a new owner GO; no provider probe
or slot is run during preparation. The owner must review
[M5-FREEZE-R18](M5-FREEZE-R18.md) and record a new explicit GO referencing
this exact protocol body digest, freeze record, candidate commit, clean
binaries, helper, persistent baseline root, configs, order, evaluator and
capacity plan. After that GO, mandatory fresh R18 non-counted provider USD
probe for both models and live capacity/Podman/config/baseline/order/cap/
preflight gates must pass before slot 1; any failure blocks both slots. R17
probe is not reused. Preparation checks on 2026-12-20:

- fix commit `9bf0656` clean clone/build, clean-checkout `make check` GREEN
  (`79.8%`), frozen-OpenCode mock `check-live` PASS including permission
  ask/deny reproduction, `make dist` and canary 8/8 recorded;
- R17 stream regression passes (exact 655478-byte stream, SHA-256
  `06dc54c8…2cc7`, contained diagnostic preserved, precise exit-0/tool-calls
  cause), explicit permission deny config test passes, policy v2 explicit
  cause and two-slot I169 transition tests pass, and hermetic per-slot domain
  audit tests pass;
- R18 configs render on persistent baselines and runner local preflight PASS;
  no real provider call was made and no R18 campaign DB/root exists.

Protocol digest (SHA-256, digest line omitted): 775b2b0dc65a2d53e9f814ea1c4a71ee631553f22c5899a74811c6b1886810e8
