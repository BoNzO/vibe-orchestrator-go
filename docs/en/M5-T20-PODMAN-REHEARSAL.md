# M5 T20 Podman infrastructure rehearsal — 2026-12-27

Status: **FAILED_INCOMPLETE — one real VM created and safely torn down; new
real-VM authorization required before readiness.** No provider call, quota
probe, credential use, campaign creation or arm C execution occurred.

## Runtime

- Podman version: `podman version 6.2.0`
- VM name used for the one real VM: `vibe-m5t20-reh-1227T054658`
- Rehearsal report: `~/AIorchestrator/m5-t20-rehearsal-report-20261227T054658Z.json`
  SHA-256 `a6c7b05b999aa223a9bd74b74bb718f997b4750e4c4c70e8df8047f111777928`
- Earlier pre-creation reports with rejected attempts are preserved:
  `m5-t20-rehearsal-report-20261227T054553Z.json` and
  `m5-t20-rehearsal-report-20261227T054642Z.json`.

## Observations and defect discovery

1. Podman 6.2.0 rejects machine names longer than 30 characters:
   `Error: machine name "..." must be 30 characters or less`. Earlier
   pre-creation rehearsal invocations used the long example name and were
   refused before creating any VM. `VMLease.precheck_absent` now rejects
   names outside 1..30 characters fail-closed before touching Podman; the
   rehearsal uses a short unique name.
2. The real VM was created, identity-verified with `machine inspect`, started,
   and reached guest SSH. Verified inside the guest:
   - `podman info` returned successfully (arm64, 2 CPUs, Fedora podman-mac)
   - `/fence` mount visible: `/fence/bin/vibe-phaseb-linux-arm64` existed in guest
   - dedicated storage/runroot directories were created and `stat` returned `700`
3. While loading the frozen local image archives, the rehearsal/runner path
   failed with `'_io.BufferedReader' object has no attribute 'encode'`.
   Root cause: image payload was passed as an open binary file object to a
   subprocess helper that defaulted to text mode. This also existed in the
   runner external-command boundary. Corrected in the shared VM provisioning
   code: the archive is read as binary bytes and the external-command helper
   selects binary mode for non-str input. Hermetic regression added.
4. Teardown ran through the ownership-verified `VMLease`:
   `machine stop` (exit 0) -> `machine rm -f` (exit 0) -> valid final inventory
   without the rehearsal VM. Both pre-existing foreign machines remained
   unchanged (`vibe-m5r12-20261218T172000Z`, `podman-machine-default`);
   residual rehearsal processes: none; no provider credential mounted.

## Not reached in the real rehearsal

Because the image-load step failed, real verification of frozen image digests,
guest controller copy/SHA-256, local `vibe m5 run` preconditions and a complete
end-to-end rehearsal report did not complete. The one authorized real VM was
already consumed and torn down. **No second real VM was created without new
owner authorization.**

Hermetic tests cover the binary payload/text-mode fix, Podman 6.2.0 name length
and machine lifecycle contract; a further single real VM rehearsal against the
final R2 package is required before declaring readiness. The R2 package below is
prospective and not live-authorized.
