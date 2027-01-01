# ADR 0046 — Parentheses and brackets in portable baseline paths

Status: accepted (2026-12-15) — implementation with I138

## Context

The M5 P1 baseline contains real documentation route paths such as `docs/app/(home)/page.tsx` and `docs/app/docs/[[...slug]]/page.tsx`. The workspace portable ASCII subset rejected `(` `)` `[` `]`, blocking baseline export and candidate import for an otherwise safe repository.

## Decision

- Add `(`, `)`, `[` and `]` to the portable ASCII path component subset. Existing checks for traversal, `.git`/metadata aliases, reserved device names, trailing dot/space, leading space, non-ASCII, backslash, colon and case collisions remain unchanged.
- The characters are ordinary on supported POSIX and Windows filesystems and are passed as exact path arguments, never shell-expanded.

## Tests and invariant

- `TestCandidateAllowsParenthesizedAndBracketedPaths` (I138).

## Consequences

- Baseline export, candidate import and symlink-target validation accept these paths consistently.
- Shell metacharacter handling is unchanged: candidate paths are never interpreted by a shell.
