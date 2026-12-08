# ADR 0041 — Classificazione tipizzata dei fallimenti prima di ogni retry

Stato: accettato (2026-12-08) — implementazione in M4 (WP-M4.1)

## Contesto

Oggi ogni esito ambiguo è già fail-closed (quarantena, nessun replay), ma la
decisione è implicita in ogni punto di chiamata e non lascia una ragione
durevole. La proposta retry chiede un classifier esplicito e vieta di trattare
un errore transitorio come automaticamente ripetibile.

## Decisione

- Un classifier di proprietà del controller mappa ogni fallimento su una classe
  di ragione durevole, in quest'ordine: integrità/esito ambiguo, autorità e
  limiti, configurazione, transitorio sicuramente ripetibile, esito
  implementativo.
- L'integrità precede sempre il retry. Nessun effetto con ack ignoto viene mai
  ripetuto. La classe transitoria è una decisione derivata da evidenza tipizzata,
  mai dal testo dell'agente.
- I reason code sono persistiti nelle righe effetto/evento esistenti; nessun
  nuovo enum, stato o tabella.
- I parametri numerici (base, cap, tentativi, jitter) restano proposte fino alla
  validazione owner dopo misure con provider reale (ADR 0038). Il classifier
  arriva prima, senza backoff.

## Test e invariante

- Classifier table-driven RT-T1, casi ambigui e sovrapposti; RT-T9 errore ignoto;
  regressione sulla crash matrix.
- Invariante **I98** (riservata): "la classe di fallimento è una decisione
  tipizzata del controller; l'integrità precede il retry; un effetto incerto non
  è mai ripetuto."
- Accettazione: ogni esito incerto ha un reason code durevole e mantiene la
  quarantena esistente; zero replay.

## Conseguenze

- Retry/backoff (RT-04) potrà essere aggiunto sopra il classifier senza spostare
  il confine di integrità.
- Parking e stati `retry_pending` restano differiti a V2.
