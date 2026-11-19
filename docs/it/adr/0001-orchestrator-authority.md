# ADR 0001 — Autorità dell’orchestratore e stratificazione

**Stato:** accettato · **Data:** 2026-11-19

## Contesto

Il PRD richiede un orchestratore Go deterministico con agenti LLM (X/Y/R)
che propongono ma non decidono mai. Senza una regola di autorità esplicita,
l’output degli agenti potrebbe guidare lo stato, aggirare i gate o
concedersi permessi.

## Decisione

- **L’LLM propone; Go dispone.** Ogni transizione di stato è validata da
  una funzione pura in `internal/orchestrator` e persistita insieme al suo
  evento di audit in un’unica transazione SQLite.
- **Approvazione e completamento non sono raggiungibili con transizioni
  generiche.** `TaskApproved` e `RunCompleted` si ottengono solo tramite
  `ApproveTaskTransition` / `CompleteRunTransition`, che impongono gate,
  verdetto, evidenze, copertura e findings. `TransitionTask(verifying,
  approved)` fallisce per costruzione.
- **Stratificazione:** `internal/orchestrator` compone gli adapter tramite
  interfacce strette (`AgentRunner`); macchine a stati, DAG, scheduler,
  approvazioni e budget sono puri e senza I/O. Lo storage non valida mai.
- **Divergenza core:** questo repo modifica file core condivisi
  (`Makefile`, `scripts/`, `tests/`, `.opencode/`). I boilerplate fratelli
  non possono essere aggiornati da qui, quindi `CORE_VERSION` **non** viene
  incrementato; questo ADR registra la divergenza invece di fingere
  allineamento.

## Conseguenze

- Le nuove transizioni devono passare da `ApplyRunTransition` /
  `ApplyTaskTransition` / `ApplyTaskApproval` / `ApplyRunCompletion`.
- Gli updater grezzi dello storage restano per test e migrazioni.
- I contratti agente (`internal/contracts`) sono l’unica forma accettata
  di output LLM; campi ignoti e requisiti inventati sono rifiutati.
