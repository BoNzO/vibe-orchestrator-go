# vibe-boilerplate-go

Go project boilerplate for AI-assisted development with OpenCode.
Opinionated defaults: `go.mod`, `gofmt`, `go vet`, `golangci-lint`, `go test -race`, pre-commit gate,
hermetic tests, bilingual docs (EN/IT).

[Italiano](README.it.md) · Last updated: 2026-11-24

## Vibe Development Platform — design PRD

The X/Y/R orchestration platform with CLI + local web dashboard and controlled autonomy is **specified, with the foundation already implemented as libraries**. See the [English PRD](docs/en/PRD.md), [Italian PRD](docs/it/PRD.md) and [proposed config](config/orchestrator.example.yaml). Implemented and hermetically tested: typed agent contracts, validated `vibe.yaml` config, SQLite state with migrations and fenced leases, deterministic state machines and scheduler, OpenCode CLI adapter with fake CLI, X planner service with plan approval, the Y executor with per-attempt diff validation and gates, and the R/X review loop with bounded rework and versioned replans. Task IDs are unique across runs; completion executes a final gate against the active plan. Engine control is implemented: start/pause/resume, run verification, crash recovery that marks uncertain attempts unknown, run-level attempt/replan/wall budgets with usage recording, and requested scope-skip approvals with expiry. The `vibe` CLI implements init/doctor/plan/prd check/prd convert/run/status/tasks/logs/pause/hold/resume/recover/retry/approve/reject/skip/report/serve/version with stable exit codes (0 ok, 1 error, 2 human decision pending); `serve` runs the embedded dashboard (loopback only, `VIBE_AUTH_TOKEN` bearer for mutations, no CDN). E11 hardening is done: `vibe version`, signal-safe `run`, Windows CI, `make dist` with checksums, and a bilingual release process (`docs/en/RELEASE.md`). Architecture decisions live in [docs/en/adr/](docs/en/adr/).

The execution services check persisted attempt, replan, and wall limits before starting work. Task and final gates require `scripts/check`; recovery preserves newer leases, and a supervisor REPLAN verdict blocks the run before replanning.

The CLI keeps run artifacts under `.vibe/runs`, applies approved skips to tasks (a pending skip parks the run so the engine cannot run the work and invalidate the decision; decide, then `resume`), and can resume interrupted work: `vibe recover --run ID` reconciles crashed attempts (parking clean runs as paused, resetting interrupted planning to created/blocked, and refusing outright while another engine holds the run lock), `vibe retry --run ID --task ID` retries an uncertain attempt and resumes a blocked run (`--force` overrides an exhausted budget for exactly one more attempt, audited on the event), and `vibe resume --run ID` restarts parked runs — it refuses blocked runs with stranded work until they are recovered. Only one engine runs a run at a time (exclusive lock on `.vibe/runs/<id>/.engine.lock`, held by `run`, `plan` and `replan` alike). The state database lives outside the worktree by default (`XDG_STATE_HOME/vibe/...`), so engine state can never invalidate a worktree diff. `vibe hold` parks a run awaiting a human decision, distinct from an operator pause. Exhausting the replan allowance still permits work on the approved plan.

The web API applies the same run-directory guard as the CLI. Its event endpoint and SSE stream use an event ID cursor, so the dashboard can follow long-running runs; `serve` accepts IPv4 and IPv6 loopback addresses and drains active engine loops before returning. Agent schemas are generated into a temp dir outside the worktree, so refreshing them can never invalidate a worktree diff mid-run.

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
[docs/en/INVARIANTS.md](docs/en/INVARIANTS.md) (19 invariants, each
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
