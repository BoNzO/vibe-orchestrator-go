# Core

Questo repo è uno dei fratelli `vibe-boilerplate-*`. Tutto ciò che è fuori
dal profilo del linguaggio è il **core** condiviso e va tenuto allineato:

- `AGENTS.md`, `AGENTS.it.md`, `opencode/`, `.opencode/`
- `Makefile`, `scripts/`, `.githooks/`
- Struttura di `docs/` e ID delle regole (`G1`–`G12`)
- Workflow `.github/` (adattati per linguaggio)
- `tests/` contract test (adattato per linguaggio)
- `.editorconfig`, `.gitignore`, `.env.example`, `.gitattributes`

Versione core corrente: vedi `CORE_VERSION` (`0.1.0`).

Quando il core cambia in un repo fratello, riporta il cambio negli altri
con un commit dedicato `chore(core): ...` e aggiorna `CORE_VERSION`
ovunque. Volutamente niente generatore né submodule: ogni repo è
self-contained e si clona pulito.
