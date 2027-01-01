# M5 public PRD-derived checks (not protected rubric)

Date: 2026-12-20. Status: public developer checks only; no protected rubric
cases were exposed or copied. No live provider call or campaign was run.

Added public PRD-derived checks under `tests/benchmark/m5/public/`:

- **P1** (`p1/m5_public_test.go.txt` → `internal/cli/m5_public_test.go`):
  strict duplicate refusal on left/right exposes observable `DUPLICATE_INPUT`,
  identifies the grouping key, and writes no output.
- **P2** (`p2/m5_public_test.go.txt` → `internal/api/m5_public_test.go`):
  missing room is rejected without booking; second cancellation is refused and
  the slot can be booked again.

These files are copied into disposable baseline/candidate checkouts, never
committed upstream and never used as hidden tests. Verified on pinned
persistent baselines with `GOTOOLCHAIN=go1.27.5 GOPROXY=off` in disposable
copies:

- P1 public check: **red at baseline** (`unknown flag: --fail-on-duplicates`).
- P2 public checks: **red at baseline** (second cancel `204`, missing room `201`).
- P3–P5 existing public gap checks were re-run read-only on baselines and
  remain **red at baseline** as expected:
  - P3 equal-timestamp content edit `Updated: 0`;
  - P4 `unknown command "config:upgrade"`;
  - P5 reservation route `404`, want `201`.

No protected rubric file was read for these checks; P3–P5 were verified only
through their public PRD gap checks. The R23 protocol makes these public checks part of the hardened C candidate
cycle while keeping the independent protected evaluator sealed.


## Control candidates and green branch

Green control candidates were verified on disposable copies of the pinned
persistent P1/P2 baselines using the tracked patches in
`tests/benchmark/m5/public/controls/` (`p1.patch`, `p2.patch`). The P1 control
implements strict duplicate refusal with observable `DUPLICATE_INPUT` and no
output publication; the P2 control implements required room validation,
second-cancel refusal and the room/stylist/idempotency behavior. With the
public test files copied into their target paths, both public suites pass:

- P1: `go test ./internal/cli -run '^TestM5PublicDuplicateInputCode$' -count=1` -> PASS.
- P2: `go test ./internal/api -run '^TestM5Public' -count=1` -> PASS.

Reproduce in disposable copies with
`GOTOOLCHAIN=go1.27.5 python3 scripts/m5/verify_public_controls.py`
(optional `--baseline-root`). The script validates the pinned baselines first
and never modifies the repository or baselines. Current digests:

- `controls/p1.patch`: `2b9f484d684f12685a20dbc982b7da88101f673dca34344a96603bf42a22ec0b`
- `controls/p2.patch`: `f0962e71c676205c3b88585c2c889f463913a1c920334f0b55395a6688842354`
- `p1/m5_public_test.go.txt`: `e6059cdd7b1dfb400f4735eeaf322f6fe784441b5877bc78c317f6e7af187295`
- `p2/m5_public_test.go.txt`: `d9a6b213521b85ba0b97f9dea632bb5bd81b590f465f9dc13f8ddf20dea0a02a`

## Integration in the hardened C candidate cycle

Public tests are installed as trusted copies under the fixture protected-test
root and bound in the policy identity (same hash/restore path as other trusted
copies; the sealed protected rubric remains separate). R23 policies include
public checks in both task and run scope, so `go test ./...` runs them on the
disposable candidate snapshot.

- **Verification:** each trusted check captures a bounded, redacted
  `output_excerpt` in the manifest (`CheckResult.OutputExcerpt`), which the
  hardened task verifier persists on the failed gate result.
- **Review/rework:** the reviewer gate summary includes the failed finding and
  `loadTaskGateFeedback` feeds the latest attempt's failed public finding into
  the next developer prompt. A red task gate does not reach approval.
- **Completion:** a failing run-scope public check produces a failed run
  manifest, so `CheckRunCompletion` refuses completion and no
  `run.completed` event or delivery manifest is written.

Hermetic proofs are pinned by `TestRunnerRecordsBoundedRedactedCheckFinding`,
`TestTaskGateFeedbackFeedsNextDeveloperPromptFromLatestAttempt`,
`TestHermeticPublicPRDCheckFeedsAgentAndBlocksRunCompletion` and, for two
consecutive domains with settlement plus upstream timeout before usage,
`TestHermeticTwoDomainSettlementAndUpstreamTimeoutFailsClosed`.
