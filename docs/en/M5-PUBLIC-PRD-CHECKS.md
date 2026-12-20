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
through their public PRD gap checks. The future live protocol should make these
public checks available as visible requirements while keeping the independent
protected evaluator sealed.
