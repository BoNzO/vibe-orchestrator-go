# M5 owner decision — ADR 0050 ratification and consolidation mandate

Date: 2026-12-26. Status: **accepted owner decision**. This decision ratifies
ADR 0050 under the conditions below and authorizes offline consolidation tasks
T09–T17 and T19 under `M5-PIANO-CONSOLIDAMENTO-C.md`. Live qualifications,
provider calls, provider spend, deploy, publication, new A/B and release
threshold changes remain suspended. Release remains **NO-GO** until a fresh
independent signed C-only qualification reaches >=135/150 and all release
gates pass.

## 1. ADR 0050 ratification (binding conditions)

- **Bounded replacement:** authorized only for infrastructure replicas with
  deterministic, verifiable proof of no provider request sent, no uncertain
  external effects, no productive work already performed in the slot, no
  unknown cost, and a verifiable recorded release of any reservation. Limits:
  at most one replica per logical slot and at most two per qualification; new
  execution ID, root, fixture, VM and operational journal or isolated journal
  domain; same candidate, configuration, project and repetition; immutable
  link to the original execution; all physical costs included in the global
  budget; no deadline reset. The mapping between logical slots and physical
  executions is defined before execution. The infrastructure-invalid original
  remains recorded; the admissible replica is the only evaluable result of the
  logical slot. Replicas are forbidden for functional failures, red gates,
  exhausted productive REWORK, insufficient quality, best-candidate selection
  and requests possibly sent with uncertain outcome.
- **Accounting and unknown:** preserve fail-closed behavior: no blind replay,
  no invented cost, no arbitrary zeroing, no unknown→observed conversion by
  inference, reservation held until verifiable reconciliation, no double
  charge/settlement, no accounting loss across crash/restart, no GO LIVE with
  unresolved unknown in the qualification. A new root or VM is not proof that
  a previous request was not executed.
- **Explicit provider refusals:** HTTP 429 and other refusals without
  authoritative proof of non-billing remain unknown. Add distinct diagnostic
  classification for exhausted plan quota, rate limiting, authentication,
  authorization, unavailable model, timeout, connection reset, relay error,
  incomplete response and missing usage. Future zero-cost reconciliation is
  allowed only with authoritative provider evidence and an approved
  deterministic rule.
- **Domain isolation (T09–T10):** design and implementation authorized. The
  coordinator keeps campaign identity, frozen order, logical slots, global
  budget, reservations, evidence registry and links between original and
  replica executions. Slots need verifiable operational isolation. Evaluate
  the simplest design compatible with the existing journal; do not add a new
  database if existing journal plus explicit domains prove the same guarantees.
  Preserve atomicity, idempotence, historical audit, physical artifact
  verification, runtime isolation, authorized-root integrity, double-admission
  protection and recovery across interrupted writes. Quarantine is never a
  simple per-run filter or historical-effect bypass.
- **Diagnostic continuation after local quarantine:** hermetic design and
  implementation authorized only with demonstrated domain isolation, no active
  writers/shared uncertain effects, independent operational journal, separate
  diagnostic authorization and budget, conservative reservation accounting,
  full preservation of the original incident, no reopening of the previous
  slot, no replay of an uncertain request, no promotion of diagnostic results
  to score and no bypass of a global quarantine. If these conditions are not
  demonstrable, the stop remains mandatory. Live diagnostic continuation stays
  suspended during consolidation.

## 2. Authorized offline work

Ratification authorizes T09, T10, T11 (fault injection), T03–T07 (hermetic
regression corpus), provider-quota readiness analysis linked to T10/T19,
T12–T15 (I195 classification and versioned recipes), T16–T17 offline
generalization separation/evaluation, optional T18 shadow reviewer, T19
hermetic 15-slot simulation, and the final report
`docs/en/M5-CONSOLIDATION-FINAL-REPORT.md`. No live qualification/provider
spend is authorized by this decision.

## 3. Contract consistency

This decision is consistent with `docs/en/PROJECT-CONTRACT.md` (S1/S3/S5/S7/S8),
`docs/en/INVARIANTS.md` (I20/I21/I22/I24/I30/I36/I38/I41/I42/I45/I147/I149/
I155/I175/I176/I185/I186/I187/I194/I197 etc.), `docs/en/ACCEPTED-RISKS.md`
(no accepted risk is weakened; wall-time budget, redaction and wire-contract
risks unchanged) and previous ADRs 0020–0024/0031/0037/0042/0044/0047–0049.
Any implementation changing fail-closed policy, quarantine or accounting
requires red tests and an invariant row/extension before/with the code change;
none of these risks is reclassified as accepted.
