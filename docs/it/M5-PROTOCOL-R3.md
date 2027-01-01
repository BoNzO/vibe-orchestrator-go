# Protocollo benchmark M5 A/B/C

Stato: bozza protocollo prospettico R3 per ratifica owner, 2026-12-17. **Nessun run misurato o iniezione recovery live è autorizzato da questo solo file.** Questa versione R3 mantiene identici corpus P1–P5, rubrica, evaluator, modelli, impostazioni, ordine arm, cap e deadline di dodici ore rispetto a R2 e vale solo per una nuova identità di campagna dopo la correzione dei difetti R2. Le campagne storiche `m5-measured` e la parziale `m5-measured-r2` restano chiuse e immutabili; nessun loro risultato o slot pending viene sostituito.

Questo è il protocollo canonico del proprietario. La proposta storica resta in [M5-PROTOCOL-PROPOSAL](../en/grill/M5-PROTOCOL-PROPOSAL.md); in caso di differenza prevale questo file.

## Decisioni del proprietario

| Campo | Valore congelato |
|---|---|
| Metrica di consumo | Il consumo dei modelli è monitorato in **USD**, indipendentemente da saldo o allowance OpenCode. L'allowance è registrata separatamente e non sostituisce mai la misura in USD. |
| Tetto campagna | **10,70 USD**, condiviso tra tutti gli arm e tutti i run. |
| Tetto per run | **3,21 USD** per ogni run. |
| Identità campagna | Nuova campagna `m5-measured-r3` con nuovi run ID `r3-s<slot>-<project>-r<repetition>-<arm>`; gli ID storici R2/R1 non vengono mai riusati. |
| Candidato codice | Commit `fc43c3cc529c8ccd1363cdad02c75ae5065cad19` (baseline parent candidato reviewer I150, contratto verifica piano shell-free I151, ceiling chat misurato A/B 2 MiB I152) costruito da checkout pulito; R3 sostituisce R2 solo prospetticamente. |
| Timeout campagna | **Dodici ore** per l'intera campagna, misurate dal coordinatore di campagna (emendamento owner 2026-12-17; supera un'ora prospetticamente). |
| Modello sviluppo (Y) | `opencode-go/deepseek-v4.1-flash` |
| Modello planner (X) | `opencode-go/claude-haiku-5-5` |
| Modello reviewer (R) | `opencode-go/claude-haiku-5-5` |
| Valutatore | Francesco custodisce e protegge i test nascosti, ne verifica la validità rispetto ai criteri, conserva i risultati firmati fuori da ogni contesto worker e giudica gli esiti in modo indipendente. |
| Provider / CLI misurati | OpenCode CLI `1.18.34`; Podman `6.2.0`; host Go `1.27.4` (darwin/arm64). Il catalogo provider è verificato rispetto al catalogo installato il 2026-12-15 per gli ID modello esatti sopra. |
| Impostazioni modelli | Nessun override non concordato; valgono i default del provider. OpenCode 1.18.34 con config pulita non espone override di modello per temperature, reasoning effort, context limit, seed o tool permissions, e la telemetria dry-run non ha esposto valori effettivi separati del provider; quei campi sono congelati come **provider-default, non misurati indipendentemente**, in modo identico per tutti gli arm. Un cambiamento materiale lato provider è un confounder esterno; modificare queste impostazioni richiede nuova versione del protocollo e nuovi run ID (emendamento owner 2026-12-17). |
| Base di prezzo modelli | Claude Haiku 5.5 è tariffato 0,10 USD per 1.000.000 di caratteri input e 0,50 USD per 1.000.000 di caratteri output; gli altri modelli approvati usano la tariffa per token in allowlist. I bound locali worst-case usano i limiti in byte di request e response come limite superiore conservativo sui caratteri. |
| Cap di sicurezza output | Claude Haiku 5.5 e DeepSeek V4.1 Flash sono limitati a 8192 token output dalla policy del profilo reale M5 (emendamento owner 2026-12-16); gli altri modelli approvati mantengono i cap output già in allowlist. |
| Normalizzazione stream provider | Gli stream SSE delle chat completion rimuovono i ripetuti oggetti intermedi `usage` con `finish_reason: null` prima di applicare il limite in byte della risposta; i chunk con finish_reason e l'usage finale restano. I byte grezzi dello stream provider sono separatamente limitati a 64 MiB. Il ceiling chat misurato arm A/B è prospetticamente **2 MiB normalizzati** (lo stream legittimo R2 slot 11 di `1.048.643` byte aveva superato di 67 byte il vecchio cap di 1 MiB); il ceiling esplicito provider arm C resta 512 KiB. La reservation preventiva per chiamata e l'esito unknown fail-closed su stream non osservabili restano invariati. |
| Immagine runtime | Da misurare sull'host della fixture selezionato e da congelare come digest immutabile prima della ratifica. |
| Config arm C statiche | Nuove config statiche per-progetto per `m5-measured-r3`, manifest SHA-256 `da66235f014ae2c7aa11fb3f949c1403acb19c92e3cc6b0f225be8a1d55a255a`; stessi PRD/rubrica/modelli/cap/deadline e identità campagna/relay digest aggiornati. |
| Runtime evaluator | Pacchetto Go sigillato host-side in `~/AIorchestrator/m5-protected`, eseguito da `runner/run.sh` con Go `1.27.5` pinned; manifest SHA-256 `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` e firma Ed25519 `m5-protected` verificati per evaluator Francesco Marconi. Non è richiesta una immagine OCI evaluator separata; vedi [M5-EVALUATOR-FREEZE](../en/M5-EVALUATOR-FREEZE.md) (emendamento owner 2026-12-17). |
| Script arm B | Gli script esatti e il workflow consentito devono essere revisionati e congelati prima della ratifica. |
| Roster iniezioni recovery | Case ID, timing ed esiti sicuri attesi in [M5-LIVE-RECOVERY-INJECTION-PLAN](M5-LIVE-RECOVERY-INJECTION-PLAN.md); l'esecuzione live richiede protocollo/freeze owner separato datato, budget/finestra e GO esplicito. |

## Contabilità dei costi in USD

1. Ogni chiamata al modello, inclusi planner X, developer Y e reviewer R, registra un costo USD per chiamata insieme a modello, arm, run e call ID.
2. Il campo provider `usage.opencode.list_cost` è la fonte USD misurata del consumo modello. `usage.cost` è l'importo addebitato al saldo ed è zero con l'allowance Go; `usage.opencode.allowance`, `usage.cost` e `billing_source` sono registrati separatamente e non sostituiscono mai `list_cost`.
3. L'importo include retry e run falliti o interrotti. Un run fallito non cancella il costo osservato.
4. Un costo mancante, malformato o non verificabile è registrato come `unknown`, mai come zero. Un costo unknown resta visibile nei totali per run e campagna e ferma in modo fail-closed l'ammissione di nuovo budget.
5. I costi si aggregano a livello chiamata, run, arm e campagna. Il totale di campagna è la somma su A, B e C e su tutti i 45 slot.
6. Prima di ogni run misurato, una chiamata di prova non conteggiata per ciascun modello deve dimostrare che `usage.opencode.list_cost` è presente e positivo quando l'account usa l'allowance OpenCode. Un `list_cost` mancante con `go` o `go-plus` fallisce chiuso, mai zero. Se il provider non espone un valore USD per chiamata affidabile, la campagna è bloccata.
7. Un consumo monetario zero è registrato come zero solo quando il provider riporta esplicitamente `list_cost` zero; altrimenti il valore è unknown. L'evidenza della probe live del 2026-12-15 è in `docs/en/evidence/M5-USD-PROBE-L.yaml` con risposte grezze sanificate e hash.

## Controlli condivisi di campagna

Il coordinatore di campagna è condiviso da tutti gli arm:

- Impone il tetto globale di **10,70 USD** su A, B e C, non solo su C.
- Impone il tetto di **3,21 USD** per run prima di ogni chiamata.
- Prenota un bound trusted per chiamata prima del dispatch e controlla in modo atomico costo osservato più prenotazioni in sospeso, così run paralleli e retry non possono superare il tetto.
- Ferma nuove chiamate quando viene raggiunto il tetto per run, il tetto di campagna o la deadline di campagna.
- Il timeout di campagna è **dodici ore per l'intera campagna**. Alla deadline, il lavoro in corso viene interrotto o fermato per quanto il runtime consente, e ogni slot non ancora completato è registrato con uno stato di timeout esplicito secondo il protocollo. Nessun risultato viene inventato per uno slot non completato.
- L'ordine fisso in [run-order.csv](../../tests/benchmark/m5/run-order.csv) è immutabile. Gli slot non possono essere riordinati o duplicati; un fallimento, timeout o stop di budget resta nel report e la programmazione continua solo come consentito dal protocollo.
- A e B usano lo shim di contabilità esterno; C usa il lifecycle Vibe durevole e la contabilità gateway. Tutti e tre scrivono gli stessi campi costo misurato/unknown e sono soggetti allo stesso coordinatore globale. Nell'arm C, il campo di configurazione Phase B `campaign_id` lega il gateway product al ledger di campagna; un run C M5 è ammesso solo quando la campagna esiste e il run ha uno slot ammesso.

## Driver operativo

Il binario product espone il piano di controllo della campagna come `vibe m5`:

- `vibe m5 init --db F --campaign ID --protocol SHA256 --run-order CSV`
  crea la campagna con i cap owner e la deadline di dodici ore.
- `vibe m5 run --db F --campaign ID --slot N --run-id ID -- <comando arm>`
  ammette uno slot nell'ordine immutabile, esegue il comando arm con
  l'ambiente della campagna e registra completamento o fallimento.
  `--dry-run` esegue il comando senza ammettere né mutare la campagna.
- `vibe m5 report --db F --campaign ID [--out FILE]` produce il report
  Markdown con tabelle summary, arm, run e per-call.

L'ambiente del comando include `VIBE_M5_DB`, `VIBE_M5_CAMPAIGN`,
`VIBE_M5_RUN_ID`, `VIBE_M5_SLOT`, `VIBE_M5_ARM` e, per i dry run,
`VIBE_M5_DRY_RUN=1`.

## Regole esistenti di valutazione e record

Popolazione, assegnazioni, accettazione indipendente, timing, contabilità interventi, fallimenti, recovery, approvazione critica e regole di evidenza restano quelle della proposta, con le decisioni owner sopra che sostituiscono le precedenti domande aperte su valuta e timeout. In particolare:

- Cinque progetti pubblici P1–P5, tre ripetizioni, tre arm: 45 run nell'ordine fissato.
- Ogni arm parte da una copia isolata fresca dell'esatto commit e tree sorgente, con la stessa versione PRD visibile, dati iniziali e stessi modello/impostazioni dove possibile.
- Arm A è implementazione OpenCode diretta; Arm B è diagnostica OpenCode guardata con script congelati; Arm C è il lifecycle product Vibe tramite `--check`, `--plan`, normale approvazione owner del piano e `--run` sullo stesso run durevole.
- Francesco custodisce casi protetti e rubric indipendente. I worker non vedono mai casi protetti, risposte attese o codice del valutatore. Waiver, skip o risultato non osservato non sono fulfilled.
- Gli audit arm C degli effetti storici fidano solo il registry immutabile `campaign_authorized_roots` scritto atomicamente all'ammissione dello slot (I149): il run corrente deve corrispondere a root fixture canonico esatto e fixture identity registrati, e ogni intento storico si mappa solo attraverso il root registrato per il proprio run nella stessa campagna.
- I fallimenti dell'audit storico sono fallimenti prodotto registrati nello slot; nessun riavvio, sostituzione o riuso automatico dello slot può aggirarli.
- Un intento reviewer read-only per un retry fissa il baseline parent registrato del candidato più recente (I150); la verifica parent del candidato non viene indebolita.
- I passi di verifica del Planner X sono comandi singoli allowlisted senza shell; prompt e validazione vietano metachar shell inclusi `=` e flag come `-count=1`, e piani invalidi sono rifiutati prima dell'esecuzione (I151).
- Il cambio del cap stream misurato A/B è un cambiamento d'ambiente congelato solo per R3; cap raw 64 MiB, reservation preventiva ed esito unknown su stream non osservabili restano in vigore (I152).
- Il report conserva tutti i 45 slot programmati, inclusi fallimenti, timeout, esaurimento budget, abort e unknown. Costo unknown o esito unknown non sono mai riportati come zero o successo.
- Il report finale include consumo USD per riepilogo chiamate, run, arm e intera campagna, insieme a versione/impostazioni, tempi, interventi, fallimenti, unknown, digest evidenze e risultati valutati per run.

## Ratifica

Prima di ogni run misurato, il proprietario deve:

1. registrare impostazioni effettive dei modelli o il loro trattamento provider-default approvato, digest immagine runtime, digest manifest/firma runtime evaluator, script arm B, hash baseline/PRD e roster recovery;
2. verificare la probe USD non conteggiata sul provider;
3. eseguire i gate di test di contabilità, cap/timeout e storico-root a due slot e `make check` da checkout pulito al commit candidato esatto;
4. congelare il testo finale del protocollo e registrare il suo digest SHA-256 nella decisione owner firmata.

Il digest è calcolato su questo documento con la riga del digest stessa omessa. Un cambiamento materiale richiede nuova versione del protocollo e nuovi run ID; i criteri storici non vengono mai rivisti.

## Limiti

- Questo protocollo non dimostra da solo il lifecycle hardened completo, l'accettazione release o sicurezza universale. Il test lifecycle ermetico e i gate live/release restano prerequisiti separati.
- a9/a10 restano in contenimento; la discovery multi-root non risolve i ref privati estranei nella loro source condivisa.

Digest del protocollo canonico inglese (SHA-256, riga digest omessa): e49d0577978f2459ca7e768bf463ac9273d81b62eb52d0e79c8ecfc28dc62a6f
