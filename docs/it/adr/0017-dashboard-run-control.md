# ADR 0017 — La dashboard può avviare le run del motore (manualmente, una alla volta)

**Stato:** accettato · **Data:** 2026-11-22

## Contesto

La dashboard era solo osserva-e-decidi: poteva pianificare una run
(`POST /runs` pianifica e risponde), ma l'esecuzione restava nella CLI
(`vibe run`). Gli utenti hanno chiesto di approvare *ed* eseguire dalla
dashboard, ed è ragionevole: dopo `run.plan_ready` l'unico passo umano
rimasto è la decisione, e la dashboard mostra già il log live.

Il blocco non era mai la UI: era l'esecuzione sicura. `vibe run` e la
dashboard condividono un database di stato e un worktree, e il lock di
run è re-entrante dentro lo stesso processo, quindi un avvio naive dal
server metterebbe in gara un engine CLI e, peggio, due click avvierebbero
due loop sulla stessa run dentro lo stesso processo.

## Decisione

- `POST /api/v1/runs/{id}/run` avvia il loop del motore in una goroutine
  e risponde subito 202. È una mutazione (bearer + same-origin),
  consentita solo con stato `ready`.
- Un `loopManager` lato server tiene al massimo un loop vivo per run:
  un secondo avvio viene rifiutato con 409 finché uno è attivo. Il lock
  su file continua a proteggere da un engine CLI avviato altrove.
- `Serve` cancella ogni loop allo shutdown e li drena prima di fermare
  il server HTTP, così `cmdServe` non chiude mai il database di stato
  sotto un motore attivo.
- Un loop che fallisce prima del primo evento scrive `run.start_failed`
  (best-effort) invece di fallire in silenzio: la UI lo mostra già.

## Conseguenze

- La dashboard non ha più bisogno del loop CLI per eseguire un piano
  approvato, ma eseguire da due posti insieme viene rifiutato ad alta
  voce invece di andare in gara: il secondo engine (da qualunque lato
  arrivi) riceve un errore di lock occupato o un 409, e non viene
  prodotto alcuno stato nuovo.
- Ctrl-C su `serve` ora significa "ferma il mondo": i loop in corso
  vengono cancellati e attesi entro un timeout limitato prima che la
  porta si chiuda.
- Il loop è l'orchestrator invariato: stessi budget, gate, lease e audit
  di `vibe run`, osservati attraverso lo stesso stream di eventi.
- Fissato da I15 (`TestLoopManagerStartsOnce`,
  `TestLoopManagerDrainsOnStop`, `TestHandleStartRunRejectsSecondStart`).
