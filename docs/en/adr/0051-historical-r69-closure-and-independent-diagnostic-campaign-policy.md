# ADR 0051 — Historical R69 closure and independent diagnostic campaign policy

Status: **ACCEPTED (2026-12-26)** — owner decision recorded in
`docs/en/M5-OWNER-DECISION-R69-GOVERNANCE.md`.

## Context

R69 stopped with an unresolved unknown call (0.557056 USD reservation, pending
intent). General consolidation F0–F5/A01–A08 is complete; a future T20
diagnostic campaign needs prospective governance that preserves historical
evidence without conflating R69 exposure with a new campaign.

## Decision

1. R69 remains historical, preserved and excluded from qualification/score;
   unknown/reservation/pending intent/database/journal/logs/evidence/results
   are immutable. No artificial reconciliation, zero-cost attribution, replay,
   reopening, deletion, alteration or score promotion.
2. The 0.557056 USD exposure is tracked separately as historical economic
   exposure and does not count as observed cost nor reset to zero.
3. A future independent diagnostic campaign requires separate owner GO and
   demonstrable ADR 0050 isolation: no active historical writer, no shared
   uncertain effect, new campaign ID, independent operational DB/journal, new
   execution IDs, independent fixture/VM, separate budget, no reuse of requests
   or authorizations, no global quarantine bypass, conservative accounting, no
   diagnostic-to-score promotion. A new database alone is insufficient proof;
   missing conditions keep the stop and must be named.
4. R69's unknown continues to block any positive qualification of R69 itself;
   it does not permanently block an independent future campaign once the
   isolation conditions are proven.

## Consequences

- Fail-closed accounting/quarantine/recovery guarantees are unchanged.
- Future T20 protocol/freeze must include the isolation evidence checklist,
  separate budget/accounting exposure reporting and explicit owner GO.
- No production/release eligibility is created by this ADR.
