# M5 T20 diagnostic protocol — C-only 5 slots (prepared, not executed)

Status: **PREPARED — separate owner GO required; no live action authorized.**
Campaign ID: `m5-t20-diagnostic`. Protocol version: `M5-T20-DIAGNOSTIC`.
Candidate code commit: `797e331` (product tree frozen; only packaging/docs/
scripts/tests packaging files added afterward, verified by preflight).

## Scope

- Arm exclusively C; five logical slots: P1, P2, P3, P4, P5 once each,
  order `run-order-t20-diagnostic-c.csv`.
- No A/B, no reuse of historical campaigns/requests/authorizations/DB/journal/
  VM/budget; new independent campaign/root/DB/journal/execution IDs.
- Frozen candidate, recipes, evaluator seal, baselines, configs, policy.
- T20 is **diagnostic only**; its results never transfer to T21 qualification
  score. R69 remains historical excluded exposure under ADR 0051.

## Budgets and deadline

Global cap proposed **5.00 USD**, per-run cap **1.00 USD**, deadline **5 hours**
(`max_wall_seconds=18000`, never reset). `max_attempts` unchanged (2),
max_replans 0; token caps unchanged (`max_input_tokens=16000000`,
`max_output_tokens=393216`); models unchanged (developer deepseek-v4.1-flash,
planner/reviewer claude-haiku-5-5). Worst-case per-request reservations:
deepseek 0.1081344 USD, haiku 0.557056 USD, both fit per-run 1.00 and global
5.00; 5 slots worst-case per-run cumulative is bounded by ledger reservations,
not by adding caps. Replicas (ADR 0050, max 1/slot and 2/campaign) do not
increase budgets; all physical costs count in the same global 5.00 cap and
no automatic replica is performed by the runner; any replica requires separate
owner authorization and fresh quota evidence, and a missing/invalid replica
does not fabricate slot completion.

## Provider quota policy (mandatory)

`--require-provider-quota --provider-quota-ttl 15m --provider-quota-min-free 10`
must be frozen at `m5 init`. Evidence uses only real `/v1/usage` point-in-time
meters (rolling/weekly/monthly, status/percent/resetsAt). TTL 15 minutes
(matches the window between probe and admission and per-slot freshness checks;
the runner records a fresh probe before each slot/replica and whenever prior
evidence is expired). Minimum free margin 10% in *all three* windows.

Decision behavior:
- sufficient -> `quota_available`, admission may proceed;
- insufficient margin or percentage/status exhaustion -> `quota_insufficient`
  (block slot/replica; stop);
- missing/invalid/meters unknown -> `quota_unknown` (fail closed, stop);
- observation older than TTL/future timestamp -> `quota_stale` (probe again;
  if unobservable stop);
- HTTP 429 quota (`GoUsageLimitError`/quota markers) -> `quota_insufficient`;
- HTTP 429 rate-only -> `rate_limited` (block/stop);
- auth 401/403 -> `auth_failed` (block/stop);
- timeout -> `timeout`; reset -> `connection_reset`; pre-send failure ->
  `refused_before_send`; potentially received/relay error ->
  `potentially_received`/unknown (block/stop).
No provider availability, API, quota reservation or zero-cost rule is invented.
The probe itself sends no prompt and is not authorized in this preparation.

## Stop policy and quarantine

Stop the campaign fail-closed on any: unresolved unknown call, open incident,
pending intent, quota blocked/unknown/stale/rate/auth/timeout/reset, provider
429, budget exhausted, deadline reached, VM teardown failure, digest drift,
historical contamination/global quarantine bypass, workspace/runtime integrity
failure. A stop preserves all evidence/reservations; no replay/resume; runner
refuses an existing campaign DB.

## ADR 0050 replica policy

Max one replica per logical slot and two per campaign; eligible only for a
demonstrated infrastructure-invalid original (no send/no uncertain effect/no
productive work/no unknown cost/reservation released) with new execution ID,
root, fixture, VM, journal/domain and immutable original link; same candidate/
config/project/repetition; no deadline reset; all physical costs in global
budget; fresh quota before replica; no functional/quality/REWORK replica.
Runner automatic replicas: **off**; a replica requires separate owner action
and ledger admission evidence.

## Evidence collection and observability

Campaign root contains `state.db`, order copy, configs/manifest, logs, per-slot
fixtures/workspaces, delivery manifests, verification/review evidence, sealed
evaluator outputs and progress log. `scripts/m5/t20_status.py --db ...` reads
existing SQLite/logs to report current slot/project/task/attempt/phase, gate
evidence available in DB, observed/expected/unknown calls, observed cost,
reservation, remaining budget, last quota decision, incidents, pending intents,
disk free, elapsed/deadline and stop reason. No new monitoring infrastructure.

## Diagnostic success criteria (frozen before run)

All must hold: 5/5 slots completed; public gates green; verification and review
concluded; valid delivery manifests tied to candidate/output/result binding;
zero unresolved unknown; zero unresolved incidents; zero pending intents;
accounting verified; budgets respected; VM teardown correct; independent
diagnostic artifact evaluation completed; zero critical regressions. T20
results are diagnostic only. Passing T20 permits requesting a separate T21
owner GO and fresh T21 protocol/freeze, not automatic T21 start or score
transfer.
