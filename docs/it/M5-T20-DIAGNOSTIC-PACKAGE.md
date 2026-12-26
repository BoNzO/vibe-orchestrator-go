# M5 pacchetto T20 diagnostico (sintesi IT)

Stato: preparato, **nessuna esecuzione live autorizzata**, GO owner separato
obbligatorio. Tutto il dettaglio è in `docs/en/M5-PROTOCOL-T20-DIAGNOSTIC.md`.
Campagna `m5-t20-diagnostic`, 5 slot C-only P1–P5 una volta, cap 5.00 USD
globale/1.00 per run, deadline 5 ore, max_attempts 2 invariato, token cap
invariati, ricette congelate, policy quota obbligatoria (`--require-provider-quota`,
TTL 15m, margine minimo 10% su rolling/weekly/monthly), policy repliche ADR 0050
(max 1/slot, 2/campagna, nessun aumento budget, replica automatica off),
stop fail-closed e criteri diagnostici congelati. R69 resta esposizione storica
separata (0.557056 USD) e non trasferisce score; T20 non trasferisce a T21.
Comandi: `scripts/m5/t20_prepare_package.py`, `t20_offline_preflight.py`,
`run_t20_diagnostic.py --validate-only`, `t20_status.py`. Vedi freeze/enactment
EN per digest e evidenze offline. Release NO-GO.
