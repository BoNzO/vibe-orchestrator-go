# M2 — ADR 0027 Fencing Implementation Report

**Date:** 2026-12-01
**Status:** ADR 0027 ACCEPTED as architecture. Implementation hermetic and partial.
Operational validation pending. Historical reconciliation NOT authorized.
**M2 acceptance: NOT GRANTED. Live gate execution: NOT DEMONSTRATED. M3 full
acceptance: PENDING LIVE VALIDATION.** Three journals unresolved, admissions closed.

No provider call, no live M3 gate, no operational VM mutation, no operational journal
or continuity registry write, no admission reopening, no quarantine resolution, no
commit/push/deploy.

## 1. Implemented and hermetically verified

### WP A — Host/guest authority

New package `internal/runtimeauthority`:

- one host-local authority file plus stable lock; no shared macOS/Linux mount;
- binds `{domain, journal, VM name, instance id, epoch, token}`;
- journal identity is device+inode, so replacing the journal at the same path fails;
- guest validation fails closed on missing/corrupt host authority, wrong
  domain/journal/VM/instance, stale epoch or token;
- a second authority cannot be created (single file, exclusive lock);
- `AuthorityRuntime` in `internal/verification` revalidates the guest generation before
  every runtime check, so a stale generation is rejected at execution time;
- no second admission/scheduler/continuity copy: the authority only binds and gates a
  guest; the existing admission and continuity remain the only admission authority.

### WP B — Fencing protocol (states and durable intent)

State machine in `runtimeauthority`:
`active → fence_requested → backend_terminated → recovery_hold → reconciled → reopened`.

- `RequestFence` persists the intent and advances the epoch **before** any
  infrastructure mutation; repeated request with the new epoch is idempotent.
- `RecordTermination` requires a trusted `Backend.Probe`; exit codes are not evidence.
  It rejects unexpected VM/instance identity, `running`, alive process or reachable
  socket.
- `BeginRecovery` requires termination evidence and a running backend with the same
  identity; false start success is rejected.
- `PrepareReconciliation` requires the complete proof; `Reopen` requires the complete
  proof **and** owner approval, and still does not grant admission by itself.
- File writes are atomic (temp+fsync+rename+dir fsync) under a lock; a crash before
  rename leaves the previous generation.
- CLI owner-side: `vibe fence status` and `vibe fence request` (read/persist intent).
  Termination/recovery/reconciliation CLI commands are not exposed because no trusted
  backend probe is authorized in this mission.

### WP C — Durable epoch and stale rejection

- Epoch advances on fence request and on reopen; old guest tokens/epochs are rejected.
- Journal replacement and wrong VM/instance are rejected.
- A reset or a different authority file cannot reuse the guest binding.
- The epoch is explicitly **not** a Podman operation cancellation and does not prove
  backend termination.
- Grant revocation beyond the epoch binding is **NOT IMPLEMENTED**: gateway/live grants
  are not touched in this mission.

### WP D — Recovery hold and reconciliation

- Recovery is distinct from reopening; reopening requires `reconciled` state, complete
  proof, owner approval.
- Proof fields: machine stopped, process absent, socket dead, instance match, no
  running writer, restart policies verified, journal intact, effects classified,
  provider uncertainty recorded.
- Owner approval alone is rejected; incomplete proof is rejected.
- Historical journals were not used; no effect was replayed.

### WP E — Controller-in-VM deployment

Procedure documented in `docs/en/M2-CONTROLLER-IN-VM.md` and the Italian counterpart:
VM-local SQLite/Git/workspace/evidence/stage, trusted host authority, no shared
authority mount, no operational migration, versioned binary upgrade/rollback, loopback
Mission Control, provider relay unchanged. **Not executed.**

### WP F — M3 integration preparation

- `verification.AuthorityRuntime` connects the real runtime boundary to the host
  authority and rejects stale generations.
- Existing admission, attestation, hardened classification, run-scope final gate and
  the synthetic-only runner remain the integration baseline.
- Still pending: authoritative runtime execution receipt from a real backend, trusted
  dependency identity derivation, integrated-candidate proof, and automatic
  verification invocation in the agentic lifecycle.

### WP G — Mission Control

- Evidence exposes a read-only `fencing` view: unavailable with the explicit reason
  "host runtime authority is not accessible from the web process".
- No fencing/reconciliation buttons, no new write path, layout/navigation unchanged.
- Observed runtime state is labelled separately from admission authority.

## 2. Test evidence

| Area | Tests |
|---|---|
| Guest binding, stale epoch/token, journal replacement, wrong VM/instance | `TestGuestBindingAndStaleGeneration` |
| Fence intent, termination probe, false start success, recovery, reconciliation, owner gate | `TestFenceTerminationRecoveryAndReopen` |
| Atomic crash before rename leaves old generation | `TestPersistCrashKeepsPreviousGeneration` |
| Concurrent create has one authority | `TestConcurrentCreateHasSingleAuthority` |
| Runtime rejects stale generation | `TestAuthorityRuntimeRejectsStaleGeneration` |
| CLI status/request and stale epoch rejection | `TestFenceCLIStatusAndRequest` |
| Mission Control read-only fencing view | web evidence tests |
| M1/M2/M3 regressions | full `make check` |

## 3. Full `make check`

```text
./scripts/check

==> gofmt -l
ok: format

==> go mod tidy
ok: modules tidy

==> go build
ok: build

==> go vet
ok: vet

==> golangci-lint
ok: lint

==> staticcheck
ok: staticcheck

==> deadcode
ok: deadcode

==> docs contract
ok: docs

==> dashboard UI
ok: dashboard UI

==> go test -race
ok: tests
ok  	github.com/BoNzO/vibe-boilerplate-go/internal/web	14.708s	coverage: 23.7% of statements in ./...
ok  	github.com/BoNzO/vibe-boilerplate-go/internal/workspace	11.352s	coverage: 4.5% of statements in ./...
ok  	github.com/BoNzO/vibe-boilerplate-go/tests	30.797s	coverage: 0.5% of statements in ./...
ok  	github.com/BoNzO/vibe-boilerplate-go/tests/live	1.458s	coverage: 0.0% of statements in ./...

==> coverage
ok: coverage 79.1% (floor 79%)
ok: no unexecuted production functions

==> coverage floor ratchet
ok: coverage floor ratchet

==> gitleaks
ok: secrets

==> govulncheck
ok: vuln

GATE GREEN
```

Coverage: **79.1%** (floor 79), no unexecuted production function. Invariant I56
(S3=56).

## 4. Proof obligations matrix

| Obligation | Status | Note |
|---|---|---|
| 1. No currently observed writer | PASS experimental | F1/F3 maintenance window. |
| 2. No surviving writer | PASS experimental | VM stop, hypervisor absent, restart inspect. |
| 3. No delayed operation creating/restarting a writer | **PARTIAL** | Backend termination demonstrated; no service operation log; late-start ordering INCONCLUSIVE. |
| 4. Durable prevention from old authority | **PARTIAL** | Epoch/token/journal/VM binding implemented; gateway grant revocation and live enforcement NOT IMPLEMENTED. |
| 5. Reconciliation of retained effects | **NOT DEMONSTRATED** | Historical journals untouched; synthetic F4 only. |

Additional explicit non-demonstrations: VM auto-restart prevention, live WAL
preservation, deterministic VM restart recovery, durable epoch enforcement by a real
backend, real protected verification.

## 5. Historical journal procedure (not executed)

1. Owner authorization; freeze admissions; read-only hashes of journals, registry,
   candidates, stages and evidence.
2. Confirm old VM identity; stop it from the trusted host; verify stopped state,
   process absence, dead socket/connections. No forced termination without a new
   authorization.
3. Controlled restart only with a verified recovery procedure; verify `restart=no`,
   full inventory, no running writer, no old controller/supervisor.
4. Reconcile committed effects without replay; unknown provider requests remain unknown
   cost; do not import historical intents into the new authority.
5. Record fencing evidence under the new generation; keep the continuity registry
   unresolved until owner review.
6. Owner may mark clean only with complete evidence; otherwise permanent containment.

No step was executed.

## 6. Minimum live validation plan (next authorization)

Mandatory:

- controller-in-VM boot with host authority/guest token, stale token rejected;
- real Podman probe for termination (state + process + socket + identity);
- real late-start/ack-loss test with a backend operation log or a verified proxy;
- VM auto-restart prevention with an explicit observation window;
- grant revocation across a real gateway (no provider calls required for local grant);
- live protected verification and hostile-worker isolation;
- historical procedure dry run on **copy-only** fixtures, never on the three journals.

Optional: Linux-native controller comparison, VM restart deterministic recovery.

## 7. Limits and residual gaps

- No trusted live backend probe is wired; termination/recovery/reconciliation CLI
  commands are intentionally absent.
- Gateway grant revocation is not integrated.
- Dependency identity and integrated-candidate proof remain M3 integration work.
- Historical journals remain unresolved; admissions remain closed.
- The authority file is a host-local trust anchor; its protection against a hostile
  administrator is outside the threat model.

## 8. Deliverables

- `M2-FENCING-IMPLEMENTATION-DIFF.patch` (mission diff)
- `docs/en|it/adr/0027-infrastructure-runtime-fencing.md` (Accepted architecture)
- `docs/en|it/M2-CONTROLLER-IN-VM.md` (deployment procedure, not executed)
- `M2-RUNTIME-AUTHORITY-REVIEW.md`, `M2-FENCING-FEASIBILITY-REPORT.md` reconciled
- `internal/runtimeauthority/`, `internal/cli/fence.go`,
  `internal/verification/authority_runtime.go`, tests and Mission Control view

## 9. P0 integration completion (this mission)

| Finding | Resolution | Status |
|---|---|---|
| P0.1 single canonical authority | `runtimeauthority.DefaultStore()` derives fixed paths from `user.Current()`; CLI `vibe fence` no longer accepts `--authority`; only test-only unexported overrides remain. The existing continuity file is validated with its authoritative schema (version, absolute paths, known states, tokens, duplicates, permissions, identities) **read-only**. An `active` entry is accepted only for the current journal identity and ownership token; other active owners and every `unresolved` entry block. No second registry is created. | IMPLEMENTED / HERMETICALLY VERIFIED |
| P0.2 host/guest channel | Guest authority is a token+epoch+journal/VM/machine/instance binding; `verification.AuthorityRuntime` revalidates before every check. The operational cross-VM transport is still owner-invoked SSH/stdin (documented, not implemented); no permanent service. Host unreachable/token stale fails closed. | PARTIAL: contract implemented, transport NOT IMPLEMENTED |
| P0.3 authoritative reconciliation evidence | `PrepareReconciliation` now consumes a `ReconciliationVerifier` (authoritative evidence source), not caller booleans; no verifier is wired in production, so production reconciliation is disabled. The persisted proof binds termination/recovery incarnations, journal SHA-256 and artifact-manifest SHA-256; `Reopen` consumes only stored applicable proof. Owner approval remains necessary but insufficient. | IMPLEMENTED / HERMETICALLY VERIFIED (production verifier NOT IMPLEMENTED) |
| P0.4 complete reopening lifecycle | `Reopen` produces `StateReopened` (not admitted); `Activate` requires clean existing continuity and issues the only token valid for `ValidateGuest`; old generations/tokens rejected. Synthetic lifecycle test covers rejected and successful reopening on a clean temporary fixture. | IMPLEMENTED / HERMETICALLY VERIFIED |
| P0.5 machine vs incarnation | `Record` separates `MachineID` (durable) from `InstanceID` (incarnation); termination binds the old instance; recovery requires the same machine and a **different** instance. Same-instance recovery and different-machine recovery are rejected. | IMPLEMENTED / HERMETICALLY VERIFIED |
| P0.6 epoch + gateway revocation | `RequestFenceWithRevocation` persists the fence intent with `grant_revocation=pending`, then revokes; a failure leaves pending and returns the error, and an idempotent retry completes only after the effect settles (`revoked`). Test against the real gateway: pre-fence token reaches the gateway boundary, post-fence token receives 401 and the grant is removed. In-flight provider effects remain accounted/uncertain. | IMPLEMENTED / HERMETICALLY VERIFIED (no provider) |
| P0.7 trusted backend adapter | `ObservedBackend` maps an injected `HostObserver` (machine, instance, state, process, socket, workers, restart policy) and refuses a nil observer. No production observer or fencing command is exposed. | PARTIAL: adapter contract only; production observer NOT IMPLEMENTED |
| P0.8 integrated M2/M3 path | Existing hardened classification, admission/attestation, run-scope final gate and `AuthorityRuntime` compose; `AuthorityRuntime` is tested against generation invalidation. No single synthetic end-to-end test of scheduler+gateway+real Git candidate+protected verification was added. | PARTIAL: components wired, full synthetic path NOT DEMONSTRATED |

### Trust boundary

- Host: canonical authority file + lock, continuity registry read-only, owner CLI,
  VM lifecycle. Not mounted into the guest.
- Guest controller: gets one generation token, validates via host contract, cannot
  edit host authority or reopen historical containment.
- Worker: no authority file, Podman socket, provider credential, state or registry.
- Provider relay: unchanged, provider-only.

### Remaining live proof obligations

- A real cross-VM host→guest session with token delivery/revocation.
- A real backend observer producing machine/incarnation identity and termination
  evidence (no PID/name/exit-code inference).
- Live epoch/grant revocation with the actual gateway and a synthetic provider (no
  external calls).
- In-flight Podman mutation ordering after client death; VM auto-restart prevention
  with an explicit observation window.
- Historical journal fencing/reconciliation, not authorized.
- A full synthetic M2/M3 path (controller-in-VM + scheduler + Git candidate + protected
  verification + final manifest) before any live gate.

### Next bounded live-validation preconditions and commands

Preconditions: owner authorization for VM mutations; no operational journal access;
synthetic provider only; temporary clean domain/continuity fixture.

```
GOOS=linux GOARCH=arm64 go build -trimpath -o /tmp/vibe-linux ./cmd/vibe
# host: create clean temporary authority/continuity paths, start experimental VM,
# deliver the guest token over the trusted SSH session (stdin, not a shared mount)
vibe fence status --json
vibe fence request --epoch 1 --reason "authorized validation"
# guest: run the synthetic M2/M3 path with the injected host observer and synthetic provider
```

Explicit residual blockers: no production host observer/fencing command, no
cross-VM transport implementation, no real gateway epoch integration into the
production serving path beyond the tested revocation call, historical journals
unresolved, admissions closed.

## 10. First hardened end-to-end run (PRIMARY)

Command:

```
go test -count=1 -run '^TestHardenedEndToEndSyntheticBoundaries$' ./internal/web/ -v
```

Result: **PASS** (see `FIRST-HARDENED-E2E-REPORT.md`). One hardened run, one task,
one small Git repository, one mandatory criterion. Real SQLite, Git, admission,
intent, verification authority, manifest, approval and completion; synthetic only at
the developer runtime and provider upstream boundaries. Durable trace:

- candidate `22e0d7ab749e95666541e56c45c70df74a0932a9`, baseline `83dc3826e06a10bf16901ea236e0c9f6c2c3cdc0`
- task manifest `vman_4tcvv0786fs8mc03dnsg`, hash `87c197176b18bc69abcdd9f41de4a81ba908cbd1899529887b1d40269ee0e975`
- run-scope manifest `vman_7698rhqacz5k77arg2w0`, hash `d39a96ad4d00b305b48619ebd383f2deadd312228cfd37bf535f7df6e51002b0`
- run `completed`, task `approved`, board clean, no attention, evidence applicability `full`, Changes bound to the candidate.

Negative coverage in the same harness/authority suite: second authority rejected,
stale generation after fence, unresolved/conflicting continuity rejected, incomplete
revocation stays pending, incomplete/fabricated reconciliation rejected, false start
success and unexpected incarnation rejected, real gateway stale token 401, red
manifest blocks approval, stale manifest blocks completion, hardened completion with an
empty legacy gate succeeds (no host gate).

# Later implementation note (2026-12-07)

This report records an earlier partial implementation state. The experimental
Phase B path now has a cross-VM authority transport and a read-only production
backend observer. A fresh synthetic-journal F.2 live test proved grant revocation,
old-epoch rejection, VM termination and new-incarnation recovery hold. Host
auto-start prevention, retained-effect reconciliation and historical settlement
remain unproven; M2 is still NO-GO. See `M2-FINAL-REPORT.md` section 20.
