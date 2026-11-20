# ADR 0007 — Web UI embedded e HTTP autenticato

**Stato:** accettato · **Data:** 2026-11-20

## Contesto

E9 ha dato alla piattaforma una CLI ma nessuna dashboard: le run si
potevano osservare solo dal terminale. E10 aggiunge la web UI locale
e le API HTTP v1 su loopback, senza introdurre cookie, trust CORS,
CDN o framework JavaScript.

## Decisione

- **Server stdlib solo su loopback.** `vibe serve` binda l'indirizzo
  validato da config (loopback enforced allo start e sugli override)
  e serve API più file statici embedded. `serve` su indirizzo non
  loopback è rifiutato, non un warning. Il loopback IPv6 usa la forma
  host:porta con parentesi quadre.
- **Bearer auth più same-origin per ogni mutazione.** Le letture
  restano pubbliche su localhost; le route POST richiedono
  `Authorization: Bearer` con confronto constant-time contro
  `VIBE_AUTH_TOKEN`, e un `Origin` presente deve combaciare
  esattamente con l'host della richiesta. Nessun header CORS viene
  mai emesso; il token vive in session storage, mai in un cookie.
- **Il token non vive mai nello YAML.** La validazione config vieta
  già i segreti nei file; il server fallisce closed quando l'auth è
  richiesta ma nessun token è configurato.
- **Eventi in stream con fallback polling.** La console eventi segue
  `GET .../events/stream` (SSE, resumibile via `Last-Event-ID`) e
  ricade sul polling dell'endpoint eventi quando `EventSource` non
  è disponibile. Entrambi gli endpoint interrogano per ID evento ed
  espongono gli stessi campi JSON minuscoli; SSE usa eventi message
  standard per il listener della dashboard.
- **La UI renderizza solo stato persistito** (report, eventi,
  approvazioni in attesa) e guida gli stessi path guarded
  dell'orchestrator usati dalla CLI: approvazioni piano, decisioni
  skip, pause e resume. La creazione di run applica il controllo CLI
  su percorsi e symlink prima della pianificazione.
- **Le azioni della run seguono la route corrente.** La navigazione azzera
  lo stato precedente e disabilita i controlli finché la run selezionata
  non viene caricata. Le risposte HTTP ed eventi tardivi della route
  precedente vengono ignorati.

## Conseguenze

- Loop E10: `vibe serve` → overview → dettaglio run (task, evidenze,
  budget, approvazioni, console eventi) → decisioni senza terminale.
- Resta: hardening E11, packaging ed E2E di release.
