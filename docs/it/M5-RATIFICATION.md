# Ratifica owner M5

Stato: ratificato dal proprietario il 2026-12-15; emendato dal proprietario il 2026-12-16 e 2026-12-17.

Il proprietario ha approvato esplicitamente e integralmente i seguenti
documenti congelati:

| Documento | SHA-256 |
|---|---|
| `docs/en/M5-PROTOCOL.md` | `81a0e5272aeffd8e0e3874f244bc1fcd2d0520cdd97f14538745f75cceea4acc` |
| `docs/en/M5-FREEZE.md` | `5fc298e4b363415e94d78339121d2f36112a74b8428ad823a8cd759102dbc086` |
| Corpo protocollo M5 (riga digest omessa) | `0c1a337b8c373a6b02aa92e700854435c6c59a1792c39362f761815380169fcd` |

Le righe di stato pre-ratifica dentro i documenti congelati restano parte del
testo congelato; questo record è la decisione owner che adotta quei digest
esatti. Il proprietario ha approvato integralmente protocollo e freeze record,
inclusi cap USD, policy modelli, digest immagini, script arm B, roster recovery
e proprietà del valutatore protetto. Il 2026-12-16 il proprietario ha
autorizzato un emendamento che porta i cap output di Claude Haiku 5.5 e
DeepSeek V4.1 Flash a 8192 token e normalizza i ripetuti usage intermedi SSE
delle chat prima del limite in byte della risposta; i digest emendati sopra
sostituiscono il record precedente. Il 2026-12-17 il proprietario ha congelato
`max_attempts: 2` per la configurazione Phase B dell'arm C misurato; il digest
del freeze emendato sopra sostituisce il record precedente.

Questa ratifica non autorizza da sola i 45 run misurati. Prima della campagna
misurata il protocollo congelato richiede ancora il congelamento dei test
protetti e del valutatore, il dry-run non conteggiato dei tre arm e il record
finale di ratifica. Un cambiamento materiale richiede nuova versione del
protocollo e nuovi run ID.
