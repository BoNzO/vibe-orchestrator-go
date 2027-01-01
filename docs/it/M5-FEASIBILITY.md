# Nota di fattibilità campagna M5

Stato: preparata dai timestamp dei dry-run non conteggiati R2–R9, 2026-12-17.
**Decisione owner pendente. Nessun run misurato è autorizzato.** Questa nota
non modifica i digest congelati di protocollo, freeze o ratifica.

## Domanda

Prima di preparare i 45 slot misurati, la campagna sequenziale congelata di 15
blocchi e 45 slot può terminare entro la deadline di un'ora? Questa nota misura
la durata osservata, verifica i limiti dell'estrapolazione e registra la
decisione richiesta all'owner.

## Metodo

Fonte: timestamp `campaign_runs` del coordinatore (`started_at` → `stopped_at`)
dai database di stato della campagna non conteggiata `m5-dryrun` per R2–R9. Ogni
blocco è una ripetizione P1-R1 con ordine fisso sequenziale A, B, C. Le durate
includono l'overhead dello slot del coordinatore; non sono la sola latenza del
modello. R2–R9 sono dry-run e non risultati misurati di 45 slot.

| Dry run | Arm A | Arm B | Arm C | Blocco A+B+C |
|---|---|---|---:|---:|
| R2 | 12,71m completed | 8,58m completed | 3,46m failed | **24,76m (1485,4s)** |
| R3 | 4,36m completed | 4,38m failed | pending | incompleto |
| R4 | 3,31m completed | 5,19m completed | 4,40m failed | **12,90m (773,9s)** |
| R5 | 3,06m failed | pending | pending | incompleto |
| R6 | 12,07m completed | 6,29m completed | 4,95m failed | **23,32m (1399,1s)** |
| R7 | 7,21m completed | 5,33m completed | 6,08m failed | **18,62m (1117,3s)** |
| R8 | 8,04m completed | 7,93m completed | 15,92m failed/timeout | **31,89m (1913,6s)** |
| R9 | 10,56m completed | 9,34m completed | 13,29m failed/blocked | **33,18m (1991,1s)** |

R3 e R5 restano evidenza ma sono esclusi dall'estrapolazione dei blocchi perché
A/B si sono fermati prima di avviare tutti e tre gli arm. I sei blocchi
A/B/C-avviati completi sono R2, R4, R6, R7, R8 e R9. L'arm C non ha mai
completato: le sue durate sono quindi lower bound censurati (fallimento
precoce, rework bloccato o timeout guest di 15 minuti in R8), non una stima di
completamento C.

## Calcolo rispetto allo schedule di 45 slot

Il protocollo congelato prevede 5 progetti × 3 ripetizioni × 3 arm = 45 slot in
15 blocchi, in ordine fisso, con deadline di campagna di un'ora.

Per i sei blocchi A/B/C-avviati (n = 6):

- tempo totale blocchi: 1446,70s;
- media: **24,11 min/blocco** (`1446,70s / 6`);
- mediana: **24,04 min/blocco**;
- intervallo osservato: **12,90–33,18 min/blocco**.

Estrapolazione sequenziale a 15 blocchi in ordine fisso:

| Base | Per blocco | 15 blocchi | Esito vs deadline di un'ora |
|---|---:|---:|---|
| Minimo osservato | 12,90m | 3h13m | supera di 3,2× |
| Media osservata | 24,11m | 6h02m | supera di 6,0× |
| Mediana osservata | 24,04m | 6h01m | supera di 6,0× |
| Massimo osservato | 33,18m | 8h18m | supera di 8,3× |

Per stare in 60 minuti con 15 blocchi servirebbe una media di **≤4,00 min** per
blocco, circa 80 secondi per arm. Il blocco osservato più veloce è 12,90
minuti. Alla mediana osservata un'ora contiene circa 2,5 blocchi (~7–8 slot
avviati), non 45; al blocco più veloce osservato circa 4,65 blocchi (~13–14
slot avviati). Questo ignora inoltre che C non ha completato e aggiungerebbe
tempo.

**Esito:** i dati disponibili non sostengono che 45 slot possano terminare
entro la deadline congelata di un'ora. Il coordinatore può fermarsi
correttamente alla scadenza, ma quello stop non dimostrerebbe le soglie del
benchmark.

## Limiti dell'estrapolazione

- Il campione è descrittivo (n = 6 blocchi completi-avviati), non una garanzia
  statistica; non si fa alcuna affermazione sulle distribuzioni future di
  latenza del provider.
- È stato esercitato solo P1-R1; P2–P5 non sono stati misurati e possono avere
  durate diverse.
- Le durate C sono lower bound right-censored: nessun arm C ha completato e un
  completamento pieno potrebbe durare più del fallimento/blocco/timeout.
- I timestamp includono l'overhead del coordinatore/slot e l'esatto setup dei
  dry-run; un setup misurato può differire nell'overhead tecnico. Questo non
  spiega un divario di 3,2× nemmeno al blocco osservato più ottimistico.
- L'ordine fisso è sequenziale nel protocollo e nel driver attuali. Eseguire
  slot in parallelo sarebbe un cambiamento materiale di protocollo/design e non
  viene assunto qui.
- L'evidenza R2–R9 resta preservata invariata; non è ammessa alcuna modifica
  retroattiva di risultati o criteri.

## Decisione richiesta all'owner

Questa nota richiede una decisione esplicita dell'owner prima di preparare la
campagna misurata o cambiare un input materiale del protocollo:

1. **Mantenere la deadline congelata di un'ora.** La campagna misurata di 45
   slot non può completare entro essa; il coordinatore si fermerebbe alla
   scadenza e gli slot non completati resterebbero fallimenti/timeout espliciti.
   Con questa opzione non è possibile dimostrare le soglie del benchmark
   avviando la campagna attuale, quindi va confermato il NO-GO esistente e non
   va speso budget per osservare lo stop.
2. **Approvare prospetticamente una nuova versione del protocollo.** Specificare
   una nuova deadline di campagna (e ogni altro cambiamento materiale) prima di
   qualsiasi run misurato. I digest di protocollo, freeze e ratifica devono
   essere aggiornati insieme nella Fase 7; R2–R9 restano evidenza storica dei
   dry-run e non vengono mai rivisti retroattivamente. I restanti prerequisiti
   vanno poi chiusi sotto la nuova versione.

**Decisione owner (2026-12-17):** opzione 2, una nuova versione prospettica del
protocollo, con **deadline di campagna di 12 ore**. Il vecchio valore di un'ora
è superato prospetticamente; R2–R9 restano evidenza storica invariata dei
dry-run. I digest di protocollo, freeze e ratifica devono essere aggiornati
insieme prima di qualsiasi campagna misurata e i restanti prerequisiti devono
chiudersi. Nessuno slot misurato è ammesso finché non viene registrato un GO
finale dell'owner sulla nuova versione.
