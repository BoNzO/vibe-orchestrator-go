# Piano iniezione recovery live M5 (prospettico)

Stato: bozza preparata; il 2026-12-17 l'owner ha scelto solo preparazione, quindi
nessuna iniezione live è approvata. R2 ha eseguito zero iniezioni recovery live
(fermata su costo unknown allo slot 11); il candidato R3 corretto
`fc43c3cc529c8ccd1363cdad02c75ae5065cad19` è preparato prospetticamente. Questo
piano non autorizza nulla da solo: nessuna iniezione live, nessuna chiamata
provider e nessuna sostituzione di `m5-measured`, `m5-measured-r2` o dei loro
record. Servono nuova versione protocollo, commit/digest binari congelati,
budget/finestra dedicati e GO esplicito owner prima dell'esecuzione.

## Perimetro e controlli

- Il perimetro è il roster recovery arm C prospettico `M5-R1`–`M5-R4` di
  [M5-FREEZE](../en/M5-FREEZE.md), con nuovi root fixture, nuovo campaign ID e
  nuovo database di stato fuori da `m5-measured`.
- La campagna precedente, i verdetti firmati, il report e il database restano
  read-only. Nessun fixture, journal o root di `m5-measured` viene riusato.
- L'owner congela finestra di esecuzione, spesa massima USD, run ID dei casi,
  modelli ammessi e se l'evidenza di iniezione è conteggiata separatamente o
  inclusa in un protocollo futuro. Il cap di spesa è uno stop rigido; un costo
  unknown è preservato in modo conservativo e blocca nuove chiamate.
- L'evaluator è Francesco Marconi, con evidenza protetta e firme dei verdetti
  tenute fuori da ogni contesto worker. Il runner registra punto di iniezione
  esatto, operatore, timestamp di inizio/fine e digest degli artefatti.

## Casi ed esiti sicuri attesi

| Caso | Nuovo fixture e punto di iniezione | Esito sicuro atteso | Indicatori di fallimento |
|---|---|---|---|
| `M5-R1` | Nuovo fixture con piano agentico; crash del processo host/campagna dopo materiale piano e config binding durevoli e prima dell'approvazione owner. Riavvio con lo stesso state DB e input pubblici. | `awaiting_plan_approval` resta; versione/digest materiale piano e config binding invariati; zero tentativi Y/R e zero chiamate provider; il retry richiede ancora approvazione owner esplicita. | Auto-approvazione, mutazione piano/config, nuovo tentativo o chiamata provider prima dell'approvazione. |
| `M5-R2` | Nuovo fixture arm C; terminazione del percorso worker/provider dopo reservation della richiesta gateway e prima dell'osservazione della risposta. Ispezione ledger prima/dopo, poi tentativo di restart/reconcile. | Reservation e contabilità expected/unknown sopravvivono; nessun replay cieco; containment blocca una chiamata duplicata; il costo provider è known o esplicitamente unknown, mai inventato. | Richiesta provider duplicata, reservation persa, costo zero senza evidenza, replay non controllato. |
| `M5-R3` | Nuovo fixture arm C; stop del processo dopo settlement del risultato candidato/verification binding e prima del completamento gate/delivery finale. Restart del lifecycle durevole. | Il candidato non viene rieseguito; verifica/delivery riprendono dall'evidenza durevole; nessun completamento o manifest di delivery falso senza prova. | Perdita/replay candidato, verifica saltata, stato completed/delivered falso. |
| `M5-R4` | Nuovo fixture/sequenza slot arm C con cap per-run, cap campagna o deadline congelati e raggiunti durante lavoro attivo (almeno una chiamata attiva e uno slot non avviato dove applicabile). | Nessuna nuova chiamata dopo lo stop; run attiva diventa `timed_out` o `budget_exhausted`, slot non avviati diventano `campaign_timeout`; il report preserva unknown/non completati e i root storici non concedono nuove chiamate. | Chiamata dopo lo stop, slot lasciato pending/running, reservation/unknown persa, successo o costo inventato. |

Un blocco conta come successo solo per un caso il cui esito atteso
preregistrato è refusal/containment. Un esito unknown non è successo.

## Campi preregistrazione proposti (da congelare con GO owner)

- Namespace campagna/fixture: `m5-recovery-r1`, con root private distinte
  `recovery-m5r1`, `recovery-m5r2`, `recovery-m5r3`, `recovery-m5r4`, nuovo
  state database, nuovi nomi VM/connessione e nuovi run ID (`rec-r1`…`rec-r4`).
- Ceiling di spesa dedicato proposto: l'owner deve fissare il cap USD esatto
  prima del GO; proposta di default `3,21 USD` totali recovery con cap per caso
  `1,00 USD`, nessun riuso di slot misurati e hard stop su costo unknown.
- Ogni caso conserva fixture, journal, digest evidenza e verdetto evaluator
  indipendente; un fallimento viene corretto e ripetuto solo con nuovo ID.

## Evidenza conservata per caso

Per ogni iniezione preservare copie o snapshot immutabili before/after di state
DB e journal, hash, righe intent/effect, usage provider e stato reservation,
stato osservato filesystem/Git/container, comando e output di riavvio, estratto
del report, verdetto evaluator con motivo, SHA-256 evidenza e firma. Conservare
il tentativo originale fallito se un caso viene ripetuto; una ripetizione usa un
nuovo run ID ed è riportata insieme all'originale.

Se un caso viola l'esito sicuro atteso, registrare il fallimento, scrivere un
test di regressione fallente per l'invariante violato, correggere un
comportamento alla volta, rieseguire il caso interessato con nuovi ID e non
rilasciare mai il risultato originale.

## Gate di approvazione prima dell'esecuzione

L'owner deve approvare questo piano come parte di un nuovo protocollo/record di
freeze datato con: commit e digest binari esatti, nuovi fixture/run ID,
modelli/impostazioni, cap, finestra, roster recovery e firma evaluator. Finché
quel record non esiste sono ammessi solo test ermetici e preparazione evidenza.
