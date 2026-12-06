# Governance Runtime addendum — v1.2

Owner approved D58–D65 in the follow-up review. Source: supplied *Agent Delegation Governance Runtime*, PRD v2.6, dated 4 December 2026. This is an adaptation for Vibe, not adoption of the source product or independent verification of its external references.

| Decision | Source inspiration | Target | ADR | Stage |
|---|---|---|---|---|
| D58 | §12.18 correctness oracle, critical canary mutants | H13 | 0032 | M0 onward, M3 formalization |
| D59 | FR-11, §8.6 receipt provenance | H14 | 0032 | M3 |
| D60 | FR-06 idempotency | H15 | 0033 | M1 |
| D61 | FR-05 reservation/reconciliation | H16 | 0033 | M4 |
| D62 | FR-15, §8.3 ConfigSnapshot | H17 | 0034 | M2 |
| D63 | FR-04 repair/no progress | H18 | 0035 | M4 |
| D64 | FR-09 capability registry | H19 | 0034 | M0 onward |
| D65 | FR-13, §12.17–12.18 benchmark and ablation | H20 | 0036 | M5 |

## Deliberate adaptations
Vibe retains Go/SQLite/Git, mandatory isolation and trusted provider gateway, original workflow authority and optional R. Oracle is a testing process, not another mandatory runtime agent. Owner approval is recorded; cryptographic signature infrastructure not required. Claims and judgments do not replace deterministic mandatory evidence. Same fingerprint alone cannot show no progress in multi-file development. Atomic claims govern Vibe invocations, not a public cross-caller protocol; uncertain remote outcomes are not exactly-once. B is diagnostic; original A/C thresholds remain. No standalone Broker, MCP/A2A, CEL, SDKs, multi-host, WASM, adaptive policy, source PRD's 270-run benchmark or market-discovery gate. Extract a reusable Go core only after actual need; no second service or duplicated state engine mandated.

## Open implementation decisions
Exact schema, transaction boundaries, provenance migration, budget units, canary list, capability probes, progress rubric and benchmark protocol are to be settled prospectively. Concrete acceptance cases in RELEASE-ACCEPTANCE are proposed verification designs, not claims of existing tests or additional numeric product thresholds.
