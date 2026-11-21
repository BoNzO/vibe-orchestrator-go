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
