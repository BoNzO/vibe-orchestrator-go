# CLEANUP proposal — reject a non-reference Go SDK at gate entry

- **Status:** proposed (I166); the control is implemented in this slice, while
  the owner decision and the separate full-regression verification are
  recorded independently per I166.
- **Failure references:**
  1. 2027-01-01, Fase 1 commit (`feat(prd): add optional pre-plan intent
     preview`): the pre-commit hook ran the gate with the default Go 1.27.4;
     `govulncheck` blocked the commit, which succeeded only after prepending
     `$HOME/sdk/go1.27.5/bin` to `PATH`.
  2. 2027-01-01, Fase 2A gate: `make check` started with Go 1.27.4 from the
     default `PATH`, differing from the CI reference Go 1.27.5, and the mismatch
     surfaced only at the scanner step instead of at entry.
- **Hypothesis:** the shared gate entry does not validate the local Go SDK
  against the CI reference, so `PATH` drift is discovered late and wastes
  build/scanner work before the mismatch is reported.
- **Affected invariants:** I166 (traceable recurring-failure proposal and
  regression), I343 (shared gate rejects a non-reference SDK before tool,
  build and scanner steps); the local toolchain contract requires CI and local
  Go 1.27.5 while the product minimum stays Go 1.25.
- **Decision on the proposed control:** adopt a single probe in
  `scripts/go-sdk`, invoked by `scripts/check`, which is already the common
  entry of `make check` and the pre-commit hook. The hook does not call the
  probe directly, so a commit with staged changes runs exactly one probe and a
  message-only amend keeps the existing fast path. `scripts/go-sdk` reads the
  pinned CI `go-version`, probes `GOTOOLCHAIN=local go env GOVERSION` even when
  the caller starts with another `GOTOOLCHAIN`, and fails before tool setup,
  build, cache or scanner with detected version, required version and the exact
  `PATH` correction. No toolchain download or implicit install occurs; `go.mod`
  minimum Go 1.25 is unchanged.
- **Regression case:** `tests/go_sdk_gate_test.go` rejects a fake Go 1.27.4
  after only the version probe (both `scripts/go-sdk` and `scripts/check`),
  accepts Go 1.27.5 with `GOTOOLCHAIN=auto` from the caller, checks the single
  probe/fast-path invariant, and `TestCheckRejectsLoweredCoverageFloor` drives
  the gate through the fake Go 1.27.5 with the fixture workflow to the ratchet
  refusal (`coverage floor decreased`). `TestPreCommitHookIsolatesLinkedWorktree`
  keeps the linked-worktree hook fixture working.
- **Red → green evidence:**
  - Red before the fixture fix: `go test ./tests -run
    '^TestCheckRejectsLoweredCoverageFloor$' -count=1` failed with
    `scripts/check: line 15: ./scripts/go-sdk: No such file or directory`,
    stopping before coverage measurement.
  - Green after the fixture provides executable `scripts/go-sdk`, the CI
    workflow file, a fake Go answering `go1.27.5` for `env GOVERSION` while
    keeping `env GOBIN` and the other simulated commands: the same test passes
    at the ratchet (`coverage floor decreased` for 85 → 79).
  - Direct rejection: Go 1.27.4 exits nonzero with
    `Go 1.27.5 required; detected: go1.27.4. Fix PATH: export
    PATH="$HOME/sdk/go1.27.5/bin:$PATH"` and only `env GOVERSION` was invoked;
    Go 1.27.5 proceeds to the complete gate.

Reference: [invariants](INVARIANTS.md) I166 and I343.
