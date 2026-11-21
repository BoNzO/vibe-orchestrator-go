# Debugging runbook

1. **Reproduce.** Write the smallest failing case first. If it cannot be
   reproduced on demand, it is not understood yet.
2. **Isolate.** Narrow the blast radius: one test, one module, one flag.
   `go test -run <Name> ./...` for focused runs.
3. **Observe.** Run with logs: `./scripts/logs` for app logs,
   `go test -v` for full tracebacks. Correlate by timestamp.
4. **Hypothesize in the open.** State the suspected cause before changing
   code. If the first fix attempt fails, say so and form a new hypothesis.
5. **Minimal fix + regression test.** The test that reproduces the bug
   ships in the same commit as the fix.
6. **Bisect when stuck.** `git bisect` for regressions; `git stash` is
   forbidden as a diagnostic (it hides state).
7. **Escalate with evidence.** When asking for help (human or agent),
   attach: command run, full error text, what was already tried.

## Tooling

- `make doctor` — toolchain, hooks, env, placeholders, and the OpenCode CLI version (older than `1.18.0` is rejected: unknown protocol).
- `make logs` — local logs, secrets redacted.
- `scripts/support-bundle [dir]` — versions, git state, recent logs,
  redacted, ready to paste.
- `make bench` — wall-clock baseline of the suite; compare before/after
  suspicious slowdowns.
- UI/timing flakes: never `sleep` a fixed time; wait on an observable
  condition with a deadline (see `tests/` helpers).

## Postmortem

After a real bug or a painful session, propose one generalizable lesson
for approval (`opencode/rules/lezioni.md`). Cap the list; merge stable
lessons into the prime directives and remove them.
