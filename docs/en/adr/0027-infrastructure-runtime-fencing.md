# ADR 0027 — Infrastructure-level runtime fencing

**Status:** ACCEPTED (architecture, 2026-12-01). Implementation and operational validation are pending. Historical reconciliation is not authorized.
**Related decisions:** D3, D8, D15–16, D36–37, D40, D45, D47, D50. ADR 0026 remains
fully applicable.

## Context

An ambiguous remote Podman mutation can complete after the client or controller
terminates. A durable operation receipt identifies the uncertainty but does not prove
that the operation has ended. Inventory snapshots, elapsed time, repeated polling, a
quiet window, operation IDs, or an epoch the backend does not enforce are not fencing.

The current account has three unresolved journals and cannot admit new live
executions. A complete fencing proof is not available with the current remote client
and Podman CLI primitives.

## Decision (proposed)

1. Move the trusted Go controller into the Linux VM with local rootless Podman. The
   provider relay keeps only provider responsibilities and must not mount the Podman
   socket or gain general runtime authority.
2. Fence an ambiguous execution domain by confirmed termination of the old VM, not by
   a receipt, polling or a client-side epoch:
   - stop the VM through the trusted host;
   - confirm machine state `stopped`;
   - confirm the hypervisor/backend process is absent;
   - confirm the previous Podman socket and connections are unusable;
   - confirm associated workloads no longer run after controlled recovery;
   - prevent automatic VM/container/controller restart and old-authority reuse;
   - preserve journals, candidates, stages, output, evidence and costs.
3. A fencing epoch and grant revocation are durable authority metadata, never a
   substitute for backend termination. Historical journals are not imported into a
   new ledger or declared reconciled automatically.
4. Reopening admission requires the fencing evidence and an explicit owner decision.
   Until then, containment persists under ADR 0026.

## Consequences

- Availability is reduced during fencing; a VM restart and inspection are required.
- No permanent new service, second scheduler, second ledger or second source of truth
  is introduced.
- The provider relay keeps its current trust boundary.
- The proof depends on verified libkrun termination semantics and workload/restart
  behavior, which must be demonstrated before acceptance.
- Receipts remain useful for attribution and reconciliation, not as proof of
  termination.
- Provider billing remains separate: local caps are preventive only within their
  scope; `billing_source` observed in a response is post-hoc and not a spending
  guarantee.

## Feasibility status

Authorized experimental F1–F4 ran in a maintenance window on an isolated libkrun
machine (only a dedicated `/fence` mount; no home, journal, registry, workspace or
provider access). Results: F1 PASS (state stopped, hypervisor absent, connection dead,
no running workload after restart); F2 PASS for containment with an accepted mutation
whose client acknowledgment was lost (post-client-death ordering INCONCLUSIVE); F3
PASS for container restart prevention and restart=no normalization (VM auto-restart not explicitly observed); F4 PASS on synthetic
artifacts (identical hashes, SQLite integrity, Git fsck). Historical journals remain
untouched and unresolved; epoch/grant invalidation and historical reconciliation are
not implemented. The operational VM was restored; one restore start attempt needed a
retry (recorded in the report). See `M2-FENCING-FEASIBILITY-REPORT.md`. Status stays
ACCEPTED as architecture; this is not M2 acceptance, not live validation and not permission to reopen the three unresolved journals.

## Implementation status

Hermetic partial: canonical host authority derived from the OS account, read-only
integration with the existing continuity registry, guest token/epoch/journal/VM/machine
binding, fencing intent before mutation, termination/recovery/reconciliation state
machine, machine-versus-incarnation separation, `Reopen` followed by an explicit
`Activate` that requires clean continuity, and real-gateway grant revocation on fence
request. The cross-VM transport and read-only production backend observer are now
implemented for the experimental Phase B path. An opt-in synthetic-journal
test has observed live VM termination, gateway grant revocation and old guest
epoch rejection across a new VM incarnation. This does not establish host VM
auto-start prevention, reconcile the retained containers or historical
journals, or prove all product ingress paths enforce the epoch. F.2 full
acceptance remains pending; see `M2-FINAL-REPORT.md` section 20. The earlier
`M2-FENCING-IMPLEMENTATION-REPORT.md` remains a dated implementation snapshot.

## Supersession

No accepted ADR is modified. ADR 0026 remains in force; this ADR only proposes how a
future trusted fencing procedure could satisfy it.
