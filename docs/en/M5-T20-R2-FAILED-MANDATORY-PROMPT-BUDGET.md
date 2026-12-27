# M5 T20 R2 — FAILED_MANDATORY_PROMPT_BUDGET (closed, preserved)

Date: 2026-12-27. Classification: **T20_R2_FAILED_MANDATORY_PROMPT_BUDGET**.
Status: **CLOSED — NOT RESUMED, NOT REUSED.**

## Preserved evidence

- Campaign ID: `m5-t20-diagnostic-r2` (never resumed or reused).
- Campaign root/DB/journal: `~/AIorchestrator/m5-t20-diagnostic-r2-20261227T070406Z`
  (read-only historical evidence; state DB preserved unmodified).
- Run log: `~/AIorchestrator/m5-t20-diagnostic-r2-run-20261227T070406Z.log`.
- Evidence manifest SHA-256: `5b2df5df1ba3c5bc47bd95550bafeeeace070fdb1bc8e809a069d1a723d397d8`.
- Package: `~/AIorchestrator/m5-t20-package-r2` (preserved unchanged).
- Lock/GO draft: `~/AIorchestrator/m5-t20-diagnostic-r2-attempt.lock`,
  `docs/en/M5-OWNER-DECISION-T20-R2-GO.md` (DRAFT — NOT APPROVED).

## Observed failure

Slot 1 (P1) planned successfully (planner plan version v1, 23 observed/measured
calls, 0.03195749 USD, zero unknown/expected calls, zero incidents/pending
intents). Developer launch then failed before any worker call with:

`phaseb: guest authority session wrapper failed; inner cause: exit status 1: orchestrator: offline recipe: recipe: mandatory prompt exceeds context budget`

The orchestrator had called `BeginTaskAttempt` before building/validating the
developer prompt, so task `rdDIwLXMwMS1wMS1yMS1j.v1.tVC0wMQ` and attempt
`att_jpy3f3gkna0t49x948vg` remained `running` with no manifest/review/delivery.
Slot 2–5 stayed pending; VM teardown was verified. The historical DB/root are
not modified by this record or by R3 preparation.

## Root cause and prospective correction

The R2 P1 project message is 2545 UTF-8 bytes, the recipe budget was 6000
while global developer instructions duplicated stack-specific rules, and the
composition failed only after attempt start. R3 prospectively introduces
explicit UTF-8-byte measurement with Unicode/token telemetry, sectioned prompt
composition with significance-aware deduplication and structured overflow
errors, reduced transversal-only global developer rules with stack rules moved
to versioned recipes, deterministic P1–P5/generic measurement report and
budgets, plan prompt-feasibility validation, and prompt validation before
`BeginTaskAttempt` so deterministic pre-launch failures leave no running
task/attempt or execution effect. R2 evidence remains historical only.
