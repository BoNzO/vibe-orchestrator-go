# M5 R7 freeze record (prospective, C-only persistent domain)

Status: candidate freeze for owner-ratified C-only campaign `m5-measured-r7`,
2026-12-18. This record supersedes no historical campaign: `m5-measured`,
`m5-measured-r2`, blocked/partial `m5-measured-r3`, preparation-aborted
`m5-measured-r4`, complete-but-C-blocked `m5-measured-r5` and closed
`m5-measured-r6` (30 signed A/B results; C failed/not scored) remain closed
and immutable. Recovery live R1 (`m5-recovery-r1`, M5-R1–R4 4/4 PASS) remains
separate. R7 runs only arm C for the 15 scheduled C slots.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R7 protocol body (digest line omitted) | `5af1f949e9c02b7cc6ff64d555cd9889a0ed7cbc28df8a5764431549901043a5` |
| M5 R7 protocol file (EN) | `eb6138f9ceb1a92e5ccda7918a889c603b7bffa356405050c9e7843df5c77638` |
| Code candidate commit | `9f840d7ce136d632e096f489b1c21e86ce8f42ed` (I153–I158 including plan-scale attempt cap and shared-root persistent C domain; clean-checkout gate GREEN, coverage `79.7%`, floor `79%`) |
| M5 PRD corpus | `24fb2935278a6d33e4eaba5bf8f98c088e7f3919d60226d37374272ac6692fea` |
| M5 baseline lock | `3fcd283fa7e7d9ba4b1980b8076b994476cd59762007e428bb3fca818747f61e` |
| M5 evaluator rubric JSON | `e9a12e76505d1e19a74711bc08dbdded88d6cbb5b52aadbbfc535dbb1d703fe5` |
| M5 protected evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signature verified for `francesco`) |
| M5 R7 arm C static configs manifest | `4a1356501c7e4f68f45da6235aaba5788ea95ee554d2150bded2f841ae0e8087` |
| M5 R7 arm C configs `manifest.sha256` | `851e395d2c282ab6baa31bacf662b4575734072dbc8c9e35d44d74be0793b840` |
| M5 C-only run order `run-order-c-r7.csv` | `3349f88b977d0e8562d35306b7c2922a6efd9fa1bca9c1159e5753f656ff1027` |
| Runner script `scripts/m5/run-measured-r7.py` | `866d41fa99240c4148cab6fcd40e4c93abc3fa1db82bdbf5b1138c86ec4a8384` |
| Host `vibe` binary (build `build-9f840d7`) | `24af5a8c368358c3ec56d558f82bbee688d99080f8c052d899cf1f7dcfc7ba5d`; `go version -m`: `go1.27.5`, `vcs.revision=9f840d7ce136d632e096f489b1c21e86ce8f42ed`, `vcs.modified=false` |
| Guest controller `vibe-phaseb-linux-arm64` | `10eff49e1f38223c4e7715743091380038feca89c223b836c02b6ecaab49b7e6` |
| Relay `vibe-m2-relay` | `c668d38b13fe0a4503c25fd21fe148ee64ebe94914400c67ee8bf223124ded3d` |
| Fixture authority helper `m5-init-authority` | `b1e72cf14fedbd454e6d56b751d5af9b77b9978a733faa2208e10e09346347cd` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN.md` | `90dc6f9712426d9a5b6a9189a79a120019bf2b3839ce67454ee5a4351c08c6ca` |
| Capacity guard `scripts/m5/disk_guard.py` | `4f98e2fa955fdb3554bcfc80f15df820dfdf0858237c00016df0d3d73fda64d5` |
| Clean-checkout gate log `clean-9f840d7-make-check.txt` | `bdbd8f5c99c98e2d96f278174c8eceba16c8b7c055f8a150a516f116c8cf46e8` |

Arm C static configs for R7 live outside the repository at
`~/AIorchestrator/m5-runtime/measured-configs-r7`; they keep the frozen
P1–P5 PRDs, rubric, models, caps and deadline, update `campaign_id` to
`m5-measured-r7` and the relay digest to the frozen R7 relay, and check all
files with `manifest.sha256`. Historical config directories are unchanged.

## Host, runtime and models

| Item | Frozen value |
|---|---|
| OpenCode CLI | `1.18.34`; digest `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| Podman | `6.2.0` |
| Go build/gate toolchain | `go1.27.5` under `GOTOOLCHAIN=go1.27.5` (`darwin/arm64`) |
| Developer image | `ghcr.io/anomalyco/opencode@sha256:7e731e85d229259ed4000dd5f62eb9d6c7d9769bb00c74bed52316904698dd50`; local `sha256:9e2522432255ffa17f11c6f414fa0ab896e7fcf4a4a99664d7c5ffb426aab3d8` |
| Verifier image | `docker.io/library/golang:1.27.5-bookworm@sha256:577fa27958e99c751f628805f89d2b2082411d9a451ee3a4624dfa0972bcd1b8`; local `sha256:85748d6371188f0d940e4ed13d55acf79f4cc80b64c5a58cd0ad2aa316140258` |
| Frozen image tars | `golang.tar` `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56`; `opencode.tar` `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Models | Y `opencode-go/deepseek-v4.1-flash`; X/R `opencode-go/claude-haiku-5-5`; output cap `8192`; provider-default treatment unchanged; measured A/B normalized chat ceiling 2 MiB / raw 64 MiB cap / 0.25 USD preventive reservation |
| Evaluator runtime | sealed host-side Go test package `~/AIorchestrator/m5-protected`, `runner/run.sh`, pinned Go `1.27.5`; no separate OCI image |

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r7` (new C-only state DB and fixtures; no reuse from `m5-measured`, `m5-measured-r2`, `m5-measured-r3`, aborted `m5-measured-r4`, C-blocked `m5-measured-r5`, `m5-measured-r6`, `m5-recovery-r1`) |
| Run IDs | `r7-s<slot>-<project>-r<repetition>-c` (all 15 new C-only IDs) |
| Slots | 15 immutable C-only slots from `tests/benchmark/m5/run-order-c-r7.csv` (P1–P5 × three repetitions; same C sub-order as the historical 45-slot order) |
| Caps | campaign `10.70 USD`; per-run `3.21 USD` |
| Deadline | twelve hours from campaign initialization (`20261218T130000Z` stamp, deadline from `m5 init --timeout 12h`) |
| Arm C limits | explicit provider budget `100` requests / `3.21 USD`; `max_attempts: 2`; `wall_semantics: active-v2`; `max_wall_seconds: 43200`; plan acceptance scales attempt cap by owner per-task allowance (I157) |
| Persistent runtime domain | one dedicated `vibe-m5r7-<stamp>-domain` Podman VM (`--disk-size 20`) initialized once before slot 1 and reused for all 15 C slots; host campaign fixture root `slots/` mounted at `/fence`; shared `stages` tree; per-slot isolated `source/control/records/proofs/protected/run/bin` under `slots/<run-id>/fixture`; historical containers retained in the single VM; VM preserved at campaign end |
| Root authority | arm C slot admission records the canonical shared campaign fixture root and fixture identity in `campaign_authorized_roots` before effects (I149); every run's historical paths map below that root; missing historical container fails closed (I158) |
| Reviewer baseline / planner contract | retry reviewer intents use latest candidate recorded parent baseline (I150); planner verification steps remain single shell-free allowlisted commands with `=`, flags containing `=`, and shell operators rejected before execution (I151) |
| Stream and path/accounting contracts | measured 2 MiB normalized ceiling with raw 64 MiB cap and 0.25 USD reservation (I152); plan expected files validated as candidate paths (I153); candidate changes validated before effects and global wall pause regression (I154); free-disk guard and write-failure accounting rollback (I155); contained post-termination stream failure preserves stdout and settles aborted without launch_uncertain (I156) |
| Capacity / preservation | C-only persistent plan: preflight `>=53 GiB` free, hard slot floor `15 GiB` (`--min-free-bytes 16106127360`), retained evidence budget `<=18 GiB`, one persistent `20 GiB` VM, SQLite/system reserve `>=10 GiB`; no deletion of fixtures/cache/logs/DB during campaign; guard and pre/post-slot monitoring in runner; controlled stop leaves next slot pending and report preserved |

## Verification performed for freeze candidate

- Clean checkout `9f840d7ce136d632e096f489b1c21e86ce8f42ed`: `GOTOOLCHAIN=go1.27.5 make check` -> GATE GREEN, coverage `79.7%`, no unexecuted production function; log digest `bdbd8f5c99c98e2d96f278174c8eceba16c8b7c055f8a150a516f116c8cf46e8`.
- Host `vibe`, guest controller and relay built from the clean checkout; host binary metadata confirms exact revision and `vcs.modified=false`.
- Protected evaluator manifest/signature verified for `francesco`; rubric digest unchanged.
- R7 arm C static config manifest and all files verified by `sha256sum -c manifest.sha256`.
- Focused tests: `TestPlanRunAcceptedPlanScalesOwnerAttemptAllowance`, `TestEnsureBudgetPersistsOwnerCaps`, `TestLoopEnforcesAttemptBudget`, `TestRequestReplanRaisesAttemptCap`, `TestCampaignSharedRootSharedStagesSecondSlotAuditsHistory`, `TestCampaignSecondCSlotAuditsHistoricalRootsAndReachesWorker`.

## Approval status

Freeze candidate prepared. Final owner GO is recorded in
[M5-OWNER-DECISION-R7](M5-OWNER-DECISION-R7.md); no measured slot is admitted
before that record.
