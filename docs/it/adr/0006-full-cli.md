# ADR 0006 — CLI completa e run end-to-end ermetici

**Stato:** accettato · **Data:** 2026-11-20

## Contesto

E0–E8 ha costruito librerie senza entrypoint utente: nessun comando
poteva inizializzare un workspace, guidare una run, decidere
un'approvazione o generare un report. E9 colma il gap con una CLI solo
stdlib e copertura end-to-end ermetica via fake OpenCode CLI.

## Decisione

- **Un binario, sottocomandi espliciti, exit stabili.** `vibe` gestisce
  init/doctor/plan/run/status/tasks/logs/pause/resume/approve/reject/
  skip/report. Exit 0 successo, 1 errore, 2 decisione umana in attesa
  (approvazione piano, review replan, run in pausa o attesa). Gli script
  possono branchare sul codice invece di parsare testo.
- **Init non sovrascrive mai; schemi embedded.** `init` rifiuta un
  workspace già inizializzato e scrive `.vibe/.gitignore` così gli
  artefatti non inquinano mai il diff controllato dai gate. Gli schemi
  agenti vengono dai contratti embedded e sono materializzati sotto
  `.vibe/`, così i prompt puntano sempre alla versione validata.
- **Il loop vive nell'orchestrator, la CLI collega solo la config.**
  `Loop` compone StartRun, gate di budget, attempt, review, rework,
  replan e completamento; la CLI mappa la config su `LoopConfig` e il
  risultato su un exit code. I report derivano solo dalle righe
  persistite.
- **E2E ermetico via dispatch sul prompt.** Il fake CLI risponde ai
  prompt di plan, task e review dal nome file, così un binario recita
  ogni ruolo di una run completa con documenti controllati dai test.

## Conseguenze

- Loop E9: init → doctor → plan → approve → run → report, tutto
  coperto da test ermetici inclusi reject, skip, pause/resume e replan.
- `serve` resta E10: la CLI non stampa dashboard né apre porte.
