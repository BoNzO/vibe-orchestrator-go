# Tool workflow

| Task                                      | Tool                                             |
| ----------------------------------------- | ------------------------------------------------ |
| Design review before coding               | `explore` agent, then `code-reviewer` agent      |
| Browser checks and real-page verification | `chrome-devtools-axi` skill                      |
| Turn work into reviewable artifacts       | `lavish` skill                                   |
| Validate changes before push              | `/no-mistakes` flow (`make check` + review + CI) |

Keep agent tooling in `~/.agents/skills/` (managed externally, never edited here).
Project-specific tools (MCP servers, custom commands) are documented in the
project `AGENTS.md`, never assumed to exist.
