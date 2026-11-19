# vibe-boilerplate-go

Boilerplate Go per sviluppo assistito da AI con OpenCode.
Default: `go.mod`, `gofmt`, `go vet`, `golangci-lint`, `go test -race`, pre-commit gate,
test ermetici, docs bilingui (EN/IT).

[English](README.md) · Ultimo aggiornamento: 2026-11-19

## Vibe Development Platform — PRD (progettazione)

La piattaforma di orchestrazione X/Y/R con CLI + dashboard web e autonomia controllata è **specificata, non ancora implementata**. Consulta [PRD italiano](docs/it/PRD.md), [PRD inglese](docs/en/PRD.md) e [configurazione proposta](config/orchestrator.example.yaml). I comandi `vibe plan/run/serve` descritti nel PRD non sono ancora disponibili.

## Avvio rapido

```bash
git clone <questo-repo> mio-progetto
cd mio-progetto
make setup     # go mod download + git hooks
make doctor    # verifica toolchain
make check     # gate completo: format, lint, tipi, test, segreti, docs
make test      # giro test veloce
```

Rinomina il modulo: cambia `module` in `go.mod` e gli import.
`make doctor` avvisa se il nome di default è ancora presente.

## Struttura

```text
.
├── AGENTS.md / AGENTS.it.md   istruzioni per gli agenti (EN canonico + IT)
├── cmd/         entrypoint applicativi
├── internal/  package privati
├── tests/       test di contratto (`go test ./...`)
├── scripts/                   check, doctor, logs, bench, support-bundle
├── opencode/                  convenzioni, regole, comandi, agenti
├── .opencode/                 config OpenCode di progetto (LSP, agenti, comandi)
├── docs/en|it/                regole, guardrail, debug, sicurezza, DoD
└── .github/workflows/         CI (lint, tipi, test, sicurezza)
```

## Comandi quotidiani

| Comando          | Cosa fa                                        |
| ---------------- | ---------------------------------------------- |
| `make setup`     | scarica moduli, installa hook                   |
| `make doctor`    | verifica toolchain, hook, env, placeholder     |
| `make check`     | gate completo (format, lint, tipi, test, scan) |
| `make test`      | go test ./...                                 |
| `make lint`      | gofmt + go vet                        |
| `make format`    | gofmt -w                       |
| `make typecheck` | go vet                                            |
| `make logs`      | coda dei log locali (se presenti)              |
| `make bench`     | baseline dei tempi della suite                 |
| `make clean`     | rimuove cache e build                           |

Con OpenCode: `/menu` elenca i comandi, `/review` revisiona il diff,
`/check` lancia il gate e riporta l’esito.

## Convenzioni

- Conventional Commits: `feat|fix|refactor|docs|test|chore` + scope.
- I docs viaggiano col codice (`README.md`, `docs/`, `description` dei comandi).
- Test ermetici: temp dir, fake, niente rete, niente dati reali.
- Mai segreti nel repo. Vedi `docs/it/SECURITY.md`.
