# M5 operations runbook (capacity, incidents, backup, install/rollback)

Status: operational procedure recorded 2026-12-18. No campaign is authorized
or running under this document. Historical M5 evidence and R12 fixtures remain
preserved and untouched. Commands below are for a future owner-approved window
or disposable test data, never for clearing an existing unknown reservation.

## 1. Sizing and capacity guard

| Control | Value | Enforcement |
|---|---:|---|
| Preflight free space | `>= 45 GiB` | `python3 scripts/m5/disk_guard.py --preflight PATH` |
| Hard slot floor | `>= 15 GiB` (`16106127360` bytes) | `vibe m5 init --min-free-bytes 16106127360`; runner guard before VM preparation/admission |
| Retained evidence budget | `<= 18 GiB` | `scripts/m5/disk_guard.py` retained inode accounting; stop before admitting next slot |
| SQLite/system reserve | `>= 10 GiB` | part of slot floor; never improvised cleanup |
| Persistent C domain | one `20 GiB` VM | reused across slots; preserved at campaign end |

Preflight checklist before any future admission:

1. `git status --short` clean on the frozen candidate commit; clean-checkout
   `GOTOOLCHAIN=go1.27.5 make check` green.
2. `python3 scripts/m5/disk_guard.py --preflight <campaign-root>` returns the
   free bytes and is at least `45 GiB`.
3. Podman inventory contains only the owner-approved stopped default machine
   and no stale unrelated workers; no historical campaign VM/fixture is
   modified or deleted.
4. Exact protocol/freeze/configs/runner/binary digests and a new explicit owner
   GO reference the candidate commit; no historical GO covers it.

Hermetic evidence: `TestCampaignDiskPreflightAndAdmissionGuard`,
`TestFreeSpaceHelpersAndRefusals`, `TestPreflightRejectsUnknownOrActiveContainers`,
`TestOfflinePreflightFailureDoesNotConsumeAttempt`.

## 2. Monitoring and alert ownership

The owner/operator (Francesco Marconi) is the sole alert recipient for a live
window. Runner logs and the campaign report are checked after every slot and on
any non-zero exit. Alerts are raised on any of:

| Signal | Immediate action | Never do |
|---|---|---|
| Cost `unknown`, unexpected `expected` call, or open incident | Stop admitting new slots; preserve DB/logs/fixtures; inspect incident and ledger; require explicit owner resolution | Do not clear reservation, retry provider, or mark slot evaluated |
| Provider 401/403/429, stream over cap, or timeout | Stop before next slot; preserve raw diagnostic metadata; check incident accounting; request new owner decision before retry | Do not retry with a different provider or raise caps implicitly |
| SQLite `database or disk is full` or write failure | Stop loop; preserve state DB and backups; check free space; do not delete historical evidence | Do not restart writes against a partial or missing DB |
| Journal/audit mismatch, missing container, or unknown-effect inventory | Quarantine and stop; preserve runtime evidence; owner/escalation review | Do not stop/remove unknown containers to make preflight pass |
| Worker crash, non-zero exit, or uncertain termination | Verify containment outcome; if unproven, leave fail-closed quarantine; inspect preserved stdout/effects | Do not replay the intent or reuse its slot |

Known safe outcomes for the injected fault classes are pinned by hermetic
tests: `TestGatewayArmCOverCeilingLeavesUnknownWithReservation`,
`TestGatewayCampaignGuardRecordsUnknownWhenUsageUnavailable`,
`TestCampaignObserveWriteFailurePreservesExpectedReservation`,
`TestGatewayObserveWriteFailurePreservesExpectedReservation`,
`TestOfflineLauncherNonZeroExitContainedWithDiagnostic`,
`TestOfflineLauncherInvalidStreamPreservesDiagnosticWithoutQuarantine`,
`TestPipelineContainedInvalidStreamAbortsAndNextRunProceeds`,
`TestApprovalCommitCrashConsistency`, `TestCompletionCommitCrashConsistency`,
`TestCampaignSecondCSlotAuditsHistoricalRootsAndReachesWorker`,
`TestCampaignSecondCSlotPausesOnlyWhenHistoricalEffectsResolved`, and
`TestCampaignDeadlineDuringSecondReviewRecordsUnknownAndPreservesCandidate`.

## 3. Controlled stop

The campaign loop stops **before** admitting the next slot when any guard,
preflight, admission, or SQLite write fails. The next slot stays `pending`,
the report is rendered, and every fixture/DB/log/stage/VM is preserved. Do not
use force-cleanup to continue a run. A stop with an open unknown/expected
effect is not a failure to reconcile manually; it is the fail-closed result.

## 4. Backup and restore on test data

The migration backup path uses `VACUUM INTO` and is covered by
`TestMigrationVersionsAndBackup` and `TestMaybeBackupNeverCollides`. For an
operational copy, run against a disposable copy or an owner-approved paused
window:

```sh
# 1. Backup snapshot to a new file (never overwrite the active DB).
sqlite3 state.db "VACUUM INTO '/path/to/state-backup-<stamp>.db'"
chmod 600 /path/to/state-backup-<stamp>.db
sqlite3 /path/to/state-backup-<stamp>.db "PRAGMA integrity_check;"
sha256sum /path/to/state-backup-<stamp>.db

# 2. Restore verification on a new path, never over the active DB.
cp /path/to/state-backup-<stamp>.db /path/to/restore-test-<stamp>.db
sqlite3 /path/to/restore-test-<stamp>.db "PRAGMA integrity_check; PRAGMA user_version;"
# Inspect counts and migrations in a disposable copy, then start a new test
# process pointing only at the restored copy.
```

No restore is complete until integrity, schema/version and expected
campaign/run counts are observed on the copy. A failed backup/restore stops
the window; the original DB remains authoritative and is never overwritten or
deleted.

## 5. Install, upgrade and rollback of the candidate binary

1. Build from a clean checkout of the frozen commit using the pinned Go
   toolchain (`GOTOOLCHAIN=go1.27.5 make check` first), and record SHA-256 of
   the resulting `vibe` host binary, Linux ARM64 guest controller and relay.
2. Install into a versioned directory (for example
   `bin/<commit>/vibe`), verify SHA-256 and `vibe version`, and switch only by
   updating the path/symlink after the gate and owner GO. Never publish or
   upload artifacts automatically.
3. Keep the previous versioned directory intact until the new window passes
   its preflight and at least the first controlled slot. Rollback means
   switching the path/symlink back to the recorded prior binary; do not
   downgrade an already-migrated DB or reuse a historical campaign identity.
4. Record the active path, binary digests, protocol/config digests and rollback
   target in the window log. If digest, version or gate differs, stop and
   obtain a new owner decision.

Current hermetic evidence for install artifacts: `make check`, `make dist`
packaging verification (`SHA256SUMS.txt` and installed binary `version`), and
`safe build/controller/relay` digest checks in `scripts/m5/run-measured-*.py`
and `tests/phaseb_scripts_test.go`. An isolated clean-host-root rehearsal of
backup/restore, versioned install, digest-checked upgrade and rollback was
executed on 2026-12-19; see
[M5-EXTERNAL-FIX-REHEARSAL](M5-EXTERNAL-FIX-REHEARSAL.md) and external evidence
`~/AIorchestrator/m5-ops-rehearsal/20261218T225548Z`. It was not a separate
physical clean host and did not touch production/Podman/provider state.
