# Ratifica owner M5

Stato: ratificato dal proprietario il 2026-12-15; emendato dal proprietario il 2026-12-16 e 2026-12-17.

Il proprietario ha approvato esplicitamente e integralmente i seguenti
documenti congelati:

| Documento | SHA-256 |
|---|---|
| `docs/en/M5-PROTOCOL.md` | `63f5172a1d8a96048ade760a2ecd33a46b4c1e89332130ce87804190288be7d0` |
| `docs/en/M5-FREEZE.md` | `5b4ed2013d100adcf5bfa529a14ea824c27def285b19c83b96e7d65e266f25ed` |
| Corpo protocollo M5 (riga digest omessa) | `9de713cc68cb5952223f1b73aee9c39edbf51d18e81e08d2dc7e0f6eab0c2993` |

Le righe di stato pre-ratifica dentro i documenti congelati restano parte del
testo congelato; questo record è la decisione owner che adotta quei digest
esatti. Il proprietario ha approvato integralmente protocollo e freeze record,
inclusi cap USD, policy modelli, digest immagini, script arm B, roster recovery
e proprietà del valutatore protetto. Il 2026-12-16 il proprietario ha
autorizzato un emendamento che porta i cap output di Claude Haiku 5.5 e
DeepSeek V4.1 Flash a 8192 token e normalizza i ripetuti usage intermedi SSE
delle chat prima del limite in byte della risposta; i digest emendati sopra
sostituiscono il record precedente. Il 2026-12-17 il proprietario ha congelato
`max_attempts: 2` per la configurazione Phase B dell'arm C misurato. Il
2026-12-17, in seguito alla [nota di fattibilità M5](../en/M5-FEASIBILITY.md), il
proprietario ha approvato una nuova versione prospettica del protocollo che
porta il timeout di campagna da un'ora a dodici ore; i digest emendati sopra
sostituiscono il record precedente e R2–R9 restano invariati. Il pacchetto
evaluator protetto è verificato e sigillato in
[M5-EVALUATOR-FREEZE](../en/M5-EVALUATOR-FREEZE.md) in attesa di approvazione
owner; la chiusura dry-run resta in
[M5-DRY-RUN-CLOSURE](../en/M5-DRY-RUN-CLOSURE.md).

Questa ratifica non autorizza da sola i 45 run misurati. Prima della campagna
misurata il proprietario deve approvare corpus ed evaluator sigillato e
registrare la decisione finale GO contro questa precisa versione del protocollo,
freeze e commit di codice. Un cambiamento materiale richiede nuova versione del
protocollo e nuovi run ID.
