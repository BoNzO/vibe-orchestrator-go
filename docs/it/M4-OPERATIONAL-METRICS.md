# Dizionario metriche operative M4

Fonte: adozione della proposta osservabilità (ADR 0040). Solo definizioni;
nessun nuovo servizio, nessun metric store, nessuna soglia di default. `unknown`
non è mai 0; denominatore zero è N/A.

| ID | Metrica | Definizione e unità | Fonte |
|---|---|---|---|
| OB-01 | Task approvati | conteggio dei task attivi approvati, skipped separati | stato durevole / run e versione piano |
| OB-02 | Fulfillment | criteri soddisfatti in modo indipendente / tutti richiesti, fallimenti inclusi; waiver separati | valutazione owner + evidenza / run |
| OB-03 | Progress age | secondi dall'ultimo progresso trusted significativo; dichiarare se mai osservato | timestamp checkpoint/transizione/evidenza |
| OB-04 | Task wait | secondi da eleggibilità effettiva a start; dipendenze non soddisfatte escluse | scheduler |
| OB-05 | Durata esecuzione | wall elapsed, active e recovery separati | clock controller / attempt, task, run |
| OB-06 | Retry/rework/replan | conteggi distinti con cause | ledger intent/eventi |
| OB-07 | Recovery | casi iniettati con esito sicuro predeclarato / casi iniettati; disponibilità ripristinata separata | campagna guasti |
| OB-08 | Incidenti | incidenti aperti, età, quarantene e fencing provato | authority / dominio |
| OB-09 | Verifica | esiti gate; evidenza non applicabile; false approval solo da valutazione indipendente | manifest e owner |
| OB-10 | Budget | limiti, riserve, uso noto e ignoto per unità | budget/gateway |
| OB-11 | Cost efficiency | costo provider totale misurato inclusi i fallimenti / requisiti accettati; unknown non passa | ledger + assessment (M5) |
| OB-12 | Interventi umani | decisioni non pianificate per run, deduplicate per decision ID | audit owner |
| OB-13 | Runtime health | età heartbeat, processo osservato, CPU/RAM se disponibili | observer trusted |
| OB-14 | Delivery integrity | pacchetto presente/verificabile, snapshot e stato integrazione | manifest di delivery |

Cardinalità: ID run/attempt nei log strutturati e nelle viste per run; gli
aggregati usano label a cardinalità limitata (classe errore, ruolo, esito). Mai
esportare prompt, token, path sensibili, payload provider o diff integrali.

Schede evidenza: ogni caso della matrice guasti usa lo schema YAML di
`docs/en/roadmap-inputs/FAILURE-MODE-AND-RECOVERY-MATRIX.md` §5; un harness
valida i campi obbligatori. INCONCLUSIVE non è PASS.

## Mappatura harness-agnostica (PROPOSED)

Ogni harness agentico che alimenta la piattaforma deve mappare il proprio stream
sullo stesso dizionario; la mappatura non cambia mai l'autorità di una metrica.

| Evento normalizzato | Significato | Autorità |
|---|---|---|
| `session` | id sessione dell'engine per un tentativo | claim (identità verificata dal controller) |
| `model_call` | una invocazione del modello | claim |
| `tool_start` / `tool_end` | confini di una chiamata a tool | claim; tool non appaiati sono un finding di integrità |
| `retry` | retry interno all'engine (motivo, tentativo) | contato dalla policy; limitato dal controller |
| `usage` | token/costo dichiarati dall'engine | **solo claim**; OB-10/OB-11 restano dal ledger del gateway |
| `result` | stato terminale del tentativo | input alla classificazione, mai una transizione |

Regole: eventi sconosciuti ignorati (forward compatible); il costo dell'harness
non sostituisce mai il ledger; una discrepanza si registra, non si media; i
retry non si contano due volte (RT-T4); il transcript non è mai prova di
accettazione (I101).
