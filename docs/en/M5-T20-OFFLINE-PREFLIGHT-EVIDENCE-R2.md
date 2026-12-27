# M5 T20 R2 offline preflight evidence (prospective, blocked on real rehearsal)

Date: 2026-12-27. Offline/hermetic only: no provider call, live quota probe,
spend, VM launch in this phase (the separate authorized rehearsal created and
tore down one real VM; see M5-T20-PODMAN-REHEARSAL.md).

## Candidate/package identity

- Campaign ID: `m5-t20-diagnostic-r2`
- Candidate: `eca7fbbec72b638974c0f60c4083697702679e21`
- Packaging head: `9304140e6f1d951f7a5a15cdd218dcaa2c20090a`
- Package: `~/AIorchestrator/m5-t20-package-r2`
- Package manifest SHA-256: `cc0ceaac5a5a8dc3dd1701ab7e8c85f168d7423b3fd3277f5f9e6f7d84245d85`
- Protocol SHA-256: `a1828fa2eb026def5bff30288f34f3f132dba5a4f81633424991616f6af4b3d0`
- Runner SHA-256: `03e4a3a02e619b994bfe2ee0e2e0ad931f10419c3ce67bc3e58c7ae73cd0194f`
- Policy SHA-256: `04fc42239151bd5654c6f5a19d57c4aca0811ab6438327ce112570a32c8470ad`
- VM lifecycle SHA-256: `e6b7c6df1186d49661a765d8fe1c3462e6389d5904ef32ff48b3642ff4523140`
- Configs manifest SHA-256: `dbd20546fcddf0eff51f7ef471af1e811ccffd59544c644a9bc6d14cfa7070f9`
- Relay SHA-256/relay_hash: `9d02e089c60475823861efc366d43eb7d3d9956226c0bda52975865f236dfa47`

## Offline verification

- Hermetic Podman 6.2.0 lifecycle suite: green (VMLease absent-init, pre-existing
  VM protection, inventory failures, collision during init, partial identity,
  start/SSH/image/controller/stop/remove/final-inventory failures, foreign VM
  unchanged, five independent slot VMs, explicit command sequences).
- Binary-input stdout stdin regression test: green (image archive payload read
  as bytes; non-str subprocess input forces binary mode).
- Quota command/chain, multi-task review/delivery, owner GO hermetic suites:
  green.
- `GOTOOLCHAIN=go1.27.5 make check`: **GATE GREEN**, coverage 79.6% (floor 79%),
  211 invariants (I217 added), no production function at 0%.
- `t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r2` and
  `run_t20_diagnostic.py --validate-only --package ...`: PASS after the freeze
  documentation commit.
- Synthetic GO compatibility probe against the definitive R2 package in a
  temporary fixture only (not registered, no real identity/signature/live
  path): **GO_SCHEMA_VALIDATION_PASS**; 10 representative single-field binding
  mutations rejected (candidate abbreviated/other, campaign, package/protocol/
  runner/policy/run-order/configs digests, deadline).
- Rehearsal gate: **INCOMPLETE/BLOCKED**. One real VM was created, SSH/mount/
  perms/teardown verified; image load failed on the now-fixed binary/text-mode
  input defect, so image digests/controller/local preconditions were not
  verified on the real VM. No second real VM was created without owner
  authorization. Therefore this package is not READY and no live GO is
  registered.
