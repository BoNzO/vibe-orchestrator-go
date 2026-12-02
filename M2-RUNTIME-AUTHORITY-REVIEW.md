# M2 — Runtime Authority & Fencing Architecture Review (revised)

**Date:** 2026-12-01
**Status:** architecture review. ADR 0027 is ACCEPTED as architecture; implementation and
operational validation are pending. M2 acceptance NOT GRANTED. Live gate execution NOT DEMONSTRATED. M3 full
acceptance PENDING LIVE VALIDATION. Three journals remain unresolved.

## 1. Revised decision

Preferred candidate: **controller Go inside the Linux VM + local rootless Podman +
infrastructure-level fencing by confirmed VM termination**. The provider relay remains
a provider relay and does not receive the Podman socket or general runtime authority.
No permanent new service, second scheduler, second ledger or second source of truth.

The candidate is now supported by a bounded experimental feasibility run: F1 PASS, F2
PASS for containment (ack-loss ordering INCONCLUSIVE), F3 PASS for container restart prevention (VM auto-restart not explicitly observed), F4 PASS on synthetic
artifacts. Historical journals, epoch/grant invalidation and the restore start anomaly
remain open. See `M2-FENCING-FEASIBILITY-REPORT.md`.

## 2. Failure model (essential)

- Controller death does not terminate previously submitted runtime operations.
- Podman CLI client death does not cancel a request already accepted by the service.
- Lost transport acknowledgment makes "not completed" and "completed but unobserved"
  indistinguishable.
- A late `start` can create a writer; a late `create` can create an effect without a
  writer; a late `update`/`stop` can change restart policy or state.
- `restart=no` must be verified, not assumed; automatic VM/container restart can
  recreate a writer.
- Provider request acknowledgment loss leaves cost unknown and admission blocked.
- A durable receipt identifies uncertainty; it does not prove termination. Application
  protocol idempotency is not backend mutation idempotency.

## 3. Evidence from the implementation

- `Runtime.mutate` records `ExpectEffect`, invokes Podman, then `ObserveEffect`; an
  error quarantines `runtime_uncertain`. No service-side in-flight ledger exists.
- `Runtime.Stop` verifies identity, disables restart, unpauses/stops and re-inspects;
  it covers container state, not delayed RPCs or child processes.
- `m2scan` is fail-closed on unknown states but is only an inventory.
- `m2Reconcile` quarantines unacknowledged effects before any decision; it never
  assumes an empty inventory means no effect.
- `offline_continuity.go` is an account-level block with a stable lock, journal identity
  (device/inode) and token; a reset/new journal is not fencing.
- The relay is `restart=no`, internal-network-isolated and provider-only; it must stay
  that way.
- The operational environment is Podman 6.2.0, libkrun, one machine
  `podman-machine-default`, user-mode networking; its libkrun process mounts host
  `/Users`, `/private`, `/var/folders` and the container config. A separate experimental
  machine can exclude those mounts; the only active-VM slot is the blocker.

## 4. Findings response

### Finding 1 — Provider relay privilege separation

Accepted. The provider relay keeps only provider routes. Preferred order:

1. Controller Go inside the VM (avoids new permanent service).
2. A separate runtime authority only if the controller must remain on macOS and the VM
   cannot be terminated for fencing.
3. A permanent supervisor only if automatic fencing is required; not recommended.

### Finding 2 — Durable receipt is not fencing

Accepted. The sequence `accepted → Podman start sent → authority dies → start completes
later` is not closed by a receipt, a pending set, polling, a quiet window, an operation
id or an unenforced epoch. A "cancelled" state without backend-attested cancellation is
not proof. The only demonstrated mechanism that stops late completion is termination of
the backend itself.

### Finding 3 — Infrastructure-level fencing

Evaluated; **not demonstrated**. Required evidence:

- immutable identity of the old VM instance (config/disk/socket; name alone is not
  identity);
- confirmed machine `stopped`;
- hypervisor/backend process absent;
- previous Podman socket and connections unusable;
- associated workloads terminated (including child processes, to be tested);
- no automatic VM/container/controller restart;
- old grants/epoch/intents invalidated;
- preserved journals, candidates, stages, outputs and evidence.

`podman machine stop` is a request, not proof. On this host a second experimental VM
could not start while the operational VM runs, so no stop/restart test was performed.

### Finding 4 — Historical journals vs future protocol

Separated. Historical journals are not imported into a new ledger and are not declared
reconciled. A future fencing procedure may return them to containment/reconciliation;
if proof is unavailable they stay `unresolved` indefinitely. No reset, new account or
new home is an alternative.

### Finding 5 — Minimum viable architecture

| Model | Assessment |
|---|---|
| Controller in VM + local Podman + VM-stop fencing | Fewest components; no permanent RPC service; recommended candidate. |
| Controller Linux-native | Same logic; simpler deployment; still needs VM/host termination proof if backend can outlive the controller. |
| Separate runtime authority in VM | Only if macOS controller and no VM stop; more privilege; receipts still do not prove late operations. |
| External fencing (host supervisor/CLI) | A procedure, not a service; required complement. |

### Finding 6 — Provider billing

Corrected: local request/byte/token/time/concurrency caps are preventive within their
scope. `billing_source` and observed cost are post-hoc; rejecting a non-included source
does not guarantee no charge. No public API hard spending ceiling is assumed.

## 5. Proof obligations: satisfied and not

| Obligation | Status today |
|---|---|
| No observed writer | PASS (experimental F1/F3). |
| No surviving writer | PASS (experimental F1/F3: hypervisor absent, restart inspect clean). |
| No delayed operation capable of creating/restarting a writer | PARTIAL: backend terminated and no writer after restart; VM auto-restart prevention not explicitly observed; no service operation log. |
| Durable prevention from old authority | PARTIAL: VM stop/owner start only; epoch/grant invalidation not implemented. |
| Reconciliation of retained effects/artifacts | NOT DEMONSTRATED for historical journals; synthetic F4 PASS. |
| Experimental isolation | Verified for the unstarted machine: only a dedicated `/fence` mount, no home/operational paths; removed after evidence capture. |

## 6. Historical journal procedure (not executed)

1. Freeze admission; preserve journal/candidate/stage/output hashes read-only.
2. Confirm old VM identity and stop it from the trusted host; verify stopped state,
   process absence, dead socket/connections. Failure = remain unresolved.
3. Restart owner-controlled; verify `restart=no`, full inventory, no writer, no
   automatic restart; old controller/supervisor must not run.
4. Reconcile committed effects and artifacts without replay; unknown provider requests
   remain unknown cost.
5. Record fencing evidence and revoke old grants/intents; keep registry unresolved.
6. Owner reviews per journal; only an explicit decision may mark an entry clean.
7. Any failed step keeps permanent containment.

## 7. Controller-in-VM strategy

- SQLite state on a trusted Linux filesystem inside the VM; state outside worker mounts.
- Git repositories, checkpoints and workspace on VM-local trusted paths; worker sees
  only disposable copies/mounts.
- Host retains owner authority, VM lifecycle control and evidence copies; no second
  controller or split-brain admission.
- Continuity locks and intent identity remain the existing account authority.
- Mission Control is served on loopback inside the VM or via a local forwarded channel;
  no public exposure and no new write path.
- The provider relay stays as-is; the gateway credential boundary is unchanged.
- The existing verification.Runtime contract is implemented by the local runtime
  adapter; synthetic runtime remains test-only.

## 8. Owner decision required

Choose:

1. **Authorize F1–F4 on a dedicated environment** (Linux host/CI or macOS host with no
   operational VM) so the one-active-VM constraint disappears; or
2. **Temporarily authorize stopping the operational VM** during a bounded experiment
   (not granted today; current mission forbids it); or
3. **Keep containment** until the live validation and historical reconciliation prerequisites are met; ADR 0027 remains accepted as architecture only.

No ADR promotion, M2 acceptance or live verification is implied by this review.
