# M5 measured-environment manifest

Status: inputs and tools gathered and clean baselines re-verified, 2026-12-17.
**Owner approval and final ratification pending; no measured run is
authorized.** This manifest covers the environment needed after a GO; no R10,
no live dry run and no provider call was made during this verification.

## Source and frozen identity

| Input | Frozen value |
|---|---|
| Code candidate (runtime deltas + FR-01 fix) | commit `2d41585a25d2990597c281efc0c00d1548dec243`; final docs/protocol candidate commit is gated separately from a clean checkout |
| Protocol (new version) | file SHA-256 `63f5172a1d8a96048ade760a2ecd33a46b4c1e89332130ce87804190288be7d0`; body `9de713cc68cb5952223f1b73aee9c39edbf51d18e81e08d2dc7e0f6eab0c2993` |
| Freeze record | SHA-256 `5b4ed2013d100adcf5bfa529a14ea824c27def285b19c83b96e7d65e266f25ed` |
| PRD corpus | `docs/en/grill/M5-PRD-CORPUS.md`, SHA-256 `134b47fe9c470e35f5462b1a9d9788747925741b681607145b363d091513213a` |
| Baseline lock | `docs/en/grill/M5-BASELINE-LOCK.md`, SHA-256 `3fcd283fa7e7d9ba4b1980b8076b994476cd59762007e428bb3fca818747f61e` |
| Evaluator rubric JSON | `e9a12e76505d1e19a74711bc08dbdded88d6cbb5b52aadbbfc535dbb1d703fe5` |
| Protected evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signature verified, see [M5-EVALUATOR-FREEZE](M5-EVALUATOR-FREEZE.md)) |
| Run order | `c5df1c8475cdb4e1bcca07a158dd6d1dea152463f9b60feda51524a3238bf800` (45 immutable slots) |
| Arm B visible-check script | `31c74499aa3586f87db937784d43bd01ff05f2bfcc0d7dcc0efed1327ad9bca3` |

## Tools and runtime

| Item | Frozen value |
|---|---|
| OpenCode CLI | `1.18.34`; wrapper `~/AIorchestrator/m5-runtime/opencode-1.18.34/node_modules/.bin/opencode` and resolved `.../opencode-ai/bin/opencode.exe`, both SHA-256 `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| Podman | `6.2.0` |
| Go gate/build toolchain | `go1.27.5` under `GOTOOLCHAIN=go1.27.5` (host default `go1.27.4`; baseline suites use the pinned `go1.27.5` offline) |
| Host | `darwin/arm64` |
| Developer image | `ghcr.io/anomalyco/opencode@sha256:7e731e85d229259ed4000dd5f62eb9d6c7d9769bb00c74bed52316904698dd50`; local image ID `sha256:9e2522432255ffa17f11c6f414fa0ab896e7fcf4a4a99664d7c5ffb426aab3d8`; `--pull=never` |
| Verifier image | `docker.io/library/golang:1.27.5-bookworm@sha256:577fa27958e99c751f628805f89d2b2082411d9a451ee3a4624dfa0972bcd1b8`; local image ID `sha256:85748d6371188f0d940e4ed13d55acf79f4cc80b64c5a58cd0ad2aa316140258`; `--pull=never` |
| Frozen image tar archives | `golang.tar` SHA-256 `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56`; `opencode.tar` SHA-256 `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |

## Models, caps and arm configuration

| Item | Value |
|---|---|
| Developer Y | `opencode-go/deepseek-v4.1-flash`, output cap `8192` |
| Planner X (C) | `opencode-go/claude-haiku-5-5`, output cap `8192` |
| Reviewer R (C) | `opencode-go/claude-haiku-5-5`, output cap `8192` |
| Model settings | No unapproved overrides; provider defaults apply. The dry-run configs set only agent/model/timeout/budget fields. The concrete temperature, reasoning-effort, context-limit, seed and tool-permission defaults were not exposed by the provider/CLI during dry runs; this remains an explicit owner/final-ratification item if strict value recording is required. |
| Campaign cap / per-run cap | `10.70 USD` / `3.21 USD` |
| Explicit provider budget (arm C) | `100` requests / `3.21 USD` per run |
| Campaign deadline | **12 hours** (new protocol version, owner amendment 2026-12-17) |
| `max_attempts` | `2` (frozen for measured arm C) |
| Wall semantics | `active-v2`; C Phase B `max_wall_seconds` is a per-config input that must be frozen for each measured project before GO (R9 dry-run used `1800` seconds) |
| Arm A/B gateway configuration | campaign-only gateway with durable run guard; A/B request/response ceilings `1 MiB`; `RequireIncludedAllowance`/`RequireSession`; OpenCode `--pure --format json --dir <workspace> --title <run>` with `deepseek-v4.1-flash` |
| Arm C configuration | Phase B `provider_mode=real`, `campaign_id` bound to the measured campaign, model/planner/reviewer as above, explicit provider budget, `max_attempts: 2`, `wall_semantics=active-v2`; each measured project needs its repo/PRD/plan-schema paths and criteria/policy inputs frozen before GO |
| Evaluator runtime | private host-side sealed Go test package (`~/AIorchestrator/m5-protected`) run under pinned `go1.27.5`; no separate OCI evaluator image has been built, so the owner must confirm the sealed runner or require an image before GO |

## Clean baseline verification (2026-12-17)

Five pinned baselines were checked out at the exact commits/trees in the
baseline lock and their original suites were run offline with fresh `GOCACHE`,
`GOTOOLCHAIN=go1.27.5` and `GOPROXY=off` (modules from the pinned local cache).
All five exited `0` and remained clean before/after the suite:

| Project | Baseline commit | Result | Log |
|---|---|---|---|
| P1 | `361889026b2c39504cce1982bcc084b49ceba161` | PASS (`go test ./...`) | `~/AIorchestrator/m5-runtime/phase5-clean-baselines/P1.log` |
| P2 | `836b87a4b7edecebc8eee56438a11db778cc325b` | PASS (`go test ./...`) | `.../P2.log` |
| P3 | `1a14891bd27d46d4bacbe1164493d2d6ce4a4a41` | PASS (`env -u NO_COLOR go test -p 1 ./...`, local sockets) | `.../P3.log` |
| P4 | `90cdcde2a969a5a9f176f9116bfe7e91b153c1c8` | PASS (`go test ./...`) | `.../P4.log` |
| P5 | `bf11267da93ebdf53a9722c940d497be97d94454` | PASS (`go test ./...`) | `.../P5.log` |

The baseline lock's P5 `LICENSE` hash was corrected to the actual value
`8cfb4812559cdf847077e805f8c94f4a044f0bd07cc1e027ccbb5a40f46a8cb6` during this
verification; the frozen source commits/trees, `go.mod`, `go.sum` and the
original suites were unchanged.

## Isolation and boundary evidence

- The worker sandbox exposes only its own workspace/temp paths, denies host
  credential files, and routes traffic only through the pinned local gateway;
  `scripts/m5/host-sandbox.sb` is part of the frozen code candidate.
- Hermetic checks pin the isolation and credential boundary:
  `TestRealProviderConfigValidationAndSecretBoundary`,
  `TestM5CLIArmABExecutionAndRefusals`, `TestPhaseBExplicitProviderBudgetValidation`,
  `TestRemoteConstructorsRefuseWrongImage`, `TestGatewayRejectsUnscopedTraffic`,
  `TestGatewayRejectsProviderKeyUnusableInHTTPHeader`,
  `TestGatewayStreamsGoUsageWithoutLeakingProviderKey` and
  `TestRemoteM2GatewayRevokeAndActiveRevoke`.
- The protected evaluator lives outside the repo at mode `0700`, is never
  mounted/copied into worker workspaces, and `runner/run.sh` only copies a
  candidate into a disposable temp directory. `results/` is empty except its
  README.
- R9 dry-run evidence records no protected root or provider key in guest
  settings/workspaces; R9 is historical evidence and is not modified here.

## Approval status

**Owner approval for this manifest and final ratification: PENDING
(2026-12-17).** The owner must confirm the effective model/settings record,
per-project arm configs and evaluator runtime choice, approve corpus/evaluator,
and record GO or NO-GO against the exact final commit and protocol/freeze
digests before any measured slot is planned or run.
