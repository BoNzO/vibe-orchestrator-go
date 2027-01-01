# M5 T20 R2 offline preflight and rehearsal evidence

Date: 2026-12-27. Offline/hermetic verification plus the separately authorized
single real Podman rehearsal R2; no provider call, quota probe, spend, campaign
init or arm C execution.

## Candidate/package identity

- Campaign ID: `m5-t20-diagnostic-r2`
- Candidate: `eca7fbbec72b638974c0f60c4083697702679e21`
- Packaging head: `9d78792db358629dbd9b9ac461ae96a3f6158c79`
- Package: `~/AIorchestrator/m5-t20-package-r2`
- Package manifest SHA-256: `f322d56a61ef693f197668cf6819d1202f0d8db2b3f7d14b98af899138b753e6`
- Protocol SHA-256: `015661e37792cb34425793a4011407aebb72e7127654bbeb33f29975dbe0514d`
- Runner SHA-256: `b19142f59a0274ad13d6607ed2fb520aaefe32a0c03517ebca5b0db69c4a7f45`
- Policy SHA-256: `04fc42239151bd5654c6f5a19d57c4aca0811ab6438327ce112570a32c8470ad`
- VM lifecycle: `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5`
- Subprocess: `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- Configs manifest: `dbd20546fcddf0eff51f7ef471af1e811ccffd59544c644a9bc6d14cfa7070f9`
- Relay SHA-256/relay_hash: `9d02e089c60475823861efc366d43eb7d3d9956226c0bda52975865f236dfa47`

## Regression and offline verification

- `LiveDependencies._ext` real subprocess bytes regression: byte-identical
  binary payload with NUL/non-UTF8 works; text input/no input/output text and
  explicit binary output pass; shared `t20_subprocess` builder used by runner,
  VMLease and rehearsal.
- Arm C deadline regression: infrastructure 300s default no longer bounds arm
  C; timeout derives from absolute campaign deadline (parent deadline/min wins),
  expired deadline fails closed before spawn, timeout during potentially
  in-flight arm C keeps result non-completed, verifies owned VM teardown and
  does not replay; product I147 deadline tests pass.
- Podman 6.2.0 lifecycle tests: pre-existing/active VM protection, unavailable/
  malformed inventory, init collision, partial identity, start/SSH/image/
  controller/stop/remove/final-inventory failures, foreign-VM unchanged, five
  independent slot VMs, explicit command sequences.
- Quota, multi-task review/delivery, owner GO hermetic suites: green.
- Real rehearsal R2: **PASS** (see M5-T20-PODMAN-REHEARSAL-R2.md); Podman
  6.2.0, real VM `vibe-t20-reh2-1227T064257` created/identity-verified/started,
  SSH/podman info/mount/perms verified, both frozen images loaded and exact
  `Id` image digests verified, controller copied/chmodded/SHA-256 verified,
  local preconditions verified, teardown stop/rm/final inventory verified,
  foreign VMs unchanged, no residual processes, no provider credentials.
- `GOTOOLCHAIN=go1.27.5 make check`: **GATE GREEN**, coverage 79.6% (floor 79%),
  212 invariants (I218 added), no production function at 0%.
- `t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r2` and
  `run_t20_diagnostic.py --validate-only --package ...`: PASS after freeze
  documentation commit.
- Synthetic GO compatibility probe against definitive R2 package in temporary
  fixture only (not registered): **GO_SCHEMA_VALIDATION_PASS**; binding
  mutations rejected.
