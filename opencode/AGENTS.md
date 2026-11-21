# Shared OpenCode conventions

Agent-facing instructions live in the repo root (`AGENTS.md`, English,
canonical) and `AGENTS.it.md` (Italian translation). This directory holds
the machine-readable pieces.

Conventions:

- Prompts and rule files are in English; user-facing prose may be bilingual.
- Prefer project-local `.opencode/` over global `~/.config/opencode/` so the
  repo works the same on every machine.
- MCP servers are opt-in per project: add them here only with a documented
  reason, least privilege, and no secrets in the file (use env vars or
  `~/.config/opencode/.secrets/` patterns, never values).
- Model/provider choices stay out of the repo (personal, in global config).

Quality rules live in `opencode/rules/quality.md` (loaded as an
instruction): mandatory gate, red-before-fix, invariants pinned by tests,
coverage ratchet, accepted risks. Read them before changing behaviour.
