# Processo di release

**Vale per:** Vibe Development Platform v1 (Go 1.23+; build multipiattaforma, esecuzione supportata Linux-first secondo il confine dell'ADR 0028)

Una release è un set di binari versionati e riproducibili più
l'evidenza di accettazione che la checklist PRD tiene. Nessun passo
pubblica nulla: gli artefatti restano locali finché un umano non li
distribuisce esplicitamente.

## 1. Versione

`CORE_VERSION` (semver, es. `0.1.0`) è la singola fonte di verità.
`vibe version` stampa la versione stampata in build (`dev` quando
compilato senza stamp).

## 2. Gate pre-release (tutti devono essere verdi)

```sh
git status --short          # deve essere pulito
make check                  # format, build, vet, lint, docs, test -race, secret, vuln
```

`make check` esegue la suite ermetica, il contratto docs, i test
UI dashboard (`node --test tests/web_ui.test.cjs`), `golangci-lint`,
`gitleaks` e `govulncheck`; se manca un tool pinnato, il gate fallisce.
La CI esegue il gate completo su Ubuntu. Il job Windows compila, esegue vet,
compila tutti i test ed esegue i test specifici dell'identità dei file (ADR 0028).

## 3. Accettazione di release (§14 PRD)

| # | Check | Come |
|---|---|---|
| 1 | Init su repo pulito non distruttiva | `TestInitNonDestructive` + `vibe init` manuale due volte |
| 2 | PRD di test produce DAG valido + copertura | `TestE2EFullRun` (fake CLI, ermetico) |
| 3 | Test Y rossi impediscono l'approval | `TestExecuteTaskAttemptReworkPaths` (gate rossi → `rework`); approval solo via `ApplyTaskApproval` su gate verdi |
| 4 | APPROVE di X non scavalca gate rossi | `TestApplyTaskApproval*` |
| 5 | Finding critici di R bloccano l'approval | `TestRunTaskReviewsCriticalBlocks` |
| 6 | Crash/restart non duplicano mai effetti | `TestRecoverRun*`: attempt unknown, fencing token |
| 7 | Scope/cancellazioni/deploy richiedono approval | config vieta auto commit/push/deploy; skip `TestSkipFlow` |
| 8 | Dashboard mostra stato + auth sulle mutazioni | test `internal/web` (401/403/decision/skip/stream) + `web_ui.test.cjs` |
| 9 | Il report ha evidenze + requisiti aperti | asserzioni JSON/MD di `report` in `TestE2EFullRun` |
| 10 | Gate unit/integration/contract/race/security | `make check` + CI Ubuntu; su Windows compilazione, vet e test specifici dell'identità |

## 4. Build della distribuzione

```sh
make dist   # cross-compila linux/darwin/windows × amd64/arm64, scrive SHA256SUMS.txt
```

Verifica locale:

```sh
cd dist && (sha256sum -c SHA256SUMS.txt 2>/dev/null || shasum -a 256 -c SHA256SUMS.txt)
./vibe-<os>-<arch> version   # deve stampare v<CORE_VERSION>
```

`CORE_VERSION` e la versione stampata devono coincidere; `vibe version`
è il tie-breaker nei bug report.

## 5. Tag

```sh
git tag -s v$(cat CORE_VERSION) -m "vibe v$(cat CORE_VERSION)"
```

Solo tag firmati. La distribuzione degli artefatti `dist/` è un passo
umano separato ed esplicito — mai automatico.
