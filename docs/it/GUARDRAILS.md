# Guardrail

Come viene imposta ogni regola, e dove. Una regola senza enforcement è un
desiderio: aggiungi il controllo nello stesso commit della regola.

| Regola                      | Imposta da                                      | Dove                                       |
| --------------------------- | ----------------------------------------------- | ------------------------------------------ |
| G1 unica fonte di verità    | code review (`/review`), contract test          | `internal/`, `cmd/`                        |
| G2 niente string-matching   | review; errori tipizzati, niente control-flow via panic | `internal/`, `tests/`                |
| G3 date confrontate         | unit test con orologi fissi                     | `internal/clock/`, `tests/`                |
| G4 niente staging ampio     | controllo umano pre-commit, review              | `.githooks/pre-commit`                     |
| G5 conventional commits     | lint del messaggio in CI (opzionale), review    | `.github/workflows/ci.yml`                 |
| G6 docs col codice          | contract test (`tests/contract_test.go`), review | `tests/`                                   |
| G7 exit code veritieri      | `scripts/check` fallisce sul primo gruppo rosso | `scripts/check`                            |
| G8 niente errori silenziosi | contract test + review (niente errori ignorati) | `tests/`, `scripts/check`                  |
| G9 scritture esplicite      | `permission` degli agent, design dei comandi    | `.opencode/agents/`, `.opencode/commands/` |
| G10 output agenti validato  | contract: un solo parser, check tipizzati       | `internal/contracts/`, `tests/`            |
| G11 test ermetici (gate)    | temp dir, orologio finto, niente rete nel gate  | `tests/`                                   |
| G12 niente binari esterni nel gate | solo helper di test compilati dal repo, review | `tests/`, CI                          |

Anche le aggiunte specifiche del linguaggio stanno in questa tabella:
una riga con ID regola, controllo che la impone e punto di implementazione.

| GO1 gofmt pulito | `gofmt -l` vuoto | `scripts/check` |
| GO2 vet + analisi statica | `go vet`, `golangci-lint` | `scripts/check`, `.golangci.yml` |
| QG1 il gate non si salta | `scripts/check` fallisce quando manca uno strumento; la CI esegue lo stesso script | `scripts/check`, `Makefile` (`tools`), `.github/workflows/ci.yml` |
| QG2 invarianti fissati | `tests/contract_test.go` (`TestQualityContract`) verifica che ogni test nominato esista e che tutte le categorie siano coperte | `tests/`, `docs/it/INVARIANTS.md` |
| QG3 ratchet di copertura | soglia da `.quality/coverage-floor`; nessuna funzione di produzione a 0% | `scripts/check`, CI |
| QG4 rischi accettati scritti | il contract test rifiuta placeholder e registri vuoti | `tests/contract_test.go`, `docs/it/ACCEPTED-RISKS.md` |
| QG5 contratto di qualità completo | `make doctor` esce 2 finché il contratto ha placeholder | `scripts/doctor`, `docs/it/PROJECT-CONTRACT.md` |
| QG6 contratto live è gate di release | `make check-live` guida la CLI reale via mock provider; mai nel gate per-commit | `tests/live/`, `.github/workflows/live.yml`, ADR-0015 |
