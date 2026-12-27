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

## Completamento A11 e hardening operativo (2026-12-26)

Runner `--execute` completo con GO JSON rigoroso vincolato ai digest reali,
controllo quota produttivo prima di init/ogni slot, capacità hardlink-aware
(2/24/16/10/12/2 GiB), isolamento ADR 0050/0051 separato in PRE_INIT (root
fresca/assente prima di init) e PRE_SLOT (permessi root, digest ordine/protocollo,
identità state.db, ordine/cap/quota policy campagna, slot pending, R69 preservata),
evaluator indipendente sigillato reale con verifica cinque risultati firmati
`diagnostic_only` vincolati a tutti i digest/provenienza/criteri e regressioni
critiche, evidenze review/verifica lette dallo schema SQLite reale (REWORK su
tentativi superati ignorato solo con tentativo finale approvato), delivery
manifest verificati contro lo schema produttivo e binding DB/artefatto/effetti,
inventario Podman/processi fail-closed e teardown verificato tramite inventario
successivo valido senza VM. Suite ermetica operativa `tests/m5_t20_operational_tests.py`
esercita le vere `LiveDependencies` simulando solo i confini esterni. Compatibilità freeze: preparazione package normalizza il riferimento Git al
commit completo verificato e rifiuta abbreviati/ambigui/non-commit; preflight
offline e `--validate-only` rifiutano manifest con candidato abbreviato; GO
richiede hash completo e binding esatto. Verifica multi-task: ogni task approvato
lega manifesto task-scope e risultato durevole al proprio candidato, catena
baseline->candidato consecutiva fino all'integrated head e al candidato finale
atteso, commit presenti/antenati nel repository workspace; delivery legata a
output/evidence DB e candidati nell'ascendenza integrata. Pacchetto congelato:
candidato completo `93ceb4b0007e9bf4149cb98e129a3ff62c05272c`, packaging
eseguibile `bf535f1`, package manifest `9f8583388afb7bb59e45f576b8e7ebb62db28b1b8c999dc05dc21dbc51ec5e71`,
preflight clean-tree PASS, prova GO sintetica sul package definitivo
`GO_SCHEMA_VALIDATION_PASS` con 21 mutazioni di binding rifiutate, digest policy
effettivo invariato `5f27c9770cd0167406290b26c5d5e2db2d876cc76a5e5b0d08ffd6b5f4965016`,
208 invarianti. GO resta DRAFT; nessuna azione live eseguita. Riferimento EN:
`M5-T20-OFFLINE-PREFLIGHT-EVIDENCE.md` e `M5-FREEZE-T20-DIAGNOSTIC.md`.


## Fix client quota e nuovo freeze prospettico (2026-12-27)

Il tentativo precedente è registrato come `T20 PREFLIGHT_FAILED —
QUOTA_CLIENT_INITIALIZATION` (zero slot, zero spesa, zero chiamate inference,
nessuna VM/DB/root); freeze e GO precedenti restano preservati e non
riutilizzati. Corretto il difetto duale `gateway.New(..., nil)` in
`cmd/m5-quota-probe` e Phase B con client read-only condiviso
`gateway.NewUsageClient` (solo GET `/v1/usage`, nessuna autorità inferenza o
ledger), credenziali condivise, diagnostica JSON sanificata e test ermetici
loopback/chain. Nuovo candidato completo
`eca7fbbec72b638974c0f60c4083697702679e21`, package manifest
`5d2ed80d6d7bc7442cae4ba1be7e3dc5e3d9f7a64216549fdba56674fe68c1ba`,
preflight clean-tree PASS e `GO_SCHEMA_VALIDATION_PASS` sintetico; serve un
nuovo GO owner esplicito. Dettaglio: `M5-T20-DIAGNOSTIC-QUOTA-CLIENT-FIX.md` e
`M5-FREEZE-T20-DIAGNOSTIC-QUOTA-CLIENT-FIX.md`.
