# M5 T20 R3 — T20_R3_INTERRUPTED_EXTERNAL_HARNESS_TIMEOUT

Date: 2026-12-27. Classification: **T20_R3_INTERRUPTED_EXTERNAL_HARNESS_TIMEOUT**.
Status: **CLOSED — NO RESUME, NO REPLAY, NO ARTIFICIAL RECONCILIATION.**

## Preserved evidence (immutable)

- Campaign ID: `m5-t20-diagnostic-r3`
- Root: `~/AIorchestrator/m5-t20-diagnostic-r3-20261227T081908Z`
- SQLite DB, WAL and SHM: `state.db`, `state.db-wal`, `state.db-shm` preserved unchanged.
- Fixture/candidate ref/output: `slots/t20-s01-p1-r1-c/fixture`, candidate
  `b23440545da3f25ace33584c05e8aabf581fb00a`, output hash
  `386d71312c4f44a9a8812bdada539a8ea760dc875f3ad57dbb79d70a7175302f`.
- GO: `~/AIorchestrator/m5-t20-diagnostic-r3-owner-go-20261227.json`
  (SHA-256 `3d83c742297b6d17e7b2480f50ca05d0076e009c9a17f2f522ac604ed7e2fe59`).
- Lock: `~/AIorchestrator/m5-t20-diagnostic-r3-attempt.lock` (0600, consumed, preserved).
- Package: `~/AIorchestrator/m5-t20-package-r3` (manifest
  `60f16dc4d0b016014ba163fad27c07ce90bb42975f144daae85899d23c2322cb`).
- Quota before/after:
  `m5-t20-diagnostic-r3-quota-before-20261227T081902Z.json`,
  `m5-t20-diagnostic-r3-quota-after-20261227T082946Z.json`.
- Incident record: `~/AIorchestrator/m5-t20-diagnostic-r3-incident-20261227T082918Z.json`
  (SHA-256 `c49df707290e74f2eafbb14ced33aec1a6cb46d2493920c14fd3d2d8a7f1e9c4`).
- Historical R69 and previous campaigns were not modified.

The DB state (`campaigns=open`, slot 1 `running`, run `running`, task `verifying`)
was **not** hand-modified, resumed, replayed or reconciled.

## What R3 demonstrated

- P1 planner completed.
- The R2 `mandatory prompt exceeds context budget` blocker was overcome: the
  developer prompt composed within the R3 budget.
- Developer attempt 1 ran and produced candidate
  `b23440545da3f25ace33584c05e8aabf581fb00a` (attempt
  `att_gkttt9mxkh51g4gbq9zg`, status `succeeded`, 52 observed calls, observed
  cost `0.06611161 USD`, zero unknown/expected/pending).
- Verification, review and delivery were incomplete; no gate result, review,
  verification manifest or delivery manifest exists.
- The runner was terminated externally by the execution harness timeout
  (SIGTERM after 600 s), while P1 task verification was running.
- Therefore **no definitive functional conclusion** about T20 R3 or the fix is
  possible from this trial; only the bounded pre-verification progress above is
  demonstrated.
