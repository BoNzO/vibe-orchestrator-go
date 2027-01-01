# M5 T20 Podman infrastructure rehearsal R2 — PASS

Date: 2026-12-27. Status: **PASS — single authorized second real VM completed
and safely removed.** No provider call, quota probe, credential use, campaign
initialization or arm C execution occurred. The previous FAILED_INCOMPLETE
rehearsal report `M5-T20-PODMAN-REHEARSAL.md` is preserved unchanged.

## Runtime and report

- Podman: `podman version 6.2.0`
- VM name: `vibe-t20-reh2-1227T064257` (length <=30; absent before init)
- Report: `~/AIorchestrator/m5-t20-rehearsal-report-20261227T064257Z.json`
  SHA-256 `8a15b402b7d0bd9a818fc70c88364fca34dd5b36e0cccb4a7bf596d69ddfcd41`
- Rehearsal execution used the shared production modules
  `scripts/m5/t20_vm_lifecycle.py` (`VMLease`, `provision_guest`) and
  `scripts/m5/t20_subprocess.py` (`run_external`), the same code recorded in
  the definitive R2 package manifest.

## Real verification completed

1. Initial Podman inventory: 2 pre-existing foreign VMs listed, target absent.
2. Disk capacity check PASS (>24 GiB floor).
3. `machine init --provider libkrun --cpus 2 --memory 4096 --disk-size 20 -v <fixture>:/fence` PASS.
4. `machine inspect` confirmed VM identity/ownership; `machine start` PASS.
5. Guest SSH and `podman info` PASS.
6. `/fence` mount visible and byte digest of mounted controller matched host.
7. Dedicated storage/runroot created; `stat` confirmed mode `700`/`700`.
8. Loaded frozen `opencode.tar` and `golang.tar` via the shared binary stdin
   subprocess path; both `image load` operations returned 0.
9. `podman image exists` and `image inspect` verified the exact frozen image
   identities:
   - `sha256:9e2522432255ffa17f11c6f414fa0ab896e7fcf4a4a99664d7c5ffb426aab3d8`
   - `sha256:85748d6371188f0d940e4ed13d55acf79f4cc80b64c5a58cd0ad2aa316140258`
   The comparison used the image identity field (`Id`) of Podman inspect,
   not generic substring matching.
10. Controller Linux ARM64 copied to guest, chmod 700, SHA-256 host/guest
    matched: `e319bcbb6997843f624075f7904f1b1ac006f458d74f3d0f529fda94c0f12c39`.
11. Local preconditions for future `vibe m5 run` verified (package `vibe`,
    quota probe, relay, controller binaries, fixture dirs, fence mount, loaded
    image digests, no provider credentials mounted).
12. Teardown: `machine stop` exit 0 -> `machine rm -f` exit 0 -> valid final
    inventory without rehearsal VM; pre-existing foreign VMs unchanged;
    residual rehearsal processes: none.

## Package identity coherence

The rehearsal used the repo operational modules whose SHA-256 values equal the
definitive R2 package manifest module digests (see
`M5-FREEZE-T20-DIAGNOSTIC-R2.md`): runner `b19142f5...`, vm_lifecycle
`d3ba5dcb...`, subprocess `00993beb...`. No live GO was registered; the R2 GO
document remains DRAFT — NOT APPROVED. No future R2 lock was created.
