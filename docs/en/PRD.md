# PRD — Vibe Development Platform

**Version:** 1.0 (specification, not implementation)  
**Date:** 2026-11-19  
**Status:** Ready for implementation planning; acceptance pending  
**Baseline:** `vibe-boilerplate-go`, Go 1.23, OpenCode, `AGENTS.md`, `scripts/check`, EN/IT documentation.

## 1. Vision and decisions

Build a **local-first**, single-repository Go development platform that turns a Markdown PRD into a verified implementation via OpenCode CLI. Agent X architects, plans and supervises; agent Y writes code; optional independent reviewer R evaluates diffs. Autonomy is **controlled** and both CLI and locally served web dashboard are required in v1. Model providers may require network connectivity; local-first does not imply offline inference.

**Success metrics:** 100% requirements-to-task-to-evidence traceability; zero approvals without green mandatory gates and X verdict; crash recovery without uncontrolled duplicate side effects; auditable state transitions; no unauthorized out-of-workspace writes; usable cross-platform setup.

## 2. Scope and users

**v1 in scope:** PRD snapshot, structured planning, task DAG, serial Y execution, X supervision, optional R, gates, SQLite, resume, approval queue, budget/timeouts, CLI, local web UI, audit/report, bilingual docs and hermetic tests. **Out of scope:** parallel workers, automatic deployment/push, multi-tenant cloud, multi-repo coordination, guaranteed semantic correctness. Worktree parallelism and OpenCode Server are later options.

Personas: owner (config/approval), X (read-only plan/review), Y (workspace-limited coding), R (read-only review). Journey: `vibe init` → `vibe doctor` → `vibe plan PRD.md` → optional plan approval → `vibe run <run-id>` → CLI/web monitoring → approvals → `vibe report <run-id>`.

## 3. Functional requirements

| ID | Priority | Requirement | Acceptance |
|---|---|---|---|
| FR-01 | P0 | Guided setup and validated versioned config | init/doctor validate schema and explain errors |
| FR-02 | P0 | Immutable PRD snapshot and stable requirement IDs | SHA-256 and requirement→task traceability |
| FR-03 | P0 | X discovery and structured DAG plan | schema-valid JSON, no cycles, task acceptance criteria |
| FR-04 | P0 | Deterministic scheduler | only dependency-approved tasks run, one lease per task |
| FR-05 | P0 | OpenCode CLI execution of Y | cancellation, timeout, exit status, persisted events |
| FR-06 | P0 | X supervision and optional R | typed verdicts and bounded rework |
| FR-07 | P0 | Mandatory independent quality gates | `scripts/check`, focused tests, recorded exit status |
| FR-08 | P0 | Persistent state and safe resume | transactional SQLite, crash reconciliation |
| FR-09 | P0 | Controlled autonomy | approval queue for scope/risky operations/budget escalation |
| FR-10 | P0 | Full CLI | init, doctor, plan, run, status, tasks, logs, pause, resume, approve, reject, report, serve |
| FR-11 | P0 | Local web dashboard | runs, DAG, logs, reviews, budget, protected approvals |
| FR-12 | P0 | Audit and final report | append-only events, requirement evidence, MD/JSON reports |
| FR-13 | P1 | Budget and circuit breaker | retry/replan/wall time/token/cost limits where available |
| FR-14 | P1 | Redacted support bundle | no secrets or unauthorized runtime data |
| FR-15 | P1 | Provider-agnostic model selection | X/Y/R models independently configurable |

## 4. Nonfunctional requirements

| ID | Constraint | Acceptance |
|---|---|---|
| NFR-01 | Security | localhost bind, auth for mutating API, CSRF/origin checks, no wildcard CORS |
| NFR-02 | Reliability | SQLite WAL where supported, transactions, fenced leases and reconciliation |
| NFR-03 | Portability | Go 1.23+, Linux/macOS/Windows, no interpolated shell commands |
| NFR-04 | Observability | structured redacted logs, correlation IDs, explicit failures |
| NFR-05 | Testability | fake OpenCode, fake clock, temporary repos, offline hermetic suite |
| NFR-06 | Maintainability | domain/application/adapter separation and small interfaces |
| NFR-07 | Integrity | versioned plans, schema migrations, safe upgrade/backup strategy |
| NFR-08 | Accessibility | keyboard-friendly embedded dashboard, reconnectable events, no CDN |

## 5. Architecture and ownership

```text
PRD → CLI/API → Go orchestration state machine + scheduler + policy
               ├─ Architect X via OpenCode CLI (read-only)
               ├─ Developer Y via OpenCode CLI (workspace writes)
               ├─ Reviewer R via OpenCode CLI (read-only)
               ├─ Independent gate runner (`scripts/check`, focused tests)
               ├─ SQLite + append-only audit + leases
               └─ localhost HTTP API → embedded web dashboard
```

Go is the source of truth for state and side effects; LLMs only propose plans, code and typed verdicts. No model can bypass gates or grant itself permissions. OpenCode agent permissions are **not** an OS sandbox.

Planned structure: `cmd/vibe/` (extend current health-check entrypoint), `internal/orchestrator/`, `internal/opencode/`, `internal/contracts/`, `internal/storage/`, `internal/gates/`, `internal/web/`, `web/`, `.opencode/agents/`, `.vibe/` (ignored runtime state), `docs/en|it/`.

**Verified repository integration notes:** the current `cmd/vibe/main.go` is a health check, not an orchestrator. Makefile uses Go tools, while README has stale JS/TS command descriptions. `.opencode/opencode.json` references `.opencode/rules/*.md` absent from the inspected archive. `docs/en|it/CORE.md` describes a shared core across sibling boilerplates: shared changes need explicit version/porting policy.

## 6. State machines and invariants

Run: `created → planning → awaiting_plan_approval → ready → running → verifying → completed`; exception states `paused`, `awaiting_human`, `blocked`, `failed`, `cancelled`. Terminal states must not resume silently.

Task: `pending → ready → running → verifying → approved`; alternate states `rework`, `blocked`, `failed`, `skipped` (skipping in-scope work requires explicit approval). A task cannot become approved without green gates, X approval, evidence and requirement mapping. Only tasks with approved dependencies are eligible. One active fenced lease per task; every transition and audit event commits atomically; replans are versioned and never erase history.

## 7. Typed agent contracts

Plan JSON: `{schema_version, requirements:[{id,text,acceptance_criteria}], tasks:[{id,title,description,depends_on,requirement_ids,acceptance_criteria,expected_files,verification}], risks, open_questions}`.

Developer JSON: `{schema_version,task_id,summary,changed_files,tests_claimed,open_issues,session_id}`. Independently verify changed files and claimed tests.

Review JSON: `{schema_version,task_id,verdict: APPROVE|REWORK|SPLIT|REPLAN|BLOCKED|REJECT,findings:[{severity,file,line,scenario,remediation}],requirement_evidence,rationale}`. X approval is necessary but not sufficient. Invalid output triggers bounded retries then `blocked`; never treat partial JSON as success.

## 8. OpenCode CLI adapter

Launch argv-based subprocesses with explicit cwd, filtered environment, timeouts, cancellation and output caps. Use `opencode run` noninteractively and JSON event output only after compatibility testing against installed OpenCode. Persist CLI version, process/session identifiers when available, event stream, exit status, cancellation, prompt hash. Do not assume each JSON line is the final response. Validate agent/model capability before a run. X/R read-only, Y workspace-limited.

## 9. Storage and recovery

SQLite in the OS state dir outside the worktree (default `<XDG_STATE_HOME>/vibe/<workspace>-<hash>/state.db`; explicit relative `storage.path` stays supported as legacy), foreign keys enabled, WAL where supported, busy timeout, schema migrations. Tables: `runs`, `requirements`, `plan_versions`, `tasks`, `dependencies`, `attempts`, `sessions`, `reviews`, `gate_results`, `approvals`, `events`, `leases`, `budgets`. Store PRD snapshot under `.vibe/runs/<id>/prd.md` and redacted artifacts with restrictive permissions. Record intent+lease before subprocess; on restart reconcile PID/session and Git diff, mark uncertain attempts `unknown`, never blindly replay non-idempotent side effects. Fencing tokens prevent stale workers from committing newer attempts. SQLite and snapshots, not LLM conversation history, are authoritative.

## 10. Security and approvals

Deny-by-default for out-of-root files, shell/network actions, credentials, push, deploy, installs and destructive migrations. Preflight Git status/branch/baseline. No broad staging or automatic commit by default. Approvals are scoped to an exact action/diff, carry risk, expiry, actor and audit record; destructive operations require explicit user confirmation in a later message per `AGENTS.md`. Dashboard must not bypass this requirement. Redact secrets from logs, reports and bundles. Enforce wall time, retries, replans, output bytes, and cost/token limits where reliable usage exists; display `unknown` otherwise.

## 11. CLI, HTTP and dashboard

Planned commands (not yet implemented): `vibe init|doctor|plan|run|status|tasks|logs|pause|resume|approve|reject|report|serve`. Support `--json` and stable exit statuses.

HTTP API: `GET/POST /api/v1/runs`, `GET /api/v1/runs/{id}`, `GET /api/v1/runs/{id}/tasks`, `GET /api/v1/runs/{id}/events`, `POST /api/v1/runs/{id}/pause`, `POST /api/v1/runs/{id}/resume`, `POST /api/v1/approvals/{id}/decision`, `GET /api/v1/runs/{id}/report`, `GET /healthz`. Localhost only by default, authenticated mutations, CSRF/origin controls, idempotency keys. UI: overview, DAG, task detail, event console, approval queue, budget and read-only settings. SSE with reconnect or polling fallback.

`config/orchestrator.example.yaml` is a **future product config example**, not consumed by the current CLI. No credentials in YAML; model identifiers are placeholders.

## 12. Test strategy

Unit: parser, DAG cycles, scheduler, policy, state machine, budgets, leases, migrations. Integration: fake CLI JSON streams, crash/timeout/retry, SQLite, HTTP auth/CSRF, workspace escape attempts. Contract: EN/IT docs, agent schemas, config, exit codes. E2E offline with fake model and minimal PRD. Optional manual real-provider smoke tests excluded from hermetic CI. `scripts/check` must explicitly run documentation contracts; optional checks must report skipped, not false green.

## 13. Implementation roadmap

| Epic | Deliverable | Depends on | Acceptance |
|---|---|---|---|
| E0 | Repository baseline fixes, OpenCode rules, contract gates, core policy | — | clean `make check` |
| E1 | JSON contracts/config validation | E0 | invalid inputs rejected |
| E2 | SQLite migrations and event store | E1 | atomic persistence tests |
| E3 | State machine, DAG scheduler, fenced leases | E2 | invariants and fault injection |
| E4 | OpenCode CLI adapter + fake CLI | E1,E3 | timeout/session/event tests |
| E5 | X planner, requirement coverage and plan approval | E4 | versioned valid plan |
| E6 | Y executor, independent gates, diff validation | E5 | no false approvals |
| E7 | R review, X supervision, bounded rework/replan | E6 | typed verdict tests |
| E8 | Policy approvals, budget, pause/resume/recovery | E7 | safe crash and approval tests |
| E9 | Full CLI and reports | E8 | stable help/JSON/exit code |
| E10 | Embedded web UI and authenticated HTTP | E8,E9 | secure accessible flows |
| E11 | Hardening, bilingual docs, packaging, E2E | E10 | release acceptance complete |

Milestones: M1 verified planning (E0–E5); M2 controlled development loop (E6–E8); M3 full CLI+Web (E9–E11).

## 14. Release acceptance checklist

1. Clean-repo init is non-destructive.
2. Test PRD yields valid DAG and complete requirement coverage.
3. Failing Y tests prevent task approval.
4. X `APPROVE` cannot override red gates.
5. Critical R findings block approval under policy.
6. Crash/restart never blindly duplicates side effects.
7. Scope changes, deletion and deployment require explicit approval.
8. Dashboard displays state and approvals; unauthorized API mutations fail.
9. Final report includes evidence and outstanding requirements.
10. Unit/integration/contract/race/security gates pass.

## 15. Risks and open decisions

Mitigations: typed JSON and independent gates for hallucinated success; retry/replan circuit breakers; treat PRD/repo as untrusted input; version-tested OpenCode adapter; journaling and reconciliation for crash safety; cost `unknown` when usage is unavailable; localhost/auth/CSRF for dashboard; explicit shared-core versioning.

Open decisions: SQLite driver (CGO vs pure Go), lightweight embedded UI stack, supported OpenCode versions and event schema, dirty-working-tree policy, binary distribution/checksums/SBOM. These do not block PRD approval but must be resolved before the affected epic.

**Readiness statement:** this is an implementable specification, not a claim that the orchestrator already exists.
