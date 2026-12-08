# ADR 0043 — Il manifest di delivery come unica dichiarazione di consegna

Stato: accettato (2026-12-08) — implementazione in M4 (WP-M4.3)

## Contesto

`integrated_head.go` traccia l'identità di integrazione e il path di delete
protegge una run attiva, ma non esiste un artefatto unico che dichiari cosa è
stato consegnato, per quale snapshot, con quali esiti, costi e decisioni owner.
H06 richiede un pacchetto riproducibile ed esplicito.

## Decisione

- Estendere il modello integrated-head/events esistente con un manifest di
  delivery: versione, run/plan, baseline e candidate SHA, riferimenti artefatti
  con digest, esito per requisito, applicabilità dell'evidenza, tentativi/tempi e
  costi noti/ignoti, decisioni owner, e stato di completion, integration e
  acceptance separati con motivi espliciti di incompletezza.
- Il manifest non contiene mai segreti. Un pacchetto parziale è dichiarato
  parziale; non è mai implicito come completo.
- Il mark "consegnato" richiede prima la verifica di integrità. Se lo snapshot
  target dell'integrazione cambia, autorizzazione e verifica sono rivalutate
  prima di qualunque dichiarazione di integrazione.
- Il delete continua a rifiutare run attive/orphan e richiede conferma distruttiva
  esplicita per l'unica copia non consegnata; la pulizia tocca solo risorse
  run-owned.

## Test e invariante

- FM-21 (snapshot cambiata dopo la delivery), FM-22 (unica copia / run attiva),
  FM-26 (delivery parziale, cleanup fallito), OB-T6.
- Invariante **I100** (riservata): "un pacchetto è consegnato solo con manifest
  integro e verificato; il parziale è dichiarato, mai implicito."
- Accettazione: nessuna dichiarazione di delivery senza manifest verificato;
  stati separati per completion, integration e acceptance.

## Conseguenze

- Il punteggio M5 può leggere costi ed esiti da un unico artefatto autorevole.
- Nessun nuovo servizio o store: il manifest è stato derivato dalle righe ed
  eventi esistenti.
