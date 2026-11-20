# ADR 0003 — OpenCode CLI adapter and gates

**Status:** accepted · **Date:** 2026-11-19

## Context

Agents run through `opencode run --format json`. Its NDJSON stream, its
permission model and its process tree are outside our control and may
drift between CLI versions.

## Decision

- **Argv only, never a shell.** Subprocesses spawn with explicit argument
  lists, an explicit working directory and a **fail-closed filtered
  environment**: an empty allowlist is rejected, `"*"` is rejected, and a
  nil environment never inherits the parent process.
- **Tolerant parser, strict result.** Malformed lines and unknown event
  types are counted and skipped, but success requires a terminal
  `step_finish("stop")` with zero session errors; an unreadable error
  event fails the run. Partial JSON is never success.
- **Timeouts kill the process group before waiting for the parser** and
  close the read side, so a tool grandchild holding stdout cannot hang
  the run. PID, exit code, timeout/cancel flags, session ID, token usage
  and output hashes are recorded.
- **Version probe:** `ProbeVersion` records the CLI version on every
  attempt for drift detection.
- **Gates run the same way:** argv only, allowlisted verification steps
  (whitespace-split, no shell metacharacters), bounded output with
  redacted evidence tails. Untrusted verification from plan output can
  never execute outside the allowlist.
- **Diff validation against the real worktree:** `git status` paths and
  Git-ignored files are fingerprinted immediately before each agent call.
  This isolates agent edits from earlier work and service-owned prompt
  writes. Every new change must be claimed and expected; edits under
  `.git` or `.vibe` are forbidden, including ignored service state.
- **Hermetic fake CLI** compiled from the repo toolchain covers ok,
  tool, invalid, hang, grandchild-hang, big, nonzero, crash, error and
  write modes. No test calls a real provider.

## Consequences

- OpenCode agent permissions are defense in depth, never an OS sandbox;
  Go-side diff validation, gates and state machines are the enforcement.
- New verification commands extend `DefaultVerificationAllowlist`
  deliberately, never by LLM output. Commands that write files, such as
  `go fmt`, are excluded from the verification allowlist.
