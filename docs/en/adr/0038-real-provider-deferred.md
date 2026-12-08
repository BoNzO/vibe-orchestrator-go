# ADR 0038 — Real-provider evidence deferred to M3

Status: accepted (2026-12-08)

## Context
M2 proves isolation, budgets and grant lifecycle against the synthetic,
network-free provider. A real-provider proof is blocked on owner-only inputs
(provider key, 0 USD budget evidence scoped to the key identity) that are not
available in this environment.

## Decision
M2 acceptance does not require the real-provider proof. It is scheduled as M3.5
with unchanged prerequisites: owner-only key path, 0 USD budget evidence scoped
to the key identity, and no provider call outside the guarded launcher.

## Consequences
- M2 stays truthful: isolation is attested in mock; the real-provider gap is
  declared, not silently ignored.
- The implementation (budget guard, `NewRealProviderLauncher`, model allowlist)
  stays in place and hermetically tested.
