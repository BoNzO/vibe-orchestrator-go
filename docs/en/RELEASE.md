# Release process

**Applies to:** Vibe Development Platform v1 (Go 1.23+; cross-platform builds, Linux-first supported execution under the hardening boundary in ADR 0028)

A release is a versioned, reproducible binary set plus the acceptance
evidence that the PRD checklist holds. No step publishes anything:
artifacts stay local until a human explicitly distributes them.

## 1. Version

`CORE_VERSION` (semver, e.g. `0.1.0`) is the single source of truth.
`vibe version` prints the stamped build version (`dev` when built
without stamps).

## 2. Pre-release gates (all must be green)

```sh
git status --short          # must be clean
make check                  # format, build, vet, lint, docs, tests -race, secrets, vuln
```

`make check` runs the hermetic suite, the docs contract, the
dashboard UI tests (`node --test tests/web_ui.test.cjs`), `golangci-lint`,
`gitleaks` and `govulncheck`; a missing pinned tool fails the gate.
CI runs the full gate on Ubuntu. The Windows job builds, vets, compiles all
tests and runs the Windows-specific identity tests (ADR 0028).

## 3. Release acceptance (§14 PRD)

| # | Check | How |
|---|---|---|
| 1 | Clean-repo init is non-destructive | `TestInitNonDestructive` + manual `vibe init` twice |
| 2 | Test PRD yields valid DAG + full coverage | `TestE2EFullRun` (fake CLI, hermetic) |
| 3 | Failing Y tests prevent approval | `TestExecuteTaskAttemptReworkPaths` (red gates → `rework`); approval only via `ApplyTaskApproval` on green gates |
| 4 | X APPROVE cannot override red gates | `TestApplyTaskApproval*` |
| 5 | Critical R findings block approval | `TestRunTaskReviewsCriticalBlocks` |
| 6 | Crash/restart never duplicates side effects | `TestRecoverRun*`: unknown attempts, fencing tokens |
| 7 | Scope/deletion/deployment need approval | config forbids auto commit/push/deploy; skip flow `TestSkipFlow` |
| 8 | Dashboard state + auth on mutations | `internal/web` tests (401/403/decision/skip/stream) + `web_ui.test.cjs` |
| 9 | Report has evidence + open requirements | `report` JSON/MD assertions in `TestE2EFullRun` |
| 10 | Unit/integration/contract/race/security gates | `make check` + Ubuntu CI; Windows compile/vet/identity checks |

## 4. Build the distribution

```sh
make dist   # cross-compiles linux/darwin/windows × amd64/arm64, writes SHA256SUMS.txt
```

Verify locally:

```sh
cd dist && (sha256sum -c SHA256SUMS.txt 2>/dev/null || shasum -a 256 -c SHA256SUMS.txt)
./vibe-<os>-<arch> version   # must print v<CORE_VERSION>
```

`CORE_VERSION` and the stamped version must match; `vibe version`
is the tie-breaker in bug reports.

## 5. Tag

```sh
git tag -s v$(cat CORE_VERSION) -m "vibe v$(cat CORE_VERSION)"
```

Signed tags only. Distribution of `dist/` artifacts is a separate,
explicit human step — never automatic.
