# Phase B Executable Runtime Adapters

B1 REAL VERIFICATION ADAPTER: IMPLEMENTED.
B2 REAL DEVELOPER ADAPTER: IMPLEMENTED.
B3 EXECUTABLE SSH AND OBSERVER: IMPLEMENTED.
B4 LIVE FIXTURE: READY.

Frozen scheduler, checkpoint, storage and authority baselines are preserved. No live
VM, Podman workload, provider call, operational journal/registry mutation or
admission was performed. Gate GREEN, coverage 79.0% (floor 79), zero unexecuted
production functions, I01–I58.

## B1 — corrected executable verification runtime

`internal/verification/podman_runtime.go`
- Real `podman run` path, no host fallback; pinned `sha256:<64hex>` image, `--pull=never`.
- `podman create/run` no longer uses `--rm`: the container and its evidence survive.
- Expectation is persisted through the durable `RuntimeEffectLedger` before mutation.
- After execution the runtime performs `podman container inspect` and validates:
  actual image ID, exited state and exit code, `network=none`, read-only root,
  `no-new-privileges`, restart policy `no`, non-privileged, and only the protected
  read-only `/work` bind. Command exit status or CID file alone is not accepted.
- Bounded stdout and stderr captured; timeout/command/inspect/mount/config failure
  preserves uncertainty and durably quarantines through the ledger. Quarantine
  persistence failure is returned, never ignored.
- `RuntimeRequest.Binding` is the durable admission ID; the ledger is mandatory.
- Tests: positive argv/config/identity, ledger expectation/observation, uncertainty
  quarantine, unpinned image, missing binding, and the real exec command boundary.

## B2 — executable developer binding

Reuses the existing trusted M2 launcher and offline pipeline; no second framework.
`internal/orchestrator/developer_runtime.go` binds the constructed pipeline to
`OfflineExecution` with Podman runtime identity, protected root, dependency paths,
host authority and guest binding. `internal/phaseb` constructs the actual
`NewMockOpenCodeLauncher`/`offline.New` pipeline with the scheduler intent gateway.
Scheduler-created intent drives gateway authorization, synthetic inference, usage
accounting and revocation; candidate import remains in the trusted offline pipeline.
No real provider credential or call.

## B3 — executable SSH controller transport and corrected observer

`internal/runtimeauthority/executable_transport.go`
- `SSHGuestCommand`: actual `podman machine ssh <vm> -- <remote> <args>`; token is
  never in argv or environment.
- `ServeGuestSession`: executable guest client with correlated IDs and session echo.
- Host session now uses a random session ID plus monotonic request ID, rejects stale
  or unrelated replies, validates generation before every effect, and fails closed
  on session loss/cancellation. A success acknowledgment never cancels a mutation.

`internal/runtimeauthority/podman_probes.go`
- Process identity requires exact `krunkit` executable and exact VM argument; a
  `gvproxy` network helper is not accepted as hypervisor identity.
- Socket probe performs an actual Unix dial, not a path stat.
- Worker inventory uses all managed containers, not just running containers.
- Restart proof checks every container restart policy and enabled Podman
  restart/auto-update units; VM auto-start is not accepted by a socket-only proof.
  Unavailable/contradictory evidence fails closed.

## B4 — executable isolated fixture

Entry point:
- `cmd/vibe-phaseb` → `internal/phaseb.Main` → real composition root.
- `internal/phaseb.ComposeWithCommand` constructs canonical authority, SSH session,
  real Podman observer-capable environment, M1/M2 launcher, offline pipeline, Podman
  verification runtime, gateway with loopback synthetic upstream, hardened
  `OfflineExecution`, and uses `orchestrator.Loop` unchanged.
- `Seed` creates run/plan/approval/criteria/policy only through normal application
  APIs; it never writes verified results, manifests or integrated heads.
- Operational/authority paths, non-loopback provider, unpinned artifacts, missing
  authority/session and provider credentials are refused before mutation.

Fixture scripts:
- `scripts/phase-b/prepare-fixture.sh` synthetic repo/protected material.
- `tests/phasebinit` creates only isolated test authority/continuity/config.
- `scripts/phase-b/build-controller.sh` Linux ARM64 controller; relay build.
- `scripts/phase-b/verify-images.sh` pinned digest verification.
- `scripts/phase-b/run-live-fixture.sh prepare|build|verify|run|evidence|negative|cleanup`.
- `tests/phasebinit` and `internal/phaseb` provide the hermetic rehearsal.

Exact invocation:
```
VIBE_PHASEB_ROOT=/tmp/vibe-phaseb-exp \
VIBE_PHASEB_VM=vibe-phaseb VIBE_PODMAN_BIN=/usr/bin/podman \
VIBE_DEVELOPER_IMAGE_ID=sha256:<64> VIBE_VERIFIER_IMAGE_ID=sha256:<64> \
VIBE_RELAY_BIN=$PWD/dist/vibe-m2-relay VIBE_RELAY_HASH=<64> \
scripts/phase-b/run-live-fixture.sh prepare
scripts/phase-b/run-live-fixture.sh build
scripts/phase-b/run-live-fixture.sh verify
VIBE_AUTHORIZE_EXPERIMENT=isolated-phaseb scripts/phase-b/run-live-fixture.sh run
scripts/phase-b/run-live-fixture.sh evidence
scripts/phase-b/run-live-fixture.sh negative
scripts/phase-b/run-live-fixture.sh cleanup
```
Proposed bounded experimental command: `VIBE_AUTHORIZE_EXPERIMENT=isolated-phaseb
scripts/phase-b/run-live-fixture.sh run`, after the read-only preflight and isolated VM
are authorized.

Hermetic evidence:
- composition of all real boundaries succeeds with only the external guest command
  injected; unsafe root/workspace/provider/unpinned/missing-authority/missing-session
  cases fail closed; Seed uses normal APIs; lost host session blocks the Loop.

Validation:
- `go test -count=1 -run '^TestHardenedSchedulerE2E$' ./internal/orchestrator/` PASS.
- M1/M2/M3/Podman regressions PASS.
- Linux ARM64 controller and relay builds PASS (ELF aarch64).
- `make check` **GATE GREEN**, coverage **79.0%**, zero untested production
  functions; gitleaks/vuln clean.

Remaining environmental prerequisites: authorized experimentalVM, pinned developer
and verifier images, built relay binary and hash, private fixture root, test authority
and synthetic gateway. No missing source-code wiring remains.

Constraints preserved: no live VM stop/start/creation, no live Podman workload, zero
provider calls, no operational journal/registry/authority modification, three
historical journals unresolved, no reconciliation, no admission reopening, no reset,
no migration, no new scheduler/authority, no M4/UI, no commit/push/deploy.
