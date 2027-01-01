# Ratifica owner M5

Stato: ratificato dal proprietario il 2026-12-15; emendato dal proprietario il 2026-12-16 e 2026-12-17.

Il proprietario ha approvato esplicitamente e integralmente i seguenti
documenti congelati:

| Documento | SHA-256 |
|---|---|
| `docs/en/M5-PROTOCOL.md` | `c8a83bfde5d769a0562f4723d55274f1214b202b36ff81f0b33b20d15a354a3c` |
| `docs/en/M5-FREEZE.md` | `3ecc61f17f0c83d5ea9890e4e651142e0b802c93acd22c83471dff2de550cb93` |
| Corpo protocollo M5 (riga digest omessa) | `dfa46887f337a67be948bdbb7371d712229c3a53ac80e8bb903d361f4bf42020` |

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
sostituiscono il record precedente e R2–R9 restano invariati. Lo stesso
emendamento registra il trattamento provider-default per impostazioni modello
non esposte, il runtime evaluator sigillato host-side (nessuna immagine OCI
separata) e le config statiche arm C per-progetto congelate in
[M5-ARM-CONFIGS](../en/M5-ARM-CONFIGS.md). Il pacchetto evaluator protetto è
verificato e sigillato in
[M5-EVALUATOR-FREEZE](../en/M5-EVALUATOR-FREEZE.md); l'owner ha approvato
corpus, rubrica ed evaluator subordinatamente alla verifica manifest/firma
(passata). La chiusura dry-run resta in
[M5-DRY-RUN-CLOSURE](../en/M5-DRY-RUN-CLOSURE.md).

Il 2026-12-17 l'owner ha registrato **NO-GO** per i 45 run misurati contro il
commit `cd322ab791cd686a93e0d078421250871d15f972` e il precedente digest
protocollo `9de713cc…`, condizionato alla chiusura delle voci
ambiente/runtime/config sopra. Dopo la loro chiusura serve un nuovo GO o NO-GO
owner contro il commit finale e i digest aggiornati; questa ratifica non
autorizza da sola run misurati. Un cambiamento materiale richiede nuova
versione del protocollo e nuovi run ID.
