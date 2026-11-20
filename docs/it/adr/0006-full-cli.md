# ADR 0006 — CLI completa e run end-to-end ermetici

**Stato:** accettato · **Data:** 2026-11-20

## Contesto

E0–E8 ha costruito librerie senza entrypoint utente: nessun comando
poteva inizializzare un workspace, guidare una run, decidere
un'approvazione o generare un report. E9 colma il gap con una CLI solo
stdlib e copertura end-to-end ermetica via fake OpenCode CLI.

## Decisione

- **Un binario, sottocomandi espliciti, exit stabili.** `vibe` gestisce
  init/doctor/plan/run/status/tasks/logs/pause/resume/recover/retry/
  approve/reject/skip/report. Exit 0 successo, 1 errore, 2 decisione umana in attesa
  (approvazione piano, review replan, run in pausa o attesa). Gli script
  possono branchare sul codice invece di parsare testo.
- **Init non sovrascrive mai; schemi embedded.** `init` rifiuta un
  workspace già inizializzato e scrive `.vibe/.gitignore` così gli
  artefatti non inquinano mai il diff controllato dai gate. Gli schemi
  agenti vengono dai contratti embedded e sono materializzati sotto
  `.vibe/`, così i prompt puntano sempre alla versione validata. I file
  degli schemi generati vengono aggiornati quando differiscono dai
  contratti embedded.
- **Il loop vive nell'orchestrator, la CLI collega solo la config.**
  `Loop` compone StartRun, il limite di durata, attempt, review, rework,
  replan e completamento; la CLI mappa la config su `LoopConfig` e il
  risultato su un exit code. I limiti di attempt e replan si applicano
  agli ingressi delle rispettive operazioni: esaurire i replan non ferma
  il piano corrente. I task ready restano schedulabili dopo
  un'interruzione. I report derivano solo dalle righe persistite.
- **Recovery e decisioni di scope esplicite.** `recover` riconcilia
  gli attempt incerti solo dopo l'arresto del precedente engine;
  `retry` registra la scelta dell'operatore per un attempt unknown prima
  di `resume`. Uno skip approvato modifica il task nella stessa
  transazione della decisione. ID e directory della run non possono
  uscire da `.vibe/runs` tramite segmenti del percorso o symlink.
- **E2E ermetico via dispatch sul prompt.** Il fake CLI risponde ai
  prompt di plan, task e review dal nome file, così un binario recita
  ogni ruolo di una run completa con documenti controllati dai test.

## Conseguenze

- Loop E9: init → doctor → plan → approve → run → report, coperto
  da test ermetici inclusi reject, skip, pause/resume, recovery e replan.
- `serve` resta E10: la CLI non stampa dashboard né apre porte.
