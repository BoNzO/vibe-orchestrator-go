# vibe-boilerplate-go

Go project boilerplate for AI-assisted development with OpenCode.
Opinionated defaults: `go.mod`, `gofmt`, `go vet`, `golangci-lint`, `go test -race`, pre-commit gate,
hermetic tests, bilingual docs (EN/IT).

[Italiano](README.it.md) · Last updated: 2026-12-30

Each gate prints its private log directory. The five latest completed gates are retained under /tmp, including failures. Active and unmarked directories are left untouched.

Rework starts in a fresh workspace from an eligible previous candidate. The original checkpoint remains the basis for validation and approval. See I232 and I233.

Developer prompts reserve 8192 UTF-8 bytes for rework feedback separately from the project base. Paired reviews share common findings while retaining attribution and divergent evidence. (I231) Across 67 historical M5 and T20 journals through R8, 48 attempts had at least one REWORK. The combined reviewer fields measured 6225 bytes at p95 and 7075 at maximum. With structured framing the figures were 6518 and 7378 bytes. The reserve rounds that maximum up to the next KiB. Gate excerpts share this allowance. Oversized blocks stop before launch.

Before journaling a candidate, the offline worker must supply all declared files and at least one scoped change. Only a verified abort permits bounded rework. Unsafe reads and ambiguous effects remain blocking. (I229)

The [M5 candidate corpus](docs/en/grill/M5-CORPUS-REGISTER.md) has five public baseline gap tests and an [owner protocol](docs/en/M5-PROTOCOL.md) (historical [proposal](docs/en/grill/M5-PROTOCOL-PROPOSAL.md)) and the `vibe m5 init|run|report` campaign control plane with a Markdown report; protected evaluation and owner approval remain pending.

Agentic Phase B routes X through the configured planner model and Y through the developer model while preserving the reviewer/supervisor agent separation (I131).

Arm C campaign historical-effect audits trust only durable root/identity rows registered atomically for the same campaign and map each historical intent through its own run root; the immutable `m5-measured` results remain unchanged (I149, [remediation](docs/en/M5-CAMPAIGN-ROOT-REGISTRY.md) and [defect card](docs/en/M5-C-ROOT-ADMISSION-DEFECT.md)).

The prospective [M5 R2 protocol](docs/en/M5-PROTOCOL-R2.md), [freeze](docs/en/M5-FREEZE-R2.md), [final owner GO](docs/en/M5-OWNER-DECISION-R2.md) and [live recovery plan](docs/en/M5-LIVE-RECOVERY-INJECTION-PLAN.md) record GO for the R2 measured campaign; live recovery execution remains preparation-only and unauthorized.

The [M5 R3 protocol](docs/en/M5-PROTOCOL-R3.md), [freeze](docs/en/M5-FREEZE-R3.md) and [final owner GO](docs/en/M5-OWNER-DECISION-R3.md) remain historical; `m5-measured-r3` is closed as blocked at slot 7 (disk full, expected slot 7/reservation preserved) and its six signed verdicts are immutable. The three R3 follow-up fixes (I153-I155: candidate-path plan validation, pre-effect candidate validation/global wall pause regression, free-disk guard plus write-failure accounting rollback) are recorded in [M5 R3 remediation](docs/en/M5-R3-REMEDIATION.md). Recovery live protocol/freeze and signed results are in [M5 recovery protocol](docs/en/M5-RECOVERY-PROTOCOL-R1.md), [freeze](docs/en/M5-RECOVERY-FREEZE-R1.md) and [results](docs/en/M5-RECOVERY-R1-RESULTS.md) (M5-R1-R4 4/4 PASS on approved criteria; actual recovery spend 0.00 USD of owner-approved 3.21/1.00 USD cap; R2 synthetic/mock cost only). The remediation is formally closed in [M5 remediation closure](docs/en/M5-REMEDIATION-CLOSURE.md) with the explicit [45-slot capacity plan](docs/en/M5-CAPACITY-PLAN.md); M5 measurement is not passed; R5 ran 45 slots but C was blocked, and release designation remains withheld pending the R6 complete measurement. The owner approved a new complete A/B/C campaign: [R4 protocol](docs/en/M5-PROTOCOL-R4.md), [freeze](docs/en/M5-FREEZE-R4.md) and [final GO](docs/en/M5-OWNER-DECISION-R4.md) are frozen against clean commit `adc637f` with clean-checkout gate green and the 45-slot capacity plan; Campaign `m5-measured-r4` was aborted during preparation before any slot completed (runner run-id prefix defect; evidence preserved, never used for scoring); the replacement [R5 protocol](docs/en/M5-PROTOCOL-R5.md), [freeze](docs/en/M5-FREEZE-R5.md) and [final GO](docs/en/M5-OWNER-DECISION-R5.md) are frozen on the same clean commit `adc637f`, and `m5-measured-r5` completed 30 A/B slots but C was blocked by the R5 invalid-stream quarantine defect; evidence preserved, never used for scoring. The [R6 protocol](docs/en/M5-PROTOCOL-R6.md), [freeze](docs/en/M5-FREEZE-R6.md) and [final GO](docs/en/M5-OWNER-DECISION-R6.md) are frozen on clean commit `a675879` with clean-checkout gate green; `m5-measured-r6` is the only new measurement authorized.

Podman verification requires one observed runtime per applicable check; a scope with no checks requires no runtime effect (I125).

The [hardening design revision 1.2](docs/en/grill/README-HARDENING.md) adds target decisions D53–D65 and requirements H08–H20. Its [compatibility review](docs/en/grill/V1.2-INTEGRATION.md) records ADR renumbering and prospective breaking changes; these design updates do not extend the accepted M1 scope or claim runtime implementation.

M1 Execution Integrity was technically accepted on 2026-11-28 for the verified personal-first offline scope. The [M1 final report](M1-FINAL-REPORT.md) records the evidence and limits; [STATUS.md](docs/en/grill/STATUS.md) tracks later milestones. This is not hardened v1 release acceptance: remote fencing and M2–M5 remain open.

M2 Security Isolation is in progress. The OpenCode Go real-provider path is implemented, disabled by default, and verified for one bounded run on 2026-12-01 (3 requests, included allowance, candidate and evidence); the [M2 status report](M2-FINAL-REPORT.md) records the evidence, the protocol deviations and the remaining gaps. The M2 release remains NO-GO for unrestricted traffic. An account-scoped continuity registry enforces ADR 0026 authority continuity: a domain reset, a new directory or a new journal cannot bypass unresolved incidents, and `vibe offline contain --db JOURNAL` records containment without resolving it. General agentic CLI/Web entries remain fail-closed.

Phase B network and relay recovery now checks a fenced `recovery_hold` authority and the current VM incarnation before reconciling a journal incident, and preserves each observation as a separate private proof. This has hermetic regression evidence only; the historical incidents and the full M2 hostile matrix remain open.

Windows CI checks compilation and the Windows file identity and lock boundaries; the runtime security gate remains Unix-only. See [ADR 0028](docs/en/adr/0028-windows-compatibility-boundary.md).

M3 Verification Integrity is implemented in the hermetic perimeter authorised by the owner: an explicit immutable `runs.hardened` classification (migration 0014), the owner-side `vibe verify` CLI, owner-versioned acceptance criteria and trusted policy, admitted disposal candidate verification with owner-protected tests restored over agent-modified ones, canonical manifest/evidence hashes, full attested applicability for hardened approval, atomic lifecycle checks, crash-consistency seams and bounded read-only Changes/Evidence/Timeline projections. See [docs/en/M3-VERIFICATION-INTEGRITY.md](docs/en/M3-VERIFICATION-INTEGRITY.md). A synthetic Linux ARM64 live run completed with two trusted verification manifests on 2026-12-05; its authority used placeholder VM IDs, so real incarnation binding still needs a new live run. See [the M2-V1.4 closure report](M2-V1.4-CLOSURE-REPORT.md). The M2 hostile matrix and ADR 0026 fencing remain open; three historical journals stay contained. M2 is not accepted and no real provider call was made. M3 full acceptance remains pending.

The product exposes `vibe offline run-plan`, `vibe offline resume`, no-replay `vibe offline recover-result`, and `vibe offline contain --db JOURNAL` for ADR 0026 containment. The supported hardened entrypoints are `vibe offline run-plan`, `vibe offline resume`, `vibe offline recover-result` and `vibe offline contain`. `vibe lifecycle --config F --check|--plan|--run` is the product entry for the hardened agentic lifecycle; `vibe-phaseb` remains the internal/test composition, not part of `make dist`; the legacy agentic entries remain fail-closed; `plan`, `prd convert`, `run`, `resume` and `recover` are refused by the product dispatcher. Direct `offline execute` is retired: a preregistered attempt is not scope authorization. Planner/Reviewer/PRD Convert and general CLI/Web agent execution remain fail-closed pending M2; model-free inspection stays available.

`vibe offline run-plan` now uses the existing planner lifecycle and serial scheduler: supply `--plan` (deterministic JSON), `--prd`, a new `--run`, existing private `--run-dir`, `--workspace`, `--baseline`, and explicit `--approve-plan`, together with the same trusted runtime/state flags and offline agent/model/message. Do not supply `--attempt`, `--intent` or `--change`: the scheduler creates the attempt and derives candidate paths from persisted task `expected_files` (explicit file paths). Run scope is immutable in SQLite migration 0009. The command stops at `verifying`; review, gates and task acceptance remain unavailable pending M2. Execution success is not run completion. Recovery of scheduler bookkeeping revalidates the existing result and never launches again. The local OS-account domain authority is independent of CLI path flags. The crash suite kills actual controllers before/after 14 protocol boundaries and distinguishes recovery from containment.


## Vibe Development Platform — design PRD

The X/Y/R orchestration platform with CLI + local web dashboard and controlled autonomy is **specified, with the foundation already implemented as libraries**. See the [English PRD](docs/en/PRD.md), [Italian PRD](docs/it/PRD.md) and [proposed config](config/orchestrator.example.yaml). Implemented and hermetically tested: typed agent contracts, validated `vibe.yaml` config, SQLite state with migrations and fenced leases, deterministic state machines and scheduler, OpenCode CLI adapter with fake CLI, X planner service with plan approval, the Y executor with per-attempt diff validation and gates, and the R/X review loop with bounded rework and versioned replans. Task IDs are unique across runs; completion executes a final gate against the active plan. Engine control is implemented: start/pause/resume, run verification, crash recovery that marks uncertain attempts unknown, run-level attempt/replan/wall budgets with usage recording, and requested scope-skip approvals with expiry. The `vibe` CLI implements init/doctor/plan/prd check/prd convert/run/status/tasks/logs/failures/pause/hold/resume/recover/retry/approve/reject/skip/report/serve/version with stable exit codes (0 ok, 1 error, 2 human decision pending); `serve` runs the embedded dashboard (loopback only, `VIBE_AUTH_TOKEN` bearer for mutations, no CDN). E11 hardening is done: `vibe version`, signal-safe `run`, Windows CI, `make dist` with checksums, and a bilingual release process (`docs/en/RELEASE.md`). Architecture decisions live in [docs/en/adr/](docs/en/adr/).

The execution services check persisted attempt, replan, and wall limits before starting work. Task and final gates require `scripts/check`; recovery preserves newer leases, and a supervisor REPLAN verdict blocks the run before replanning.

The CLI keeps run artifacts under `.vibe/runs`, applies approved skips to tasks (a pending skip parks the run so the engine cannot run the work and invalidate the decision; decide, then `resume`), and can resume interrupted work: `vibe recover --run ID` reconciles crashed attempts (parking clean runs as paused, resetting interrupted planning to created/blocked, and refusing outright while another engine holds the run lock), `vibe retry --run ID --task ID` retries an uncertain attempt and resumes a blocked run (`--force` overrides an exhausted budget for exactly one more attempt, audited on the event), and `vibe resume --run ID` restarts parked runs — it refuses blocked runs with stranded work until they are recovered. Only one engine runs a run at a time (exclusive lock on `.vibe/runs/<id>/.engine.lock`, held by `run`, `plan` and `replan` alike). The state database lives outside the worktree by default (`XDG_STATE_HOME/vibe/...`), so engine state can never invalidate a worktree diff. `vibe hold` parks a run awaiting a human decision, distinct from an operator pause. Exhausting the replan allowance still permits work on the approved plan.

The web API applies the same run-directory guard as the CLI. Its event endpoint and SSE stream use an event ID cursor, so the dashboard can follow long-running runs; `serve` accepts IPv4 and IPv6 loopback addresses and drains active engine loops before returning. Agent schemas are generated into a temp dir outside the worktree, so refreshing them can never invalidate a worktree diff mid-run. The embedded Mission Control shell at `/v2` reads the same v1 API (board, chronology, evidence) and adds no write path.

Developer and reviewer runs snapshot Git-ignored files, including `.vibe/`, immediately before each agent call (dependency directories such as `node_modules` are excluded: they are never agent work). Agent changes to ignored user files or service state fail validation, and tasks that declare expected files must leave at least one worktree change. The dashboard clears run controls during navigation and ignores responses from older routes.

## Quickstart

```bash
git clone <this-repo> my-project
cd my-project
make setup     # go mod download + git hooks
make doctor    # verify toolchain
make check     # format, build, vet, tests; optional local lint/scans
make test      # fast test run
```

Rename the module: change `module` in `go.mod` and the import paths.

To run the app itself (init → plan → approve → run → dashboard), follow
[Getting started](docs/en/GETTING-STARTED.md).

## Layout

```text
.
├── AGENTS.md / AGENTS.it.md   agent instructions (EN canonical + IT)
├── cmd/         application entrypoints
├── internal/    private packages
├── tests/       repo contract tests (`go test ./...`)
├── scripts/                   check, doctor, logs, bench, support-bundle
├── opencode/                  shared conventions, rules, commands, agents
├── .opencode/                 project OpenCode config (LSP, agents, commands)
├── docs/en|it/                rules, guardrails, debugging, security, DoD
└── .github/workflows/         CI (lint, types, tests, security)
```

## Everyday commands

| Command          | What it does                                  |
| ---------------- | --------------------------------------------- |
| `make setup`     | download modules, install hooks               |
| `make doctor`    | check toolchain, hook, env, placeholders      |
| `make tools`     | install the pinned linters the gate requires |
| `make check`     | the full mandatory gate (see below)            |
| `make check-live`| real CLI vs mock provider (release gate, ADR-0015) |
| `make test`      | go test ./...                                  |
| `make lint`      | fail on unformatted Go files; run go vet |
| `make format`    | gofmt -w                      |
| `make typecheck` | go vet                                           |
| `make logs`      | tail local logs (if any)                      |
| `make bench`     | baseline timing of the test suite             |
| `make clean`     | remove caches and build output                  |

Before writing code, fill [docs/en/PROJECT-CONTRACT.md](docs/en/PROJECT-CONTRACT.md)
(ten decisions: gate, toolchain, invariants, coverage floor, accepted
risks, smoke, review protocol, freeze, tools, ownership). `make doctor`
blocks while it still contains placeholders.

`make check` is mandatory, not advisory: format, build, vet,
`golangci-lint`, `staticcheck`, `deadcode`, docs contract, dashboard UI,
`go test -race`, the coverage floor ratchet, `gitleaks` and `govulncheck`. A missing tool fails the
gate instead of being skipped; `make tools` installs the exact pinned
versions, and CI runs the same script. The quality contract lives in
[docs/en/INVARIANTS.md](docs/en/INVARIANTS.md) (322 invariants, each
pinned by tests), [docs/en/ACCEPTED-RISKS.md](docs/en/ACCEPTED-RISKS.md)
(closed tradeoffs, not bugs) and
[docs/en/SMOKE.md](docs/en/SMOKE.md) (the manual real-agent check the
hermetic suite cannot cover).

With OpenCode: `/menu` lists available commands, `/review` reviews the diff,
`/check` runs the gate and reports.

## Conventions

- Conventional Commits: `feat|fix|refactor|docs|test|chore` + scope.
- Docs ship with code changes (`README.md`, `docs/`, command `description`s).
- Tests are hermetic: temp dirs, fakes, no network, no real user data.
- No secrets in the repo, ever. See `docs/en/SECURITY.md`.

### Offline resume and domain authority (M1)

Use `vibe offline resume --run RUN` with the same `--db`, `--control`, `--stages`, `--records`, `--proofs`, `--podman`, `--connection`, and `--image-id` flags as the original run. Do not supply workspace, baseline, run directory, agent, model, message or candidate paths: migration 0010 persists the approved invocation with run creation. Older runs without this metadata are refused; missing scope is never reconstructed from caller input.

The product pins one offline domain per local OS account under `.vibe-execution-domain` in the OS-account home (not `$HOME` or a CLI override). A private durable manifest binds all state roots, runtime binary, connection selector and image, and its directory lock spans the whole operation. Changing any binding, including an equivalent connection alias, is refused. This is conservative local ownership, not remote identity attestation or distributed fencing. Tests inject temporary authority roots only in test-compiled code. Bootstrap pins the first trusted configuration; recovery never removes or rebinds it. Historical journals outside that configuration require explicit trusted reconciliation before adoption; this change does not discover arbitrary previously configured journals.

Migration 0011 records remote operations as one-shot durable effects. A kill or ambiguous response before acknowledgement blocks future writers regardless of empty inventories or failure to write an explicit quarantine row. ADR 0026 forbids automatic resolution without verified fencing. `resume` can finish evidence, settlement, binding, completion and task bookkeeping when candidate/output are already durable; earlier incomplete executions retain their artifacts and fail closed. A successful resume is not task approval, run completion, or release acceptance.

Bootstrap exclusively creates a new journal. The authority retains a hard-link identity witness (`journal.anchor`), never opened as a SQLite database; reopening requires the same file identity. Missing or replaced journals and lost/partial manifests block without automatic repair. Authority and journal must reside on the same filesystem. Existing journals are not automatically adopted. Retain all artifacts for trusted reconciliation; deleting the authority is not a recovery procedure. The hard link detects file replacement; the separate audit-event watermark detects rollback of confirmed SQLite content within the same file. Neither protects against a hostile administrator or simultaneous rollback of all trusted resources. Verification against retained execution evidence remains required.

The closure recovery path records a verified preservation abort for early crashes and marks the attempt unknown and task blocked; it never fabricates a candidate or task approval. A durable audit-event prefix in the private authority detects rollback of confirmed SQLite events even if the database inode is unchanged. Events committed after the last seal during a crash remain subject to direct effect discovery; the watermark alone does not prove their history. Remote operations without durable acknowledgment remain quarantined under ADR 0026.

A verified aborted candidate expectation remains auditable across later runs. Offline admission checks the aborted receipt, preservation archive and the absence of its expected Git ref while inventorying all retained effects. A fresh run can use the same domain and workspace after a verified abort; missing or altered historical proof blocks it.

Review prompts now pin the canonical task ID and use a neutral guest instruction filename (I235).

R11 delivery binding is covered by I238.

P3 R11 fileInfo reference patch is pinned by I239.

R12 verifier timeout evidence and fail-closed diagnosis are recorded in `docs/en/M5-T20-R12-VERIFIER-TIMEOUT.md` (I241).

Planner retries use the requested stage schema and bounded correction guidance (I244).

Staged detail retries use four named criterion fields and validate the ordered result against the original plan contract (I246).

The diagnostic evaluator uses an isolated archive of the integrated delivery commit (I247). Historical single-slot checks require a pinned evidence manifest and separate output.

Phase B checks developer prompt budgets before approval with the execution project, invocation message and versioned task IDs (I249). The R16 P4 regression uses both tasks with a separate feedback reserve.
