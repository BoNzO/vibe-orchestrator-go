# M2 — Infrastructure Fencing Feasibility Report

**Date:** 2026-12-01 (maintenance window executed)
**Status:** F0–F5 executed on an isolated experimental VM. **F1 PASS, F2 PASS
(containment; ordering INCONCLUSIVE), F3 PASS, F4 PASS (synthetic).**
**M2 acceptance: NOT GRANTED. Live gate execution: NOT DEMONSTRATED. M3 full
acceptance: PENDING LIVE VALIDATION.** ADR 0027 is ACCEPTED as architecture; implementation and
operational validation remain pending. Three journals remain unresolved; admissions remain closed.

No provider call, no live M3 gate, no journal/registry/database write, no reset, no
new account, no admission reopening, no operational runtime configuration change.

## 1. Operational environment verified before stop

| Item | Observed |
|---|---|
| Podman | 6.2.0 client darwin/arm64; server 6.2.0 linux/arm64 rootless |
| Machine | `podman-machine-default`, running, `libkrun`, 6 CPU, 2048 MiB, 100 GiB |
| Hypervisor | `krunkit` PID **74178** |
| gvproxy | PID 74177 |
| Config | `<HOME>/.config/containers/podman/machine/libkrun` |
| SDK socket | `unix:///run/user/227387961/podman/podman.sock` |
| Operational mounts | `/Users`, `/private`, `/var/folders`, container config |

## 2. Preflight inventory (F0.1)

- Containers/pods/volumes in the operational VM: **none** (`[]`, `[]`, `[]`).
- Networks: only the default `podman` bridge.
- Automatic services: `podman.socket` active/enabled; `podman-restart.service`,
  `podman-auto-update.service`/timer disabled; no container units.
- No Vibe/OpenCode workload in the VM. Host `opencode` processes were outside the VM
  and were not touched.
- Three unresolved journals and the continuity registry hashed (read-only), plus
  per-file manifests for candidates/stage/evidence directories.
- Restore plan: owner-controlled `podman machine start`, inventory, restart-unit check,
  journal/registry hash comparison. No blocker found.

## 3. Operational stop (F0.2)

- Re-checked machine identity immediately before the command.
- `podman machine stop podman-machine-default` (ordinary stop; no forced kill, no
  reset, no rm, no config/disk edit).
- Observed: state `stopped`; hypervisor PID 74178 absent; old API socket unusable.
- The stop was **not** interpreted as historical fencing; journals/registry untouched.

## 4. Experimental environment

| Item | Value |
|---|---|
| Machine | `vibe-fence-f1-1796163654`, libkrun, 2 CPU/2048 MiB/20 GiB |
| Mounts | only `/tmp/vibe-fence-fixture-vibe-fence-f1-1796163654` → `/fence` |
| Home/operational mounts | none (`/Users`, `/private`, `/var/folders` excluded) |
| Runtime | libkrun, rootless, separate socket/config/disk |
| State | created, used, removed after evidence copy |
| Evidence | `<HOME>/AIorchestrator/m2-fencing-evidence-20261201-232001` |

The isolation gate passed on the machine config: exactly one dedicated mount; no
operational path. The experimental VM never had access to Vibe journals, registry,
workspaces or provider credentials (none present).

## 5. Commands executed (summary)

```
podman version/info/machine inspect/list/info/init/start/stop/rm
podman --connection <exp> pull/create/start/stop/inspect/ps/update
podman machine ssh <exp> systemctl list-units/list-unit-files, ps
curl --unix-socket ... /v4.0.0/libpod/_ping (in VM, 200)
in-VM python3 API client: POST /v4.0.0/libpod/containers/<id>/start, then killed client
sha256 manifests of journals/registry/run artifacts
sqlite3 copy integrity_check; git fsck --strict
```

No command targeted the operational VM except its authorized stop/start. No
`podman machine set/reset/rm` on the operational machine.

## 6. F1 — Confirmed VM termination — PASS

- Experimental stop took **11 s**.
- Machine state: `stopped`.
- Hypervisor PID 73999: **absent**.
- Previous API connection: **dead**.
- After controlled restart: container `vibe-fence-work` **not running**.
- Its marker in `/fence` was preserved.
- Exit code alone was not used as proof; state, process absence and socket failure were
  checked.

## 7. F2 — Late mutation containment — PASS (containment), ordering INCONCLUSIVE

Initial condition demonstrated in the experimental VM:

- a client submitted `POST /v4.0.0/libpod/containers/<id>/start` over the VM Podman
  socket;
- the client process was gone while the **container was running** and the start marker
  existed (`request-sent` + `container-started`);
- acknowledgment was therefore absent, while the mutation had been accepted.

Then the experimental VM was stopped with the F1 checks:

- state `stopped`, hypervisor absent, connection dead;
- after restart the same container was **not running**;
- the marker survived.

**Explicit limit:** the client/container timestamps came from different clocks (VM
clock offset), and no backend delay hook exists, so “start completed specifically
after client death” is **INCONCLUSIVE**. What is demonstrated is: an accepted mutation
with lost acknowledgment did not survive the VM termination as a writer. No sleep was
used as proof.

## 8. F3 — Restart prevention and controlled recovery — PASS

- `podman-restart.service` and `podman-auto-update.timer` are disabled.
- A container created with `--restart=always` was **not running** after a full
  VM stop/start cycle (`false always` observed).
- After controlled restart, `restart=no` was set and the container stopped.
- **VM auto-restart prevention is NOT DEMONSTRATED**: no explicit wait-after-stop was
  performed in this run. No Podman machine auto-start unit was found, and recovery
  required an explicit owner `machine start`.
- No old controller/supervisor existed in the VM; previous connections were dead
  during stop.

## 9. F4 — Artifact preservation — PASS (synthetic)

- 34 synthetic files in `/fence` (stage, candidate, Git repo, SQLite DB, client
  artifacts) had **identical SHA-256 manifests** before/after the final stop/restart.
- SQLite copy `PRAGMA integrity_check` → `ok`.
- `git fsck --strict` → clean.
- Files remained accessible from the VM after recovery.
- Limits: the WAL was empty after fixture creation, so **WAL-frame preservation under a
  live writer is not demonstrated**; whole-file equality is not a substitute for a
  live Vibe journal integrity test (no Vibe journal was opened).

## 10. Proof obligations

| Obligation | Result |
|---|---|
| 1. No currently observed writer | **PASS (experimental)** after controlled restart: no running container. |
| 2. No surviving writer | **PASS (experimental)**: VM stop + hypervisor absent + restart inspect; no container running. |
| 3. No delayed operation capable of creating/restarting a writer | **PASS bounded (experimental)**: the backend instance no longer exists after confirmed stop; no auto restart; no writer after restart. No operation-level service log; post-stop RPC impossibility is inferred from backend termination, not from a receipt. |
| 4. Durable prevention of future effects from old authority | **PARTIAL**: VM stop and owner-controlled start prevent the old instance; fencing epoch/grant invalidation is not implemented. |
| 5. Reconciliation of retained effects/artifacts | **NOT DEMONSTRATED** for historical journals; only synthetic artifact preservation was tested. |

## 11. Historical journals

The three journals remain exactly as before:

| Journal | SHA-256 prefix |
|---|---|
| `m2-real-20261201-084517/state.db` | `c93698483c16dd8b…` |
| `m2-real2-20261201-101914/state.db` | `41b0364ce8b22c15…` |
| `m2-real3-20261201-104124/state.db` | `85dad39f4b056eaf…` |

Registry hash unchanged; per-run artifact manifests unchanged. No journal was opened,
checkpointed, repaired, migrated, imported or reconciled. They remain `unresolved`.
The historical reconciliation procedure was **not executed**.

## 12. Operational restoration (F5)

- Experimental machine and fixture removed only after evidence copy.
- `podman-machine-default` restarted under owner control.
- Final state `running`; new gvproxy/krunkit PIDs (75024/75025).
- Containers: none. `podman.socket` active; `podman-restart` and auto-update disabled.
- No Vibe/OpenCode process in the VM.
- Journal/registry hashes and run-artifact manifests: **unchanged**.
- **Anomaly recorded:** the first restore start reported success but the machine
  remained `stopped` with no hypervisor process; an immediate second start succeeded
  (state `running`). The operational VM is currently restored and healthy; this
  start-instability must be re-tested in a controlled window before relying on
  automated recovery.

## 13. Decision and recommendation

**GO for the accepted ADR 0027 architecture (infrastructure-level fencing via confirmed
VM termination) based on this experimental evidence, with the limits below.** The minimal model (controller in
the VM, local rootless Podman, provider relay unchanged, owner-controlled stop/start)
is supported for the tested libkrun environment.

**NO-GO for M2 acceptance, admission reopening or historical journal resolution.**
The remaining prerequisites are:

1. Implement the durable fencing epoch/grant invalidation and an owner-gated reopening
   protocol (ADR 0027 acceptance is architectural; enforcement is pending).
2. Demonstrate the historical journal fencing/reconciliation procedure separately; if
   proof is incomplete, keep the three journals unresolved.
3. Re-test the observed restore start anomaly and define a deterministic recovery
   procedure.
4. Run the live protected-verification and hostile-worker tests of the M3 plan before any
   live gate execution.

## 14. Evidence and reproducibility

- Evidence: `<HOME>/AIorchestrator/m2-fencing-evidence-20261201-232001`
  (`preflight/`, `stop/`, `experiment/`, `restore/`, fixture copy, scripts output).
- Reproducible script: `scripts/m2-fencing-feasibility.sh` (requires
  `VIBE_FENCING_AUTHORIZED=1`; refuses if any other machine is running; creates an
  isolated experimental machine with only a dedicated `/fence` mount; preserves
  evidence outside the fixture; removes only its own machine). It reflects this
  experiment, including the F2 API-client and the config-based isolation gate.
- No commit, merge, push or deploy.
