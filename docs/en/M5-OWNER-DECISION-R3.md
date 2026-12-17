# M5 R3 preparation record — final GO pending

Status: preparation record on 2026-12-17 after the R2 follow-up fixes. **No
measured run and no live recovery injection is authorized by this record.** The
R2 GO applied only to commit `73ae650889c957018f7318f93ec32868d63cb068` and
does not transfer to the corrected candidate. The historical `m5-measured` and
partial `m5-measured-r2` campaigns remain closed and immutable.

## Work recorded

- R2 defect fixes are in code candidate
  `fc43c3cc529c8ccd1363cdad02c75ae5065cad19`:
  - I150: reviewer intent baseline follows the latest candidate's recorded
    parent baseline on retries; candidate parent verification remains strict.
  - I151: planner verification steps remain single shell-free allowlisted
    commands; prompt/error explicitly forbid `=` and flags such as
    `-count=1`, with no weakening of shell-operator rejection.
  - I152: prospective measured arm A/B normalized chat ceiling is 2 MiB
    (R2 slot 11 stream was 67 bytes over the old 1 MiB cap); raw 64 MiB cap,
    0.25 USD preventive reservation and fail-closed unknown behavior remain.
- R3 draft protocol: [M5-PROTOCOL-R3](M5-PROTOCOL-R3.md), body SHA-256
  `e49d0577978f2459ca7e768bf463ac9273d81b62eb52d0e79c8ecfc28dc62a6f`.
- R3 draft freeze: [M5-FREEZE-R3](M5-FREEZE-R3.md), file SHA-256 EN
  `200a83231796cf46e64f8faab1b2d71da3e9a82f190ed16753af6bb0292c78df`.
- R3 arm C static config manifest: `da66235f014ae2c7aa11fb3f949c1403acb19c92e3cc6b0f225be8a1d55a255a`.
- Live recovery injections `M5-R1`–`M5-R4`: still **zero executed**; plan in
  [M5-LIVE-RECOVERY-INJECTION-PLAN](M5-LIVE-RECOVERY-INJECTION-PLAN.md).
  Execution requires a separate dated owner protocol/freeze, dedicated
  budget/window and explicit GO.

## Decision still required

The owner must review the exact R3 candidate commit, protocol/freeze digests,
clean-built binaries, arm C config manifest and recovery plan, then record an
explicit final GO or NO-GO for R3 and separately for live recovery execution.
Until then only hermetic tests and evidence preservation are allowed.
