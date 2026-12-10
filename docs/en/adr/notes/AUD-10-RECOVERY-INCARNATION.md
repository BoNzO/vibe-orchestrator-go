# AUD-10 — Recovery incarnation: contract check (2026-12-09)

Status: **no normative divergence found.** Analysis only; no ADR and no code
changed. This note records the clause-by-clause check the RC1 audit asked for.

## Code under review

`internal/runtimeauthority/authority.go` `BeginRecovery` requires:

1. the caller's `epoch` equals the stored epoch (`ErrStale` otherwise);
2. the stored state is `BackendTerminated` with termination evidence;
3. a trusted backend probe that reports the machine **running**, the **same
   `MachineID`**, an `InstanceID` different from the recorded one and from the
   terminated one; and
4. then moves the record to `recovery_hold` for trusted reconciliation.

Error text: "recovery must be a new incarnation of the same machine".

## Clause mapping

| Source | Clause | Reading |
|---|---|---|
| ADR 0026 §4 | deny admissions in a quarantined domain, including after controller restart | recovery never reopens admissions by itself; `BeginRecovery` only enters `recovery_hold` |
| ADR 0026 §9 | preserve interrupted work; destructive actions need explicit owner authorization | `Reopen`/`Activate` are separate, owner-gated |
| ADR 0027 | "machine-versus-incarnation separation" | identity is the machine plus a boot incarnation; a new `InstanceID` is a fresh boot of the same machine |
| ADR 0027 | "epoch rejection across a new VM incarnation" | a demonstrated property of the flow, not a requirement to create a different VM |
| M2 §22 (live) | termination → `recovery_hold` → reconciliation proof → `reopen` epoch 3 | matches the implemented sequence |

## Conclusion

The requirement is **same machine, fresh boot** — not a new VM: `MachineID`
must be equal, `InstanceID` must differ. That is the only way to prove both
"the terminated incarnation is gone" and "the backend serving recovery is not
the quarantined one" from the trusted probe. It is not an arbitrary VM
recreation: the code refuses a *different* machine.

A controller crash with a healthy, running VM never enters `BeginRecovery`
(state must be `BackendTerminated`); that case uses the existing offline
lifecycle (`vibe offline resume` / `recover-result`), which does not restart
the VM.

Historical journals stay in containment; nothing here reopens them.

## Proposal (not applied; owner decision required)

If the owner wants recovery on the *same boot* after a trusted quiesce oracle
proves no writer remains (no termination of the backend), that is a normative
change: it needs a new ADR clause defining the evidence set and the admission
re-enablement, plus tests. It is deliberately not implemented here. The
accepted decision (ADR 0027 machine-vs-incarnation separation) stays in force.

## Relationship with runtime-identity retirement

Retirement is a separate, already accepted decision: `Reopen`/`Activate`
rotate the generation and epoch, the old guest is rejected (`stale_epoch`),
the grant is revoked, and M2 §22 records the live sequence
(termination → `recovery_hold` → reconciliation proof → reopen epoch 3).
`BeginRecovery` implements the entry into `recovery_hold` for a machine that
was terminated; it does not itself retire identity, reopen admissions or
reconcile journals. Machine identity is preserved (same `MachineID`) while the
boot incarnation changes, which is exactly the machine-versus-incarnation
separation ADR 0027 names.

## Owner decisions still required

1. **Same-boot recovery**: whether a trusted quiesce oracle is sufficient to
   recover without a fresh boot. This changes ADR 0026/0027 semantics; it is
   documented, not implemented.
2. **Production reconciliation verifier**: production has no
   `ReconciliationVerifier` wired, so reconciliation/reopen is unavailable
   outside fixtures. Wiring one is an owner decision (new trusted component).
3. **Host auto-start prevention beyond macOS**: I97 currently attests launchd;
   other platforms fail closed and cannot yield a positive restart claim.
4. **Historical journals**: unresolved journals remain in containment and need
   an explicit owner reconciliation; nothing here reopens them.
