# ADR 0006 — Full CLI and hermetic end-to-end runs

**Status:** accepted · **Date:** 2026-11-20

## Context

E0–E8 built libraries without a user-facing entrypoint: no command
could init a workspace, drive a run, decide an approval or render a
report. E9 closes that gap with a stdlib-only CLI and hermetic
end-to-end coverage using the fake OpenCode CLI.

## Decision

- **One binary, explicit subcommands, stable exits.** `vibe` dispatches
  init/doctor/plan/run/status/tasks/logs/pause/resume/recover/retry/
  approve/reject/skip/report. Exit 0 success, 1 error, 2 human decision pending
  (plan approval, replan review, paused or awaiting run). Scripts can
  branch on the code instead of parsing prose.
- **Init never overwrites; schemas ship embedded.** `init` refuses an
  initialized workspace and writes `.vibe/.gitignore` so run artifacts
  never leak into the gate-checked worktree diff. Agent schemas come
  from the embedded contracts and are materialized under `.vibe/`,
  so prompts always point at the validated version. Existing generated
  schema files are refreshed when their content differs from the embedded
  contracts.
- **The loop lives in the orchestrator, the CLI only wires config.**
  `Loop` composes StartRun, the wall-time gate, attempts, reviews, rework,
  replan and completion; the CLI maps config to `LoopConfig` and the
  result to an exit code. Attempt and replan limits apply at the entry
  points for those operations, so exhausting replans does not stop the
  current plan. Ready tasks remain schedulable after interruption.
  Reports render from persisted rows only.
- **Recovery and scope decisions are explicit.** `recover` reconciles
  uncertain attempts only after the previous engine has stopped;
  `retry` records the operator's choice for an unknown attempt before
  `resume`. An approved skip changes the task in the same transaction
  as its decision. Run IDs and artifact directories cannot escape
  `.vibe/runs` through path segments or symlinks.
- **E2E hermetic via prompt dispatch.** The fake CLI answers plan,
  task and review prompts from the prompt filename, so one binary
  plays every role of a full run with test-controlled documents.

## Consequences

- E9 loop: init → doctor → plan → approve → run → report, covered
  by hermetic tests including reject, skip, pause/resume, recovery and replan.
- `serve` stays E10: the CLI prints no dashboard and opens no ports.
