# ADR 0048 — Budget provider finanziato per chiamata per turni agentici sequenziali

Stato: accettato (2026-12-16) — emenda ADR 0047 e I139

## Contesto

ADR 0047 richiedeva che ogni budget esplicito finanziasse `max_requests × worst_case_per_call` prima del run. I dry-run M5 reali mostrano che un agente developer usa legittimamente decine o ~100 turni provider mentre il consumo reale DeepSeek è una frazione di centesimo per chiamata (72 chiamate misurate: 0,119 USD). Il bound conservativo byte-to-token faceva rifiutare dal ceiling di 25 richieste l’unico budget M5 finanziato, e il worker si fermava a 25 turni prima del completamento.

La guardia di campagna durevole prenota già atomicamente `MaxRequestCostUSD` prima di ogni chiamata e rifiuta se `spesa_committed + bound_in_sospeso <= per_run_cap` non è vero; il costo osservato sostituisce la prenotazione dopo ogni risposta. Anche le chiamate parallele sono limitate dalla stessa somma.

## Decisione

- Legacy M2 resta `M2RealMaxRequests = 4`, `M2RealMaxCostUSD = 1,00`.
- Phase B/M5 esplicito può chiedere fino a 100 richieste e un ceiling di costo fino a 3,21 USD.
- La validazione richiede che il bound worst-case per chiamata (limiti richiesta/risposta e allowlist esistenti) rientri in `provider_max_cost_usd`; non richiede più che tutte le richieste siano contemporaneamente al worst-case.
- Il ceiling di 3,21 USD per run resta imposto dalla run guard di campagna prima di ogni chiamata, con prenotazione atomica e sostituzione con il costo osservato; il fail-closed all’esaurimento resta invariato.
- Ceiling durata/autorizzazione gateway e cap output modelli restano invariati (8192 max output da emendamento owner).

## Test e invariante

- `TestExplicitRealBudgetRequiresFundedWorstCase`, `TestPhaseBExplicitProviderBudgetValidation` (I139).
- I test di prenotazione di campagna restano la prova che spesa cumulativa più bound in sospeso non supera il cap.

## Conseguenze

- Un agente lento può usare molti turni limitati mentre la spesa misurata resta sotto il ceiling congelato.
- Una singola richiesta costosa resta rifiutata quando il bound per chiamata non rientra nel cap residuo; modelli non in allowlist e non pinnati restano rifiutati.
