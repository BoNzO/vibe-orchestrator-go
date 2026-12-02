# First Isolated Live Hardened Run

**FIRST ISOLATED LIVE HARDENED RUN: FAIL**

No operational VM was stopped or restarted, no experimental VM was created, no live
Podman workload, provider call, operational journal/registry/database change was made.

## Readiness achieved

- **AUTOMATED TWO-TASK HARDENED SCHEDULER E2E: PASS**
  (`go test -count=1 -v -run '^TestHardenedSchedulerE2E$' ./internal/orchestrator/`)
- B0 → T1 → C1 approval → T2 from C1 → C2 approval; C2 contains A+B; fresh run-scope
  manifest binds exact C2; original checkout unchanged; integrated-head CAS enforced.
- Multi-check gate association, gateway bound to the scheduler intent, authority
  validation, dependency identity at the exact candidate commit, protected material
  distinct from candidate, task-scope vs run-scope policy checks are implemented.
- `make check` **GATE GREEN**, coverage **79.1%** (floor 79), zero unexecuted production
  functions, I01–I58.
- Crash harness made deterministic with an explicit crash exit marker; M1/M2/M3
  regressions preserved.

## Why the live run did not start

The mandatory Phase B readiness items are not complete:

- authenticated SSH host/guest invocation is implemented as a generic protocol but is
  not wired to an experimental VM controller;
- the real libkrun host observer/probes are not connected to a live experiment;
- real rootless developer and protected-verification container adapters are not
  implemented/wired;
- no reproducible isolated live fixture has been prepared in an experimental VM.

Starting the authorized maintenance window without those adapters would not meet the
acceptance criterion (actual Linux controller, real developer/verification containers,
live runtime receipts) and would only produce another synthetic result. No VM mutation
was attempted.

## Required next implementation (within the approved scope)

1. Wire the real Podman developer adapter through the existing M2 launcher and the
   protected verification adapter through `verification.Runtime`.
2. Wire the SSH controller command and real observer probes into an isolated fixture.
3. Re-run the readiness gate.
4. Repeat the operational preflight, stop only if safe, create the dedicated
   experimental libkrun VM, and execute the bounded live fixture plus negative matrix.
5. Preserve evidence and restore the operational VM with verified state/process/socket
   and unchanged journal/registry hashes.

## Operational state

`podman-machine-default` remains running; three historical journals `unresolved`;
admissions closed; historical reconciliation not authorized; no live gate; no provider.
No commit, merge, push or deploy.

M2 acceptance NOT GRANTED. Live gate execution NOT DEMONSTRATED. M3 full acceptance
PENDING LIVE VALIDATION.
