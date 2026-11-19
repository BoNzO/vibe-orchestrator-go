# Core

This repo is one of the `vibe-boilerplate-*` siblings. Everything outside
the language profile is the shared **core** and must stay aligned:

- `AGENTS.md`, `AGENTS.it.md`, `opencode/`, `.opencode/`
- `Makefile`, `scripts/`, `.githooks/`
- `docs/` structure and rule IDs (`G1`–`G12`)
- `.github/` workflows (adapted per language)
- `tests/` contract tests (adapted per language)
- `.editorconfig`, `.gitignore`, `.env.example`, `.gitattributes`

Current core version: see `CORE_VERSION` (`0.1.0`).

When the core changes in one sibling, port the change to the others in a
dedicated `chore(core): ...` commit and bump `CORE_VERSION` everywhere.
There is intentionally no generator and no submodule: each repo is
self-contained and clones cleanly.
