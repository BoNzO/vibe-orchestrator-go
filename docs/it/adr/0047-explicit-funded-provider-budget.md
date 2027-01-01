# ADR 0047 — Budget provider esplicito e finanziato per Phase B/M5

Stato: accettato (2026-12-16); emendato da ADR 0048 (2026-12-16) — implementazione con I139

## Contesto

Il profilo provider legacy M2 limita un intento a 4 richieste e 1,00 USD perché il flusso sintetico richiedeva una chiamata titolo più due turni streammati. La pianificazione e l’implementazione agentica Phase B usano legittimamente turni di ispezione read-only; il planner M5 esaurisce il cap legacy mentre sta ancora producendo un piano valido. Alzare il default globale allargherebbe il budget di ogni chiamante M2 esistente.

## Decisione

- Il default legacy resta `M2RealMaxRequests = 4` e `M2RealMaxCostUSD = 1,00`.
- Phase B/M5 può passare un budget esplicito finanziato con ceiling massimo di 25 richieste e 3,21 USD, coerente con il cap per-run congelato di M5.
- Il budget è accettato solo quando il costo worst-case del modello (usando l’allowlist e i limiti richiesta/risposta esistenti) rientra in `provider_max_cost_usd` per ogni modello configurato: developer, planner e reviewer.
- Il ceiling totale di costo dell’autorizzazione gateway è 3,21 USD, così l’autorizzazione Phase B può coprire il costo finanziato mantenendo attivi i limiti per-richiesta e le guardie di campagna/run.
- Raggiungere il cap richieste o costo continua a fallire chiuso: nessun output parziale, nessun completamento riuscito, nessun gate o verifica saltati.

## Test e invariante

- `TestExplicitRealBudgetRequiresFundedWorstCase`, `TestPhaseBExplicitProviderBudgetValidation` (I139).

## Conseguenze

- I chiamanti legacy M2 restano invariati.
- Le configurazioni benchmark M5 devono impostare esplicitamente entrambi i ceiling richieste e costo per usare più di 4 richieste.
- Se il worst-case di un futuro modello allowlistato supera il budget finanziato, la validazione rifiuta la configurazione prima di qualsiasi container o chiamata provider.
