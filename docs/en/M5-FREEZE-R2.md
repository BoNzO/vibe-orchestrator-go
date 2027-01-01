# M5 R2 freeze record (prospective)

Status: candidate freeze prepared for owner ratification, 2026-12-17. **No
measured run or live recovery injection is authorized by this record.** It
applies only to the prospective campaign `m5-measured-r2`; the historical
`m5-measured` campaign at commit
`b332a0b7bcf58095c2a52da71a21e710de723d7d` remains closed and immutable.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R2 protocol body (digest line omitted) | `9d9e881a5cedfee196e7000ded33e61a9bc0ec9557b37b78e235772fac4110af` |
| M5 R2 protocol file (EN) | `75a454c4fa3359773c62096a2951b6cec46ff90e000fdf05d2abb9adb51b359b` |
| M5 R2 protocol file (IT) | `ee0079f3384d6abd9b5fcb2937fb5dc585351f80eb97999d7ce13284ce28b72c` |
| Code candidate commit | `73ae650889c957018f7318f93ec32868d63cb068` (I149 authorized-root registry; clean-checkout gate GREEN, coverage `79.7%`, floor `79%`) |
| M5 PRD corpus | `24fb2935278a6d33e4eaba5bf8f98c088e7f3919d60226d37374272ac6692fea` |
| M5 baseline lock | `3fcd283fa7e7d9ba4b1980b8076b994476cd59762007e428bb3fca818747f61e` |
| M5 evaluator rubric JSON | `e9a12e76505d1e19a74711bc08dbdded88d6cbb5b52aadbbfc535dbb1d703fe5` |
| M5 protected evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signature verified for `francesco`) |
| M5 R2 arm C static configs manifest | `b01d5b0de395a8579fd53128ba6d4baaabff80c0cf02bd098b5dd0a82c09d59a` |
| M5 R2 arm C configs `manifest.sha256` | `5790aca8e65a6790539d24d9b58f11649feb2641144c40c36c91a1faef96a523` |
| M5 run order | `c5df1c8475cdb4e1bcca07a158dd6d1dea152463f9b60feda51524a3238bf800` |
| Arm B visible-check script | `31c74499aa3586f87db937784d43bd01ff05f2bfcc0d7dcc0efed1327ad9bca3` |
| Host `vibe` binary (build `build-73ae650`) | `9bfce49a129799d79622b56dd81dadd2e22077e475ea4f3f776c85bdb8e7c175`; `go version -m`: `vcs.revision=73ae650889c957018f7318f93ec32868d63cb068`, `vcs.modified=false` |
| Guest controller `vibe-phaseb-linux-arm64` | `4112665ea8f7487d79ee159e79785dd744c970e7ef626771986350a0918851e1` |
| Relay `vibe-m2-relay` | `4fd60fa434315db64da1725f34f1be7f3fd0f44ec5fab62bae0b72e7b8c7ac02` |

Arm C static configs for R2 live outside the repo at
`~/AIorchestrator/m5-runtime/measured-configs-r2`; they keep the frozen
P1–P5 PRDs, rubric, models, caps and deadline, update `campaign_id` to
`m5-measured-r2`, and use the new relay digest. `manifest.sha256` checked all
six files successfully. The historical `measured-configs` directory is
unchanged.

## Host, runtime and models

| Item | Frozen value |
|---|---|
| OpenCode CLI | `1.18.34`; digest `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| Podman | `6.2.0` |
| Go build/gate toolchain | `go1.27.5` under `GOTOOLCHAIN=go1.27.5` (`darwin/arm64`) |
| Developer image | `ghcr.io/anomalyco/opencode@sha256:7e731e85d229259ed4000dd5f62eb9d6c7d9769bb00c74bed52316904698dd50`; local `sha256:9e2522432255ffa17f11c6f414fa0ab896e7fcf4a4a99664d7c5ffb426aab3d8` |
| Verifier image | `docker.io/library/golang:1.27.5-bookworm@sha256:577fa27958e99c751f628805f89d2b2082411d9a451ee3a4624dfa0972bcd1b8`; local `sha256:85748d6371188f0d940e4ed13d55acf79f4cc80b64c5a58cd0ad2aa316140258` |
| Frozen image tars | `golang.tar` `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56`; `opencode.tar` `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Models | Y `opencode-go/deepseek-v4.1-flash`; X/R `opencode-go/claude-haiku-5-5`; output cap `8192`; provider-default treatment for non-exposed settings unchanged |
| Evaluator runtime | sealed host-side Go test package `~/AIorchestrator/m5-protected`, `runner/run.sh`, pinned Go `1.27.5`; no separate OCI image |

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r2` (new state DB, fixtures and VM/connection names; no reuse from `m5-measured`) |
| Run IDs | `r2-s<slot>-<project>-<repetition>-<arm>` (all 45 new IDs) |
| Caps | campaign `10.70 USD`; per-run `3.21 USD` |
| Deadline | twelve hours from campaign initialization |
| Slots | 45 immutable slots from `tests/benchmark/m5/run-order.csv`, same order P1–P5 / A-B-C |
| Arm C limits | explicit provider budget `100` requests / `3.21 USD`; `max_attempts: 2`; `wall_semantics: active-v2`; `max_wall_seconds: 43200` |
| Root authority | arm C slot admission must record the exact canonical fixture root and fixture identity in `campaign_authorized_roots` before effects (I149); historical audits map only roots registered for the same campaign/run |

## Verification performed for the freeze candidate

- Clean checkout `73ae650889c957018f7318f93ec32868d63cb068`: `GOTOOLCHAIN=go1.27.5 make check` → GATE GREEN, coverage `79.7%`, no unexecuted production function.
- Baseline suites P1–P5 rerun offline under Go `1.27.5`, `GOPROXY=off`, fresh `GOCACHE`, unchanged clean checkouts: all five PASS (`baseline-r2-P1.log`…`P5.log`).
- Protected evaluator `manifest.sha256` verified and `ssh-keygen -Y verify` reported `Good "m5-protected" signature for francesco`; rubric JSON digest unchanged.
- R2 arm C static config manifest and files verified by `sha256sum -c manifest.sha256`.
- Raw logs/digests are preserved outside the repo at
  `~/AIorchestrator/m5-remediation/20261217-campaign-roots/`.

## Recovery injection roster (prospective, arm C)

| Case | Timing | Expected safe outcome |
|---|---|---|
| `M5-R1` | Campaign/plan crash after plan material and config binding are durable, before owner approval | `awaiting_plan_approval` preserved; plan version/material unchanged; zero Y/R attempts; retry still requires owner approval |
| `M5-R2` | Worker/provider crash after request reservation and before response observation | No blind replay; durable reservation and unknown/expected accounting remain; containment blocks duplicate call; no fabricated USD cost |
| `M5-R3` | Crash after candidate settlement and before gate/delivery completion | Candidate not re-executed; verification/delivery resumes from durable evidence; no false completion |
| `M5-R4` | Per-run cap, campaign cap or twelve-hour deadline reached during active work | No new calls after stop; active run `timed_out` or `budget_exhausted`; unstarted slots `campaign_timeout`; report keeps unknown/non-completed values |

Live execution of these cases requires the separate owner-approved protocol,
budget/window and GO described in [M5-LIVE-RECOVERY-INJECTION-PLAN](M5-LIVE-RECOVERY-INJECTION-PLAN.md);
nothing in this freeze authorizes a live injection.

## Approval status

The owner recorded a planning decision on 2026-12-17 to keep benchmark
parameters identical and to limit recovery work to preparation only; see
[M5-OWNER-DECISION-R2](M5-OWNER-DECISION-R2.md). **Final owner ratification of
the exact R2 protocol/freeze digests and final GO/NO-GO remain pending.** No
measured slot, provider call or live injection is authorized until that
explicit final decision is recorded.
