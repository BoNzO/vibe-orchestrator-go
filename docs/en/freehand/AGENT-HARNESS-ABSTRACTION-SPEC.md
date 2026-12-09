# Agent Harness Abstraction — Specification

**Status: PROPOSED — for owner review. Not an ADR. Not an authorization. No code.**
Date: 2026-12-09.

## 0. Justification rule

The mission forbids speculative abstractions. This spec is justified **only**
because there are (or will be) **two concrete implementations**: the existing
OpenCode adapter (`internal/opencode`) and a FreeHand adapter proven by the PoC
in the decision report. If the PoC is not authorized, this spec stays PROPOSED
and nothing is implemented.

## 1. Boundary

```text
Vibe Control Plane (SQLite state machine, admission, budget, verification)
        |  AgentHarness contract (this spec)
   +----+----------------+
OpenCode adapter    FreeHand adapter
        |                 |
   Isolated Execution Plane (Podman rootless, ro stage for X/R, relay-only net)
        |
Trusted Verification Plane (unchanged: manifests, independent oracle)
```

The harness **never** owns a state transition. A harness success is an *input*;
task acceptance remains the verification plane's decision (H04, I95, I100).

## 2. Contract (Go, conceptual)

```go
// Harness is one executable agent engine.
type Harness interface {
    Name() string                       // "opencode", "freehand"
    Capabilities() Capabilities
    Run(ctx context.Context, req RunRequest) (Outcome, error)
}

type RunRequest struct {
    Role      Role          // planner | developer | reviewer | supervisor
    Agent     string        // engine-native agent name, if any
    Model     string        // provider-scoped model id
    Message   string        // prompt; inline or file reference by role policy
    Timeout   time.Duration
    Env       []string      // filtered; ephemeral token via env only
    WorkDir   string        // container path
}

type Capabilities struct {
    Roles            []Role // model-level roles the harness understands
    SessionResume    bool
    StreamingEvents  bool
    UsageReporting   bool   // local meter, never authoritative
    VerifiedKill     bool   // group termination can be observed
    SchemaVersion    int
}

type Outcome struct {
    SessionID           string
    Text                string
    TerminalReason      string   // stop | tool_limit | error | timeout
    ExitClass           ExitClass // ok | usage_limit | start_error | interrupted | failed
    Usage               Usage    // tokens/cost as claimed by the harness
    TerminationVerified bool     // I99: process group gone
}
```

## 3. Event normalisation

Both engines emit JSONL. The contract defines a **normalised event vocabulary**
mapped from each engine; unknown events are ignored (forward compatible):

| Normalised | OpenCode source | FreeHand source |
|---|---|---|
| session | session id in stream | `session` (`schema`, `id`, `resumed`) |
| model_call | step start | `model_call` |
| text / reasoning | text deltas | `text` / `reasoning` |
| tool_start / tool_end | tool parts | `tool_start` / `tool_end` |
| retry | (none) | `retry` / `retry_end` (reason, attempt, wait_s) |
| usage | usage chunk | `result.usage` |
| result | terminal step `stop` | `result` (status, summary, session, usage) |

Rules: only the controller parses; the agent's text is never a transition
(`classifyEvent` precedent in `internal/web/projections.go`). Cost from the
harness is recorded as a *claim* next to the gateway ledger, never replacing it
(RT-T4: one accounting, no double count).

## 4. Identity mapping

| Vibe | Harness |
|---|---|
| run_id / task_id / attempt_id | carried in intent and prompt, not trusted back |
| session id | must be unique per attempt; one live session per intent (OpenCode guard precedent) |
| intent/effect ids | never derived from harness data; logical id is controller-owned (I102) |

## 5. Security requirements (non-negotiable)

1. The harness runs inside the existing execution plane: read-only stage bind for
   X/R, writable only for Y within scope; no host mounts beyond the stage.
2. Provider access only through the Vibe relay; the ephemeral credential is
   passed by env and revoked at the end of the attempt (I46, I88).
3. The harness's own "sandbox" or container recipe is **never** accepted as
   evidence (mission §8).
4. Termination: the launcher verifies the process group is gone (I99); a harness
   exit status alone is not fencing.
5. Retries inside the harness are disabled or bounded by the Vibe policy, and
   every retry counted (RT-04/RT-T4, I98).
6. No harness may write outside its stage; any write is an effect the controller
   observes, not a claim.

## 6. Contract tests (hermetic, shared)

A single suite runs against every adapter with fake executables:

1. session identity: one session, stable id, one-session guard.
2. normalised events: text/reasoning/tool/retry/usage mapping (golden JSONL
   fixtures per engine).
3. exit taxonomy: 0/1/2/130 → `ExitClass` classification table.
4. timeout → verified termination (process group gone), no success claim.
5. malformed/hostile stream: unknown events ignored, malformed lines rejected,
   never a transition.
6. usage is a claim: the gateway ledger wins; a discrepancy is recorded, not
   averaged.
7. credential hygiene: no token in argv, files, or persisted events.

## 7. What this spec deliberately does NOT do

- It does not add a new scheduler, state machine, or parallel execution path.
- It does not grant the harness any authority over admission, approval, or
  completion.
- It does not define capabilities Vibe does not need (ACP, web UI, MCP): those
  are engine features invisible to the contract.
- It does not replace the OpenCode adapter unless a PoC proves parity on X/Y/R.

## 8. Rollout

1. PoC adapter behind a build flag (no production path).
2. Contract suite green on both adapters.
3. Shadow comparison on one fixture (same PRD, same model) — evidence only.
4. Decision report; only then a production switch is even considered, per role
   and per model class.
