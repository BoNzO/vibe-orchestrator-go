# M5 R6 freeze record (prospective)

Status: candidate freeze for owner-ratified campaign `m5-measured-r6`,
2026-12-18. This record supersedes no historical campaign: `m5-measured`,
`m5-measured-r2`, blocked/partial `m5-measured-r3`, preparation-aborted
`m5-measured-r4` and complete-but-C-blocked `m5-measured-r5` remain closed and
immutable. R5 exposed the contained post-termination invalid-event-stream defect
(I156); its 45-slot evidence, 30 A/B completed runs, 15 C failures, costs and DB
are preserved and never used for scoring. Recovery live R1
(`m5-recovery-r1`, M5-R1–R4 4/4 PASS) remains separate.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R6 protocol body (digest line omitted) | `526c02ace0d34e75873a1896b4a4a4193caf8bfa7798ddd53635a6b1025567b5` |
| M5 R6 protocol file (EN) | `9b43f7e930a23901085d135cf3a2466f034fca0132b83b747e5947e218be8e31` |
| Code candidate commit | `a67587962f5b48deb24585057e34f39f857fe9ea` (I153–I156 fixes including contained stream failure; clean-checkout gate GREEN, coverage `79.7%`, floor `79%`) |
| M5 PRD corpus | `24fb2935278a6d33e4eaba5bf8f98c088e7f3919d60226d37374272ac6692fea` |
| M5 baseline lock | `3fcd283fa7e7d9ba4b1980b8076b994476cd59762007e428bb3fca818747f61e` |
| M5 evaluator rubric JSON | `e9a12e76505d1e19a74711bc08dbdded88d6cbb5b52aadbbfc535dbb1d703fe5` |
| M5 protected evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signature verified for `francesco`) |
| M5 R6 arm C static configs manifest | `ad7429bbeb63d53fbf57803c1f2731e3a8641a61af22a74d2e7b487eeef04952` |
| M5 R6 arm C configs `manifest.sha256` | `6981d442f06c45536635d68b31b9efebf0a5e398f3651c5e7d22e179e896beb4` |
| M5 run order | `c5df1c8475cdb4e1bcca07a158dd6d1dea152463f9b60feda51524a3238bf800` |
| Arm B visible-check script | `31c74499aa3586f87db937784d43bd01ff05f2bfcc0d7dcc0efed1327ad9bca3` |
| Runner script `scripts/m5/run-measured-r6.py` | `54e586514671e320fbb839b25fbfa0ae6ec165681c11f0e74212393f9a4e413f` |
| Host `vibe` binary (build `build-a675879`) | `7d67483afec8bde7f921e65c41e217615fec167bd356a4821215dd0b62389f47`; `go version -m`: `go1.27.5`, `vcs.revision=a67587962f5b48deb24585057e34f39f857fe9ea`, `vcs.modified=false` |
| Guest controller `vibe-phaseb-linux-arm64` | `3f20685b5b474acdfec9de20d79cb60b7727e5cc7897f2fc592033a768516949` |
| Relay `vibe-m2-relay` | `07f3182b30a1a201f3c5af87f31eea7527f6b77205c29f44a7a62ef16b01a8e9` |
| Fixture authority helper `m5-init-authority` | `b1e72cf14fedbd454e6d56b751d5af9b77b9978a733faa2208e10e09346347cd` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN.md` | `1be28ae0e76a0e617c409ca2c172a717a411ec02240983af2f95f3fa99b18573` |
| Capacity guard `scripts/m5/disk_guard.py` | `230327c5ec1c91fb2543fb49ee226e9f44d379f00a9359daca6128389cac1598` |
| Clean-checkout gate log `clean-a675879-make-check.txt` | `0b1c791fdb69eefa7b462c8b02e517ae6abe35d66a1baf60a3409e554e4221f9` |

Arm C static configs for R6 live outside the repo at
`~/AIorchestrator/m5-runtime/measured-configs-r6`; they keep the frozen
P1–P5 PRDs, rubric, models, caps and deadline, update `campaign_id` to
`m5-measured-r6` and the relay digest to the frozen R6 relay, and check all six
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
| Models | Y `opencode-go/deepseek-v4.1-flash`; X/R `opencode-go/claude-haiku-5-5`; output cap `8192`; provider-default treatment for non-exposed settings unchanged; measured A/B normalized chat ceiling 2 MiB / raw 64 MiB cap / 0.25 USD preventive reservation |
| Evaluator runtime | sealed host-side Go test package `~/AIorchestrator/m5-protected`, `runner/run.sh`, pinned Go `1.27.5`; no separate OCI image |

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r6` (new state DB and fixtures; no reuse from `m5-measured`, `m5-measured-r2`, `m5-measured-r3`, aborted `m5-measured-r4`, `m5-measured-r5`, `m5-recovery-r1`) |
| Run IDs | `r6-s<slot>-<project>-r<repetition>-<arm>` (all 45 new IDs) |
| Caps | campaign `10.70 USD`; per-run `3.21 USD` |
| Deadline | twelve hours from campaign initialization (`2026-12-18T07:59:30Z` stamp, deadline from `m5 init --timeout 12h`) |
| Slots | 45 immutable slots from `tests/benchmark/m5/run-order.csv`, same order P1–P5 / A-B-C |
| Arm C limits | explicit provider budget `100` requests / `3.21 USD`; `max_attempts: 2`; `wall_semantics: active-v2`; `max_wall_seconds: 43200` |
| Root authority | arm C slot admission records exact canonical fixture root and fixture identity in `campaign_authorized_roots` before effects (I149); historical audits map only roots registered for the same campaign/run |
| Reviewer baseline / planner contract | retry reviewer intents use latest candidate recorded parent baseline (I150); planner verification steps remain single shell-free allowlisted commands with `=`, flags containing `=`, and shell operators rejected before execution (I151) |
| Stream and path/accounting contracts | measured A/B 2 MiB normalized ceiling with raw 64 MiB cap and 0.25 USD reservation (I152); plan expected files validated as candidate paths (I153); candidate changes validated before effects and global wall pause regression (I154); free-disk guard and write-failure accounting rollback (I155); contained post-termination invalid-stream failure preserves stdout and settles aborted without launch_uncertain (I156) |
| Capacity / preservation | preflight `>=80 GiB` free, persisted hard slot floor `48 GiB` (`--min-free-bytes 51539607552`), retained evidence budget `<=31 GiB`, one `20 GiB` transient VM per C slot removed only as its own teardown, no deletion of fixtures/cache/logs/DB during campaign; capacity guard and pre/post-slot monitoring in runner; controlled stop leaves next slot pending and report preserved |

## Verification performed for freeze candidate

- Clean checkout `a67587962f5b48deb24585057e34f39f857fe9ea`: `GOTOOLCHAIN=go1.27.5 make check` -> GATE GREEN, coverage `79.7%`, no unexecuted production function; log digest `0b1c791fdb69eefa7b462c8b02e517ae6abe35d66a1baf60a3409e554e4221f9`.
- Host `vibe`, guest controller and relay built from the clean checkout; host binary metadata confirms exact revision and `vcs.modified=false`.
- Protected evaluator manifest/signature verified for `francesco`; rubric digest unchanged.
- R6 arm C static config manifest and all files verified by `sha256sum -c manifest.sha256`.
- R3 remediation hermetic logs and recovery R1 signed 4/4 register verified before freeze.

## Approval status

Freeze candidate prepared. Final owner GO is recorded in
[M5-OWNER-DECISION-R6](M5-OWNER-DECISION-R6.md); no measured slot is admitted
before that record.
