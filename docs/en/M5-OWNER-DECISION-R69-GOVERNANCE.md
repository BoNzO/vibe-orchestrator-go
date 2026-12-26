# M5 owner decision — historical R69 preservation and independent future diagnostic campaigns

Date: 2026-12-26. Status: **accepted owner decision (prospective governance)**.
This decision does not authorize any provider call, probe, spend, live campaign
or modification of historical campaigns/evidence/verdicts. T20/T21/T22
remain suspended pending separate owner GO.

## 1. Decision on R69

R69 is a historical campaign definitively excluded from qualification and is
preserved in its original state. Unchanged: the unknown call, its **0.557056
USD reservation**, pending intent, database, journal, logs, evidence and
historical results. Not authorized: artificial reconciliation, zero-cost
attribution, replay, reopening, deleting/altering evidence, or promoting R69
results to a qualification score.

The historical economic exposure (0.557056 USD) is recorded and considered
separately in the overall cost picture; it is not zeroed and does not count as
observed cost. The historical unknown continues to prevent any positive
qualification of campaign R69 itself.

## 2. Future independent diagnostic campaign

A future diagnostic campaign is allowed only after a separate explicit owner
GO and only when all ADR 0050 isolation conditions are demonstrated:

- no historical writer active;
- no uncertain effect shared with the new domain;
- new campaign ID;
- independent operational database and journal;
- new execution IDs;
- independent fixture and VM;
- separate budget;
- no reuse of old requests or authorizations;
- no bypass of global quarantines;
- conservative accounting of exposures;
- no promotion of diagnostic results to qualification score.

The mere existence of a new database is **not** proof of isolation. Without
demonstrable evidence of every condition, the stop remains mandatory and the
missing requirement is recorded. The historical R69 unknown does not by itself
permanently forbid an independent future campaign once this isolation is
demonstrated; it permanently blocks only R69 qualification/score reuse.

## 3. Compatibility check

- **ADR 0050:** consistent: bounded replacement and diagnostic isolation rules
  are applied without weakening fail-closed accounting/quarantine; this
  decision is complementary prospective governance and does not rewrite ADR
  0050.
- **PROJECT-CONTRACT (S1/S3/S5/S7/S8):** consistent: truthfulness (no invented
  zero cost/reconciliation), safety (no historical mutation), contract/test
  pairing for any implementation, gate discipline.
- **INVARIANTS:** consistent with I20–I22, I24–I29, I132/I133/I134, I147,
  I176, I199–I207 (fail-closed unknown, reservations, quarantine, authority
  reconciliation). R69 evidence remains untouched; no invariant is weakened.
- **Accounting policy:** reservation retained as unknown exposure; new budget
  separate; all physical costs of any future campaign counted in its own
  global budget incl. replicas; no double settlement/zeroing.
- **Recovery/security:** global quarantine remains fail-closed; new domain
  requires demonstrated quiescence/fencing and independent journal; no secret
  or historical artifact changes.

## 4. Document fixes

`docs/en/M5-PROVIDER-QUOTA-READINESS.md` historical-strategy wording is
clarified so R69's unknown is not an eternal block of any future independent
campaign: it blocks R69 qualification and is separate exposure; a future
campaign still requires ADR 0051 isolation evidence, quota reset/headroom and
separate owner GO. Audit, final report and register are updated consistently.
Historical protocols/results remain immutable.
