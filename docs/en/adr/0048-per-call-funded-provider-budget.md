# ADR 0048 — Per-call funded provider budget for sequential agent turns

Status: accepted (2026-12-16) — amends ADR 0047 and I139

## Context

ADR 0047 required every explicit budget to fund `max_requests × worst_case_per_call` before the run. Real M5 dry runs show that a developer agent legitimately needs dozens or ~100 provider turns while actual DeepSeek consumption is a fraction of a cent per call (72 measured calls cost 0.119 USD). The conservative byte-to-token bound made the 25-request ceiling reject the only funded M5 request budget, and the worker stopped at 25 turns before completion.

The durable campaign guard already reserves `MaxRequestCostUSD` atomically before every call and refuses the call unless `committed_spend + outstanding_bound <= per_run_cap`; observed cost replaces the reservation after each response. Parallel calls are bounded by the same sum.

## Decision

- Legacy M2 stays `M2RealMaxRequests = 4`, `M2RealMaxCostUSD = 1.00`.
- Explicit Phase B/M5 may request up to 100 requests and a cost ceiling up to 3.21 USD.
- Validation requires the per-call worst-case bound (existing request/response bounds and model allowlist) to fit `provider_max_cost_usd`; it no longer requires every request to be simultaneously at its worst case.
- The 3.21 USD per-run ceiling remains enforced by the campaign run guard before every call, with atomic reservation and observed-cost replacement; fail-closed behavior on cap exhaustion is unchanged.
- Gateway duration/auth ceilings and model output caps remain unchanged (8192 max output as amended by the owner).

## Tests and invariant

- `TestExplicitRealBudgetRequiresFundedWorstCase`, `TestPhaseBExplicitProviderBudgetValidation` (I139).
- Campaign reservation tests remain the proof that cumulative spend plus the outstanding bound cannot exceed the cap.

## Consequences

- A slow agent can use many bounded turns while its measured spend remains under the frozen ceiling.
- A single expensive request is still refused when its per-call bound cannot fit the remaining cap; non-allowlisted and unpinned models remain refused.
