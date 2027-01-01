# M5 T20 offline preflight and hermetic operational evidence

Date: 2026-12-27. No provider call, live probe, VM launch, spend or live
campaign was executed. All builds/checks/tests are offline/hermetic.

## Freeze identity

- Candidate product commit read from the real package manifest:
  `93ceb4b0007e9bf4149cb98e129a3ff62c05272c` (40-hex full commit; product
  tree `internal/`, `cmd/`, `verification-recipes/`, `go.mod/go.sum`,
  `Makefile`, `scripts/check` unchanged after candidate).
- Final executable packaging commit: `bf535f1`
  (`bf535f12e5c414b81bf96845a93cdcd3c5a20a42`); prior freeze-compatibility
  commit `6bfc963e3ec7b6c94fc34e88faa76152a0e9b31c` (`6bfc963`):
  - `t20_prepare_package.py` resolves candidate refs with
    `git rev-parse --verify <ref>^{commit}` plus commit-type verification,
    rejects missing/ambiguous/non-commit refs and writes only the full 40/64-hex
    commit.
  - Offline preflight and `--validate-only` reject abbreviated/non-canonical/
    missing/non-commit package candidate commits; owner GO keeps strict full
    hash validation.
  - Multi-task review/verification evidence validates each task's own
    verification manifest candidate/baseline/identity/status/hash and durable
    run-scoped result, consecutive integrated chain to the final integrated
    head/expected candidate, candidate existence/ancestry in the workspace
    repository, and delivery intent result candidates in the integrated
    ancestry instead of requiring every task to point at the final candidate.
- Final freeze documentation commit: documentation-only update after `bf535f1`;
  package manifest pins `bf535f1` as packaging head.
- Package persistent root: `~/AIorchestrator/m5-t20-package` (no live state DB,
  root or journal).

## Clean-tree preflight result

`PYTHONDONTWRITEBYTECODE=1 python3 scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package`
returned **PASS** with errors `[]`; `worktree_clean=true`; candidate ancestor of
HEAD; only allowed packaging paths changed after candidate.

- Package manifest SHA-256 `9f8583388afb7bb59e45f576b8e7ebb62db28b1b8c999dc05dc21dbc51ec5e71`
- Candidate commit in package manifest `93ceb4b0007e9bf4149cb98e129a3ff62c05272c`
- Configs manifest SHA-256 `ea892a535bacb2373cd9abee31ab6e2ef4dbb17792753ff6ebe8edccc537ae05`
- Configs manifest.sha256 `28bd54de9378818a4076e1f1864833a90db192aadeda664321b28026a86a66ab`
- Protocol SHA-256 `b45055de49e6fa186fb4ff59556f9ae7ceb2ed9f2be8d050af64fc85123c24c0`
- Run order SHA-256 `7e9284f800c0cf7e5e6bb41e1b8b0ec0f7d746e619159779ac2c7351aabbdb81`
- Recipe manifest SHA-256 `729174de293761a1d7e384629ee568909a191029102e50041263d570b2a7e741`
- Runner SHA-256 `0349094f12e3ed3712c327c2db41807b704d46cbce1641f8b72409327f40547b`
- Policy SHA-256 `5f27c9770cd0167406290b26c5d5e2db2d876cc76a5e5b0d08ffd6b5f4965016`
- Modules: capacity `b882ed21d8c840e5d222174354d1d64f65527ceda80945642f8affce099bdce2`;
  evaluator `79803699e13d5ab16c19d8192456120e642b202c515ba492876cae0ff8f6410c`;
  isolation `f547606a462a5c5861acc1de9fde5533748eb2d5c07c4477ee6fc363f0c00751`;
  preflight `47b459eeedfa5f32e0e435a36d67aca2855e4d89f39596a67ddbc5a4c8557df9`;
  protocol `b45055de49e6fa186fb4ff59556f9ae7ceb2ed9f2be8d050af64fc85123c24c0`;
  renderer `43d0cc0100443033b145355a0bcecb82e7d33c5711572c3f45372d20372f23ef`;
  runner `0349094f12e3ed3712c327c2db41807b704d46cbce1641f8b72409327f40547b`.
- Host binaries: `vibe` `f53126979303859738a73a32cd22cfd0442297b0c07746bcee1c526969f546f5`;
  `m5-quota-probe` `1d6f246dbabc82d68a8a3cea1a36dc8f34c35566e63658ac008a079b2629b7f4`.
- Guest/relay ELF ARM64: `vibe-phaseb-linux-arm64`
  `5329c73a68a7566016aacd879bf467f53518dcd78b90c53b7a50c9e6e9e77595`;
  relay `37d923e0a180c590545041f964943bd7e3a3f4cf2795633468f01268f993c7e7`.
- Persistent inputs verified unchanged: opencode, helper, images, protected seal.
- Capacity policy unchanged: offline 2 GiB; preflight 24 GiB; slot floor 16 GiB;
  retained cap 10 GiB; transient VM growth headroom 12 GiB; SQLite/system margin
  2 GiB.

## Freeze compatibility regression evidence

- Candidate normalization: `93ceb4b` resolves to full
  `93ceb4b0007e9bf4149cb98e129a3ff62c05272c`; nonexistent, ambiguous
  branch/tag and non-commit blob references are rejected.
- Package manifest: abbreviated candidate rejected by `validate_offline`
  (shared by offline preflight and `--validate-only`); full candidate accepted.
- Synthetic GO on hermetic package: full commit with actual digests accepted;
  abbreviated commit rejected; different full commit rejected.
- Definitive-package compatibility probe (temporary fixture only, no repo GO
  document, no real identity/signature, no live path/probe): `load_owner_go`
  against `~/AIorchestrator/m5-t20-package` returned **GO_SCHEMA_VALIDATION_PASS**
  with full candidate and actual package/protocol/runner/policy/run-order/
  configs digests; all 21 single-field mandatory mutations were rejected.

## Multi-task regression evidence

Hermetic test uses a temporary real Git repository with three concatenated
candidate commits A->B->C, production SQLite migrations, three approved tasks
with per-task attempts, reviews, task-scope verification manifests, durable
execution results, final integrated head and delivery manifest:
- valid chain A->B->C accepted with per-task candidates and valid delivery;
- previous candidate legitimately integrated (baseline chain and Git ancestry);
- foreign candidate, wrong-attempt review, altered verification manifest
  JSON/status, final candidate differing from integrated head, result of another
  run, and non-applicable delivery rejected;
- intermediate task with REWORK on an earlier attempt followed by valid final
  approval accepted.

## Hermetic test evidence

- `tests/m5_t20_runner_hermetic.py`: fake-dependency positive/GO/operational
  stop-policy path through `execute_campaign` (`T20_HERMETIC_RUNNER_TESTS_OK`).
- `tests/m5_t20_operational_tests.py`: real `LiveDependencies`/`execute_campaign`,
  production SQLite migrations, temp Git repos, sealed evaluator verification
  and bridge, review/verification/delivery strictness, Podman/process fail-closed
  and inventory teardown, freeze-compatibility and multi-task regressions
  (`T20_OPERATIONAL_TESTS_OK`).
- `GOTOOLCHAIN=go1.27.5 make check`: **GATE GREEN**, coverage 79.4% (floor 79%),
  no production function at 0%, 208 invariants across all eight categories.
