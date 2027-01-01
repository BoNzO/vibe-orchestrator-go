# M5 R17 C-only two-slot validation result (stopped at slot 1; slot 2 pending)

Status: closed/stopped on 2026-12-20 under the frozen R17 policy. The owner
GO in [M5-OWNER-DECISION-R17](M5-OWNER-DECISION-R17.md) (`89afbd8`) authorized
only the two-slot C-only validation. Slot 1 ran and failed; the frozen policy
stopped before slot 2, which remained `pending`. **I169 is not live-verified**
and no A/B or release acceptance is authorized. Release remains **NO-GO**;
R16 remains closed as preflight failure with zero slots.

## Post-GO gates (passed before slot 1)

- Campaign `m5-measured-r17`, code candidate `4849345...`, protocol body
  `bfe85108...`; caps `1.00 USD` global / `1.00 USD` per run.
- Fresh R17 non-counted provider USD probe: **PASS** for both models
  (`deepseek-v4.1-flash`: `cost=0`, `list_cost=1.005e-05`,
  `billing_source=go`; `claude-haiku-5-5`: `cost=0`, `list_cost=3.6e-06`,
  `billing_source=go`); evidence under
  `~/AIorchestrator/m5-measured-r17/20261220T000000Z/probe/`.
- Live preflight: **PASS** (candidate clone, policy/order/caps, binaries and
  configs, persistent baselines and manifest `baseline_root`, config baseline
  pins, evaluator seal, free space `99791310848` bytes, Podman policy only
  stopped default + exact stopped R12). Record:
  `~/AIorchestrator/m5-measured-r17/20261220T000000Z/logs/preflight-after-probe.txt`.

## Slot 1 outcome

- Slot 1 `r17-s01-p1-r1-c` ran in fresh VM `vibe-m5r17-s01` on fresh fixture
  and persistent P1 baseline.
- Planner X succeeded and produced an approved plan
  (`awaiting_plan_approval` then owner approval); lifecycle `--run` prepared
  and settled one execution-repository intent and launched the worker.
- Worker launch failed with `admission launch: offline launcher: invalid event
  stream` under `phaseb: guest authority session: exit status 1`; the run
  ended `failed`. Both execution intents are `settled`/`aborted`, observed
  containers `2`, open incidents `0`, pending intents `0`, unknown calls `0`;
  VM teardown succeeded.
- Calls/cost: 30 observed calls (8 Haiku + 22 DeepSeek), `0` unknown, `0`
  reserved, observed campaign cost `0.039597 USD` under the `1.00 USD` cap.
- No candidate manifest was produced (`verification_manifests = 0`). The
  sealed evaluator was run on the P1 baseline fallback and produced signed
  result `~/AIorchestrator/m5-protected/results/r17-s01-p1-r1-c.json`
  (`run_status=failed`, artifact `baseline:361889026b2c39504cce1982bcc084b49ceba161`,
  P1 3 fulfilled / 7 failed); this is a fallback record, not an arm C score.

## Frozen policy decision and slot 2

`policy-slot1.json` records the frozen decision:

```json
{"action": "stop", "i169_verified": false, "reason": "infrastructure/budget failure: guest authority session"}
```

The policy matched the frozen `guest authority session` stop marker on the
failed slot-1 guest authority session (the inner worker failure was invalid
event stream). No override, no loop continuation, no auto-resume: slot 2
`r17-s02-p2-r1-c` remained `pending`, no slot-2 fixture/VM/state was created,
and the runner stopped with exit 0. Campaign `state.db` remains preserved with
status `open` and deadline `2026-12-20T20:43:46Z`; runner is not active and VM
`vibe-m5r17-s01` was removed.

I169 requires slot 2 to pass historical admission in a fresh domain and reach
the execution-repository lifecycle; because slot 2 never ran, **I169 is not
live-verified by R17**. Slot 1's own empty-history admission is not
cross-domain evidence. No A/B was started; R16, R15, R12 and historical
evidence remain untouched. A further attempt would require a new explicit
owner decision and new prospective package/probe after addressing the invalid
event stream and the policy-stop condition; R17 is not resumed automatically.
