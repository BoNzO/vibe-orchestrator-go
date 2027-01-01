# M5 R3 remediation: disco, path candidati ed effetti outstanding

Ultimo aggiornamento: 2026-12-17

`m5-measured-r3` remains a closed blocked campaign. Its state DB, logs,
fixtures, six signed terminal verdicts, the blocked slot 7 running/expected
reservation and the 38 pending slots are preserved unchanged. This record
covers the three follow-up fixes and the prospective controls before any new
campaign.

## 1. Disk exhaustion during slot 7

R3's SQLite commit failed with `database or disk is full (13)` while slot 7
was observing provider usage; the gateway request and campaign call stayed
`expected` with reservation `0.294912 USD`, the slot stayed `running`, and the
coordinator blocked further admission. After owner-authorised cleanup of
stopped historical Podman VMs (only old dry-run/M2/R2-R9 machines; no DB,
logs or evidence), free space on `/System/Volumes/Data` rose from ~6.5 GiB to
~87 GiB (now ~89 GiB).

Space reconstruction (owner-local evidence outside the repo):

- R3 root: `3.0 GiB` total -> `modcache` `2.1 GiB` (P1 810 MiB, P2 609 MiB,
  P3 737 MiB), `slots` `883 MiB` (terminal/partial slot workspaces, up to
  ~722 MiB per C slot), `bin` `13 MiB`, `logs` `3.2 MiB`, `state.db`
  `568 KiB`, `evaluation` `144 KiB`, `closure` `48 KiB`.
- The main consumer was historical stopped Podman machines not removed by
  earlier dry-runs: 15 machines (`vibe-m5-dryrun`, `vibe-m5-r2`..`r9`,
  `vibe-m2-*`), roughly 40-80 GiB of raw VM disks; `podman-machine-default`
  was kept.
- Sizing for 45 slots: ~15 C slots at <=0.7 GiB evidence + 30 A/B slots at
  <=0.4 GiB + ~4 GiB module cache + logs plus ~5 GiB transient VM disk per C
  slot gives a conservative ~33 GiB consumption and 48 GiB frozen minimum.

Controls implemented:

- `vibe m5 init --min-free-bytes N` persists `campaign_disk_limits.min_free_bytes`
  (migration 0026). `Start` checks the database filesystem before creating the
  campaign; every `AdmitRun` checks it before changing a pending slot.
  Insufficient space returns `ErrInsufficientDiskSpace` and leaves the slot
  `pending`, so the runner stops the loop without admitting a partial slot.
- `scripts/m5/disk_guard.py` (`DEFAULT_MIN_FREE_BYTES = 48 GiB`) is the runner
  preflight/between-slot guard, called before VM preparation and between
  slots. Future measured runs must pass `--min-free-bytes 51539607552` and
  call the guard before each slot.
- Write-failure regression: SQLite triggers forcing `database or disk is full`
  prove `ObserveCall` rolls back atomically and the expected call/reservation
  remain counted and block completion; both ledger-level and gateway-level
  tests pin it, and a later explicit unknown observation retains the
  reservation.

## 2. Unsafe candidate path in C slot 3

The worker produced `expected_files` entry
`engine/parser/ (duplicate counting helper, if needed)` from descriptive plan
prose. Plan acceptance validated only `contracts.ValidateWorkspacePath`
(relative/canonical), while `workspace.candidatePath` rejected commas later
at worker admission. Fix (I153): `workspace.ValidateCandidatePath` is exported
and `ValidatePlanForRun` validates every expected file with the same portable
candidate predicate before plan approval/storage, so invalid plans are
rejected (run parked, no approval, no attempt) and never normalized into a
different path. Valid parenthesized/bracketed route paths remain accepted.

## 3. Residual `candidate expected` effect in C slot 5

In slot 3 the pipeline recorded `ExpectExecutionEffect("candidate")` before
`ImportCandidate`; refusal of the unsafe path left the intent `authorized`
with an `expected` candidate effect. `pauseWallAfterPlan` is database-global
and correctly refused slot 5 (`wall pause refused: 1 outstanding records`).
Fix (I154): candidate changes are validated with
`workspace.ValidateCandidateChanges` before admission/intent/effect creation
in `offline.Pipeline.ExecuteSettled` and before `BeginTaskAttempt` in
`executeOfflineTask`; an invalid path now fails with zero intents/effects.
The wall pause remains global, pinned by a two-run same-DB regression where
the first C plan fails invalid, a second C plan pauses once history is clean,
and a historical unresolved expected effect still blocks a third C plan until
observed.

## Verification

- Failing reproductions: plan acceptance accepted the comma/prose path before
  I153; invalid pipeline path test left `intents=1 effects=5` before I154;
  disk/write-failure tests pin the new guard and atomic rollback.
- `GOTOOLCHAIN=go1.27.5 make check` green on clean commits `7e63bbf` and
  `74da716`, and on this remediation commit; coverage floor remains 79%.
- Signed R3 verdicts and closure evidence remain immutable.

## Recovery live status

`m5-recovery-r1` is the separate namespace with owner-approved cap
`3.21 USD` total / `1.00 USD` per case. Recovery R1 protocol/freeze and results
are recorded in `M5-RECOVERY-PROTOCOL-R1.md`, `M5-RECOVERY-FREEZE-R1.md` and
`M5-RECOVERY-R1-RESULTS.md`: M5-R1, M5-R2, M5-R3 and separately M5-R4 are PASS
live, actual recovery spend `0.00 USD` (synthetic/mock), with signed verdicts
and manifests outside the repo; release designation remains separate.
