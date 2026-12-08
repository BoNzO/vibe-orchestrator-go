# ADR 0042 — Draining e arresto verificato prima del checkpoint

Stato: accettato (2026-12-08) — implementazione in M4 (WP-M4.2)

## Contesto

La CLI annulla il contesto su SIGTERM, ma non esiste una procedura che provi
l'arresto del writer prima di prendere un checkpoint, né un watchdog
dell'invocazione con stop forzato verificato. Un kill per timeout non è prova di
cessazione.

## Decisione

- Ogni shutdown segue un'unica procedura: registrare richiesta e ragione (se il
  DB è disponibile), bloccare dispatch e nuove grant, chiedere stop cooperativo
  con grace limitata, escalare a terminate/kill, **verificare** la cessazione di
  processo/socket con l'observer trusted, poi checkpoint e consolidamento delle
  evidenze. Se la cessazione è ambigua, quarantena del dominio e mai riuso del
  workspace.
- Watchdog dell'invocazione (TM-02) e di progresso (TM-09) segnalano soltanto;
  non fanno mai retry. Un heartbeat non è progresso; lo è un checkpoint/evento
  trusted.
- SIGTERM e SIGKILL sono test distinti: un SIGKILL deve preservare tutto e non
  deve mai dichiarare che la persistenza è avvenuta.
- Il monitoraggio di uno stop non dipende mai dall'auto-dichiarazione dell'agente.

## Test e invariante

- FM-18 (stallo), FM-19 (SIGTERM durante scrittura/gate), FM-20 (SQLite non
  disponibile).
- Invariante **I99** (riservata): "lo shutdown si completa solo dopo arresto
  verificato del writer; SIGKILL preserva lo stato e non dichiara nulla di
  persistito."
- Accettazione: nessun dispatch dopo l'inizio dello stop; nessun checkpoint senza
  cessazione verificata; finalizzazione parziale esplicita.

## Conseguenze

- La finalizzazione della delivery e le misure M5 dipendono da questo protocollo.
- La semantica di parking resta fuori scope (V2).
