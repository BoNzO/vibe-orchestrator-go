# ADR 0050 — Isolamento campagne, guasti infrastrutturali e politica di sostituzione limitata

Status: **ACCETTATO (2026-12-26) — ratifica owner registrata in
`docs/en/M5-OWNER-DECISION-ADR0050.md` con condizioni vincolanti.**
L'implementazione offline T09–T10 è autorizzata alle condizioni ivi riportate;
la continuazione diagnostica live e tutte le qualificazioni live restano
sospese durante il consolidamento. Restano vigenti le regole fail-closed/zero
unknown di default.

## Contesto

Il ledger campagne e il gateway M5 sono intenzionalmente fail-closed:

- il ledger registra una prenotazione prima dell'invio provider e rifiuta
  prenotazioni/ammissioni quando esiste un costo unknown irrisolto nella run o
  nella campagna (`ErrCostUnknown`); la scadenza della deadline marca gli slot
  pending come timed out e le chiamate expected come unknown;
- il gateway prenota prima della chiamata upstream; un errore di stream senza
  usage terminale lascia la richiesta expected/unknown, mantiene la riserva
  esposta, marca l'autorizzazione uncertain e rifiuta il replay; la policy
  effettiva è stop globale della campagna su unknown, incidente aperto o
  intento pendente;
- una run possiede journal durevole, storia intenti/effetti e fixture root; i
  guasti infrastrutturali non sono oggi isolati dal ledger globale della
  qualificazione.

Evidenze osservate R67–R69 (`evals/failures/catalog.json`):

- R67 slot 6 P3-R2: reset TCP upstream dopo l'inizio risposta; chiamata
  unknown/riserva 0.108134 USD, incidente `launch_uncertain`, intento pendente,
  campagna fermata, slot 7–15 pending.
- R68 slot 4 P4: reset TCP prima degli header; chiamata unknown/riserva
  0.108134 USD, incidente `launch_uncertain`, intento pendente, campagna
  fermata, slot 5–15 pending.
- R69 slot 2 P2: il provider ha rifiutato con HTTP 429 `GoUsageLimitError`
  (quota settimanale Go) durante una review; il gateway ha registrato il
  rifiuto, la richiesta è rimasta unknown con riserva 0.557056 USD, intento
  authorized, attach fallito, campagna fermata, slot 3–15 pending; nessuna
  riga incidente esecuzione.
- R63 slot 3 P4: lettura stream upstream scaduta dopo 204 s senza marker
  terminale/usage; unknown/pendente e stop campagna. Il timeout da sleep host
  R58 slot 6 fu corretto con watchdog wall-clock I194; il reset HTTP/2 R59
  slot 4 fu corretto con trasporto HTTP/1.1. I reset di trasporto ricorrono
  comunque sul percorso rete/provider attuale.

Esempio puramente illustrativo di fragilità (non stima di affidabilità del
provider): con 1.500 chiamate indipendenti e probabilità costante `p` di
interruzione per chiamata, la probabilità di nessuna interruzione è
`(1-p)^1500`: a `p=0,05%` è 47,2%, a `p=0,10%` è 22,3%, a `p=0,20%` è 5,0%.
Gli errori reali possono essere correlati.

La regola zero unknown resta requisito di release: una campagna con costo
unknown irrisolto non diventa GO LIVE aprendo un nuovo dominio. Un nuovo
dominio non prova che una richiesta precedentemente forse inviata non sia stata
eseguita. Non si presuppone un'API di riconciliazione del provider.

## Decisione richiesta

L'owner deve decidere i seguenti punti prima di ogni modifica di policy o
codice (implementazione T09/T10/T11):

1. **Eventi ammissibili a sostituzione.** Confermare se una sostituzione
   limitata è ammessa. Se sì, solo eventi deterministici con prova che nessuna
   richiesta provider è stata inviata e nessuna incertezza/costo esiste (per
   esempio fallimento locale pre-invio dopo prenotazione, con rilascio
   prenotazione esplicito e auditato) possono qualificarsi. Reset/timeout di
   stream o attach fallito dopo un possibile invio **non** sono ammissibili:
   restano unknown e bloccano.
2. **Rifiuto esplicito provider.** Decidere se un rifiuto esplicito non-200 con
   risposta autorevole e nessun usage (es. HTTP 429 quota R69) possa essere
   regolato deterministicamente a costo zero oppure debba restare unknown.
   Questo ADR raccomanda di lasciarlo unknown finché non esiste una prova
   autorevole di billing/riconciliazione; cambiarlo richiede decisione owner
   esplicita e nuovi test.
3. **Limiti di sostituzione e scoring.** Se ammesse: al massimo una sostituzione
   per slot logico ammissibile e due per qualificazione; regola di
   ammissibilità deterministica congelata prima del punteggio; nuovi ID
   esecuzione, root, fixture, VM e journal; collegamento immutabile
   all'originale; preservare esito originale e tutti i costi fisici;
   contabilizzare tutte le riserve aperte e la spesa aggiuntiva nel cap
   globale; nessun reset deadline; definire in anticipo come le esecuzioni
   fisiche concorrono ai 15 slot logici; vietare la scelta del migliore tra
   candidati; un unknown/guasto irrisolto resta nel registro e blocca il GO se
   in uno slot di qualificazione.
4. **Prosecuzione diagnostica dopo quarantena locale.** Decidere se è
   autorizzata una continuazione diagnostica isolata dopo quarantena locale.
   Se sì, richiede protocollo prospettico, root/ledger/garanzie contabili
   separate, nessuna promozione a punteggio di qualificazione e preservazione
   della campagna bloccata originale; nessun replay di chiamata incerta.
5. **Standard di evidenza provider.** Se in futuro si rivendica una prova di
   riconciliazione esterna, specificare l'evidenza autorevole nativa accettata;
   non inventare API né marcare unknown come regolato senza prova.

## Proposta da ratificare (non ancora vigente)

- Mantenere stop globale e zero unknown come default per il prossimo pacchetto
  di qualificazione. Non implementare repliche o continuazione isolata finché
  l'owner non registra una decisione esplicita sui punti sopra.
- Se in futuro approvata la sostituzione limitata, implementare solo la classe
  pre-invio/nessun-usage dimostrata con rilascio ledger esplicito,
  collegamento immutabile originale → sostituzione, contabilità nel cap globale
  e rifiuto di tutti i casi trasporto/attach/429 ambigui. Nessuna sostituzione
  può convertire unknown in observed per assunzione.
- Se in futuro approvata la continuazione diagnostica, isolarla in
  journal/dominio operativo separato mentre il coordinatore globale mantiene
  ordine congelato, identità slot logico, registro evidenze ed esposizione
  costi; nessuna nuova ammissione può duplicare uno slot logico esistente e
  nessun filtro per run può aggirare la quarantena unknown globale.

## Matrice decisionale fissa per l'implementazione dopo ratifica

| Evento accertato | Trattamento |
|---|---|
| Gate funzionale rosso o REWORK fondato | Correzione entro budget produttivo |
| Tentativi produttivi esauriti | FAIL prodotto definitivo, nessuna replica infrastrutturale |
| Piano invalido | Retry solo nei casi/limiti già autorizzati |
| Mancato invio dimostrato | Eventuale retry limitato registrato per protocollo, solo se ratificato |
| Terminale e usage completi e verificati | Settlement deterministico, una sola contabilizzazione |
| Reset/timeout dopo possibile invio senza usage | Unknown, riserva mantenuta, quarantena, nessun replay |
| Attach fallito | Accertare identità, terminazione, effetti e stato upstream separatamente |
| Worker potenzialmente attivo | Quarantena, nessun nuovo lavoro nel dominio coinvolto |
| Evidenza alterata, isolamento violato o budget globale esaurito | Stop globale |
| Stato ambiguo | Mantenere blocco e registrare prova mancante |
| Rifiuto esplicito HTTP non-200 senza usage | Regola attuale: unknown; eventuale settlement solo con decisione owner esplicita |

## Conseguenze e gate di implementazione

- T09 (isolamento journal), T10 (accounting globale/ammissione), T11 (fault
  injection) restano bloccati su questa decisione owner; nessun cambio policy
  in questo passo di consolidamento.
- Il comportamento fail-closed attuale resta coperto dai test gateway/storage;
  ogni futuro cambiamento deve aggiungere test rossi per pre-invio,
  post-prebooking, reset pre-header, reset mid-stream, rifiuto esplicito 429,
  attach attivo/uscito, restart/recovery idempotente, cap/riserve e rifiuto
  replay non autorizzato.
- Root R67/R68/R69 e precedenti restano preservate e mai riusate o
  riqualificate.
