# M5 measured-environment manifest

Status: inputs and tools gathered, arm C configurations frozen and clean
baselines re-verified, 2026-12-17. **Owner final approval and ratification
pending; the owner recorded NO-GO against the prior commit; no measured run is
authorized.** This manifest covers the environment needed after a new GO; no
R10, no live dry run and no provider call was made during this verification.

## Source and frozen identity

| Input | Frozen value |
|---|---|
| Code candidate (runtime deltas + FR-01 fix) | commit `2d41585a25d2990597c281efc0c00d1548dec243`; final docs/protocol candidate commit is gated separately from a clean checkout |
| Protocol (new version) | file SHA-256 `c8a83bfde5d769a0562f4723d55274f1214b202b36ff81f0b33b20d15a354a3c`; body `dfa46887f337a67be948bdbb7371d712229c3a53ac80e8bb903d361f4bf42020` |
| Freeze record | SHA-256 `3ecc61f17f0c83d5ea9890e4e651142e0b802c93acd22c83471dff2de550cb93` |
| PRD corpus | `docs/en/grill/M5-PRD-CORPUS.md`, SHA-256 `24fb2935278a6d33e4eaba5bf8f98c088e7f3919d60226d37374272ac6692fea` |
| Baseline lock | `docs/en/grill/M5-BASELINE-LOCK.md`, SHA-256 `3fcd283fa7e7d9ba4b1980b8076b994476cd59762007e428bb3fca818747f61e` |
| Evaluator rubric JSON | `e9a12e76505d1e19a74711bc08dbdded88d6cbb5b52aadbbfc535dbb1d703fe5` |
| Protected evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signature verified, see [M5-EVALUATOR-FREEZE](M5-EVALUATOR-FREEZE.md)) |
| Run order | `c5df1c8475cdb4e1bcca07a158dd6d1dea152463f9b60feda51524a3238bf800` (45 immutable slots) |
| Arm B visible-check script | `31c74499aa3586f87db937784d43bd01ff05f2bfcc0d7dcc0efed1327ad9bca3` |
| Arm C static configs manifest | `~/AIorchestrator/m5-runtime/measured-configs/manifest.json` SHA-256 `6a03e105ef877b078d52b6db7e18b93df119ff8a55c59590892bd49a9b9edfcb`; `manifest.sha256` SHA-256 `693ea32409b02416a37817ba7d5a9a7f1e229ba30f639a506c9b957a57fb8c55`; per-project digests and access rules in [M5-ARM-CONFIGS](M5-ARM-CONFIGS.md) |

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
| Model settings | No unapproved overrides; provider defaults apply. A clean OpenCode `1.18.34` resolved config exposes no model override fields, and dry-run configs set only agent/model/timeout/budget fields; concrete temperature, reasoning-effort, context-limit, seed and tool-permission values are not exposed by the CLI/provider. Explicit owner-approved treatment recorded in the protocol: **provider-default, not independently measured**, identical across all arms; provider-side changes are external confounders. |
| Campaign cap / per-run cap | `10.70 USD` / `3.21 USD` |
| Explicit provider budget (arm C) | `100` requests / `3.21 USD` per run |
| Campaign deadline | **12 hours** (new protocol version, owner amendment 2026-12-17) |
| `max_attempts` | `2` (frozen for measured arm C) |
| Wall semantics | `active-v2`; C static per-project configs freeze `max_wall_seconds: 43200` (12h; R9 dry-run used `1800`) in the private manifest above |
| Arm A/B gateway configuration | campaign-only gateway with durable run guard; A/B request/response ceilings `1 MiB`; `RequireIncludedAllowance`/`RequireSession`; OpenCode `--pure --format json --dir <workspace> --title <run>` with `deepseek-v4.1-flash` |
| Arm C configuration | Phase B `provider_mode=real`, `campaign_id=m5-measured`, model/planner/reviewer as above, explicit provider budget `100`/`3.21`, `max_attempts: 2`, `max_wall_seconds: 43200`, `wall_semantics=active-v2`; per-project static configs are frozen in `~/AIorchestrator/m5-runtime/measured-configs` with digest table in [M5-ARM-CONFIGS](M5-ARM-CONFIGS.md); fixture-time paths/identities are listed there as dynamic fields |
| Evaluator runtime | private host-side sealed Go test package (`~/AIorchestrator/m5-protected`) run under pinned `go1.27.5`; the protocol amendment of 2026-12-17 adopts this sealed host runner as the evaluator runtime and requires no separate OCI evaluator image (subject to final owner ratification) |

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

On 2026-12-17 the owner approved the corpus/rubric/evaluator subject to
manifest/signature verification (passed), conditioned environment approval on
freezing P1–P5 C configs, recording or explicitly treating non-exposed provider
defaults, and resolving the evaluator runtime requirement in the protocol, and
recorded **NO-GO** for the 45 measured runs against commit `cd322ab` and
protocol digest `9de713cc…`. This record and [M5-ARM-CONFIGS](M5-ARM-CONFIGS.md)
close those technical conditions in the next candidate; **final environment
approval, protocol ratification and a new GO/NO-GO remain pending**. No
measured slot is authorized until the owner records that new decision against
the exact final commit and digests.
