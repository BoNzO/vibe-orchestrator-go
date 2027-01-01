# M5 T20 pre-init quota bloccata — 2026-12-27

Stato: **T20 PRE_INIT_QUOTA_BLOCKED** (zero slot; arresto prima
dell'inizializzazione campagna secondo stop policy congelata).

Tentativo eseguito con il package prospettico quota-client-fix e il nuovo GO
owner `~/AIorchestrator/m5-t20-owner-go-20261227-quota-client-fix.json`
(SHA-256 `aacbb7c6425e2011dabff74d34c4dac3e114115f05ffd64dcd15ad82bd35d48d`).
Il precedente tentativo bloccato e il precedente GO
`~/AIorchestrator/m5-t20-owner-go-20261227.json` restano preservati invariati.

## Evidenza

- Candidato: `eca7fbbec72b638974c0f60c4083697702679e21`
- Package manifest: `5d2ed80d6d7bc7442cae4ba1be7e3dc5e3d9f7a64216549fdba56674fe68c1ba`
- Root richiesta: `~/AIorchestrator/m5-t20-diagnostic-20261227T005614Z` (**non creata**)
- Log: `~/AIorchestrator/m5-t20-diagnostic-run-20261227T005614Z.log`
  SHA-256 `743a756c74d8ace7834bbae469abb5af65683dd38c958dafd13ab5dce7036fb2`
- Probe quota read-only reale (`gateway.NewUsageClient` tramite `m5-quota-probe`
  congelato), osservato `2026-12-27T00:56:16.95828Z`:
  - decisione `rate_limited` / `provider_refusal` (exit 3)
  - rolling `0%` ok reset `2026-12-27T05:56:16.835Z`
  - weekly `100%` rate-limited reset `2026-12-28T00:00:00.000Z`
  - monthly `50%` ok reset `2027-01-11T08:00:28.000Z`
  - `HeadroomOK` fallito sulla finestra weekly.
- Slot **0**, inferenze **0**, spesa **0.00 USD**, reservation **0.00 USD**,
  database campagna **non creato**, VM **nessuna**, R69 e campagne precedenti
  intatte.

Nessuna modifica al prodotto è stata introdotta sulla base di questo esito.

## Compatibilità protocollo per un tentativo successivo

Il tentativo precedente non ha eseguito `m5 init` né creato root/state DB. Il
protocollo congelato richiede root nuova/nuovo DB e rifiuta un DB campagna
esistente; non richiede un campaign ID diverso quando nessuno stato campagna è
stato inizializzato. Un singolo tentativo successivo può quindi usare lo stesso
campaign ID congelato `m5-t20-diagnostic` con nuova root indipendente, nuovo
DB/journal e nuovo GO owner esplicito, senza modifiche al freeze/package. Il GO
condizionato successivo è registrato separatamente in
`~/AIorchestrator/m5-t20-owner-go-20261228-quota-reset.json` (valido per un solo
tentativo non prima di `2026-12-28T00:15:00Z`).
