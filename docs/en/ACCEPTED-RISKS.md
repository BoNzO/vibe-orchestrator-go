# Accepted risks (v1)

These are **deliberate** tradeoffs, reviewed and accepted. They are not
bugs. A finding that lands here is closed by pointing at this list; a
finding that is not on the list is a bug candidate and must name a
broken invariant.

| Risk | Why it is accepted | Revisit when |
|---|---|---|
| Wall-time budget starts at run creation, so a plan approval taking longer than `max_wall_time` blocks the run. | The budget bounds the whole run lifetime; blocking is visible and recoverable (`replan`/new run). | Users routinely approve plans slowly; then start the clock at first `run`. |
| The reviewer reads the whole repository as context, while findings are scoped to the task's files. | The workspace is the source of truth and surrounding code is legitimate context; the prompt forbids reporting on paths outside the task. | The model still reports out-of-scope paths and causes rework rounds. |
| Redaction is best-effort on free text (regex + reflection). Unlabelled high-entropy secrets in agent output are not detected. | Perfect secret detection in arbitrary text is unsolved; labelled keys, bearer tokens and common credential shapes are covered. | A real leak path is found. |
| `--json` is honoured by read commands, not by `retry/recover/skip/pause/resume/hold`. | Those commands print one actionable human line and a stable exit code. | Scripts need machine output from them. |
| A legacy `.vibe/state.db` keeps being used (with a warning) instead of being migrated automatically. | Automatic migration of user state is riskier than a loud warning. | A v2 release can offer an explicit `vibe migrate`. |
| Git-ignored build outputs (`dist`, `build`, `out`, `coverage`) are fingerprinted, so a gate that writes there fails the attempt. | Build outputs can be deliverables; dependency caches (`node_modules`, `target`, `vendor`) are the only ones excluded. | A common gate writes large ignored outputs. |
| One-shot `retry --force` grants exactly one extra attempt and can exhaust the run-level cap for other tasks. | Explicit human override with audit; the alternative (silently raising caps) hides budget drift. | Operators need bulk overrides. |
| The wire contract with the real OpenCode CLI is pinned by `make check-live` (needs the binary and network for the provider package), not by `make check`, so it is a release gate, not a per-commit gate. | Hermetic per-commit runs must not depend on a downloaded binary or npm; the mock-provider harness (ADR-0015) still drives the real CLI end to end with a scripted brain. | The CLI becomes installable hermetically (vendored binary) or breaks in production between releases. |
| Windows execution is not a release target: the Windows CI job builds, vets, compiles all tests and runs the file-identity/continuity tests, but does not run the full POSIX-dependent behavioral gate (ADR 0028). | The full pinned gate and E2E run on Linux; Windows-specific identity and lock behavior has targeted tests. Cross-platform compilation does not establish supported execution. | Windows becomes a supported execution target; then port and run the complete behavioral and security gate there. |

| Run-scoped files (PRD snapshot, prompts, the engine lock) live under `.vibe/runs` in the worktree instead of next to the state DB. | The run dir is created beside the work it describes; I10 plus the snapshot exclusions keep run files out of gate diffs, and `init` git-ignores `.vibe`. | Run files leak into a gate diff or an agent reads another run's prompts. |
| Malformed JSONL lines in agent output are counted (`Result.MalformedLines`) and skipped, never fatal: a `stop` verdict with malformed lines still succeeds. | Failing on any malformed line would let CLI version skew break runs; unknown event kinds are ignored for the same forward-compatibility reason. | Malformed lines are found to hide verdict-relevant content; then surface the count in the run report. |
| PRD conversion fidelity is not machine-verified: a converted PRD can drop or reshape a requirement. | The ID rule proves the document is planable, not faithful; the operator reviews the converted PRD before planning. | Conversion fidelity causes a bad plan; then require an explicit approval of the conversion. |
| A rework that changes nothing is accepted when the expected files already exist in the worktree. | Attempts are diffed per attempt, so work done by a previous attempt looks like a no-op; rejecting it would strand reworks of already-correct files. The gate and the reviewer still judge the content. | The no-op path is found to let idle agents pass work they never did; then require a per-task baseline. |
## Freeze

v1 is feature-complete. Until the invariants in
[INVARIANTS.md](INVARIANTS.md) stay green across a full release cycle,
no new features land: only fixes that restore an invariant, with a
regression test.

| R-REAL | Real-provider evidence is deferred to M3 (ADR 0038): isolation and budgets are attested against the synthetic provider only. |
| R-MATRIX | H.2–H.5 live hardening matrices are deferred to M3 (ADR 0039); hermetic coverage remains and no invariant is weakened. |
