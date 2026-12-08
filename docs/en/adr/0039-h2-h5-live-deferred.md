# ADR 0039 — H.2–H.5 live hardening matrices deferred to M3

Status: accepted (2026-12-08)

## Context
H.1 is PASS with live attestations. H.2–H.5 require complete live probe
matrices (filesystem/credentials, network/registries, runtime limits/lifecycle,
product ingress/pinned environment). Hermetic coverage for worker, gate, network
subset and ingress flows already exists.

## Decision
M2 exit criteria are re-scoped: H.2–H.5 live matrices move to M3 as explicit
debt, with this order: M3.1 H.2, M3.2 H.3, M3.3 H.4, M3.4 H.5, then M3.5
real-provider, then M3.6 full-criteria GO. Nothing is removed from the contract;
only the evidence timing changes and is declared.

## Consequences
- No invariant is weakened.
- The deferred work is scheduled and visible in ACCEPTED-RISKS.
