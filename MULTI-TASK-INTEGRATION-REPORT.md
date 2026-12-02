# Multi-task integration

**AUTOMATED TWO-TASK HARDENED SCHEDULER E2E: PASS**

One command drives the real scheduler through two sequential hardened tasks with an
evolving execution base, real SQLite/Git/import/verification/approval and a fresh
run-scope final verification.

## Reproduction

```
go test -count=1 -v -run '^TestHardenedSchedulerE2E$' ./internal/orchestrator/
```

Observed trace:

```
B0=90efd14af4d7d7e01ad085f749366d42bb9313d5
C1=0221201459aea3e3167f2435901965363fd58112
C2=b35953d55e5086edc903d2fb1f20a94971d4f27c
task_manifests=vman_0x25zzk3h1ka85w0vce0,vman_fyeep30far0hkrw791xg
run_manifest=vman_m9ans35e68nhtv7f13e0 hash=5afa20668ad3e6979976b65a36beb73ae285196b37becc400dcdf9dc29c0cb4e
run=completed
```

## Root cause

`Discovery.AuditIdle` re-used the current-task HEAD check while auditing the previous
settled intent:

- new task clone HEAD was the approved base `C1`;
- historical checkpoint passed to `VerifyJournaledCheckpoints` was `B0`;
- inventory reported `baseline mismatch head=C1 expected=B0`.

`ImportCandidate` was never the problem: T2 correctly imported `C2(C1)`.

## Correction

- `discovery.discover` now takes an explicit `expectedHead`.
- `Discover` (current intent) passes its own checkpoint commit and still requires
  `HEAD == checkpoint`.
- `AuditIdle` (historical settled intent) passes an empty expected head: private refs,
  journaled checkpoints, worktrees, staging, candidates, outputs and clean checkout are
  still verified, but a historical checkpoint no longer constrains the new HEAD.
- `VerifyJournaledCheckpoints` keeps all existing identity/ref/worktree checks; no
  check was removed globally.
- `run_integrated_heads` remains the only evolving-base authority; stale/conflicting
  advances are rejected. The original B0 checkout is untouched.

New regression in `TestDiscoverySequentialHistory` proves:

- audit accepts a settled history while the clone HEAD is the approved `C1`;
- current `Discover` still rejects a HEAD different from its checkpoint;
- an altered historical candidate is rejected during audit.

## Execution trace

- T1: B0 → writes `a.txt`, `b.txt` stub, weakened `scripts/check` → trusted importer
  creates C1; protected verification restores the trusted check only in the disposable
  copy; C1 approved; integrated head advanced to C1 atomically.
- T2: execution base C1 (clone checkout C1); writes `b.txt` final; importer creates
  C2 with parent C1; protected verification A+B passes; C2 approved and head advances
  to C2.
- Fresh run-scope manifest binds exact C2; completion through real transitions; no host
  gate fallback; original checkout remains B0 and clean; no second writer.

## Negative and recovery coverage

- Stale execution base: `VerifyCleanBaseline` rejects.
- Unrelated/altered refs, unjournaled worktrees/staging: inventory rejects.
- Historical checkpoint/workspace or phase mismatch: AuditIdle rejects.
- Stale/conflicting integrated-head advancement: `AdvanceIntegratedHead` CAS rejects.
- Rejected candidate cannot advance head because advancement is inside valid approval.
- Existing M1 crash/recovery tests remain intact; protected red/stale manifest/no host
  fallback/authority races remain covered by the hardened verification and authority
  suites.

## Quality

`make check` → **GATE GREEN**, coverage **79.1%** (floor 79), zero unexecuted
production functions, I01–I58. Source preserved; no operational journal/registry/VM
modification; no commit/push.

## Remaining live-validation dependencies

- Real cross-VM SSH transport and real libkrun observer (not demonstrated).
- Real rootless Podman developer and verification containers (not executed).
- Live synthetic-provider gateway path through the real controller.
- Historical journal reconciliation remains unauthorized.
- Production admissions remain closed; M2 acceptance NOT GRANTED; live gate execution
  NOT DEMONSTRATED; M3 full acceptance PENDING LIVE VALIDATION.
