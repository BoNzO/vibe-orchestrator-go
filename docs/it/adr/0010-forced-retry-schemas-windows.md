# ADR 0010 — Retry forzato, budget sensibile al replan, schemi fuori worktree, skip Windows

**Stato:** accettato · **Data:** 2026-11-20

## Contesto

Una review successiva al codice hardened (ADR-0009) ha trovato quattro
difetti residui. Il cap attempt a livello run restava congelato alla
dimensione del piano iniziale: un replan che aggiunge task bloccava la
run prima che il lavoro legittimo potesse partire. Un task bloccato da
budget per-task esaurito non aveva via d'uscita dopo aver corretto
l'ambiente: il retry normale rifiuta attempt falliti oltre budget e lo
`skip` scarta il lavoro. Riscrivere gli schemi agente sotto `.vibe`
durante una run invalidava gli attempt in corso, perché lo snapshot
calcola l'hash dei file del worktree. Il job CI Windows non era mai
partito e i test dipendenti dalla shell vi avrebbero fallito.

## Decisione

- **Il cap attempt run-level è ricalcolato a ogni piano, solo al
  rialzo.** `runPlanningPipeline` alza il cap a allowance per-task ×
  task del nuovo piano dopo aver persistito ogni versione
  (`BumpAttemptCap`); un piano che si restringe mantiene il cap più
  alto come limite superiore innocuo, così i budget restano decisi
  all'avvio e i replan che crescono possono comunque eseguire. CLI,
  replan del loop e creazione run via web passano tutti l'allowance
  per-task.
- **Il retry forzato è un override esplicito con audit.**
  `vibe retry --force` riprova un attempt fallito oltre il budget
  per-task e alza il budget run-level di esattamente un attempt, così
  il loop può schedularlo. Il permesso è un flag one-shot sul task
  (`force_next_attempt`, migrazione 0004), consumato all'avvio del
  prossimo attempt: grant obsoleti non autorizzano altri attempt. La
  decisione è tracciata con `"forced":true` sull'evento task.ready.
  Un attempt riuscito o ancora in corso non è mai riprovabile e un
  lease attivo blocca sempre: force aggira i budget, mai il fencing.
  Un attempt forzato che fallisce torna blocked (un colpo per ogni
  decisione esplicita). Comando `vibe replan` ed endpoint web
  recover/retry restano fuori scope per una milestone separata.
- **Gli schemi agente vivono in una temp dir fuori dal worktree.**
  `MaterializeSchemas` scrive i contratti embedded in una directory
  fresca `os.MkdirTemp` per processo; setup CLI, copie di riferimento
  di `init` e web server non toccano più `.vibe`. `init` non scrive
  più schemi e un regression test verifica che sotto `.vibe` restino
  solo `runs/` e `.gitignore`.
- **I test dipendenti dalla shell vengono skippati su Windows.**
  I test che eseguono lo stub `#!/bin/sh` del quality gate si
  fermano con `requireSh`/`requireShGate` (controllo
  `runtime.GOOS`: git-bash nel PATH non rende eseguibili gli script
  senza estensione). I fake binari compilati in Go aggiungono `.exe`
  così i test non-shell continuano a girare su Windows.

## Conseguenze

- I replan che aggiungono task completano entro i budget per-task;
  un task bloccato da budget esaurito è riprovabile una volta per
  decisione umana con audit completo; gli aggiornamenti degli schemi
  non possono più far fallire attempt; il job CI Windows ha un
  percorso verde.
