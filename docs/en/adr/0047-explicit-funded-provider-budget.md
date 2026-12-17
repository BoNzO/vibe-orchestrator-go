# ADR 0047 — Explicit funded provider request budget for Phase B/M5

Status: accepted (2026-12-16); amended by ADR 0048 (2026-12-16) — implementation with I139

## Context

The legacy M2 provider profile caps one intent at 4 requests and 1.00 USD because the synthetic flow needed one title call plus two streamed turns. Phase B agentic planning and implementation legitimately use read-only inspection turns; the M5 planner exhausted the legacy cap while still producing a valid plan. Raising the global default would widen the budget of every existing M2 caller.

## Decision

- The legacy default remains `M2RealMaxRequests = 4` and `M2RealMaxCostUSD = 1.00`.
- Phase B/M5 may pass an explicit funded budget with a hard ceiling of 25 requests and 3.21 USD, matching the frozen per-run M5 cap.
- The budget is accepted only when the worst-case model cost (using the existing model allowlist and request/response bounds) fits `provider_max_cost_usd` for every configured model: developer, planner and reviewer.
- The gateway total authorization cost ceiling is 3.21 USD so the explicit Phase B authorization can carry its funded cost while per-request bounds and campaign/run guards stay active.
- Reaching the request cap or cost cap continues to fail closed: no partial output, no successful completion, no skipped gate or verification.

## Tests and invariant

- `TestExplicitRealBudgetRequiresFundedWorstCase`, `TestPhaseBExplicitProviderBudgetValidation` (I139).

## Consequences

- M2 legacy callers are unchanged.
- M5 benchmark configs must explicitly set both request and cost ceilings to use more than 4 requests.
- If a newer allowlisted model's worst case exceeds the funded budget, configuration validation refuses it before any container or provider call.
