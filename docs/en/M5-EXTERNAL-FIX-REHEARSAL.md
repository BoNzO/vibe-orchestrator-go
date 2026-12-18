# M5 external fixture fixes and operational rehearsal

Date: 2026-12-19. Status: external reference fixes and isolated-host operational
rehearsal recorded; historical M5 campaigns, baselines, signed verdicts and R12
fixtures remain untouched. This record does **not** authorize or start a
campaign and does not change the release NO-GO status.

## 1. P1–P5 external fixture reference fixes

Workspace (outside this repository):
`~/AIorchestrator/m5-product-fixes/20261218T224438Z`. Each project was cloned
from the pinned baseline commit in `M5-BASELINE-LOCK.md` into a disposable
checkout, verified, and given a separate `fix/m5-p1-p5` branch. Baseline
commits remain immutable and clean. The protected 10/10 criteria per project
were used as verification oracle without generating campaign signatures.

| Project | Baseline | Fix commits on external branch | Protected criteria | Project suite |
|---|---|---|---|---:|
| P1 | `361889026b2c39504cce1982bcc084b49ceba161` | `11223b3` diagnostic code, `649cc7a` distinct exit status | 10/10 fulfilled | `go test ./...` PASS |
| P2 | `836b87a4b7edecebc8eee56438a11db778cc325b` | `a5c3297` domain/store validation + cancel, `35ac1a4` SQLite parity, `af46863` API room/idempotency contract | 10/10 fulfilled | `go test ./...` PASS |
| P3 | `1a14891bd27d46d4bacbe1164493d2d6ce4a4a41` | `4dbd695` default content-hash reconcile + rebuild counts, `646b53e` atomic reset and updated reporting | 10/10 fulfilled | `go test ./...` PASS |
| P4 | `90cdcde2a969a5a9f176f9116bfe7e91b153c1c8` | `c72f055` env interpolation parity, `67e2dac` atomic no-clobber writer, `20dbb87` `config:upgrade` command without DB | 10/10 fulfilled | `go test ./...` PASS |
| P5 | `bf11267da93ebdf53a9722c940d497be97d94454` | `e078caa` durable reservation schema/migration, `1934a66` reservation/release API and balance reporting | 10/10 fulfilled | `go test ./...` PASS |

Evidence logs are under the external workspace `evidence/baseline-P*.jsonl`,
`evidence/P*-final.jsonl` and `SUMMARY.md`. The fixes are reference/verification
artifacts; they are not merged into the frozen A/B/C corpus baselines. Any use
as new benchmark baselines would require a new corpus version and owner
decision.

## 2. Isolated clean-host operational rehearsal

Workspace (outside this repository):
`~/AIorchestrator/m5-ops-rehearsal/20261218T225548Z`. Rehearsal ran in a clean
fixture root with fresh clones, no historical campaign data, no Podman VM and
no provider calls.

| Scenario | Command / guard | Expected | Observed |
|---|---|---|---|
| Clean clone gate | `GOTOOLCHAIN=go1.27.5 make check` on clean clone `f154ebf` | gate green, clean status | GREEN, empty `git status --short`; log `clean-check.log` |
| Versioned install | build host binary from clean `6129dd0` and `f154ebf` clones; activate via `bin/active` symlink | binary digest recorded, `version` prints, active selects expected version | hashes recorded in `binaries.sha256`; both print `vibe 0.1.0`; active switched current |
| Upgrade | switch active symlink to current; verify digest | active current | active current, version/hash match |
| Tampered candidate | append byte to candidate, compare expected SHA-256 before switch | reject before switch | rejected (`expected=6f0f... actual=bb3b...`) |
| Rollback | switch active symlink back to previous | previous active, state unaffected | `active_now=prev`, version `vibe 0.1.0` |
| SQLite backup | `VACUUM INTO` new file, `chmod 600`, `PRAGMA integrity_check` | integrity ok, original hash unchanged | `ok`; original SHA-256 unchanged |
| SQLite restore on new path | copy backup to `restore-test.db`, verify rows | runs `completed/blocked`, unknown call `cost=0.108134` preserved, expected effect preserved | `2` runs, `1` unknown preservation row, `1` expected effect; `restore-checks.txt` |
| Failed backup | `VACUUM INTO` unwritable directory | non-zero failure, original unchanged | exit `14`, original SHA-256 unchanged |

Observed limits: this was an isolated clean fixture root on the current host,
not a separate physical clean host; no production/provider/Podman VM was
touched. Evidence is preserved in the external rehearsal workspace. The release
remains withheld pending a complete independently evaluated campaign and owner
GO.
