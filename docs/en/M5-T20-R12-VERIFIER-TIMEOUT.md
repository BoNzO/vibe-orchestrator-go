# R12 verifier timeout: evidence and remediation

Last updated: 2026-12-28

The preserved R12 run-scope `p1-go-test` started its Podman command at 08:40:06.337Z and returned at 08:50:02.755Z after 596.417 s. The policy timeout was 600 s; its parent context started before the snapshot and container command. The runtime returned `context deadline exceeded`, recorded no exit status, quarantined the effect and opened `verification_runtime_uncertain`. The CID file contained a valid container ID, but the original telemetry did not inspect the container after expiry. This evidence does not establish a test failure, OOM, Podman crash or VM failure. The VM teardown succeeded. The P1 task checks passed before the run-scope timeout.

`runCheck` now records the effective deadline from the earlier of the check timeout and parent context. After quarantine it performs a read-only container inspect with a separate three-second deadline. Telemetry distinguishes a missing identity, failed inspect, running/exited/paused/dead and OOM. None of these observations settles the effect or produces a verification manifest. Tests exercise each diagnostic branch, inherited deadline, and the unchanged fail-closed ledger result.

The R12 change does not make a check that exceeds the existing 600-second policy limit pass. Before another five-slot live attempt, measure `p1-go-test` with the candidate and VM resource profile under representative load, and investigate sustained runtimes near the limit. A new live package and owner decision are required. R8–R12 and their ledgers remain read-only; release remains NO-GO.
