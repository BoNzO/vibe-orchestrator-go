# RC1 — Targeted closure report

Date: 2026-12-10 (UTC). Mode: build, feature freeze. Base of this worktree:
`c766f5f` (`docs(fencing): record the AUD-10 recovery-incarnation contract
check`). No commit, merge, push or deploy was made. No provider call, no
credential use, no operational journal touched or cleared.

## Finding matrix

| Finding | Verdict | Evidence | Regression / fix |
|---|---|---|---|
| AUD-01 fixture authorization | **Open boundary confirmed and closed** | `Seed` approved agentic plans as `owner` whenever the JSON flag was set; the flag itself proved nothing about product ingress | Fixture approvals are now recorded under actor `fixture-preauthorized`, never `owner`; matrix test proves all four decision cases; product ingress (`vibe offline run-plan`) requires explicit `--approve-plan` and rejects any fixture knob; owner lifecycle on a pending agentic plan verified end-to-end |
| AUD-03 transport cancellation | **Confirmed and completed** | `roundTrip` only bounded the read goroutine; `writeFrame` was synchronous; `stdioTransport.Close` closed nothing (and closing process stdio is harmful) | Cancellation now uses transport deadlines (read **and** write), the guest transport reports closed state without pretending to interrupt I/O, and a real subprocess test proves the controller exits on interrupt with a silent host |
| AUD-11 runtime observation | **Confirmed (verifier accepted foreign identity)** | A 64-hex identity unrelated to the `start:<cid>` resource became an observed effect; the launcher path itself always binds cid, but the verifier did not enforce it | Verifier refuses a start-effect identity different from the resource's container id; regression refuses the foreign identity (RED before fix, GREEN after); an integrated launcher-path test pins that the recorded identity is the created container id |
| AUD-02 documentation alignment | **Confirmed (stale SMOKE, ambiguous phaseb role)** | SMOKE still described refused `vibe plan`/`run`; docs called `vibe-phaseb` a product-style composition | Four categories are now explicit: offline deterministic lifecycle (product), agentic hardened lifecycle (test-only Phase B composition), fixture/test-only entrypoints, fail-closed entries; help/README/GETTING-STARTED/SMOKE aligned; refusals untouched |
| AUD-10 recovery incarnation | **Accepted analysis preserved** | No code change; memo extended with the retirement relationship and the owner decisions still required | `docs/en|it/adr/notes/AUD-10-RECOVERY-INCARNATION.md`: same machine + fresh boot; retirement rotates generation/epoch and rejects the old guest; four owner decisions listed; no ADR edited |

## AUD-01 — what changed and why it is structural

- `internal/phaseb/phaseb.go`: `seededPlanApproval` now returns
  `(approve, approver, reason)`. Deterministic owner-supplied plans keep
  `owner`; fixture agentic plans use `fixture-preauthorized`; a product
  agentic plan returns no approval.
- `internal/cli/offline.go` is untouched in behaviour: the product ingress
  already requires `--approve-plan` and has no fixture field to consume.
- `TestProductIngressRequiresExplicitPlanApproval` (new, real product
  dispatcher): missing `--approve-plan` is refused with
  "explicit plan approval"; `--fixture-pre-authorized` is not a flag the
  product accepts.
- `TestSeedAgenticWithoutFixtureRecordsNoApproval`: agentic seed records zero
  owner decisions.
- `TestSeedFixtureApprovalUsesFixtureActorAndProceeds`: fixture approval is
  recorded as `fixture-preauthorized`, run proceeds (`ready`).
- `TestOwnerApprovalLifecycleUnblocksPendingAgenticPlan`: a pending agentic
  plan is unblocked only by the existing owner approval lifecycle
  (`awaiting_plan_approval` → `ready`), then the normal loop continues.

## AUD-03 — what changed and why the test is not artificial

- `internal/runtimeauthority/bidirectional.go`: a `transportDeadlines`
  capability sets read and write deadlines from the caller's context and
  forces them to "now" on cancellation, so blocked I/O returns through the
  kernel deadline path. Read and write both run in goroutines with a
  `ctx.Done()` select as the fallback for transports without deadlines.
- `internal/phaseb/guest.go`: `stdioTransport` forwards deadlines to the
  underlying files, tracks its own closed state, and `GuestMain` wires
  `signal.NotifyContext` so an interrupt cancels the session.
- `TestRoundTripCancelBoundsBlockedRead`: real `os.Pipe`; the peer is **not**
  released by the test; cancellation returns in ~100 ms and goroutines return
  to baseline through the deadline itself.
- `TestRoundTripCancelBoundsBlockedWrite`: blocking writer with a deadline;
  write cancellation bounded in ~100 ms.
- `TestGuestMainExitsOnInterruptWithSilentHost`: real subprocess, real pipes,
  silent host, SIGINT; the controller exits within 2 s. RED evidence: with
  the transport change stashed, both round-trip tests hang until the package
  timeout (`FAIL … 12.382s`). No claim is made that `Close` interrupts I/O.

## AUD-11 — what changed and the caller-path proof

- `internal/recovery/offline/product_verifier.go`: for `runtime` resources
  shaped `start:<cid>`, the observed identity must equal `<cid>`. Immutable
  hex shape remains a necessary, not sufficient, condition. Other runtime
  resources (`network:<name>`, `relay:<name>`) keep their generated ids; the
  verifier does not duplicate the runtime observer.
- `TestProductVerifierRuntimeObservationContract` now expects the bound
  identity to equal the resource's container id and refuses a foreign
  well-formed identity. RED evidence: `FAIL …
  foreign runtime identity accepted for a start effect` with the verifier fix
  stashed; GREEN after.
- `TestLauncherObservesRuntimeIdentityFromCreatedContainer` (new integrated
  path): the real `OfflineLauncher` writes observations into the durable
  journal; every `start:<id>` row binds identity `<id>` with 64 hex chars,
  proving the existing caller already supplies the created container id.

## AUD-02 — documentation alignment

- `internal/cli/cli.go` usage splits supported hardened entrypoints from
  fail-closed entries and names `vibe-phaseb` as test-only (not in
  `make dist`).
- `README.md` / `README.it.md`: offline lifecycle is the product surface;
  `vibe-phaseb` is the test-only Phase B composition; agentic product entry
  stays fail-closed.
- `docs/{en,it}/GETTING-STARTED.md`: release note distinguishes offline
  deterministic, agentic hardened (test-only composition), fixture/test-only
  entrypoints and fail-closed entries; legacy sections marked as fixture paths.
- `docs/{en,it}/SMOKE.md`: rewritten to the supported `vibe offline run-plan`
  procedure (real provider gated by owner caps; zero-cost loopback rehearsal).

## Validation

| Check | Result |
|---|---|
| `make check` | **GATE GREEN**, coverage **79.2%** (floor 79; 79.1% during the targeted iteration), zero unexecuted production functions |
| Targeted tests | AUD-01 (7 tests), AUD-03 (3 tests), AUD-11 (2 tests) all PASS |
| RED evidence | transport tests hang without the deadline change (package timeout); foreign-identity test fails without the verifier rule |
| Race | `go test -race ./internal/phaseb ./internal/runtimeauthority ./internal/recovery/offline ./internal/recovery/podmanruntime` → all ok |
| Provider calls / credentials | none |
| Journals | no operational journal read, written, reset or cleared |

## Governance reconciliation

- `docs/{en,it}/HARDENED-V1-READINESS.md`: the recorded owner decision is
  preserved with an explicit perimeter: GO for the M2–M4 evidence set and the
  live campaigns; **not** hardened v1 release acceptance; release checkboxes
  stay open; M5 not demonstrated.
- `docs/en/grill/RELEASE-ACCEPTANCE.md`: dated evidence snapshot added;
  every checkbox remains open.
- `docs/it/grill/RELEASE-ACCEPTANCE.md` (new, compact): same status, points to
  the EN matrix, invents no acceptance.
- `docs/{en,it}/grill/STATUS.md`: same evidence snapshot recorded; H01–H07
  statuses unchanged.
- No owner acceptance was invented; RC2 not started.

## Owner decisions still required (AUD-10 memo)

1. Same-boot recovery after a trusted quiesce oracle (ADR change).
2. Wiring a production `ReconciliationVerifier`.
3. Host auto-start prevention beyond macOS/launchd.
4. Explicit reconciliation of historical journals.

## Git manifest

```
repo:   BoNzO/vibe-orchestrator-go
branch: master
HEAD:   c766f5f (unchanged; nothing committed)
entry:  no commit, merge, push or deploy
```

## Changed files (SHA-256 at capture time)

```
00de6af48f04e26fbac151478770643cd53b49c1c88d27649cfd13689a434712  README.it.md
a1f267929b02b33edd5042e45a00d3313f288900d5dbc380474983298779ee82  README.md
50a54331be2467876650f16863878eadda5061f265949e977d232922c53da5e7  docs/en/GETTING-STARTED.md
0029d24b00c27e3fe2e0126556d54b26056ad477696d262ffd6f97480fa3323a  docs/en/HARDENED-V1-READINESS.md
755c081eaef19fd6b68ac81520ed817cb0a2198d066af6aaab9f9858228c1a93  docs/en/INVARIANTS.md
15504b4d72e96661c518943028e15bad70fb126ed7353551e83292576763fd7c  docs/en/adr/notes/AUD-10-RECOVERY-INCARNATION.md
f73254efe44b92d9c786e16013c829fee5d82f8abd1013fd7aee2d41a2a65fed  docs/en/grill/RELEASE-ACCEPTANCE.md
e8850ef79d53378873bfb910c623c05701f10220861b175a6d1149072046d337  docs/en/grill/STATUS.md
0b1001e2f89f09119df21eea287e0e7e4eb1396c8f2fd0c4b6ee42efc27e5abc  docs/it/GETTING-STARTED.md
db0718bf5fc228652b70c1a314ed2628591149361c28734b162ed1867ef456c9  docs/it/HARDENED-V1-READINESS.md
944f6577934a3b2aad47ffba3082314dc2162fab1ca84e7bbf1c0c316b48a6d7  docs/it/INVARIANTS.md
156915182af591bd476c0dbbad3af9c3549b850b1a2df9a7b6f413d4ac5f3253  docs/it/adr/notes/AUD-10-RECOVERY-INCARNATION.md
ff166a8527f535a7f3de0c6fbe61196bbbfb0ca8e9465fab61a268b73c317956  docs/it/grill/RELEASE-ACCEPTANCE.md
2531450a0fbeae8125ea56ea4904ae2bf2ec79fd7c0d01e2fb26968bafe5aee8  docs/it/grill/STATUS.md
bfa791b892cd69b99240a8bf24f1aa99a9c2957b71ea3085e284371ab9462d12  internal/cli/cli.go
4e8df894536c67bcc6859a45618483e3ba786b2b8297d65d0ad876fd2bdde067  internal/cli/product_ingress_test.go
00c8ec8d4869f8d3d6ff38a5d6948280cc88743590649a2fc5e52885dfffc4b7  internal/phaseb/guest.go
f04d48362fc5b56aabd492b3488f8209ed0c556c84e8eac40af6585ae424df51  internal/phaseb/guest_signal_internal_test.go
474e2aa89111075fe92c987f2617296f7df24a238c3bc1fe3e2001d33694cb7d  internal/phaseb/phaseb.go
67733a434bd6f97a11b8428352995c6b2db57b24c30b8ed6c47c4902e07d846d  internal/phaseb/seed_approval_internal_test.go
460d47c4c20c8e015332f8d3e154f8d2b6221033f2da2f6633a6f25c6c745381  internal/recovery/offline/authority_pipeline_internal_test.go
bdfad48e8f477a712a8e7b1bb4396c2358aa8425151612b82bf9d2cc4b295338  internal/recovery/offline/product_verifier.go
43b635d77d5e38b22536fd580e817154a5b9dceeb4af155e4c5a80f946e5266c  internal/recovery/podmanruntime/launcher_test.go
35a980868b6d9df79dceef63b8e9fe4415a048f237dcf6e5c976b15da665a77f  internal/runtimeauthority/bidirectional.go
aafdde176ca25f370c95adbfceb3aa0cf976325cf840f529a5ce28d764f9e349  internal/runtimeauthority/cancel_read_internal_test.go
c83a85d052db283ef0fd8312303d8baf446896058536140dcd5b637b2a6b7d4f  RC1-CLOSURE-DIFF.patch
```
