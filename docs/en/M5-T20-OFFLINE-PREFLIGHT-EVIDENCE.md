# M5 T20 offline preflight and hermetic operational evidence

Date: 2026-12-26. No provider call, live probe, VM launch, spend or live
campaign was executed. All builds/checks/tests are offline/hermetic.

## Freeze identity

- Candidate product commit: `93ceb4b` (`93ceb4b0007e9bf4149cb98e129a3ff62c05272c`);
  only packaging/runner/tests/docs commits after it; product tree `internal/`,
  `cmd/`, `verification-recipes/`, `go.mod/go.sum`, `Makefile`, `scripts/check`
  unchanged after candidate.
- Executable packaging commit: `ff30b30` (`ff30b302440cbff8145f7c7e42df931e5d12b3f7`):
  PRE_INIT/PRE_SLOT isolation split, independent sealed evaluator bridge,
  strict SQLite review/verification extraction, production-schema delivery
  manifest binding, fail-closed Podman/process inventory and inventory-based
  teardown, real `LiveDependencies` operational test suite.
- Final freeze documentation commit: documentation-only update after `ff30b30`;
  package manifest pins `ff30b30` as packaging head.
- Package persistent root: `~/AIorchestrator/m5-t20-package` (no live state DB,
  root or journal).

## Clean-tree preflight result

`PYTHONDONTWRITEBYTECODE=1 python3 scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package`
returned **PASS** with errors `[]`; `worktree_clean=true`; candidate ancestor of
HEAD; only allowed packaging paths changed after candidate.

- Package manifest SHA-256 `6438969ace8c5c29cc70a28758760b0f9fd7f296bb19b2a37f560d2d2a9add88`
- Configs manifest SHA-256 `ea892a535bacb2373cd9abee31ab6e2ef4dbb17792753ff6ebe8edccc537ae05`
- Configs manifest.sha256 `28bd54de9378818a4076e1f1864833a90db192aadeda664321b28026a86a66ab`
- Protocol SHA-256 `898e421e32186536d4a2edc6dfd015cb7006c9419d268666245dacb51d108296`
- Run order SHA-256 `7e9284f800c0cf7e5e6bb41e1b8b0ec0f7d746e619159779ac2c7351aabbdb81`
- Recipe manifest SHA-256 `729174de293761a1d7e384629ee568909a191029102e50041263d570b2a7e741`
- Runner SHA-256 `f726ff374f666860e20f3cea101ec7ce7062b4c23d882843b1211d4f46efd0e8`
- Policy SHA-256 `5f27c9770cd0167406290b26c5d5e2db2d876cc76a5e5b0d08ffd6b5f4965016`
- Modules: capacity `b882ed21d8c840e5d222174354d1d64f65527ceda80945642f8affce099bdce2`;
  evaluator `79803699e13d5ab16c19d8192456120e642b202c515ba492876cae0ff8f6410c`;
  isolation `f547606a462a5c5861acc1de9fde5533748eb2d5c07c4477ee6fc363f0c00751`;
  preflight `47b459eeedfa5f32e0e435a36d67aca2855e4d89f39596a67ddbc5a4c8557df9`;
  protocol `898e421e32186536d4a2edc6dfd015cb7006c9419d268666245dacb51d108296`;
  renderer `43d0cc0100443033b145355a0bcecb82e7d33c5711572c3f45372d20372f23ef`;
  runner `f726ff374f666860e20f3cea101ec7ce7062b4c23d882843b1211d4f46efd0e8`.
- Host binaries: `vibe` (Mach-O native arm64) `f53126979303859738a73a32cd22cfd0442297b0c07746bcee1c526969f546f5`;
  `m5-quota-probe` (Mach-O native arm64) `1d6f246dbabc82d68a8a3cea1a36dc8f34c35566e63658ac008a079b2629b7f4`.
- Guest/relay ELF ARM64: `vibe-phaseb-linux-arm64`
  `5329c73a68a7566016aacd879bf467f53518dcd78b90c53b7a50c9e6e9e77595`;
  relay `37d923e0a180c590545041f964943bd7e3a3f4cf2795633468f01268f993c7e7`.
- Persistent inputs verified: opencode `7b63b34f...`, helper `8b1bbf68...`,
  golang/opencode images, protected seal digest `7baffd04...`; persistent P1–P5
  baselines commit/tree/clean/files; public checks/task-run split; accounting
  migrations 0029/0030.
- Capacity policy (`t20_capacity.py`): offline 2 GiB; preflight 24 GiB; slot
  floor 16 GiB; retained cap 10 GiB; transient VM growth headroom 12 GiB;
  SQLite/system margin 2 GiB.
- Isolation: PRE_INIT checks fresh/absent root, overlaps, historical campaign
  IDs, active historical writers, historical VMs, R69 authority reuse and R69
  preserved exposure; PRE_SLOT re-verifies initialized root permissions,
  order/protocol digests, `state.db` identity, campaign order/caps/quota policy,
  pending target slot and R69 preservation. Podman/process inventory failures
  block; teardown requires a valid post-teardown inventory without the VM.

## Hermetic test evidence

- `tests/m5_t20_runner_hermetic.py` (run by
  `TestM5T20RunnerHermeticExecutionPath`) keeps the fake-dependency positive
  path, GO negatives and operational stop-policy negatives through
  `execute_campaign`.
- `tests/m5_t20_operational_tests.py` (run by
  `TestM5T20OperationalLiveDependenciesIntegration`) exercises real
  `LiveDependencies`/`execute_campaign` with only external boundaries simulated:
  real `m5 init` CLI/SQLite/migrations, temp git baselines/repositories,
  fake external Podman/VM/provider transport, temp evaluator keys and an
  external evaluator subprocess.
  - Isolation sequence PRE_INIT -> real init -> PRE_SLOT slots 1/2/5 on temp
    filesystem/SQLite; negative root/protocol/order/DB identity/writer/VM/
    campaign cases.
  - Evaluator verification: positive five signed diagnostic_only results and
    negatives for empty/five empty records/root missing/artifact missing/alter
    /wrong candidate/missing signature/wrong signature/wrong slot/duplicate
    verdict/incomplete criteria/critical regression; real bridge
    `evaluate_candidate_slot` with temp key and fake sealed runner.
  - Reviews: real SQLite schema with valid plan/task/attempt/reviewers,
    missing/negative/wrong-candidate/wrong-task and SQLite query error cases,
    plus superseded-attempt REWORK ignored after valid final approval.
  - Delivery manifests: production schema positive bound to DB
    config_fingerprint/criteria_digest/integrated head/attempts/intents/
    verification hashes/candidate git artifact; negatives for legacy
    `delivery:null`, empty `delivery`, completion-only without binding, other
    run, altered candidate/output/result, missing manifest.
  - Podman/process inventory: missing/timeout/nonzero/empty/invalid JSON/bad
    structure/missing-name/ps failure all block; teardown accepts valid
    post-teardown inventory without VM and rejects lingering VM/invalid
    inventory.
  - Full `execute_campaign` positive returns `GO_DIAGNOSTIC` with evidence
    manifest; restart on existing root returns `BLOCKED_PREFLIGHT`.
- `GOTOOLCHAIN=go1.27.5 make check`: **GATE GREEN**, coverage 79.4% (floor 79%),
  no production function at 0%, 206 invariants all eight categories covered.
