# Getting started with vibe

Start with the [local PRD check](../../README.md#build-and-try-it-locally).
It uses a temporary document and needs no model credentials. Sections 3 and
9 explain workspace initialization and the local dashboard.

For ambiguous tickets, use the [pre-plan intent template](INTENT-PRE-PLAN.md) before generating a plan.

For a local ticket JSON, use the [ticket intake guide](TICKET-INTAKE.md) before preparing the curated PRD.

For isolated execution, `vibe offline run-plan` takes an owner-approved
deterministic plan. The experimental agentic route is
`vibe lifecycle --config FILE --check` with a prepared lifecycle JSON
configuration. Once check passes, `--plan` produces a plan for owner approval
and `--run` executes the approved plan. This requires a provisioned runtime,
authority, provider and verification policy. `vibe init` creates a workspace
configuration, while lifecycle takes its own configuration.

The dispatcher refuses `plan`, `run`, `resume`, `recover` and `prd convert`
with `isolation unavailable`. Sections 5–7 document the legacy fixture flow.
`vibe-phaseb` is used by fixtures and tests and is excluded from `make dist`.

Conventions used below: `go run ./cmd/vibe …` runs the CLI from the
repo root. Build a binary with `go build -o vibe ./cmd/vibe` and use
`./vibe …` instead. (`make build` only type-checks; `make run` with no
arguments prints the help and exits 1.)

### Standalone Go trial

Use `provider_mode: "synthetic"` and `synthetic_variant: "trial-v1"` in the
lifecycle JSON. Set `synthetic_upstream` to `http://127.0.0.1:9` and leave
`campaign_id` and provider credentials unset. The gateway answers in memory.
Use agent/model pairs `plan / vibe-fixture/plan`, `build / vibe-fixture/synthetic`
and `plan / vibe-fixture/review`. Use the normal owner approval between
`--plan` and `--run`.

Start from a committed, dependency-free Go module with package `greeting`
and a protected executable `scripts/check` that runs `go test ./...`. The
PRD must list both requirements:

| ID | Priority | Requirement | Acceptance |
| --- | --- | --- | --- |
| FR-01 | P0 | Normalize names | Trim surrounding whitespace, including whitespace-only input. |
| FR-02 | P0 | Greet a person | Greet the normalized name or use guest for an empty name. |

T1 writes `normalize.go`. T2 depends on T1 and writes `greeting.go`.
Set the mandatory task check to `./scripts/check`. Set both requirements as
mandatory criteria and use `functional_binding_version: 1` with these mandatory
run checks. Each check covers its own requirement.

| Requirement | Check ID | Exact test name |
| --- | --- | --- |
| FR-01 | `trial-fr01` | `TestNormalizeNameAcceptance` |
| FR-02 | `trial-fr02` | `TestGreetingAcceptance` |

For each run check use `go test -count=1 -v -run ^TestName$ ./...` with the
corresponding name. Keep the two independent tests in `acceptance_test.go`
under the protected root and list the file in both `protected_paths` and
`run_only_protected_paths`. The review claims name the check and protected
file. Only observed results for the named tests on the integrated candidate
can supply delivery evidence. The trial still needs the normal VM, images,
relay and authority. The hermetic test substitutes those runtime boundaries. Before
`vibe lifecycle --plan`, create a private `stages/.outputs` directory under the
shared root with `mkdir -m 700 "$HOME/VibeTrial/share/stages/.outputs"` if absent.
The launcher requires a real, canonical directory and refuses symlinks.
A successful `--check` does not verify this launcher prerequisite.

### Personal lifecycle with OpenCode Go

Use lifecycle JSON with `execution_mode: "personal-v1"` and
`provider_mode: "real"`. Leave `campaign_id` and `synthetic_upstream`
unset. Configure a private `provider_key_file` outside the shared runtime
root. Choose allowlisted `vibe-gateway/…` models for the planner, developer
and reviewer. The personal mode uses the same isolated VM, images, relay,
authority, protected tests and verification policy as the hardened lifecycle.
Use a private canonical `state_root` separate from the shared root.

Set positive `provider_max_requests` and `provider_max_cost_usd` for each
agent intent. Set the run caps `max_attempts`, `max_wall_seconds`,
`max_input_tokens`, `max_output_tokens` and `max_cost_usd`, use
`wall_semantics: "active-v2"`, and choose `max_replans` and
`recovery_reserve_usd` explicitly. Each request reserves the model's upper
cost bound against both ceilings. The run cost ceiling includes planning
and review, and consumes reservations even when the included allowance
makes the observed monetary cost zero. Choose caps that leave room for
the model's maximum request size and output tokens.

Use the lifecycle JSON for all three lifecycle commands. Use a separate
workspace `vibe.yaml` for approvals, with a relative `storage.path` pointing
to the same host journal. For example, put the YAML in `state_root` with
`storage.path: state.db` and run the approval command from there.

```sh
vibe lifecycle --config /path/to/host/lifecycle.json --check
vibe lifecycle --config /path/to/host/lifecycle.json --plan --authorize-provider
# Review the plan JSON and copy its approval_id.
(cd /path/to/host && vibe approve --config vibe.yaml --approval "$APPROVAL_ID" --actor owner)
vibe lifecycle --config /path/to/host/lifecycle.json --run
```

`--check` reports configuration validation and `environment: "not_probed"`.
Both live actions require a successful quota probe before inference.
`--authorize-provider` records the owner's bounded planning consent before
the planner sends an inference request. `--run` requires the owner's
persisted approval of the active plan and the same lifecycle configuration.
The gateway checks these facts alongside the durable request reservation.
Campaign runs continue to require their campaign guard.

## 1. Prerequisites

- **Go 1.25.0** is the product minimum because the verifier uses symlink
  support in `os.CopyFS`. **Go 1.27.5** is the development and CI reference.
  Install the SDK on `PATH`, provision dependencies before offline work,
  and use `GOTOOLCHAIN=local` to prevent implicit SDK downloads. T20
  independently freezes Go 1.27.5 for package builds and module preparation.
- For development, the [README](../../README.md) lists the tools for
  `make check`. The built-in PRD check and dashboard work without Node or
  model credentials.

## 2. First-time setup

From a clone of Vibe, use the README example to check the CLI. To
contribute to Vibe itself, `make setup` provisions modules and Git hooks,
`make doctor` checks the development environment, and `make tools` installs
the versioned tools for `make check`.

For a workspace you want to inspect with Vibe, use section 3. The optional
`scripts/new-project --help` describes scaffold options. Scaffolding a
workspace or adding model IDs does not provision an admitted lifecycle.

## 3. Initialize a workspace

Inside the project you want the agents to work on:

```bash
vibe init
```

This writes `vibe.yaml` (from the embedded example; it never
overwrites an existing file) and creates `.vibe/` plus
`.vibe/runs/`. Then **edit `vibe.yaml`** — the three model IDs are
placeholders. The model settings below are workspace settings:

```yaml
opencode:
  executable: opencode        # CLI binary `vibe` shells out to
  timeout: 45m                # per-agent-call ceiling
  max_output_bytes: 10485760
  env_allowlist: ["PATH", "HOME", "TMPDIR", "LANG", "OPENCODE_*"]
  # Explicit allowlist only: the child environment is built ONLY from
  # these. Never use "*": it would leak every secret. Add provider
  # credentials (e.g. OPENCODE_API_KEY) only where the model needs them.
agents:
  architect:  {name: architect, model: <your-model>, read_only: true}
  developer:  {name: developer, model: <your-model>, read_only: false}
  reviewer:   {enabled: true, name: code-reviewer, model: <your-model>, read_only: true}
  converter:  {name: prd-converter, model: <your-model>, read_only: true}  # optional
execution:
  max_parallel_tasks: 1      # v1 is serial; must stay 1
  max_attempts_per_task: 3
  max_replans: 3
  max_wall_time: 4h           # budget starts at run creation
  require_plan_approval: true
  require_acceptance_criteria: false # strict readiness (opt-in)
  prompt_variant: standard           # standard | concise # a human approves every plan
  auto_commit: false          # auto commit/push/deploy are forbidden in v1
  auto_push: false
  auto_deploy: false
  require_quality_gate: true  # cannot be disabled
  quality_gate_command: ["./scripts/check"]  # the mandatory gate
web:
  bind: 127.0.0.1            # loopback only: 127.0.0.1, ::1, localhost
  port: 8787
  require_auth_for_mutations: true  # mandatory in v1
# storage.path is optional and empty by default: the state database
# then lives outside the worktree (see section 10).
```

Validation is strict and fail-closed: unknown keys, a second YAML
document, `env_allowlist: ["*"]`, a writable architect, a readable
reviewer, `max_parallel_tasks != 1`, or a non-loopback bind are all
rejected with a field-level error. Check your work with:

```bash
vibe doctor            # config, opencode probe, git repo, state path
vibe doctor --json     # machine-readable
```

`doctor` also verifies the OpenCode CLI speaks the protocol
(`--format json`) and meets the supported version.

`init` also writes `.opencode/agents/` (architect, developer,
code-reviewer) with explicit read-only tool permissions for
non-interactive runs; without them every agent tool call is denied and
planning fails. Missing agent files are never overwritten, and an
already initialized workspace can gain them later with:

```bash
vibe init --agents       # repair mode: write only missing agent files
vibe init --agents --force  # refresh outdated scaffolds (overwrites)
```

`init --agents` writes the files under the names configured in
`vibe.yaml`, so renamed agents are repaired too. These definitions are
the engine's: do not confuse them with interactive subagent files, which
use `mode: subagent` and are ignored by `opencode run`.

`vibe doctor` checks the three definitions exist **and** declare
`mode: primary` (a `subagent` file makes `opencode run` fall back to a
default agent whose tools are denied).

## 4. Write a PRD

The PRD is Markdown. Requirement tables are the normative form: the
first cell of each row is the requirement ID, and plans must cover
exactly these IDs — no more, no less.

```markdown
| FR-01 | P0 | Add a file greeting.txt containing one line "hello" | greeting.txt exists with one line |
```

ID rules (enforced before any agent runs):

- IDs look like `FR-01` or `NFR-12` (two or more digits). The two
  schemes can coexist in one table; what is refused is a non-canonical
  scheme in a requirements table (e.g. `REQ-02`, `fr-01` or `FR-1`
  next to canonical IDs).
- Unknown or stray IDs (e.g. a table cell shaped like an ID that is
  not a requirement) are refused; technical tokens such as `SHA-256`
  are not mistaken for IDs.

## 5. Plan (`vibe plan` — legacy fixture path)

Check the PRD first — the same ID rule `plan` enforces, without
spending a model call:

```bash
vibe prd check --prd prd.md            # exit 0: canonical FR-##/NFR-## IDs present
vibe prd check --prd prd.md --suggest  # no IDs? one architect call proposes
                                       # the table to insert and where;
                                       # the PRD is never rewritten
```

- `prd check` is read-only: it never writes to the workspace and never
  calls a model unless `--suggest` is passed.
- `--json` output: `prd`, `requirements`, `stray`, `ok`.

To rewrite an unoptimized PRD instead of only checking it:

```bash
vibe prd convert --prd raw.md            # writes raw.vibe.md
vibe prd convert --prd raw.md --out prd.md
vibe prd convert --prd raw.md --verbose # stream tool calls to stderr
```

- One converter call (`agents.converter`; without it, the architect
  **model** with the converter's instructions, declared in the output).
  The PRD travels inline in a temp dir, so the model never touches the
  workspace.
- The output is written **only** if it passes the same ID rule; a
  rejected answer is saved as `<out>.rejected.md` and exits 1.
- `--out` defaults to `<prd>.vibe.md` and never aliases the input.
- `--json` output: `input`, `output`, `model`, `fallback`,
  `requirements`, `ok`; `--verbose` narrates tool calls on stderr (stdout
  keeps the verdict, or JSON).

```bash
vibe plan --prd prd.md --run r1
```

- `--run` is required and must be a single path component (no `/`).
- The architect (X) produces a versioned plan; tasks get unique
  runtime IDs and every task maps to at least one requirement.
- Human-readable output: `plan v1 ready: N tasks`, plus
  `approval pending: <id>` when approval is required (the default).
- `--json` output: `run`, `plan_version`, `plan_version_id`,
  `approval` (empty when approval is off), `tasks` (ordered IDs).
- A rejected plan (schema, coverage, DAG or verification violation)
  blocks the run with the reason; nothing is scheduled. Exit code `1`
  on error, `2` when a human decision is pending.
- Verification steps run without a shell, executed verbatim by the
  engine: each must be one command from the allowlist (`go build`,
  `go list`, `go test`, `go vet`, `go version`, `gofmt` without `-w`,
  `./scripts/check`), with no prose, backticks, pipes, `&&` or `;`.
  Prose like "run the tests" is rejected at plan time, before it can
  block a task mid-run.
- `terminal="tool-calls"` means the architect could not read what it
  was pointed at: its tool calls were denied. This is always a missing
  `.opencode/agents/` definition — run `vibe init --agents` in the
  project, then `vibe doctor` (the `agents` check must be green).
- A rejected plan saves the raw agent text to
  `.vibe/runs/<id>/prompts/plan.result.txt` next to the prompt, so a
  `not valid JSON` block can be inspected without reproducing the run.
  Prose or one markdown fence around the single JSON document is
  tolerated; two documents (or none) are rejected, never guessed.

## 6. Approve the plan (legacy fixture path)

```bash
vibe approve --approval <id> [--reason "..."] [--actor owner]
vibe reject  --approval <id> [--reason "..."] [--actor owner]
```

- Approve moves the run to `ready`; reject moves it to `blocked`,
  from which it can be replanned (see section 9).
- Plan approvals expire after 24 hours. Deciding an expired approval
  expires it loudly and blocks the run instead of applying a stale
  human judgment.

## 7. Run (`vibe run` — legacy fixture path)

```bash
vibe run --run r1
```

The serial engine repeats: pick the next eligible task, attempt it
under a lease, run the verification steps plus the mandatory gate,
collect reviews (R, then supervising X), and apply the verdict —
approve, rework within budget, replan, or block. Ctrl-C stops the
loop between tasks: every attempt commits atomically. Flags:
`--corr` (correlation id) and `--max-iterations` (loop backstop,
default 1000).

Exit codes:

- `0` — run completed: every in-scope task approved or skipped and
  the final gate green.
- `2` — a human decision is pending (plan or skip approval, or a
  parked run).
- `1` — error or blocked run. The human-readable line ends with the
  reason (e.g. `run blocked after 3 iterations: task … blocked`).

Budgets gate new work, never completion bookkeeping: attempts are
capped at `max_attempts_per_task × tasks` (raised additively by
replans, never lowered), replans are capped by `max_replans`, and the
wall clock runs from run creation. An exhausted budget blocks
scheduling with an explicit message instead of starving silently.

## 8. Follow progress

```bash
vibe status --run r1              # status, plan version, tasks done/total,
                                  # pending approvals, events, budget line
vibe tasks  --run r1              # one line per task: id [status]
                                  # attempts=N verdict=… gates=green|red — title
vibe logs   --run r1 [--limit N]  # audit event trail, newest last (default 100)
vibe failures --run r1 [--json]   # deterministic failure clusters (class/code)
vibe report --run r1 [--format md|json] [--out PATH]
                                  # requirement traceability and evidence
```

`failures` reads only the recorded audit trail: it groups classifications by
class and code (sorted), surfaces corrupt payloads as `unknown/undecodable`,
and never calls a model (`--json` gives the same object as the web API would).

All five accept `--json` (for `report`, `--json` implies JSON
format). `status`/`tasks`/`logs`/`failures`/`report` also accept `--config PATH`
to point at another `vibe.yaml`, like every command.

## 9. Dashboard (`vibe serve`)

Use a workspace initialized in section 3. In the product, the dashboard
shows recorded runs and accepts supported owner actions. Legacy run
creation, agent execution, resume and PRD adaptation described below
apply to fixtures. Those operations return `isolation unavailable` in
the product. Use the printed loopback address and port; the server
validates the Host header before routing.

```bash
export VIBE_AUTH_TOKEN="$(openssl rand -hex 32)"
vibe serve --port 8787 --bind 127.0.0.1
# vibe dashboard on http://127.0.0.1:8787 (mutations require VIBE_AUTH_TOKEN bearer)
```

You invent the token yourself: any strong random string works (e.g.
the `openssl` line above). It comes from no service — it is a shared
secret between you and the dashboard. It exists so that no other
local process or website can press the dashboard's buttons for you:
reads are free on loopback, but every mutation requires the bearer
header plus a same-origin request.

- Binds loopback only: any other bind is refused. A taken port fails
  loudly instead of serving elsewhere.
- Without `VIBE_AUTH_TOKEN` the command refuses to start. The token is
  required to start the server; once running, reads are free and only
  mutations need the bearer token. The token never lives in YAML (nor in
  committed scripts). If you lose it, generate a new one and restart
  `serve`: no state depends on it.
- Open the printed URL and paste the token (kept in `sessionStorage`).
  The field is masked with a Show/Hide toggle, and Save first probes
  the token against the server: `token valido` stores it, `token non
  valido` means retype it (nothing is stored on failure).
  Reads are free; every mutation sends the bearer header and must
  come from the same origin. No CDN, no external requests.
- The overview page creates runs: paste PRD markdown (or load a `.md`
  file, which only fills the box) with an optional run id — empty
  means the client generates one. Creating a run only plans it, and the
  page navigates immediately: the event stream narrates the background
  planning live (`run.created` → `run.planning` → `agent.started` →
  `agent.finished` → `run.plan_ready` or `run.blocked`), so a stuck plan
  is visible instead of a frozen button.
- The pre-flight panel mirrors `vibe doctor` (config, OpenCode
  probe, repo, state database): check it before the first plan, as
  bad models or a missing CLI surface here instead of mid-run.
- The run detail page requests scope skips: pick a pending, ready or
  blocked task, set risk (default `scope`) and an optional reason, and
  decide the resulting approval in Approvals. Skips requested here
  always use the default 24 h TTL; custom TTLs need the CLI. The
  engine parks instead of scheduling undecided scope.
- The dashboard follows runs over server-sent events (with polling
  fallback). It observes and decides, and it can also start an approved
  run: the **Run** button (enabled when the run is `ready`) starts the
  engine loop in the background, narrated by the agent log. Only one
  loop per run may exist — starting twice, or while `vibe run` holds it
  elsewhere, is refused — and Ctrl-C on `serve` cancels and drains every
  loop before the port closes.
- The detail page has an **Agent log**: what was written to the agent
  (the Prompt button shows the exact prompt, PRD the requirements) and
  what the agent does live — tool calls with target and status, model
  text aggregated per step, errors. Model text is redacted and
  truncated, the log caps at 200 events per agent invocation plus one
  truncation marker (the events table is append-only), and the DOM keeps
  the newest 500 rows.
- **Files** shows what the run produced: the active plan's expected
  files that exist in the worktree, with their content (bounded, binaries
  flagged, never a path outside the plan). **Rejected plan** shows the
  raw architect text of a plan the engine refused — it only exists for a
  rejected plan, so a successful run says so inline. Requirement
  evidence recorded by the reviewers appears under **Evidence**.
- The run detail shows an **Execution** table with one row per task:
  full summary, status and actions (approve/reject on the mapped
  requirement approvals, skip for pending ones). Creating a run goes
  through the **Review PRD** gate by default: `Create run` opens Adapt
  first and only **Approve & run** creates the run; uncheck the gate to
  create directly.
- **Delete** removes a run for good from the table (Actions column)
  or the run detail menu, after a dialog naming the run id and its
  status: the row, its history and `.vibe/runs/<id>` go, workspace
  files stay, and a run an engine is working is refused — stop it
  first. The append-only event log survives by design (ADR 0019).
- **Adapt PRD** (on the overview) runs the converter as a background
  job: the click returns at once, the panel streams the live log
  (tool calls, text, errors) with model, duration and event count, and
  on success shows the adapted document in an **editable** box with the
  requirement count. **Approve & run** copies your edited version into
  the PRD field and creates the run; **Discard** drops it and keeps the
  original. A failure shows the error with the rejected output for
  inspection. Jobs are in-memory: a restart drops them, never the PRD.

## 10. Human in the loop

Scope drops, parking, crashes and retries:

```bash
vibe skip --run r1 --task <id> [--risk "…"] [--reason "why the scope is dropped"] [--ttl 24h]
vibe approve --approval <id>   # applies the skip
vibe reject  --approval <id>   # leaves the task untouched
vibe pause  --run r1           # operator stop (parked)
vibe hold   --run r1           # park awaiting a human decision
vibe resume --run r1           # back to running (refuses blocked runs with stranded work)
vibe recover --run r1          # reconcile after the engine stopped:
                               # running attempts become unknown, clean runs park,
                               # interrupted planning resets; refuses while
                               # another engine holds the run lock
vibe retry --run r1 --task <id> [--force]
                               # retry an uncertain recovered task;
                               # --force overrides an exhausted per-task
                               # budget for exactly one more attempt (audited)
vibe delete --run r1 --yes    # hard-delete the run and .vibe/runs/r1
                               # (refuses live runs; --yes is mandatory)
```

Rules that matter:

- A skip can be requested only for pending, ready or blocked tasks,
  and it is decided only while pending and unexpired (default TTL
  24 hours). Applying checks the exact task id, the approved status
  and the expiry together.
- While a skip is undecided, the engine parks instead of scheduling
  the task; an attempt that loses the race refuses to start.
- `retry` resumes a blocked run so the next `vibe run` continues it;
  `resume` restarts parked runs.

## 11. Where state lives

- **State database** (default): outside the worktree at
  `XDG_STATE_HOME/vibe/<workspace>-<hash>/state.db`, so engine state
  can never invalidate a worktree diff. Set `storage.path` to
  override; a relative path keeps the legacy in-worktree layout with
  a warning.
- **Run directory**: `.vibe/runs/<id>/` holds the PRD snapshot,
  prompts and `.engine.lock`. One engine per run: a second `run`,
  `plan`, `replan` or `recover` on the same run fails fast instead
  of racing it. The lock releases when the process dies, so crash
  recovery still proceeds.
- **Events table** is append-only (UPDATE/DELETE rejected by
  triggers): the audit trail is the source of truth.

### Project vs platform: what to commit

When you use vibe as a tool — build the binary once, `vibe init` in
any repository — a commit holds only your project: its files plus
`vibe.yaml`. Everything else stays out by design:

- `.vibe/` (run dirs, prompts, snapshots, locks, legacy state) is
  git-ignored by `vibe init` itself.
- The state database lives outside the worktree by default; agent
  schemas go to a temp dir.
- Secrets never land in files: provider keys and `VIBE_AUTH_TOKEN`
  travel via the environment only, and `vibe.yaml` holds names, not
  values.

Rule of thumb: `git status` should show project files and `vibe.yaml`
— nothing else. (If you develop *inside* a clone of this
boilerplate instead, platform and project share one repo by
construction.)

## 12. Troubleshooting

| Symptom | Cause | What to do |
|---|---|---|
| `plan rejected: …` (schema/coverage/DAG) | PRD or plan violates the contract | Read the reason, fix the PRD (IDs, coverage, deps), plan again; the run stays plannable |
| Gate red, `gates=red` on a task | Verification or `./scripts/check` failed | Inspect the excerpt in `logs`, fix, the task reworks within budget then blocks |
| `attempt budget exhausted (n/m)` | Per-task allowance spent | `retry --force` for one audited attempt, or replan (adds tasks, raises the cap) |
| `skip approval expired` | Decision took longer than the TTL | The run blocks loudly; request a fresh skip |
| `plan approval expired` | Decision took longer than 24h | The run blocks; replan from `blocked` |
| `is already running under another engine` | A live engine owns the run | Stop that engine first, then `recover`/`run` |
| `refusing non-loopback bind` | `--bind` outside 127.0.0.1/::1/localhost | Bind loopback; the dashboard is local-only by design |
| `mutating API requires auth` | `VIBE_AUTH_TOKEN` unset | Export it before `serve` |
| `opencode … older than supported` | CLI too old | Upgrade OpenCode (>= 1.18.0); `doctor` reports the version |
| `run left …` / `no eligible tasks` | A task dead-ended outside the scheduler | `recover`, then `retry`/`skip` the stranded task, then `resume` + `run` |
| `task … is …, an attempt requires ready or rework` | Manual state poke or race | `recover` to reconcile, then proceed |

## 13. Next steps

- `docs/en/SMOKE.md` — the real-agent end-to-end check the hermetic
  suite cannot cover; run it before a release and after touching
  prompts, schemas, agent configs or the adapter.
- `docs/en/DEBUGGING.md` — logs, bundles and the debug loop.
- `docs/en/SECURITY.md` — threat model, secrets handling, auth.
- `docs/en/INVARIANTS.md` — the enforced invariants and the
  tests that pin them.
- `docs/en/PROJECT-CONTRACT.md` — the ten pinned decisions.
- `docs/en/adr/` — architecture decision records.
- `internal/cli/example.yaml` — the annotated config reference
  `vibe init` copies.
