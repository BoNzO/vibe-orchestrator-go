# ADR 0044 — Identità logica dell'effetto distinta da attempt e trasporto

Stato: accettato (2026-12-08) — implementazione in M4 (WP-M4.6)

## Contesto

Oggi la deduplicazione è per `kind\x00resource` dentro un intent. Basta per i
flussi attuali a singolo attempt, ma non riconosce "la stessa operazione logica"
tra attempt diversi e non segnala un replay in conflitto con parametri materiali
diversi.

## Decisione

- Aggiungere un'identità logica `(intent, kind, logical-id)` in una nuova colonna
  nullable con indice unico (migrazione `0018`), mantenendo `kind\x00resource`
  come percorso di lettura.
- Il logical-id è derivato dal controller da dati durevoli (dominio e intent più
  l'identità della risorsa), mai dal testo dell'agente. Lo stesso logical-id con
  parametri materiali diversi è un conflitto e deve bloccare, non fondere.
- Le righe esistenti continuano a funzionare senza backfill; le nuove scritture
  portano l'identità. Nessuna nuova tabella e nessun secondo ledger.
- Un nuovo attempt è distinto da un replay dello stesso effetto.

## Test e invariante

- Test di dedup FM-04/FM-05, test di migrazione, regressione crash matrix.
- Invariante **I102** (riservata): "l'identità logica di un effetto è durevole e
  di proprietà del controller; un replay in conflitto blocca."
- Accettazione: crash matrix verde; migrazione reversibile nei test; nessun
  effetto esterno duplicato dopo recovery.

## Conseguenze

- È l'unico item M4 con migrazione schema; arriva per ultimo e da solo.
- Rifiutato: idempotency key offerte ai provider (non si presume esistano).
