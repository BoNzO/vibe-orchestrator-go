# M4 operational metrics dictionary

Source: ADR 0040 adoption of the observability proposal. Definitions only; no
new service, no metric store, no default thresholds. `unknown` is never 0;
zero denominator is N/A.

| ID | Metric | Definition and unit | Source |
|---|---|---|---|
| OB-01 | Approved tasks | count of active approved tasks, skipped kept separate | durable state / run and plan version |
| OB-02 | Fulfillment | independently fulfilled criteria / all required, failures included; waivers separate | owner assessment + evidence / run |
| OB-03 | Progress age | seconds since last trusted significant progress; declare if never observed | checkpoint/transition/evidence timestamps |
| OB-04 | Task wait | seconds from effective eligibility to start; unmet dependencies excluded | scheduler |
| OB-05 | Execution duration | wall elapsed, active and recovery time separated | controller clock / attempt, task, run |
| OB-06 | Retry/rework/replan | distinct counts with causes | intent/event ledger |
| OB-07 | Recovery | injected cases with the predeclared safe outcome / injected cases; restored availability counted separately | failure campaign |
| OB-08 | Incidents | open incidents, age, quarantines and proven fencing | authority / domain |
| OB-09 | Verification | gate outcomes; inapplicable evidence; false approvals only from independent assessment | manifest and owner |
| OB-10 | Budget | limits, reserves, known and unknown usage per unit | budget/gateway |
| OB-11 | Cost efficiency | total measured provider cost including failures / accepted requirements; unknown never passes | ledger + assessment (M5) |
| OB-12 | Human interventions | unplanned decisions per run, deduplicated by decision ID | owner audit |
| OB-13 | Runtime health | heartbeat age, observed process, CPU/RAM when available | trusted observer |
| OB-14 | Delivery integrity | package present/verifiable, snapshot and integration status | delivery manifest |

Cardinality: run/attempt IDs in structured logs and per-run views; aggregates use
low-cardinality labels (error class, role, outcome). Never export prompts,
tokens, sensitive paths, provider payloads or full diffs.

Evidence cards: every failure-matrix case uses the YAML schema from
`docs/en/roadmap-inputs/FAILURE-MODE-AND-RECOVERY-MATRIX.md` §5; a harness
validates required fields. INCONCLUSIVE is not PASS.

## Harness-agnostic mapping (PROPOSED)

Any agent harness feeding this platform must map its stream into the same
dictionary; the mapping never changes the authority of a metric.

| Normalized event | Meaning | Authority |
|---|---|---|
| `session` | engine session id for one attempt | claim (identity cross-checked by the controller) |
| `model_call` | one model invocation | claim |
| `tool_start` / `tool_end` | tool invocation boundaries | claim; unpaired tools are an integrity finding |
| `retry` | engine-internal retry (reason, attempt) | counted by policy; bounded by the controller |
| `usage` | tokens/cost as reported by the engine | **claim only**; OB-10/OB-11 stay sourced from the gateway ledger |
| `result` | terminal status of the attempt | input to classification, never a transition |

Rules: unknown event types are ignored (forward compatible); the harness cost
never replaces the ledger; a discrepancy is recorded, never averaged; retries
are never double-counted (RT-T4); the transcript is never evidence of
acceptance (I101).
