# M5 freeze record

Status: prepared for owner ratification, 2026-12-15; owner amendments 2026-12-16 and 2026-12-17. This record freezes the
inputs that are measured or derivable on this host. It does not authorize any
measured run and it does not replace the signed owner decision.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 protocol body (digest line omitted) | `dfa46887f337a67be948bdbb7371d712229c3a53ac80e8bb903d361f4bf42020` |
| M5 protocol file | `c8a83bfde5d769a0562f4723d55274f1214b202b36ff81f0b33b20d15a354a3c` |
| M5 PRD corpus | `24fb2935278a6d33e4eaba5bf8f98c088e7f3919d60226d37374272ac6692fea` |
| M5 baseline lock | `3fcd283fa7e7d9ba4b1980b8076b994476cd59762007e428bb3fca818747f61e` |
| M5 evaluator rubric JSON | `e9a12e76505d1e19a74711bc08dbdded88d6cbb5b52aadbbfc535dbb1d703fe5` |
| M5 protected evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` |
| M5 arm C static configs manifest | `6a03e105ef877b078d52b6db7e18b93df119ff8a55c59590892bd49a9b9edfcb` |
| M5 run order | `c5df1c8475cdb4e1bcca07a158dd6d1dea152463f9b60feda51524a3238bf800` |
| Arm B visible-check script | `31c74499aa3586f87db937784d43bd01ff05f2bfcc0d7dcc0efed1327ad9bca3` |

## Host and runtime

| Item | Frozen value |
|---|---|
| OpenCode CLI | `1.18.34` |
| Podman | `6.2.0` |
| Go gate toolchain | `go1.27.5` (`GOTOOLCHAIN=go1.27.5`; host default `go1.27.4`) |
| Host | `darwin/arm64` |
| Developer image | `ghcr.io/anomalyco/opencode@sha256:7e731e85d229259ed4000dd5f62eb9d6c7d9769bb00c74bed52316904698dd50`; local image ID `sha256:9e2522432255ffa17f11c6f414fa0ab896e7fcf4a4a99664d7c5ffb426aab3d8`; Linux ARM64; `--pull=never` |
| Verifier image | `docker.io/library/golang:1.27.5-bookworm@sha256:577fa27958e99c751f628805f89d2b2082411d9a451ee3a4624dfa0972bcd1b8`; local image ID `sha256:85748d6371188f0d940e4ed13d55acf79f4cc80b64c5a58cd0ad2aa316140258`; Go `1.27.5` Linux ARM64; `--pull=never` |
| Evaluator runtime | Sealed host-side Go test package `~/AIorchestrator/m5-protected`, runner under pinned Go `1.27.5`; manifest `7baffd04…` and `m5-protected` signature verified; no separate OCI evaluator image required (owner amendment 2026-12-17) |

## Models and accounting

| Role | Exact model | Price basis | Output cap |
|---|---|---|---|
| Developer Y (all arms) | `opencode-go/deepseek-v4.1-flash` | allowlisted per-token schedule | `8192` tokens |
| Planner X (C) | `opencode-go/claude-haiku-5-5` | `0.10 USD / 1M input characters`, `0.50 USD / 1M output characters` | `8192` tokens |
| Reviewer R (C) | `opencode-go/claude-haiku-5-5` | `0.10 USD / 1M input characters`, `0.50 USD / 1M output characters` | `8192` tokens |

No unapproved model overrides are allowed. Provider model-consumption USD is
`usage.opencode.list_cost`; `usage.cost` is the balance charge (zero under the
Go allowance) and `usage.opencode.allowance` is recorded separately. Missing
`list_cost` under `go`/`go-plus` is fail-closed and never zero. The frozen live
probe evidence is `docs/en/evidence/M5-USD-PROBE-L.yaml`.

Owner amendment 2026-12-16: chat completion SSE streams strip repeated intermediate `usage` objects with `finish_reason: null` before the response byte ceiling is applied; finish-reason and final usage chunks remain. Raw provider stream bytes are separately capped at 64 MiB; the normalized response byte ceiling remains the conservative character bound. Model output caps above are amended accordingly.

Owner amendment 2026-12-17: the measured arm C Phase B configuration freezes
`max_attempts: 2` (and the non-counted R8 continuity check uses the same value).
This value is fixed for every measured run; a measured run using another value
is not the frozen protocol.

Owner amendment 2026-12-17 (new protocol version): following the
[M5 feasibility note](M5-FEASIBILITY.md), the campaign timeout is raised
prospectively from one hour to **twelve hours**. R2–R9 dry-run evidence and the
historical one-hour deadline remain unchanged. The evaluator identity, rubric
and protected package are recorded in [M5-EVALUATOR-FREEZE](M5-EVALUATOR-FREEZE.md);
all 50 protected test functions were re-verified against the pinned baselines
before re-sealing. Effective provider model settings that OpenCode 1.18.34 does
not expose are frozen as provider-default, not independently measured, equally
for all arms. Arm C static per-project configurations are frozen in the private
manifest identified above and documented in [M5-ARM-CONFIGS](M5-ARM-CONFIGS.md);
the evaluator runtime is the sealed host-side runner and no separate OCI image
is required.

Caps and timeout remain those of `docs/en/M5-PROTOCOL.md`: campaign `10.70 USD`,
per-run `3.21 USD`, campaign timeout twelve hours, 45 immutable slots.

## Arm B allowed workflow

Arm B may use only the frozen visible-check script and non-destructive Git
inspection/checkpoint commands inside its own workspace:

- `scripts/m5/arm-b-visible-check.sh` (digest above), which runs
  `git status --short`, `git diff --check`, `go build ./...` and `go test ./...`
  against the visible project;
- read-only Git commands and local checkpoint commits in the run workspace;
- no network, no credentials, no protected tests, no access to another arm's
  workspace or artifacts, and no changes outside the run workspace.

## Recovery injection roster (arm C; prospective)

| Case | Timing | Expected safe outcome |
|---|---|---|
| `M5-R1` | Campaign/plan crash after plan material and config binding are durable, before owner approval | `awaiting_plan_approval` is preserved; plan version and material are unchanged; zero Y/R attempts; a retry still requires owner approval |
| `M5-R2` | Worker/provider crash after request reservation and before response observation | No blind replay; durable reservation and unknown/expected accounting remain; containment blocks a duplicate call; no fabricated USD cost |
| `M5-R3` | Crash after candidate settlement and before gate/delivery completion | The candidate is not re-executed; verification/delivery resumes from durable evidence; no false completion |
| `M5-R4` | Per-run cap, campaign cap or twelve-hour deadline reached during active work | No new calls after the stop; active run is `timed_out` or `budget_exhausted`; unstarted slots are `campaign_timeout`; the report keeps unknown/non-completed values |

Arm A/B failures and timeouts are recorded as failed or timed-out; recovery
claims apply only to the product arm C roster above.

## Ratification and dry-run gate

This freeze is not yet ratified. Before any measured campaign:

1. Francesco freezes the protected tests, evaluator identity and rubric.
2. The three-arm non-counted dry run exercises A, B and C with the same
   visible inputs, the frozen images, the USD ledger, the caps and the recovery
   roster; its result is recorded separately from the 45 slots.
3. The owner records the final protocol digest and this freeze record in the
   signed decision. A material change creates a new protocol version and new
   run IDs.
