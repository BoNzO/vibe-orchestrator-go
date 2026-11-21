# Real-agent smoke test (manual, one run)

The hermetic suite uses a fake OpenCode CLI that ignores prompts: it
proves the orchestration logic, not the prompt → schema → agent → output
contract. That contract can only be verified against the real CLI. Run
this before a release and after any change to prompts, schemas, agent
configs or the OpenCode adapter.

## Prerequisites

- Go toolchain matching CI (`go version`).
- OpenCode installed and authenticated (`opencode --version` works).
- A cheap model configured for all three roles in `vibe.yaml`:
  `agents.architect.model`, `agents.developer.model`,
  `agents.reviewer.model`.
- A throwaway git repository with a green `./scripts/check` (the
  mandatory gate must pass on the untouched baseline).

## Procedure

1. `cd` into the throwaway repo and run `vibe init`, then edit
   `vibe.yaml` with the real executable and models.
2. Write a one-requirement PRD (`prd.md`):

   ```markdown
   | FR-01 | P0 | Add a file greeting.txt containing one line "hello" | greeting.txt exists with one line |
   ```

3. `vibe doctor` → every check must be OK.
4. `vibe plan --prd prd.md --run smoke-1 --json`
   - Expect `plan_version: 1`, one task, one approval id.
   - If the plan is rejected, the agent did not respect the schema:
     inspect `vibe logs --run smoke-1`.
5. `vibe approve --approval <id>` then `vibe run --run smoke-1`.
   - Expect exit `0`, `completed: true`, and `greeting.txt` in the repo.
6. `vibe report --run smoke-1` → the requirement must be covered, the
   gate green, and the verdict `approve`.
7. `git status` → the only change is `greeting.txt`; no `.vibe`
   artifacts, no state database inside the worktree.
8. Sanity-check the schemas were read by the agent: `vibe logs` must
   show a session id, and the run dir must contain the prompt files
   under `.vibe/runs/smoke-1/prompts/`.

## Failure triage

| Symptom | Likely cause |
|---|---|
| `result rejected` / `plan rejected` | Agent output did not match the schema (prompt or model issue). Check the prompt file and the model's JSON. |
| `agent run has no terminal step` | OpenCode exited without a terminal `step_finish("stop")`. |
| `diff rejected: unexpected=[...]` | The agent touched files outside `expected_files`. |
| `no worktree changes for expected files` | The agent claimed success without changing anything. |
| `no session id captured` | CLI version drift; check `opencode --version` against the adapter's parser. |

Record the outcome (date, CLI version, model, result) next to the
release notes. This is the only check that cannot be automated hermetically.

## Automated live tier (mock provider, no model needed)

Proven against opencode v1.18.34 (see ADR-0015): a local
OpenAI-compatible mock drives the **real** CLI end to end, no model or
API key required.

1. Start a mock server on `127.0.0.1:<port>` implementing `POST
   /v1/chat/completions` as **streaming SSE** (`Content-Type:
   text/event-stream`, `data: {...}\n\n` chunks, terminal `data:
   [DONE]`). Non-streaming replies make the agent loop with
   `step_finish` reason `"unknown"`.
2. Point opencode at it with an isolated HOME and project dir:
   `opencode.json` → `"provider": {"<name>": {"npm":
   "@ai-sdk/openai-compatible", "options": {"baseURL":
   "http://127.0.0.1:<port>/v1"}, "models": {...}}}`, auth via
   `<NAME>_API_KEY` (any dummy value is accepted).
3. Run `opencode run --model <name>/<model> "<prompt>" --format json`
   (add `--auto` where a tool call would ask for confirmation).
4. Assert on the event stream: a `text` event, a final `step_finish`
   with `reason: "stop"`, a captured `sessionID`, and any
   tool-call side effects the scripted brain ordered (e.g. a marker
   file created in the workdir by the agent itself).
5. For tool-call scripts, answer the first turn with a `tool_calls`
   delta (`choices[0].delta.tool_calls`) plus a final chunk with
   `finish_reason: "tool_calls"`; on the follow-up turn (which carries
   `role: "tool"` messages) answer with the final text and
   `finish_reason: "stop"`.

This tier is deterministic (scripted brain, hermetic HOME + workdir)
and belongs in CI as a non-blocking job plus a blocking release gate.
It is implemented once, in `tests/live`, and run with `make check-live`
(needs the `opencode` binary; `VIBE_LIVE=1` is set for you).
