# M5 T20 verifier benchmark results (local isolated Podman, no provider)

Date: 2026-12-27. All runs used `scripts/m5/t20_verifier_benchmark.py`, a
dedicated `VMLease` Podman VM, frozen verifier image and module cache, no
provider credentials/calls, no campaign database. Checks: `go build ./...`,
`go vet ./...`, `go test ./...` with 600 s timeout each; containers:
`--pull=never --network=none --read-only --cap-drop=ALL
--security-opt=no-new-privileges --pids-limit=256 --memory=3072m`, read-only
`/work` and module cache, disposable removal.

## Evidence paths (outside repo evidence roots, preserved)

- A/B/C/D candidate P1 exploratory: `~/AIorchestrator/m5-t20-verifier-benchmark-20261227T102307Z/results.json`
- Final E candidate P1 ×3: `~/AIorchestrator/m5-t20-verifier-benchmark-20261227T112343Z/results.json`
- Final E pinned baseline P1–P5: `~/AIorchestrator/m5-t20-verifier-benchmark-20261227T111015Z/results.json`
- P3 diagnostic with 768m cache failure: `~/AIorchestrator/m5-t20-verifier-benchmark-20261227T110534Z/results.json`
- Final E baseline module cache: `~/AIorchestrator/m5-t20-bench-modcache`

## Final E configuration

`--cpus=2 --memory=3072m --tmpfs=/go-cache:rw,size=1536m,exec,nosuid,nodev
--env=GOMAXPROCS=2 --env=GOFLAGS=-p=2` (B parallel plus tmpfs 1536m).
Security flags and cold per-check Go cache are unchanged: each check still
runs in a fresh disposable container; no test cache is shared.

## Measurements (seconds, wall-clock; single/repeated runs, not statistical percentiles)

| Project/source/config | build | vet | test | total | result |
|---|---:|---:|---:|---:|---|
| P1 candidate A original | 54.2 | 62.7 | 122.3 | 239.2 | pass |
| P1 candidate B 2CPU cold | 31.4 | 35.1 | 67.8 | 134.3 | pass |
| P1 candidate B repeat 1 | 38.8 | 43.5 | 89.3 | 171.6 | pass |
| P1 candidate B repeat 2 | 50.9 | 59.5 | 100.8 | 211.2 | pass |
| P1 candidate C native FS | 35.1 | 43.3 | 85.3 | 163.7 | pass |
| P1 candidate D warm private cache | 31.1 | 9.2 | 41.1 | 81.4 | pass (not selected) |
| P1 candidate E final #1 | 38.0 | 43.0 | 75.9 | 156.9 | pass |
| P1 candidate E final #2 | 33.1 | 37.3 | 82.4 | 152.8 | pass |
| P1 candidate E final #3 | 34.2 | 41.8 | 90.1 | 166.1 | pass |
| P1 pinned baseline E | 42.7 | 47.6 | 79.4 | 169.7 | pass |
| P2 pinned baseline E | 24.5 | 25.5 | 28.4 | 78.4 | pass |
| P3 pinned baseline B (768m cache) | 41.0 | 50.4 | 101.1 | 192.5 | fail: link `no space left on device` |
| P3 pinned baseline E | 34.1 | 46.3 | 110.0 | 190.4 | pass |
| P4 pinned baseline E | 21.6 | 27.9 | 29.9 | 79.4 | pass |
| P5 pinned baseline E | 46.7 | 57.1 | 56.2 | 160.0 | pass |

No final E run had timeout, OOM, cleanup failure or unresolved runtime effect.
Peak RSS sampling was not enabled in these runs (declared unavailable);
container exit/OOM state was inspected (`OOMKilled=false`, `exited`, exit 0).
R4 full latency (421/483/>600 s between effects) was not reproduced by
container-command benchmark (A 239 s total); exact R4 amplification outside
the measured container command is not proven and remains a residual risk.
