# M5 public baseline gap evidence

Recorded 2026-12-15. These five tests are public admission checks, not protected evaluator tests. They were run in temporary clones at the commits listed in [the corpus register](../../../docs/en/grill/M5-CORPUS-REGISTER.md). Each repository's original `go test ./...` passed before the gap test was added. The gap test files are stored as `.go.txt` so Vibe's own `go test ./...` does not treat them as packages. To reproduce, copy the file to the listed destination in a disposable checkout at the exact commit, then run the listed command. The source repositories are third-party projects; do not commit these test files upstream.

| ID | Copy test to candidate checkout | Command | Expected baseline failure observed |
|---|---|---|---|
| P1 | `internal/cli/m5_gap_test.go` | `go test ./internal/cli -run '^TestM5StrictDuplicateInputRefusal$' -count=1` | Ordinary reconciliation passes; strict mode returns `unknown flag: --fail-on-duplicates` instead of `DUPLICATE_INPUT` |
| P2 | `internal/api/m5_gap_test.go` | `go test ./internal/api -run '^TestM5RoomCannotBeBookedTwice$' -count=1` | Second booking gets 201, expected 409 |
| P3 | `internal/index/m5_gap_test.go` | `go test ./internal/index -run '^TestM5EqualTimestampContentChangeIsReindexed$' -count=1` | Changed note content yields update count 0, expected 1 |
| P4 | `cmd/migrator/m5_gap_test.go` | `go test ./cmd/migrator -run '^TestM5UpgradeYAMLConfigToJSON$' -count=1` | CLI reports `unknown command "config:upgrade"` |
| P5 | `internal/in/http/api/handlers/stock/m5_gap_test.go` | `go test ./internal/in/http/api/handlers/stock -run '^TestM5StockReservationEndpointExists$' -count=1` | Reservation endpoint returns 404, expected 201 |

P1, P4 and P5 pin a new public interface in addition to the missing behavior. P2 and P3 exercise existing interfaces. A passing result after implementation must also satisfy the rest of the [PRD corpus](../../../docs/en/grill/M5-PRD-CORPUS.md), not merely change the failing assertion. The independent evaluator must prepare separate protected tests and review that each criterion is observable. These public gap tests cannot be used as hidden tests.

Additional public PRD-derived checks for the blockers observed in R22 are in
[`public/`](public/README.md), with tracked control-candidate patches under
`public/controls/` verified green by `scripts/m5/verify_public_controls.py`.
They are separate from the protected rubric; baseline checks and the hardened
C-cycle integration are recorded in
[M5-PUBLIC-PRD-CHECKS](../../../docs/en/M5-PUBLIC-PRD-CHECKS.md).

## P3 incremental CLI counts (2026-12-28)

The R16 delivery used incremental reconciliation for text but rebuilt the index for JSON.
The CLI and binary tests still expected all existing notes as additions. FR-01 requires
an edit to count as an update and FR-02 preserves no-op behavior. I251 adds a trusted
run-only test in future T20 configurations. It covers the first import, a same-size edit
with restored mtime, and an unchanged scan via the alias. The task workspace excludes it.

The reference patch applies only to the exact R16 P3 candidate. It shares the operation
between the two output formats and corrects both stale expectations. Never apply the
patch automatically to generated candidates. A patched export is a separate, unsigned
diagnostic input and cannot replace the original result or count toward qualification.

To reproduce from the integration repository on the original offline host, use a fresh
temporary directory. The last command requires the previously verified evaluator seal.
The public test runs on a separate copy to keep the diagnostic input unchanged.

```bash
set -eu
base="$HOME/AIorchestrator"
root="$base/m5-t20-diagnostic-r16-20261228T174109Z"
repo="$root/slots/t20-s01-p3-r1-c/fixture/run/execution-repo"
rev=87f8c047c987511152b4101389822175714f9db5
p="$PWD/tests/benchmark/m5/public/p3"
w=$(mktemp -d)
echo "$w"
mkdir "$w/input"
git -C "$repo" archive -o "$w/source.tar" "$rev"
tar -xf "$w/source.tar" -C "$w/input"
(cd "$w/input" && git apply --unidiff-zero --check "$p/r16_reindex.patch" &&
 git apply --unidiff-zero "$p/r16_reindex.patch")
cp -R "$root/modcache/P3" "$w/mod"
export PATH="$HOME/sdk/go1.27.5/bin:$PATH" GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMODCACHE="$w/mod" GOCACHE="$w/cache"
cp -R "$w/input" "$w/public"
cp "$p/m5_public_test.go.txt" "$w/public/internal/cli/m5_public_test.go"
(cd "$w/public" && env -u NO_COLOR TERM=xterm-256color go test -mod=readonly -p 1 ./...)
python3 -B -c 'import sys,pathlib; sys.path.insert(0,"scripts/m5"); import t20_evaluator as ev; sys.exit(bool(ev.verify_protected_seal(pathlib.Path.home()/"AIorchestrator/m5-protected")))'
sh "$base/m5-protected/runner/run.sh" P3 "$w/input" "$w/raw.jsonl"
```
