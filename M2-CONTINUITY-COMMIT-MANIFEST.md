# M2 continuity correction — future commit manifest

Base: `94712bebf40aae65597ae45050512d1a58265187` (`origin/master`, M2 milestone commit).
This manifest is a consolidation aid only. **No commit, merge, push or deploy was performed.**

## Scope
Continuity-registry atomicity, journal identity and read-only containment (ADR 0026), plus the
matching report/docs updates. No M2 redesign, no new ADR, no real provider call, no credential read,
no evidence deletion, and no change to `~/.vibe-execution-domain` or the four real journals.

## Files to include
| Action | Path | Note |
|---|---|---|
| modify | `internal/cli/offline_continuity.go` | account lock (`flock`), active token, atomic replace, identity (dev/inode), read-only `contain`, pending-WAL and post-query snapshot conservative containment, finalize compare-and-set |
| modify | `internal/cli/offline.go` | authoritative check-and-mark under the lock; lock/registry overlap guards |
| modify | `internal/storage/storage.go` | `OpenReadOnly` (`mode=ro`, `immutable=1`, `query_only`, no sidecars); refuses a non-empty WAL (`ErrJournalWALPending`) and `ReadOnlyUnchanged` detects a WAL/journal change after the containment query |
| modify | `internal/cli/offline_continuity_internal_test.go` | concurrency, contain-vs-admission/finalize, SIGKILL-at-rename, reset-after-crash, replacement identity, read-only journal, pending-WAL conservative contain, late-WAL snapshot regression |
| add | `internal/storage/readonly_internal_test.go` | invalid read-only opens, pending WAL, late WAL appearance and journal replacement |
| modify | `internal/cli/offline_continuity_test.go` | authority reset regression: blocked `run-plan` creates no DB and no authority |
| add | `internal/gateway/gateway_transitions_test.go` | was left untracked by `94712be`; passes the gate and must be committed |
| modify | `M2-FINAL-REPORT.md` | atomicity/identity/read-only verdict and consolidation note |
| modify | `docs/en/M2-SECURITY-ISOLATION.md` | lock/identity/read-only and pending-WAL containment |
| modify | `docs/it/M2-SECURITY-ISOLATION.md` | lock/identity/read-only and pending-WAL containment |

Exact patch: `M2-CONTINUITY-DIFF.patch` (9 files). Cumulative M1→M2 patch: `M2-FINAL-DIFF.patch` (50 files).

## Validation
- Targeted continuity tests: registry block/active/clean, concurrent updates (no lost entries),
  contain-vs-admission, contain-vs-finalize, SIGKILL during the registry rename, reset after a crash
  left `active`, journal replacement cannot clear a block, read-only contain leaves hash/mtime/size/
  sidecars unchanged, and pending-WAL containment is conservative (`ErrJournalWALPending`, main DB
  and WAL byte-identical, block preserved).
- `internal/cli` M1 crash matrix and admission/quarantine regressions: PASS.
- Synthetic live suite: 14/14 PASS.
- `make check`: **GATE GREEN**, coverage **80.0%** (floor 79), no unexecuted production function.

## Excluded (never commit)
`ADGR/`, `CONTEXT.md`, `M1-COMMIT-MANIFEST.md`, `M1-FINAL-DIFF.patch`, `M2-CONTINUITY-DIFF.patch`,
`M2-FINAL-DIFF.patch`, `PREMIUM_UX_V4.md`, `README-HARDENING.md`, `docs/en/grill/M0-*.md`,
`gateway.py`, `scripts/m0-git-probe.sh`, `vibe-hardening-final.zip`, `.vibe-m2-*` fixtures, and
`.opencode/opencode.json` (local LSP activation, unrelated to M2).

## Suggested commit
`fix(m2): serialize continuity registry and preserve journal identity`

