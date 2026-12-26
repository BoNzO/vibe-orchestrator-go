# M5 T20 offline preflight and hermetic runner evidence

Date: 2026-12-26. No provider call, live probe, VM launch, spend or live
campaign was executed. All builds/checks/tests are offline/hermetic.

## Freeze identity

- Candidate product commit: `93ceb4b` (full
  `93ceb4b` tree; only packaging/runner/tests/docs commits after it; product
  tree `internal/`, `cmd/`, `verification-recipes/`, `go.mod/go.sum`,
  `Makefile`, `scripts/check` unchanged after candidate).
- Executable packaging commit: `4805ab4` (runner, policy, capacity/isolation,
  preflight, package builder, status, tests, docs, protocol/freeze/GO draft).
- Freeze digest refresh: `c3a5584`; this evidence file adds documentation only.
- Package persistent root: `~/AIorchestrator/m5-t20-package` (no live state DB,
  root or journal).

## Clean-tree preflight result (`c3a5584`)

`PYTHONDONTWRITEBYTECODE=1 python3 scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package`
returned **PASS** with errors `[]`; `worktree_clean=true`; candidate ancestor of
HEAD; only allowed packaging paths changed after candidate.

- Package manifest SHA-256 `07fe0d9229386169a6a31fb10d24a8c45f35c55a1891005b8b1debfa71a36f4a`
- Configs manifest SHA-256 `ea892a535bacb2373cd9abee31ab6e2ef4dbb17792753ff6ebe8edccc537ae05`
- Configs manifest.sha256 `28bd54de9378818a4076e1f1864833a90db192aadeda664321b28026a86a66ab`
- Protocol SHA-256 `1ed7289a79a192d0390bbdffbc873cd5b7ea6cbe823b096e950747318411d0ca`
- Run order SHA-256 `7e9284f800c0cf7e5e6bb41e1b8b0ec0f7d746e619159779ac2c7351aabbdb81`
- Recipe manifest SHA-256 `729174de293761a1d7e384629ee568909a191029102e50041263d570b2a7e741`
- Runner SHA-256 `0a3d91786290cb8f95a2acc0bd25a9b4cf5bf36aa1103e73d484422e68b675f5`
- Policy SHA-256 `5f27c9770cd0167406290b26c5d5e2db2d876cc76a5e5b0d08ffd6b5f4965016`
- Modules: capacity `b882ed21d8c840e5d222174354d1d64f65527ceda80945642f8affce099bdce2`;
  isolation `5f837f72aa7c9664123e4fb104c0995e18ca516a42ca8b3ca598dba0849d5edc`;
  preflight `47b459eeedfa5f32e0e435a36d67aca2855e4d89f39596a67ddbc5a4c8557df9`;
  renderer `43d0cc0100443033b145355a0bcecb82e7d33c5711572c3f45372d20372f23ef`.
- Host binaries: `vibe` (Mach-O native arm64) `f53126979303859738a73a32cd22cfd0442297b0c07746bcee1c526969f546f5`;
  `m5-quota-probe` (Mach-O native arm64) `1d6f246dbabc82d68a8a3cea1a36dc8f34c35566e63658ac008a079b2629b7f4`.
- Guest/relay ELF ARM64: `vibe-phaseb-linux-arm64`
  `5329c73a68a7566016aacd879bf467f53518dcd78b90c53b7a50c9e6e9e77595`;
  relay `37d923e0a180c590545041f964943bd7e3a3f4cf2795633468f01268f993c7e7`.
- Persistent inputs verified: opencode, helper, golang/opencode images,
  protected seal digest; persistent P1–P5 baselines commit/tree/clean/files;
  public checks/task-run split; accounting migrations 0029/0030.
- Capacity policy (`t20_capacity.py`): offline 2 GiB; preflight 24 GiB; slot
  floor 16 GiB; retained cap 10 GiB; transient VM growth headroom 12 GiB;
  SQLite/system margin 2 GiB. Available disk at check ~72.4 GB > 24 GiB.
- Isolation: historical R69 DB present and read-only verified (`m5-measured-r69-qualification`
  has 1 unknown call reserving 0.557056 USD and 1 pending intent); check_static
  rejects root overlap/package overlap/non-fresh root/historical campaign IDs/
  active historical writers/historical VMs/R69 authority reuse; new execution
  IDs/root/DB/journal/VM and separate budget required; quarantine bypass absent.

## Owner GO validation and hermetic `--execute` proof

`tests/m5_t20_runner_hermetic.py` (run by `TestM5T20RunnerHermeticExecutionPath`)
exercises the same `execute_campaign` path used by CLI `--execute`, with fake
external dependencies and a synthetic structurally valid GO confined to temp
fixtures (no test/synthetic switch exists on the CLI live path):

- Positive: valid package/GO/isolation/quota/init/5 slots P1–P5 in order/
  accounting/teardown/evidence manifest/evaluator/strict criteria → `GO_DIAGNOSTIC`.
- GO negatives (abort before probe/init/VM): missing GO, DRAFT, only
  `Status: APPROVED`, wrong campaign, wrong candidate commit, wrong package
  digest, wrong budget, wrong deadline, altered config, wrong runner digest,
  existing campaign root/restart → all `BLOCKED_PREFLIGHT`, zero probes/init/slot.
- Operational negatives: insufficient quota, stale quota, provider 429,
  timeout unknown after slot 1, reset failure after slot 1, open incident,
  pending intent, insufficient disk, VM teardown failure, historical root
  overlap, active historical writer, missing delivery manifest, incomplete
  evaluator, failed slot → expected stop state, no continuation beyond allowed
  slot count, never `GO_DIAGNOSTIC`.
- Strict criteria: `"false"`, null, bool used as counter, negative counter,
  missing fields rejected; positive only with JSON bool true/int non-negative.

## Capacity plan

See `docs/en/M5-CAPACITY-PLAN-T20-DIAGNOSTIC.md`: derivation from read-only R69
measurements (retained 1.5 GiB/2 slots, modcache 1.4 GiB hardlinked, images
1 GiB, package 56 MiB, baselines 25 MiB, transient VM headroom 12 GiB, SQLite/
system 2 GiB) yields 24 GiB preflight / 16 GiB per-slot floor / 10 GiB retained
cap for 5 slots; no deletion to reclaim, no 80 GiB restoration.
