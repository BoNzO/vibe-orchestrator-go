# M2 trusted fencing procedure (copy-only, not executed)

Status: procedure draft. F1/F3/F4 evidence collected on `vibe-m2-exp-20261202`; full retirement/epoch procedure NOT executed. No admission reopening.

1. Freeze: owner confirms no controller, no worker, no provider request in flight. Record machine list, authority/continuity hashes, journal hashes and sidecars.
2. Confirm old identity: `podman machine inspect <old>`; record machine ID, state, instance and config. The host authority must bind the same VM/journal/instance/epoch.
3. Persist fence intent before mutation: `vibe fence request --epoch <epoch> --reason <reason>` with gateway grant revocation callback. Stop on revocation failure; state remains `fence_requested`.
4. Stop the old VM with the normal (non-force) owner command. Record state `stopped`, hypervisor/process absence, dead socket/connection and absence of running containers after restart observation. A restart is not fencing.
5. Do not reuse the old disk as an active runtime. Preserve the old VM/disk and evidence; create a new runtime identity only after the termination proof is complete.
6. Record termination evidence through the trusted probe (`RecordTermination`); reject wrong machine/instance or any remaining process/socket.
7. Recovery/retirement: use a new incarnation/identity; `BeginRecovery` must accept only the new identity under the owner-authorized retirement semantics. The old epoch/token/controller must be rejected.
8. Reconcile retained effects separately: classify runtime effects and provider requests; keep provider accounting uncertain where no authoritative usage exists. Do not replay.
9. Verify journal/artifact hashes, WAL presence, restart policies, services and no auto-start. Preserve copies.
10. Owner-gated reopen only after complete proof and grant revocation; `Reopen`/`Activate` still do not grant admission. Continuity registry decides admission.
11. Historical journals remain unresolved unless a separate authorized reconciliation proves otherwise.

Evidence obligations:

- immutable VM identity and old/new instance IDs;
- state/process/socket observations at stop and after observation window;
- restart/auto-start units and container policies;
- gateway grant revocation and stale epoch/token rejection;
- journal/WAL and artifact hashes before/after;
- provider uncertainty preserved as unknown, never guessed.
