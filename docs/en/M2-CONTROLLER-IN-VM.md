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
