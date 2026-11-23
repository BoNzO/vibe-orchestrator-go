# ADR 0019 — Eliminazione definitiva delle run

**Status:** accettato · **Data:** 2026-11-24

## Contesto

Le run si accumulano: spike abbandonati, piani fuori scope, attempt
andati in crash poi superati. La dashboard elenca ogni run per sempre
e le directory degli artefatti crescono, senza modo di pulire. Gli
operatori hanno chiesto di poter eliminare le run dal pannello.

L'eliminazione è distruttiva e irreversibile, quindi servivano regole
esplicite: cosa sparisce, cosa viene rifiutato, cosa non cambia mai.

## Decisione

- `orchestrator.DeleteRun` elimina definitivamente una run: la riga del
  database (le tabelle operative figlie vanno in cascade) più
  `.vibe/runs/<id>`. Il worktree non viene mai toccato: i file prodotti
  dalla run restano dove sono.
- L'eliminazione è rifiutata mentre un engine lavora la run. La
  dashboard controlla prima il proprio registro dei loop — il file lock
  è rientrante nello stesso processo e non fermerebbe un loop partito
  dalla dashboard — poi il servizio controlla il lock della run e
  restituisce `ErrRunBusy`.
- L'event log append-only sopravvive per scelta: la tabella `events`
  non ha foreign key e i trigger `events_no_update`/`events_no_delete`
  rifiutano qualsiasi scrittura, quindi l'audit trail non si può
  rimuovere senza una migrazione. Nessun pannello o API elenca eventi
  senza run.
- Entrambe le superfici condividono servizio e guard:
  `DELETE /api/v1/runs/{id}` (bearer + stessa origine; 200 con il
  verdetto, 404 per run sconosciute, 400 per id malformati, 409 mentre
  un engine tiene la run) e `vibe delete --run <id> --yes` (`--yes`
  obbligatorio).
- L'eliminazione dalla dashboard richiede un dialog di conferma
  esplicito con id e stato della run.

## Conseguenze

- Gli operatori puliscono le run morte dalla tabella (colonna Actions)
  o dal menu della pagina di dettaglio; eliminare la run aperta torna
  alla home.
- Una rimozione fallita della directory artefatti non fa fallire
  l'eliminazione: la riga è già sparita per scelta (il database fa
  fede) e il risultato riporta `artifacts_removed: false` con un
  warning.
- Fissato da I18 (`TestDeleteRunRefusesBusyEngine`,
  `TestDeleteRunRemovesRowAndArtifacts`,
  `TestHandleDeleteRunRejectsActiveLoop`).
