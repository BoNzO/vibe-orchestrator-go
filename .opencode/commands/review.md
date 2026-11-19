---
description: Review the current diff for bugs, regressions and missing tests (read-only).
subtask: false
---

Review the uncommitted changes (`git diff` plus staged `git diff --cached`).
Delegate the deep review to the `code-reviewer` agent, then summarize: the
concrete issues found (or an explicit all-clear), the files touched, and
whether `make check` passes. Do not modify anything. Answer in English
unless the user asked for another language.
