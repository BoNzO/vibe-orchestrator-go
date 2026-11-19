# Guardrail

Come viene imposta ogni regola, e dove. Una regola senza enforcement è un
desiderio: aggiungi il controllo nello stesso commit della regola.

| Regola                      | Imposta da                                      | Dove                                       |
| --------------------------- | ----------------------------------------------- | ------------------------------------------ |
| G1 unica fonte di verità    | code review (`/review`)                         | `src/`                                     |
| G2 niente string-matching   | ast-grep (`no-string-matching`), review         | `.ast-grep/rules/`                         |
| G3 date confrontate         | unit test con orologi fissi (`fixed_now`)       | `tests/`                                   |
| G4 niente staging ampio     | controllo umano pre-commit, review              | `.githooks/pre-commit`                     |
| G5 conventional commits     | lint del messaggio in CI (opzionale), review    | `.github/workflows/ci.yml`                 |
| G6 docs col codice          | contract test (`tests/contract_test.go`), review | `tests/`                                   |
| G7 exit code veritieri      | `scripts/check` fallisce sul primo gruppo rosso | `scripts/check`                            |
| G8 niente errori silenziosi | contract test + review (niente `except:` nudi)  | `tests/`, `.ast-grep/rules/`               |
| G9 scritture esplicite      | `permission` degli agent, design dei comandi    | `.opencode/agents/`, `.opencode/commands/` |
| G10 output agenti validato  | contract: un solo parser, check tipizzati       | `src/`, `tests/`                           |
| G11 test ermetici           | fixture che blocca i socket, temp dir           | `tests/`                                   |
| G12 niente binari esterni   | contract test per gli shim, CI senza extra      | `tests/`, CI                               |

Anche le aggiunte specifiche del linguaggio stanno in questa tabella:
una riga con ID regola, controllo che la impone e punto di implementazione.

| GO1 gofmt pulito | `gofmt -l` vuoto | `scripts/check` |
| GO2 vet + analisi statica | `go vet`, `golangci-lint` | `scripts/check`, `.golangci.yml` |

