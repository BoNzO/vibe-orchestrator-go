# FreeHand — Technical Assessment

**Status: PROPOSED — for owner review. Not an ADR. Not an authorization.**
Date: 2026-12-09. Author: agent assessment for the owner.

## 0. Revision analysed

- Repository: `github.com/microsoft/FreeHand`, branch `main`,
  **commit `5b1136d2f0372bd68d44023bda549e4a83017723` (2026-12-09)**.
  Cloned shallow, read-only, outside this repository; **no dependency added**.
- Paper: arXiv:2612.02442v1, "Freehand: The The Bitter Lesson Comes to Agent
  Harnesses" (submitted 2026-12-01), 31 pages.
- Code size: ~16.3k lines of Python under `src/freehand/` (`wc -l`).
- Licence: MIT. Packaging: PyPI `freehand-ai`, Python ≥3.10 via uv.
  Project self-describes as **alpha** (README), 160 commits, 8.8k stars.

## 1. Evidence classification

The mission requires separating five levels. Throughout, claims carry one of:
**[D]** documented only, **[C]** confirmed in the cloned code, **[X]** verified
experimentally by us (none yet in this mission), **[H]** hypothesised, **[M]**
missing.

| Capability | Level | Reference |
|---|---|---|
| One `bash` tool, no preset tool suite | D+C | `docs/usage.md`, `src/freehand/tools*` |
| ~200-word runtime prompt | C | `src/freehand/prompt.md` = 202 words |
| Model-managed context (agent edits its transcript) | D+C | `/context`, `context_edit` events `control.py` |
| Meter: context, tokens, cost, time per turn | D+C | `PRICING` in `runtime/agent.py`, `result.usage` |
| Headless mode with JSONL | C | `cli.py`; `--json` emits one object per line |
| Versioned event schema | C | `{"type":"session","schema":JSON_SCHEMA,...}` `ui.py:3258` |
| Exit status taxonomy 0/1/2/130 | D+C | README §Headless; `cli.py:452,580,586,618,690,857…` return 2 for start failures |
| Sessions, resume, fork | D+C | `-c`, `--resume`, `/fork`; `~/.freehand/sessions/` |
| Undo via per-folder git snapshots | D+C | `docs/usage.md` §Undo |
| Internal model-call retries, observable | C | `retry` / `retry_end` events `control.py:430,467`; `anthropic_client(max_retries=0)` default |
| Provider: OpenAI Responses (default), Anthropic Messages, OpenAI-compatible Chat Completions, gateways | C | `runtime/providers.py`; `api_base + "/chat/completions"` at `providers.py:960` |
| ACP v1 over stdio | D | `freehand acp`, `docs/acp.md` |
| MCP servers reached *through bash* commands | D+C | no tool surface change; `freehand mcp …` |
| **No sandbox; runs with user permissions** | D+C | README §Security, `docs/security.md` |
| Hooks (`pre_bash` can block a command) | C | `hooks.py:6,11,25` |
| Environment filtering (`*KEY*/*SECRET*/*TOKEN*`) | D+C | `shell_environment_policy`, `docs/config.md` |
| Container recipe (network still reachable) | D | `docs/container.md` |
| Token/cost accounting authoritative for a third party | M | cost is a local meter, not an external ledger |
| Effect ledger, fencing, state machine, PRD planning | M | out of scope by design |
| Attestable transcript (non-repudiable) | M | the transcript is editable by the agent |

## 2. Architecture (as read)

- A single loop: model call → tool call (`bash`) → observe → repeat. No
  planner, scheduler, task DAG, or durable workflow state outside the session.
- Context is a first-class, model-editable object; compaction is optional and
  off by default (threshold compaction adapted from `pi`).
- Providers are pluggable behind one client interface; the OpenAI-compatible
  Chat Completions provider takes `--api-base` and `--api-key-env`, i.e. it
  speaks exactly the shape Vibe's provider relay already serves
  (`/v1/chat/completions`, `internal/gateway/relay.go`).
- State lives under `~/.freehand/` (auth 0600, config, sessions, snapshots,
  models cache). In a container, `FREEHAND_HOME` is a volume.

## 3. What FreeHand is, and is not

**It is** an agent harness: model interaction, command execution, file editing,
context management, session persistence, local resource metering.

**It is not** an orchestrator or governance layer. It has no: PRD planning,
dependency scheduling, durable intent/effect ledger, runtime authority, fencing,
recovery, trusted verification, external budget enforcement, delivery manifest,
or owner acceptance. Those are Vibe's (compare `docs/en/INVARIANTS.md` I1–I102,
ADR 0026/0027, M2 report §21–§22, ADR 0040–0044).

The layer hypothesis in the mission is therefore **confirmed** by both
repositories: FreeHand sits below the orchestration boundary.

## 4. Critical reading of the paper's claims

- Benchmarks are single-task agentic suites (Terminal-Bench 4/Science, Agents'
  Last Exam, OSWorld 2.1, AutomationBench). They measure task score, cost per
  task and normalized time — **not** owner-accepted requirements over a
  multi-task PRD, which is Vibe's M5 criterion.
- The "harness vs orchestration" value is **confounded** by construction: the
  paper compares harnesses directly. It says nothing about running a harness
  under an orchestration and verification layer; the 4-arm design in the
  benchmark spec exists to separate these.
- "Better with frontier, worse with weaker models" is reported honestly and is
  the most decision-relevant finding: any Vibe adoption must be
  model-conditional (role-based model/harness selection already expressible in
  `internal/phaseb` config).
- Alpha status and rapid interface churn: the versioned `schema` field is the
  mitigation; new events/fields are additive by design.

## 5. Security comparison (mission §8)

FreeHand's own security model is **insufficient by Vibe's standards** and is
explicitly not used as evidence:

- No sandbox: commands run with user permissions; container/VM is the user's
  duty and *the container still reaches the network* (`docs/container.md`).
- The transcript is agent-editable: never probative (Vibe already treats agent
  claims as non-authoritative; I101, OB-T1).
- Hooks and env filtering are useful defence-in-depth, not fencing.

In Vibe the isolation boundary is the **execution plane**, not the harness:
Podman rootless, read-only stage for X/R, internal network + relay for provider
egress, effect ledger, quiesce/fencing (`internal/phaseb`, `runtimeauthority`,
I88/I93/I94/I97/I99). A FreeHand process would run *inside* that boundary, so
its lack of sandbox is neutralised **only if** the launcher keeps the same
mount/network/env policy. This must be proven by the PoC, not assumed.

## 6. Compatibility with Vibe (fact-based)

| Area | Vibe today | FreeHand | Verdict |
|---|---|---|---|
| Agent invocation | `internal/opencode/runner.go` argv `--pure run --format json --agent … --model …` | `freehand -p TASK --json` + provider flags | **Compatible shape**; argv adapter needed |
| Event stream | OpenCode JSONL parsed by `internal/opencode/parser.go` | JSONL `schema:1` with named events | **Normalisable**; event mapping table needed |
| Session identity | OpenCode `sessionID` parsed, one-session guard | `session` event with stable id, resume by id | **Compatible** |
| Exit/termination | exit code + `TerminationVerified` (I99) | 0/1/2/130; process group handling | **Compatible**; Vibe's verified kill stays authoritative |
| Provider path | Vibe relay `/v1/chat/completions` + ephemeral grant | `--provider openai-chat --api-base <relay> --api-key-env <VAR>` | **Promising**; prove in PoC |
| Usage/cost | gateway ledger authoritative (`GatewayUsage`) | local meter in `result.usage` | **Not authoritative**; must reconcile, no double counting |
| Retries | none in Vibe; RT-T4 forbids hidden multiplication | internal retries, observable via `retry` events | **Must be capped/counted** by policy |
| Agent roles X/Y/R | `--agent build` / `--agent plan` (OpenCode semantics) | no role concept | **Lost** unless prompt/policy carries it |
| Read-only X/R | read-only bind + agent `plan` + edit-deny | no read-only agent mode | **Enforced by Vibe's mounts**, not by harness |

Conclusion: coupling with OpenCode is **moderate and localised** in
`internal/opencode` plus the two launchers; there is **no existing harness
abstraction**, only a concrete adapter. An abstraction is justified *if and only
if* a second implementation is actually built (see the abstraction spec).

## 7. Overlap with the adopted reliability inputs (ADR 0040)

The four archived inputs (`docs/en/roadmap-inputs/`) already cover retry
classification (I98), draining/verified stop (I99), delivery (I100),
observability dictionary and failure matrix. FreeHand touches only two of them:

- **RT-04/RT-T4**: its internal retries must be inside Vibe's budget/accounting
  (no duplicate accounting; no retry storms).
- **OB-10/OB-11**: its meter is a *claim*; Vibe's gateway stays the ledger.

No new requirement is needed; the existing invariants already bound the risk.

## 8. Bottom line

FreeHand is a credible, well-executed harness from a strong team, with a real
thesis (less prescription, better frontier results) and an interface that is
unusually easy to normalise (JSONL schema, exit taxonomy, OpenAI-compatible
chat). It is **not** a competitor of Vibe and **not** a drop-in OpenCode
replacement today (alpha, no sessions roles, no sandbox, no verification). Its
main value to Vibe is twofold: (a) a **second harness** that makes a harness
contract worth defining; (b) **design pressure** on Vibe's prompt prescriptiveness
and on trusting the model's own context management.
