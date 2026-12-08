# ADR 0040 — Adopt the reliability specifications as normative input

Status: accepted (2026-12-08)

## Context

Four technical proposals were submitted for review: execution reliability,
failure-and-recovery matrix, retry/timeout policy and observability/operational
controls. They are written as proposals ([A] target, [P] proposal, [E] evidence),
not as accepted decisions, and their baseline predates the formal M2 acceptance.

## Decision

1. The four documents are accepted as **normative input**, not as evidence. Their
   originals are archived in `docs/en/roadmap-inputs/` and are not normative
   themselves.
2. The baseline is the current repository: M2 accepted (H.1 PASS §21, F.2 PASS
   §22), invariants I1–I97, ADR 0037–0039.
3. The M2 windows they propose (ER-W1/W2) are **closed and superseded**: they are
   not reopened. Residual work flows into M3 (ADR 0039) and M4.
4. Every accepted behaviour becomes an invariant row (I98+) with a failing-first
   test in the same commit; ADR and checks change together. Milestone plans live
   in this ADR set and in the M3/M4 documents.
5. This ADR authorizes planning only. No implementation starts from the archived
   text without the corresponding ADR and red test.

## Consequences

- The proposals cannot silently extend scope: each item is either mapped to an
  existing invariant, deferred, or rejected with a reason.
- Rejected here: reopening M2; treating illustrative numeric parameters as
  defaults; cost-efficiency gates before a real provider (ADR 0038); any new
  service, broker or parallel authoritative ledger.

## Mapping

- Already implemented: ER-01–05, ER-07, FM-01/02/04/05/06/07/13, TM-01/05/06/07,
  parts of budget accounting (ADR 0033) and verification manifests.
- M3 additions: FM-10/11/12/13 (verification integrity) in `M3-VERIFICATION-INTEGRITY.md`.
- M4 work packages: retry classifier (ADR 0041), draining (ADR 0042), delivery
  manifest (ADR 0043), minimal projections, metrics dictionary, effect identity
  (ADR 0044).
- Deferred to V2: `retry_pending`/`parked` states, circuit breaker, `/metrics`,
  full Attention panel, p50/p95 aggregations.
