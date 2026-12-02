# REAL TRANSPORT & EXECUTABLE RUNTIME INTEGRATION

**HOST/GUEST TRANSPORT: PASS** (protocol implemented and exercised with a real OS
process; live SSH-to-VM execution NOT DEMONSTRATED)

**TRUSTED HOST OBSERVER: PASS** (implementation plus injected command/process tests;
live libkrun observation NOT DEMONSTRATED)

**AUTOMATED HARDENED SCHEDULER E2E: BLOCKED** (the existing scheduler loop does not
create execution intents/candidates or invoke verification; the accepted application
E2E remains a manually assembled harness and is not accepted as this result)

No provider call, no live Podman/VM mutation, no operational journal/registry/database
change, no admission reopening, no M4/UI work, no commit/push.

## 1. Host/guest transport

Implementation: `internal/runtimeauthority/transport.go`.

- `StartHostSession(cmd, store)` starts an owner-configured trusted command with
  stdin/stdout pipes; no token in argv or environment.
- The guest presents `{op, domain, journal, vm, machine, instance, epoch, token}` on
  every `Check`; the host calls `Store.ValidateGuest` **before** the round-trip, so a
  revocation/fence is observed on the next check.
- Session loss, invalid reply, stale token/epoch, wrong journal/VM/machine/instance or
  host authority unavailability fail closed.
- Token delivery is not treated as a one-time capability: it is revalidated per
  checked effect, and a static token alone cannot survive generation revocation.

Reproduction:

```
go test -count=1 -v -run 'TestHostSession' ./internal/runtimeauthority/
```

Observed: real `sh` child process served the session; pre-fence check succeeded;
`RequestFence` invalidated the generation; the next check was rejected; a dead child
failed closed. Live `podman machine ssh` wiring is documented but **not executed**;
the transport command is an injected trusted boundary so the future SSH command can
replace the `sh` fixture without application changes.

## 2. Trusted host observer

Implementation: `internal/runtimeauthority/podman_observer.go`.

- `PodmanObserver` executes read-only `podman machine inspect` through `CommandRunner`
  and combines it with injected process, socket, worker and restart probes.
- Durable machine identity = SHA-256 of machine name, creation identity and config
  directory; runtime incarnation comes from the process probe (`InstanceID`), not the
  PID or name alone.
- A `running` machine with no process, a `stopped` machine with a live process/socket,
  unknown state, missing incarnation or incomplete inspect are rejected.
- `ExecCommandRunner` is the real read-only command adapter; `NewPodmanObserver`
  binds it to caller-supplied trusted probes. No production fencing command is
  exposed.

Reproduction:

```
go test -count=1 -v -run 'TestPodmanObserver|TestExecCommandRunner' ./internal/runtimeauthority/
```

Observed: same machine with a new incarnation, false stopped/running contradictions,
unknown state and missing probes all rejected. **Live libkrun observation is NOT
DEMONSTRATED**; no VM was touched.

## 3. Automated hardened scheduler E2E — BLOCKED

Exact path inspected:

- `orchestrator.Loop` → `loopStep` → `ExecuteTaskAttempt` → `reviewStep`.
- The loop does not create execution intents/checkpoints, does not import a Git
  candidate or bind an `execution_results` row, and never invokes the verification
  lifecycle.
- `verification.CheckTaskApprovalTx` / `CheckRunCompletionTx` require an admitted
  manifest, current attestation, durable result candidate and run-scope manifest.
  Therefore a hardened run driven by the current loop cannot reach approval/completion
  without external setup.

The existing `TestHardenedEndToEndSyntheticBoundaries` is automated but **manually
constructs** the attempt, gate, review, commit and intent settlement; it is retained as
an application integration regression, not claimed as this result.

**BLOCKED call path:** `orchestrator.Loop` → `ExecuteTaskAttempt` (no durable
execution intent/candidate result) → `reviewStep` → `ApplyTaskApproval` →
`verification.CheckTaskApprovalTx` → `ErrNoManifest`/`ErrNoCandidate`.

**Smallest required wiring (not implemented):** have the existing execution path create
the durable intent/checkpoint, use `workspace.ImportCandidate` for the developer diff,
bind the result, and invoke the existing verification lifecycle before `reviewStep`.
No new scheduler or authority is needed.

## 4. Functional synthetic provider

`internal/runtimeauthority/gateway_internal_test.go`:

- gateway `Authorize`, request to `/openai/v1/chat/completions`, synthetic
  `jsonTransport` response, `200`, `Summary` usage accounting, `Revoke`;
- a second test proves a revoked token is `401` at the real gateway boundary;
- no external network or provider call.

Reproduction:

```
go test -count=1 -v -run 'TestGatewaySyntheticInferenceAccounting|TestFenceRevokesRealGatewayGrant' ./internal/runtimeauthority/
```

## 5. Corrections and enforcement

- Canonical continuity validation: required fields, version, known states, absolute
  clean paths, tokens, duplicates, permissions, journal identity; active ownership is
  accepted only for the current journal+token; unresolved/conflicting active entries
  block.
- Fence request persists `grant_revocation=pending` before revocation; failure stays
  pending; idempotent retry settles only after the effect; a pending/absent revocation
  cannot reach activation/reopening.
- Activation is separate from reopening and requires `grant_revocation=revoked` plus
  clean continuity; reopening never implies admission.
- Reconciliation requires a `ReconciliationVerifier`; production has no verifier, so
  reconciliation is disabled and caller-supplied booleans are not accepted.
- Machine identity and runtime incarnation are separate; recovery requires the same
  machine with a new incarnation.
- Hardened completion still avoids the legacy host gate (previous E2E regression).

## 6. Linux ARM64 build

```
GOOS=linux GOARCH=arm64 go build -trimpath -o /tmp/vibe-linux-arm64 ./cmd/vibe
file /tmp/vibe-linux-arm64
```

Observed: ELF 64-bit LSB executable, ARM aarch64, statically linked, 19,833,192 bytes.
No operational migration; no deployment to the VM.

## 7. Quality

`make check` → **GATE GREEN**, coverage **79.1%** (floor 79), zero unexecuted
production functions, all existing checks/invariants. Full output archived at
`/tmp/real-runtime-check5.log`.

## 8. Remaining live proof obligations

- Actual SSH/stdin transport to the VM controller (the protocol is tested with a local
  OS process only).
- Live libkrun observer using the real process/socket/worker probes; no VM mutation
  authorized here.
- Automated scheduler wiring (Section 3).
- Real rootless Podman verification runtime and hostile-worker isolation.
- Historical fencing/reconciliation, not authorized.
- Live M3 gate and final verification; provider remains synthetic/zero-call.

## 9. Bounded next live-validation procedure

1. Owner authorizes a temporary experimental VM/controller window; no operational
   journals or registry.
2. Start the Linux controller with the authority token over the SSH session stdin;
   run `vibe fence status` and a guest check.
3. Fence request followed by stale-token check; verify session loss and revocation.
4. Run the observer against the experimental machine; require machine identity,
   incarnation, process/socket contradictions and unknown-state rejection.
5. Run the synthetic gateway request/response/accounting/revocation path.
6. Only after Section 3 wiring, run the hardened scheduler E2E with the synthetic
   developer/provider and protected verification.

## 10. Residual blockers

- Automated hardened scheduler E2E is the primary blocker; no PASS is claimed.
- Production SSH command wiring and live observer are unexecuted.
- Production reconciliation evidence source is absent.
- Historical journals unresolved; admissions closed.
- M2 acceptance NOT GRANTED; live gate execution NOT DEMONSTRATED; M3 full acceptance
  PENDING LIVE VALIDATION.
