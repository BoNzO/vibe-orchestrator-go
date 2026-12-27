# M5 T20 verifier performance diagnosis and remediation

Date: 2026-12-27. Scope: verifier runtime only; no provider calls, no live
campaign, no qualification evidence. Product candidate R5 includes the bounded
parallel verifier configuration and persistent per-check telemetry.

## R4 primary failure evidence

R4 slot 1 P1 task verification admission `vadm_jdmxn5tpr7456ywg2qv0` used policy
checks with `timeout_seconds=600` each (`p1-task-build`, `p1-task-vet`,
`p1-task-test`). R4 effect timestamps (UTC) show:
- admission `09:45:30`;
- build effect expected `09:45:38` (duration to next effect ~421 s);
- vet effect expected `09:52:39` (duration to next effect ~483 s);
- test effect expected `10:00:42`; at `10:10:36` `p1-task-test` hit its 600 s
  deadline (`verification: Podman runtime: context deadline exceeded`),
  `QuarantineEffect` opened `verification_runtime_uncertain` and the frozen stop
  policy stopped the campaign.

The direct trigger is therefore the **verifier check timeout** on
`p1-task-test`; the R4 database cannot prove the exact time split inside a
check between container start, Go compilation, test execution, snapshot
copy/hash or host contention. R4's launcher was not the cause: it ran
continuously ~51m47s and stopped cleanly after the runner failure.

## Isolated benchmark evidence

Harness: `scripts/m5/t20_verifier_benchmark.py`, local dedicated Podman VM via
`VMLease`, frozen verifier image `sha256:85748d...` and frozen module cache,
isolated copy of R4 candidate `b8ad6c60...` (or pinned baseline), no provider
credentials, no campaign DB, real `go build ./...`, `go vet ./...`,
`go test ./...` in disposable read-only rootless containers with
`--network=none`, `--cap-drop=ALL`, `--security-opt=no-new-privileges`,
pinned image and read-only `/work` + module cache. Each check had 600 s
timeout and all checks in the table below exited 0 (no OOM, no timeout).

Measured results (seconds; wall-clock, single runs; not statistical
percentiles):

| Config | Checkout | build | vet | test | total | Notes |
|---|---|---:|---:|---:|---:|---|
| A original R4 | candidate b8ad | 54.2 | 62.7 | 122.3 | 239.2 | 1 CPU, GOMAXPROCS=1, -p=1, tmpfs cache |
| B bounded parallel | candidate b8ad | 31.4 | 35.1 | 67.8 | 134.3 | 2 CPU, GOMAXPROCS=2, -p=2 |
| B repeat 1 | candidate b8ad | 38.8 | 43.5 | 89.3 | 171.6 | variability observed |
| B repeat 2 | candidate b8ad | 50.9 | 59.5 | 100.8 | 211.2 | worst final measurement; max check 100.8 s (<600) |
| C native guest workspace | candidate b8ad | 35.1 | 43.3 | 85.3 | 163.7 | same as B + guest-native copy, identity-verified; no gain over B |
| D warm private cache volume | candidate b8ad | 31.1 | 9.2 | 41.1 | 81.4 | shared only across checks of one benchmark admission; not selected |
| E final (B + 1536m /go-cache) P1 run 1 | candidate b8ad | 38.0 | 43.0 | 75.9 | 156.9 | final config, pass |
| E final P1 run 2 | candidate b8ad | 33.1 | 37.3 | 82.4 | 152.8 | final config, pass |
| E final P1 run 3 | candidate b8ad | 34.2 | 41.8 | 90.1 | 166.1 | final config, pass; max check 90.1 s (<600) |
| E final baseline P1 | pinned p1 | 42.7 | 47.6 | 79.4 | 169.7 | pass |
| E final baseline P2 | pinned p2 | 24.5 | 25.5 | 28.4 | 78.4 | pass |
| E final baseline P3 | pinned p3b | 34.1 | 46.3 | 110.0 | 190.4 | pass; with B 768m cache P3 test failed at 101.1 s with `link: mapping output file failed: no space left on device` (tmpfs exhaustion, real negative detected) |
| E final baseline P4 | pinned p4 | 21.6 | 27.9 | 29.9 | 79.4 | pass |
| E final baseline P5 | pinned p5 | 46.7 | 57.1 | 56.2 | 160.0 | pass |

All final E runs exited 0 for every build/vet/test check; no timeout, no OOM,
no cleanup error, no runtime effect left unresolved in the positive benchmark
containers. Detailed evidence is in `M5-T20-VERIFIER-BENCHMARK-RESULTS.md`.

## Diagnosis

- The R4 container sequence itself is feasible: even original A finishes all
  three checks in ~4 minutes in the isolated benchmark, whereas R4 observed
  ~7–8 minutes between effects and a 600 s timeout on the test check. The exact
  R4 amplification (host/monitor contention, shared-filesystem snapshot copy and
  hashing, or runtime wait outside the measured container command) is not
  provable from R4 evidence; it is explicitly **not** assumed to be merely a
  too-small timeout.
- Cold Go cache and serialized compilation are real and measurable: A → B
  reduced container sequence ~44% (239.2 → 134.3 s); B repeats show host/VM
  variability (134–211 s) while every check stays well below 600 s.
- Guest-native workspace C did not improve on B (163.7 vs 134.3 s): shared
  virtiofs source read is not the dominant container cost.
- Warm private cache D reduced vet dramatically (35.1 → 9.2 s) and total to
  81.4 s, but cross-container cache lifecycle/security (per-admission private
  writable volume, poisoning/cleanup proof, isolation across candidates/tasks/
  domains) is not adopted here; B/E already gives ≥3.6× margin at the worst
  measured final check (110 s vs 600 s). Cache remains cold per check so no
  previous test result can be reused as current proof.
- The 768 MiB `/go-cache` tmpfs was proven insufficient for P3 baseline:
  `go test ./...` failed `cmd/gote` link with `mapping output file failed: no
  space left on device`; increasing the private tmpfs to 1536 MiB made P3 pass
  (110.0 s) while keeping read-only rootfs, tmpfs exec, network none and memory
  limit 3072m. This is the **E final** configuration selected for R5.

## Implemented correction

`internal/verification/podman_runtime.go`:
- bounded parallel verifier defaults: `--cpus=2`, `--memory=3072m`,
  `GOMAXPROCS=2`, `GOFLAGS=-p=2`, `/go-cache` private tmpfs 1536m (unchanged
  security flags, image pin, network none, read-only rootfs, cap drop,
  no-new-privileges, read-only /work and module cache, disposable container
  removal, ledger expect/observe/quarantine);
- sanitized persistent per-check telemetry (`verification-telemetry.jsonl` in
  the private verification scratch root): admission ID, check ID, phase,
  UTC start, effective deadline, timeout, duration, exit code, classification
  (`started`, `passed`, `check_failed`, `runtime_timeout`, `runtime_error`,
  `quarantine_failed`, `cleanup_failed`), container status, cleanup status and
  resource configuration. Written at start and completion/error, including
  timeout paths where no final manifest exists. No source, rubric or provider
  payload is recorded.
`internal/verification/runner.go`: propagates check ID into the runtime
telemetry request. Timeout remains fail-closed and existing aggregate
`QuarantineEffect` behavior is unchanged.


## Capacity estimate (not a live measurement)

Observed verifier task sequence final E: 152.8–166.1 s candidate P1; baseline
P1 169.7 s, P2 78.4 s, P3 190.4 s, P4 79.4 s, P5 160.0 s (run-scope tests add
one more `go test ./...`, ~75–110 s each). T20 5 slots nominal: assume ~2–3
tasks/project × ~2.5 min verifier sequence + ~110 s run-scope test per slot,
plus planner/developer/reviewer ~10–25 min/slot and VM provisioning/teardown
~5 min/slot → nominal ~2–3 h, conservative ~4–5 h with rework/repair and host
variability. T21 15 slots nominal ~6–9 h, conservative ~12–15 h (beyond the
current 5h T20-style deadline); this is an estimate, not certified availability
and requires owner decision on T21 deadline/budget if pursued.
