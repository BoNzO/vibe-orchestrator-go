# Vibe Evolution — Mission Control ADE (design revision V2)

**Status: proposal only. No production code is implemented by this document.** V2 is a design revision based on the reference `vibe-mission-control-v2.html` (visual/functional reference, not code to copy) and the layout experience of [stablyai/orca](https://github.com/stablyai/orca). It does not change M1/M2 acceptance criteria, does not become a release blocker, and does not authorize parallel writers.

Related: [ROADMAP](docs/en/grill/ROADMAP.md), [HARDENING-SPEC](docs/en/grill/HARDENING-SPEC.md), [STATUS](docs/en/grill/STATUS.md), ADR 0001–0026, D1–D52. Review artifact: `.lavish/vibe-evolution.html`.

## 1. Design direction and goal

Vibe must read as an **Agent Development Environment**, not an administrative dashboard or a page of widgets:

- Full-screen application with a compact 48px header and a 30px status bar.
- Professional dark theme, semantic colors, thin separators (`--bg:#141618`, `--rail:#191c1f`, `--line:#303438`, `--green:#73d6a5`, `--amber:#e3b879`, `--blue:#8eb8ef`).
- **Three resizable panels**: Project Explorer left, operational workspace center, contextual Inspector right.
- **Compressible technical console** at the bottom of the central workspace.
- Project hierarchy navigation, a read-only task board, a Git candidate view, authoritative evidence, and a chronological timeline.

Non-goals: Electron, React or any mandatory new framework; copying the reference HTML as production code; changing the scheduler for purely visual needs; agent access to the database; an interactive host terminal; altering single-writer; drag-and-drop that changes task state; implicit approvals; replay that executes anything.

## 2. Existing code analysis (verified)

| Foundation | Where | Reuse in V2 |
|---|---|---|
| Append-only event ledger + SSE | `events` (migration 0001, no-update/no-delete triggers), `AppendEvent`/`ListEventsAfter` (`internal/storage/events.go`), `GET /api/v1/runs/{id}/events/stream` (`internal/web/api.go:593`) | Activity, Timeline, live status |
| Agent invocation audit | `run.agent_started` payload `{agent,model}`, `run.agent_finished` `{agent,terminal,duration_ms,input_tokens,output_tokens,cost}` (`internal/orchestrator/activity.go`) | Inspector agent context, no schema change |
| Run/task/attempt state | `runs`, `tasks`, `attempts` (migration 0001) | Tasks board, breadcrumb, status |
| Execution intents/effects/results | migrations 0005–0011, `execution_intents`, `execution_effects`, `execution_results`, `execution_incidents` | Evidence, Timeline, Inspector runtime facts |
| Evidence store + resolver | `internal/recovery/evidence/store.go`, `internal/recovery/resolver` (`Verify`/`VerifyAborted`), `ReadSettlement` | Evidence tab |
| Gateway accounting | migration 0012 `gateway_authorizations`/`gateway_requests` | Inspector budget/writer/quarantine |
| Reviewer + supervisor | `internal/orchestrator/reviewer.go` (`BuildReviewPrompt`, `RunTaskReviews`, read-only enforced) | Reviewer profiles (focus packs) |
| Agent config per role | `AgentsConfig` + `AgentConfig{Name,Model,ReadOnly}` (`internal/contracts/config.go:53-72`), strict `KnownFields(true)` | Model per role already exists; profiles additive |
| Brief | `contracts.PlanTask{ExpectedFiles,AcceptanceCriteria,Verification,...}` | Task detail in Inspector |
| Per-run budget | `budgets` + `CheckRunBudget` | Inspector budget; watchdog input |
| Dashboard shell | `internal/web/static/{index.html,app.js,style.css}`, `loopManager` | Reuse; restructure shell only |

**Gaps:** no unified chronology/diff/evidence read endpoints; no provenance classification (agent claim vs runtime observation vs owner decision vs controller transition); agent→`LoopConfig` wiring duplicated in `internal/cli/commands.go` and `internal/web/api.go`; no owner-level budget.

## 3. Proposed architecture

```
SQLite journal (source of truth) ──read-only──▶ projections ──▶ V2 ADE shell (SSE reuse)
  events, tasks, attempts,                       board.go            header / status bar
  execution_intents/effects/results,             chronology.go       Explorer · Workspace · Inspector
  gateway_*, incidents                           evidence.go         bottom console
                                                 changes.go
Engine Go (authority, unchanged) ──config──▶ reviewer profiles, orchestration presets
                                 ──additive──▶ parking (events), watchdog (read-only)
```

- **Pinned derivations (owner-approved):**
  - **Budget %** = `used attempts / max_attempts` from the `budgets` row (tokens and cost shown as secondary values; unavailable → `non disponibile`).
  - **Needs attention** = runs in `awaiting_human`, `blocked` or `awaiting_plan_approval`, plus runs with an open execution/domain incident.
  - **Project label** = basename of the run workspace (`offline_run_scopes.workspace`, else the configured workspace root); the technical run/agent IDs stay visible on the secondary line.
  - **Writer** = live execution intents for the run (`phase <> 'settled'`), capped at one; **Quarantine** = open `execution_incidents`/`execution_domain_incidents` (the CLI-level continuity registry is not in SQLite and is never inferred by the dashboard).
- **Read-only projections (no new tables):**
  - `GET /api/v1/runs/{id}/board` — run/task/agent context for the Inspector (and navigation summaries).
  - `GET /api/v1/runs/{id}/chronology` — events, effect/result transitions and reviewer records (`reviews`, `task.reviewed`) merged into one read-only timeline. Reviewer findings are rendered as agent/advisory records, never as authoritative evidence.
  - `GET /api/v1/runs/{id}/evidence` — `execution_results` + evidence store manifest/verification (Evidence).
  - `GET /api/v1/runs/{id}/changes` — candidate ref/commit and a bounded diff restricted to the plan's `expected_files` (Changes). No arbitrary file access.
  - Existing `GET /runs/{id}`, `/tasks`, `/events`, `/events/stream`, `/artifact` are reused.
- **Activity provenance without a migration:** classify each event from its type/actor into `agent_claim`, `runtime_observed`, `owner_decision`, `controller_transition`. The UI separates them visually; agent claims are labelled advisory and never shown as evidence or approval.
- **Shell (UI-only):** header (brand, environment, mobile toggles), three resizable panels (drag dividers, clamped, hidden on narrow screens), workspace with tabs, compressible console, status bar (writer, quarantine, budget, SSE state, historical indicator). Same vanilla HTML/CSS/JS, same hash routing, same SSE, loopback only. The review artifact's “Design notes” drawer and demo labels are not product features.
- **No scheduler changes** for graphics. The console is display-only; there is no host terminal. Actions that mutate state (start/pause/approve) remain the existing authorized endpoints and are not implied by any view.

## 4. Navigation

Left Project Explorer, hierarchy **Project → Run → Agent session**:

- Workspace: **Overview**, **Needs attention** (runs awaiting owner/verification).
- Projects: `vibe-orchestrator-go` → runs (readable name + status + role) → agent sessions.
- Environment: local rootless Podman, SQLite journal.
- Readable names dominate; technical IDs (`run_7f3a`, task/agent IDs) stay visible on the secondary line or tooltip, never as the primary label.
- Search filters runs/agents by name, ID and role.

## 5. Central workspace (tabs)

| Tab | Purpose | Source |
|---|---|---|
| **Activity** (default) | Communications and activity, with provenance: agent claim (advisory), runtime observation, owner decision, controller transition. | events + SSE |
| **Tasks** | Kanban **read-only**; cards show a small agent/model icon (role initial + model tooltip) and use a state color edge instead of text badges. Real task states: Parked (`blocked`/`awaiting_human`), Ready, Running, Verifying, Approved (`approved`), Skipped. Click selects the task in the Inspector; no drag changes state. | report/tasks |
| **Changes** | Git candidate: commit/ref, expected files, bounded diff, verification state. | new `/changes` |
| **Evidence** | Authoritative proofs: checkpoint, candidate, settlement receipt, preservation manifest, verification result. Missing fields show “non disponibile”. | new `/evidence` |
| **Timeline** | Chronological event list; “Inspect” opens a read-only historical detail and enters a historical banner; “Torna alla vista corrente” exits. | new `/chronology` |

Activity must never present an agent message as authoritative. The Inspector and Evidence are the places where trusted facts live.

## 6. Inspector

Contextual to the selected run, task or agent; it avoids repeating what the center already shows:

- Run: status, phase, writer, quarantine, budget, last transition — from the journal/gateway; unknown values are `non disponibile`. The SSE state lives only in the status bar (no duplication in the Inspector).
- Task: brief (scope `ExpectedFiles`, criteria, verification), acceptance state (never implied).
- Agent: role, model, state, authority (advisory).
- Evidence links and incident state (none/unknown explicitly).

No coupon controls or inactive buttons: every control shown has a real function (switch tab, open read-only detail, return to live). Approvals, if present later, must use the existing authorized endpoints and never be implied by the UI.

## 7. Bottom console and status bar

- **Console (bottom, compressible):** runtime/technical log with timestamps and source (`controller`, `agent`, `runtime`), demo-labelled until a real SSE stream is connected. `aria-expanded` and a focusable toggle.
- **Status bar:** local environment, writer `n / 1`, quarantine, budget, SSE connection state, and a visible **historical** indicator when replay mode is active.

## 8. Data model and additive changes

No SQLite migration is required: all views project the journal. Additive, read-only API and UI helpers:

1. `internal/web/board.go`, `chronology.go`, `evidence.go`, `changes.go` — read-only projections.
2. Provenance classifier (event type/actor → four classes) in the web read model.
3. New read-only routes in `internal/web/api.go`; reuse `handleStream`.
4. Three-column shell, tabs, Inspector, console and status bar in `index.html`/`app.js`/`style.css`; resizable/collapsible panels; persisted widths (localStorage, UI-only).
5. Reviewer profile focus packs and orchestration presets (config, §10).
6. Optional shared `LoopConfig` builder to remove CLI/web drift.

Changes diff is bounded to the plan `expected_files`; no path traversal, no arbitrary read. Evidence endpoint only exposes verified artifacts/manifest metadata. Chronology never mutates or replays.

## 9. Value / complexity / risk

| # | Feature | Value | Complexity | Risk | Verdict |
|---|---|---|---|---|---|
| 1 | ADE shell (3 panels, header, status bar) | High | Low–Medium (UI) | Low | Post-M2 |
| 2 | Project Explorer hierarchy | High | Low (read) | Low | Post-M2 |
| 3 | Activity with provenance | High | Low–Medium | Low | Post-M2 |
| 4 | Tasks read-only Kanban | High | Low | Low | Post-M2 |
| 5 | Changes (candidate diff) | High | Medium (endpoint) | Low–Medium (path safety) | M3 |
| 6 | Evidence view | High | Low–Medium | Low | M2/M3 |
| 7 | Timeline + historical inspection | High | Medium | Low | M3 |
| 8 | Contextual Inspector | High | Low | Low | Post-M2 |
| 9 | Reviewer profiles | High | Low (config) | Low | v1 |
| 10 | Orchestration presets | Medium–High | Medium | Medium | Std/Deep v1; Milestone M4; Parallel v2 |
| 11 | Parking + watchdog | High | Medium | Medium (never resolve) | M4 |
| 12 | Accessibility/SSE/reconnect hardening | High | Low–Medium | Low | Cross-cutting |

## 10. Reviewer profiles (unchanged decision)

One reviewer role R with declarative focus packs selected by the trusted controller from config — never by an agent. R remains read-only; the verdict policy and supervisor are unchanged. Config lives in `AgentsConfig` (additive, validated, unknown pack → fail-closed). Per-task selection is deferred (Plan schema v2).

```yaml
agents:
  reviewer:
    enabled: true
    name: reviewer
    model: opencode-go/deepseek-v4.1-flash
    read_only: true
    default_profile: quality
    profiles:
      - name: quality
        focus: [regressions, tests, error-handling]
      - name: security
        focus: [injection, secrets, path-traversal, authz]
```

## 11. Files affected (proposed, not implemented)

New: `internal/web/{board.go,chronology.go,evidence.go,changes.go}`, `internal/orchestrator/watchdog.go` (M4), `internal/orchestrator/briefs.go` (optional), `internal/orchestrator/agentconfig.go` (shared LoopConfig builder).
Modified: `internal/contracts/config.go` (profiles, orchestration mode; strict validation preserved), `internal/orchestrator/reviewer.go` (focus injection), `internal/orchestrator/loop.go` (presets; watchdog hook), `internal/web/api.go` (read-only routes), `internal/web/static/{index.html,app.js,style.css}` (V2 shell), docs.

Not touched: SQLite schema, OpenCode, Trusted Gateway, isolation, admission, quarantine, single-writer.

## 12. ADR compatibility

| ADR | Impact |
|---|---|
| 0001 orchestrator authority | Preserved: UI reads; all transitions stay in the controller |
| 0002 SQLite source of truth | Preserved: projections read the journal; no second store |
| 0003 adapter and gates | Preserved: same adapter; profiles change prompt focus only |
| 0004 review/rework/replan | Preserved: verdict policy unchanged |
| 0007 web dashboard | Extended; loopback only |
| 0013 plan gating | Preserved: briefs reuse `PlanTask`; no plan schema change |
| 0016 attempt budget | Preserved: watchdog reads, never raises |
| 0017 dashboard run control | Preserved: start/pause/resume unchanged |
| 0021 execution isolation | Preserved: no new service, no host fallback |
| 0023 owner budget | Watchdog respects; owner ceilings remain M4 |
| 0026 remote fencing | Preserved: replay/console/timeline are read-only; no resolution |

D1–D52 unchanged.

## 13. Acceptance and test plan

Acceptance:

- Usable on desktop, laptop and narrow screens; side panels hide/resize; console compresses.
- Every tab has a functional purpose; no inactive buttons or misleading controls.
- Accessibility: visible focus, keyboard tabs (arrows/Home/End), tree selection, Escape closes modal/drawer, skip link, `aria-live` for activity/console.
- Safe rendering: all agent output escaped (`textContent`/escape helper), never raw HTML.
- SSE reconnection with fallback polling; live vs historical is explicit.
- Replay is read-only; no state change from Tasks drag (there is none), no implicit approval.

Tests:

- Hermetic projection tests for board/chronology/evidence/changes with fixture journals; provenance classification; missing values → `non disponibile`.
- Web `httptest` for the new GET routes, auth posture, bounded diff/path safety, SSE unaffected.
- UI tests for keyboard navigation, tab semantics, escaped rendering, historical mode, resizable/collapsible panels, SSE reconnect.
- Reviewer profile prompt tests; orchestration preset mapping; watchdog (fake clock) never approves/resolves.
- M1/M2 regressions + `make check`; coverage floor 79.

## 14. Roadmap

| Horizon | Work |
|---|---|
| Post-M2 (non-blocking) | V2 ADE shell, Project Explorer, Activity provenance, Tasks read-only, Inspector, console/status bar |
| M3 | Changes and Evidence tied to protected verification; Timeline historical inspection |
| M4 | Standard/Deep presets, parking, deterministic watchdog, owner ceilings |
| v2 (separate authorization) | Parallel Audit/parallel candidates, cross-run board, per-task profiles |

None is a release blocker.

### Implementation status (2026-12-01, M2 bounded-verified — NOT accepted)

M2 is **not** accepted and must not be described as closed. The real-provider path is
verified for one bounded run, but the release remains **NO-GO for unrestricted
traffic**: the full hostile worker/product ingress matrix and ADR 0026 remote runtime
fencing are **NOT DEMONSTRATED**, three historical real journals remain contained as
`unresolved`, and general agentic CLI/Web entries stay fail-closed. The V2 shell is a
read-only baseline, not an M2 acceptance argument.

Read-only backend foundation landed and gate green (`make check`):

- `GET /api/v1/runs/{id}/board` — project/status, writer `active/max` (max 1),
  run/domain quarantine counts, attention reasons, budget `used/max/percent`
  (`used attempts / max_attempts`), task lanes with derived agent/model,
  agents `x/y/r`, last event with provenance.
- `GET /api/v1/runs/{id}/chronology` — merged events, reviewer records and
  execution effects/results, each with provenance, newest first, capped.
- `GET /api/v1/runs/{id}/evidence` — checkpoint, candidate, settlement,
  observed effects, open incidents; the evidence-store manifest is reported
  unavailable (not mounted in the dashboard process), never guessed.
- Storage helpers: `ExecutionIntentsForRun`, `AttemptsForRun`, `LastEvent`,
  `OpenDomainIncidentCount` (all read-only).

V2 shell landed at `/v2` (embedded `static/v2.html`, `v2.css`, `v2.js`):
resizable Explorer/workspace/Inspector grid, tabs Activity / Tasks /
Evidence / Changes / Timeline, provenance chips, live refresh via SSE,
collapsible console and status bar. Activity merges the server-classified
chronology; Tasks is the read-only lane board; Evidence shows controller
proofs and reports the manifest/unavailable reasons honestly; Changes is an
explicit M3 empty state. No scheduler, agent-DB, host terminal, approval
flow or write path was added. Still to build: the bounded candidate diff
(M3) and the remaining Timeline filters.

## 15. Owner decisions (recorded 2026-12-01, V2)

1. Reviewer profiles in `AgentsConfig` (additive, validated).
2. Reviewer profile selection run/config-level in v1; per-task deferred.
3. `orchestration_mode` config-level; no per-run persistence.
4. Parallel Audit v2 with separate authorization; single writer in v1.
5. Board endpoint one `/board` payload; large artifacts reuse existing endpoints.
6. Dashboard is the **V2 ADE shell**: full-screen, three resizable panels, Project Explorer hierarchy, workspace tabs, Inspector right, compressible console bottom, compact status bar; vanilla HTML/CSS/JS, no Electron/React.
7. Activity provenance is explicit (agent claim / runtime observed / owner decision / controller transition); agent claims are advisory.
8. No drag-and-drop changes task state; no implicit approval; replay read-only.
9. The earlier 80% budget warning chip is **superseded** by the plain budget percentage in the V2 status bar/Inspector.

## 16. What will NOT be built

- Electron/React or a mandatory new frontend framework; a copy of the reference HTML as production.
- Agent access to the database; an interactive host terminal; changes to single-writer.
- Drag-and-drop that alters task state; implicit approvals.
- Replay that executes, replays or resolves anything.
- A second scheduler or distributed service.
