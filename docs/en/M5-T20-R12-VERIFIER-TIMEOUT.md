# R12 verifier timeout: evidence and remediation

Last updated: 2026-12-28

The preserved R12 run-scope `p1-go-test` started its Podman command at 08:40:06.337Z and returned at 08:50:02.755Z after 596.417 s. The policy timeout was 600 s; its parent context started before the snapshot and container command. The runtime returned `context deadline exceeded`, recorded no exit status, quarantined the effect and opened `verification_runtime_uncertain`. The CID file contained a valid container ID, but the original telemetry did not inspect the container after expiry. This evidence does not establish a test failure, OOM, Podman crash or VM failure. The VM teardown succeeded. The P1 task checks passed before the run-scope timeout.

`runCheck` now records the effective deadline from the earlier of the check timeout and parent context. After quarantine it performs a read-only container inspect with a separate three-second deadline. Telemetry distinguishes a missing identity, failed inspect, running/exited/paused/dead and OOM. None of these observations settles the effect or produces a verification manifest. Tests exercise each diagnostic branch, inherited deadline, and the unchanged fail-closed ledger result.

The R12 change does not make a check that exceeds the existing 600-second policy limit pass. Before another five-slot live attempt, measure `p1-go-test` with the candidate and VM resource profile under representative load, and investigate sustained runtimes near the limit. A new live package and owner decision are required. R8–R12 and their ledgers remain read-only; release remains NO-GO.


## Offline R12 p1-go-test measurement and root cause

Date: 2026-12-28. Dedicated VMLease Podman VM (`libkrun`, 2 CPU, 4096 MiB),
frozen verifier image `sha256:85748d...`, R12 candidate
`3d45304cd29fedc237d3e60b7fb5b9e312571369` plus protected P1 public test,
read-only `/work` and module cache, cold per-container tmpfs `/go-cache` 1536m,
`GOMAXPROCS=2`, `GOFLAGS=-p=2`, no provider credentials, no campaign DB.
Harness: `scripts/m5/t20_r12_verifier_benchmark.py` and
`scripts/m5/t20_r12_verifier_sequence_probe.py`.

Runs executed with normal launchd QoS (no `ProcessType=Background`):

| Measurement | Run 1 | Run 2 | Run 3 |
|---|---:|---:|---:|
| Snapshot preparation (copy/chmod/hash) | 0.609 s | 2.825 s | 0.411 s |
| Podman container start latency | 5.023 s | 0.287 s | 0.268 s |
| Container `go test ./...` span | 94.065 s | 97.727 s | 129.005 s |
| Host total including inspect/cleanup | 99.174 s | 99.353 s | 129.911 s |
| Peak CPU (podman stats sample) | 121.04% | 128.19% | 120.69% |
| Peak memory | 1203.2 MiB | 1131.5 MiB | 1300.5 MiB |
| Container final state | exited 0, no OOM | exited 0, no OOM | exited 0, no OOM |

All three runs passed and stayed below 600 s with worst-case margin 471.0 s
(4.65x). Sequential productive-transport probe (build/vet/test then
`p1-go-test` in one VM) measured 64.39 s / 69.33 s / 99.63 s / 106.86 s.
Snapshot preparation and Podman startup are sub-3-second and sub-6-second
respectively; they are not the cause of the timeout.

Root cause identified: `scripts/m5/t20_launcher.py` generated the launchd
plist with `ProcessType=Background`. Launchd applies background QoS/I/O
throttling to that job and its descendant runner/guest-controller/Podman VM
process tree, making verifier checks and VM file I/O several times slower
(live R10/R11/R12 `p1-go-test`: 422-596 s; live task checks ~180-478 s versus
offline ~64-129 s). The same fixture preparation under a Background plist did
not finish hardlink copy in more than five minutes and was aborted, while the
fixed Standard-QoS launcher plist completed all three full benchmark runs.
The fix removes `ProcessType=Background` (default Standard QoS) and adds a
regression assertion rejecting `ProcessType`/`Background` in the generated
plist. The 600 s timeout, fail-closed quarantine, container resource/security
limits and all other policy checks are unchanged. Verification after the fix:
`p1-go-test` 94.1-129.0 s (worst margin 471 s < 600 s), no OOM, no timeout;
gate GREEN. R8-R12 evidence remains read-only; release remains NO-GO until a
new R13 package and separate live owner GO prove P1-P5 end-to-end.


### Offline P1-P5 verifier path check after the launcher fix

`scripts/m5/t20_verifier_benchmark.py --source p12345 --variants E`
(pinned baseline projects, frozen verifier image and module cache, 600 s
timeout per check, fixed Standard-QoS launchd plist):

| Project | build | vet | test | result |
|---|---:|---:|---:|---|
| P1 | 39.1 s | 43.1 s | 92.2 s | pass |
| P2 | 41.2 s | 48.9 s | 47.8 s | pass |
| P3 | 113.0 s | 106.1 s | 113.9 s | pass |
| P4 | 23.1 s | 27.5 s | 32.7 s | pass |
| P5 | 48.5 s | 52.3 s | 57.0 s | pass |

Worst single check is 113.9 s (486.1 s margin under the unchanged 600 s
limit). All checks exited 0 with no timeout or OOM and VM teardown verified.
The P1-P5 prompt/rework matrix also passes offline.
