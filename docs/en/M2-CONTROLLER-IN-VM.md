# M2 controller-in-VM deployment (procedure, not executed)

Status: implementation preparation only. No operational migration was performed.
M2 acceptance NOT GRANTED. Live gate execution NOT DEMONSTRATED.

## Authority model

- The **trusted host** owns the `runtimeauthority` file and the VM lifecycle. The
  guest never edits host authority and cannot reopen a domain.
- The controller runs only in the VM. There is no concurrent host controller and no
  second admission/scheduler. The existing SQLite state, intent ledger, continuity
  lock and verification authority remain the only authorities.
- The guest receives `{domain, journal, vm, instance, epoch, token}`; the host
  validates it against the authority file before every runtime check. Missing host
  state, stale epoch/token, or a different VM/journal identity fails closed.
- The authority file and its lock live on a **host-local filesystem**. Do not put them
  on a shared macOS/Linux mount. The VM must not mount the authority file or the
  operational continuity registry.
- The provider relay stays provider-only and never receives the Podman socket.

## Layout inside the VM (trusted, VM-local)

| Path | Purpose |
|---|---|
| `/var/lib/vibe/state/state.db` | SQLite state (trusted Linux filesystem) |
| `/var/lib/vibe/checkpoints/` | Git checkpoint refs / metadata |
| `/var/lib/vibe/workspaces/` | Authoritative per-run workspaces |
| `/var/lib/vibe/evidence/` | Evidence and manifests |
| `/var/lib/vibe/stage/` | Disposable copies (removed per run) |
| `/etc/vibe/vibe.yaml` | Owner-controlled config (0600 if secrets, none by default) |

Workers get only disposable mounts; no state, Git metadata, authority file,
continuity registry or provider credential.

## Build and install (proposed)

1. Build on the trusted host:
   `GOOS=linux GOARCH=arm64 go build -trimpath -o /tmp/vibe-linux ./cmd/vibe`.
2. Verify checksum and copy into the VM through the trusted connection to a versioned
   directory, e.g. `/usr/local/libexec/vibe/versions/<version>/vibe`.
3. Verify `vibe version` and the config inside the VM. Never copy host state into the
   VM.
4. Create the VM-local directories with owner-only permissions. Do not migrate
   operational data; a new VM-local state is a new domain only with explicit owner
   authorization.
5. Start the controller under the VM user (systemd user unit or an owner-invoked
   process). Obtain the host authority token only through the trusted host connection,
   not a shared file. Validate the guest binding before work starts.
6. Serve Mission Control on VM loopback, or forward it through a local trusted channel.
   No public bind, no new web write path.

## Upgrade / rollback

- Stop the controller through the owner path; do not fence the VM for an upgrade.
- Install the new version beside the old one; switch the launcher symlink atomically.
- Keep the previous version until the new one passes `make check`-equivalent and
  smoke checks inside the VM.
- Roll back by switching the symlink back. State schema upgrades must remain additive;
  a rollback across a schema change is not implied.
- Never copy or edit the host authority file as part of an upgrade.

## Constraints

- No Podman socket in the provider relay.
- No second scheduler, admission authority, ledger or continuity copy.
- No host fallback if the VM, authority file or identity is unavailable.
- No migration of operational journals or registry in this mission.

### Guest entry over authority stdio

`vibe offline run-plan --authority-stdio --authority-config /private/guest.json`
uses the same guest composition as `vibe-phaseb --guest --config /private/guest.json`.
The private configuration must include the host-issued `journal_ref`. The guest
sends that logical reference and no physical SQLite path. Missing references are
rejected before transport. Local offline flags cannot be combined with this mode.
The scheduler uses `RemoteLoopJournal` and the pipeline uses `RemoteJournal`.
Stdout is reserved for the authority protocol; run results are written to stderr.
The configuration remains a private phase-B configuration; it must not be logged.
The host must serve `ServeHostAuthorityWithJournal` on the other end of the stream.
This entry alone does not make the legacy phase-B fixture copy script a split
host/VM deployment: that script still requires a separate deployment correction.

### Remote synthetic M2 execution

- The M2 launcher consumes `M2Gateway` (authorize/summary/revoke) and
  `M2Journal` (effects, gateway state, revocation, incident) interfaces. The
  local constructors keep the same `BoundToJournal` checks; the guest uses the
  remote constructors with typed adapters over the authority session.
- The typed authority methods are `m2_authorize`, `m2_summary`, `m2_revoke`,
  `m2_gateway_state`, `m2_revoke_gateway`, `m2_revoke_gateway_active` and
  `m2_open_incident`. The host adapter receives the DB and gateway through the
  controller services; no handle crosses the session.
- The gateway listener remains host-only loopback. The pinned relay is mounted
  from `/fence/vibe-m2-relay`; the relay reaches the host listener through the
  libkrun `host.containers.internal` alias. No public bind or published port is
  introduced.
- The host composition supplies a deterministic, network-free synthetic
  `http.RoundTripper` covering the title request, the tool-call turn and the
  final answer, with SSE usage, `billing_source` and `[DONE]`.
- Host completion now verifies: run completed, exactly one `run.completed`,
  observed M2 usage, every grant revoked, no pending/uncertain request, observed
  candidate/output and no open incident or expected effect.

### Reuse an existing experimental VM

`VIBE_PHASEB_REUSE_VM=1` uses the existing `vibe-m2-exp-20261202` VM without
`podman machine init` or `rm`. The script verifies the single `/fence` mount,
ARM64 rootless Podman, the pinned images and the controller/relay binaries
inside the VM. Images are transferred only when absent. The operational default
VM is stopped only when needed and restored on exit. The database, authority
and continuity registry stay outside the `/fence` mount. This is live
preparation; no live VM run is part of V1.4.
