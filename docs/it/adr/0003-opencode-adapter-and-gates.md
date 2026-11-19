# ADR 0003 — Adapter OpenCode CLI e gate

**Stato:** accettato · **Data:** 2026-11-19

## Contesto

Gli agenti girano via `opencode run --format json`. Lo stream NDJSON, il
modello di permessi e l’albero dei processi sono fuori dal nostro
controllo e possono cambiare tra versioni della CLI.

## Decisione

- **Solo argv, mai shell.** I subprocess nascono con lista argomenti
  esplicita, working directory esplicita e **ambiente filtrato
  fail-closed**: allowlist vuota rifiutata, `"*"` rifiutato, ambiente nil
  mai ereditato dal padre.
- **Parser tollerante, risultato severo.** Righe malformate e tipi ignoti
  contati e saltati, ma il successo richiede `step_finish("stop")`
  terminale e zero errori di sessione; un evento di errore illeggibile
  fa fallire la run. Mai JSON parziale accettato come successo.
- **I timeout uccidono il process group prima di attendere il parser** e
  chiudono il lato lettura, così un nipote che tiene stdout non può
  bloccare la run. PID, exit code, flag timeout/cancel, session ID, uso
  token e hash output registrati.
- **Version probe:** `ProbeVersion` registra la versione CLI a ogni
  tentativo per rilevare derive.
- **Gate allo stesso modo:** solo argv, step di verifica in allowlist
  (split su spazi, niente metacaratteri shell), output limitato con code
  di evidenza redatte. La verifica non fidata dal piano non può eseguire
  fuori allowlist.
- **Validazione diff contro il worktree reale** (`git status`): snapshot
  dei contenuti separano ogni tentativo dalle modifiche già presenti
  all’avvio. Ogni nuova modifica deve essere dichiarata, con path dentro
  il workspace e fuori `.git`/`.vibe`.
- **Fake CLI ermetica** compilata dal toolchain del repo: modalità ok,
  tool, invalid, hang, grandchild-hang, big, nonzero, crash, error,
  write. Nessun test chiama un provider reale.

## Conseguenze

- I permessi agente OpenCode sono difesa in profondità, mai una sandbox
  OS; l’enforcement è in diff validation, gate e state machine Go.
- I nuovi comandi di verifica estendono `DefaultVerificationAllowlist`
  deliberatamente, mai da output LLM.
