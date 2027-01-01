# Proposta CLEANUP — rifiutare all’ingresso del gate un SDK Go diverso dal riferimento

- **Stato:** proposta (I166); il controllo è implementato in questa slice,
  mentre la decisione owner e la verifica full-regression separata sono
  registrate a parte secondo I166.
- **Riferimenti ai fallimenti:**
  1. 2027-01-01, commit Fase 1 (`feat(prd): add optional pre-plan intent
     preview`): l’hook pre-commit ha eseguito il gate con Go 1.27.4 di default;
     `govulncheck` ha bloccato il commit, riuscito solo dopo aver anteposto
     `$HOME/sdk/go1.27.5/bin` al `PATH`.
  2. 2027-01-01, gate Fase 2A: `make check` è partito con Go 1.27.4 dal `PATH`
     di default, diverso dal riferimento CI Go 1.27.5, e la discrepanza è emersa
     solo allo step degli scanner invece che all’ingresso.
- **Ipotesi:** l’ingresso condiviso del gate non valida l’SDK Go locale rispetto
  al riferimento CI, quindi lo scostamento del `PATH` viene scoperto tardi e
  spreca lavoro di build/scanner prima di essere segnalato.
- **Invarianti impattati:** I166 (proposta tracciabile da fallimento ricorrente
  e regressione), I343 (l’ingresso condiviso del gate rifiuta un SDK diverso
  prima di tool, build e scanner); il contratto toolchain locale richiede Go
  1.27.5 tra CI e locale, mentre il minimo di prodotto resta Go 1.25.
- **Decisione sul controllo proposto:** adottare una sola sonda in
  `scripts/go-sdk`, invocata da `scripts/check`, già ingresso comune di
  `make check` e dell’hook pre-commit. L’hook non chiama direttamente la sonda:
  così un commit con modifiche esegue una sola sonda e l’amend del solo
  messaggio conserva il fast path esistente. `scripts/go-sdk` legge il
  `go-version` fissato in CI, interroga `GOTOOLCHAIN=local go env GOVERSION`
  anche se il chiamante parte con un altro `GOTOOLCHAIN`, e fallisce prima di
  tool setup, build, cache o scanner mostrando versione rilevata, versione
  richiesta e correzione esatta del `PATH`. Nessun download di toolchain o
  install implicito; il minimo Go 1.25 in `go.mod` resta invariato.
- **Caso di regressione:** `tests/go_sdk_gate_test.go` rifiuta un finto Go
  1.27.4 dopo la sola sonda di versione (sia `scripts/go-sdk` sia
  `scripts/check`), accetta Go 1.27.5 con `GOTOOLCHAIN=auto` dal chiamante,
  verifica la sonda unica e il fast path, e
  `TestCheckRejectsLoweredCoverageFloor` porta il gate col finto Go 1.27.5 e il
  workflow della fixture fino al rifiuto del ratchet (`coverage floor
  decreased`). `TestPreCommitHookIsolatesLinkedWorktree` mantiene funzionante
  la fixture dell’hook sul worktree collegato.
- **Evidenza rosso → verde:**
  - Rosso prima della correzione della fixture: `go test ./tests -run
    '^TestCheckRejectsLoweredCoverageFloor$' -count=1` falliva con
    `scripts/check: line 15: ./scripts/go-sdk: No such file or directory`,
    fermandosi prima della misura della copertura.
  - Verde dopo che la fixture fornisce `scripts/go-sdk` eseguibile, il
    workflow CI e un Go finto che risponde `go1.27.5` a `env GOVERSION`
    mantenendo `env GOBIN` e gli altri comandi simulati: lo stesso test passa
    al ratchet (`coverage floor decreased` per 85 → 79).
  - Rifiuto diretto: Go 1.27.4 esce nonzero con
    `Go 1.27.5 required; detected: go1.27.4. Fix PATH: export
    PATH="$HOME/sdk/go1.27.5/bin:$PATH"` e viene invocato solo `env GOVERSION`;
    Go 1.27.5 procede al gate completo.

Riferimento: [invarianti](INVARIANTS.md) I166 e I343.
