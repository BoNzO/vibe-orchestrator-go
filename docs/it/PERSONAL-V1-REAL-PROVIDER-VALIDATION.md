# Validazione personal-v1 con provider reale

Questa nota registra la prima validazione con provider reale del lifecycle
autonomo `personal-v1` prodotto dal commit `2ec4e00` (Fase 3 di
stabilizzazione, branch `rc3-integration`). Non modifica codice di prodotto:
registra i risultati osservati, le run riuscite, un rifiuto fail-closed e i
passi operativi richiesti dall'ambiente.

## Configurazione fissa

Entrambe le run riuscite hanno usato lo stesso baseline
`a067f47dfca0ff90c59342c954efc14a9be64ede`, lo stesso PRD (fixture greeting),
gli stessi test protetti e la stessa policy, con questo profilo fisso:

| Impostazione | Valore |
| --- | --- |
| Planner, developer, reviewer | `vibe-gateway/deepseek-v4.1-flash` |
| `provider_max_requests` | 20 per intent |
| `provider_max_cost_usd` | 3.21 per intent |
| `max_cost_usd` | 10.0 per run |
| `recovery_reserve_usd` | 0.01 |
| `max_input_tokens` / `max_output_tokens` | 2000000 / 100000 |
| `max_attempts` / `max_replans` | 1 / 0 |
| `max_wall_seconds` | 900 |
| `wall_semantics` | `active-v2` |

Il tetto run di 10.0 USD limita le prenotazioni conservative per richiesta; il
costo monetario osservato di ciascuna run riuscita e' stato inferiore a
0,008 USD.

## Risultati

| Run | Esito | Candidato | SHA-256 delivery manifest | FR-01 / FR-02 |
| --- | --- | --- | --- | --- |
| `personal-06` | completed | `ea7d9bbfed403b47ee9a13b7cc56f4ca3cd04873` | `2c103968b0cdf5c3474084beb12b9d5de24ba6212575ace25b0bcc10273ee4c4` | VERIFIED / VERIFIED |
| `personal-07` | completed | `3ed692ac3338c12b51ce5652c045cc3b8f3aad9d` | `667b0bc157367e451c2a9dac4018b2d69dbbe84f433503fa7bbb40e482005f46` | VERIFIED / VERIFIED |
| `personal-08` | blocked (fail-closed) | nessuno | nessuno | rifiutata |

Conteggi journal per `personal-06` e `personal-07`: 7 intenti (6 completed,
1 aborted iniziale), 29 richieste, 7 grant revocati, 0 incidenti aperti,
0 effect expected, 0 approval pendenti. Costo osservato: 0,0078136 USD per
`personal-06` e 0,0075229 USD per `personal-07`. Digest criteria:
`0f3b54edf3d8aeba8356fe4fcb751f939866ef4defb9305ede2ab78aa5c3de5b`
(`personal-06`) e `fb66726b703aa6ed8198c623214481c7af4aa666dcaf10abcc2489aba139666c`
(`personal-07`).

`personal-08` si e' fermata in stato `blocked` dopo un'iterazione con
l'errore esatto `orchestrator: task approval requires complete functional
coverage: proof_tampered for FR-01: invalid or conflicting evidence
binding`. La policy richiedeva correttamente il binding di FR-01 al check
run-scope `trial-fr01`. Il reviewer aveva indicato la prova di requisito
corretta; il supervisore build ha copiato il riferimento del gate task. Il
controllo ha rifiutato la claim incoerente in modo fail-closed. La gestione
delle risposte di review e' stata corretta nel commit `7b3ff67` con una
regressione sulla claim esatta e una richiesta di correzione limitata entro
il budget di retry autorizzato. La verifica di ripetibilita' (tre successi
consecutivi) resta aperta e ripartira' su un nuovo commit con configurazione
fissa.

## Ripetibilita' su `8f051ca`

Dopo il fix, tre run consecutive con provider reale sono terminate sul commit
`8f051ca` con fixture, stato e identita' di run nuovi e lo stesso profilo
fisso indicato sopra. Ogni run ha rispettato tutti i criteri di successo:

| Run | Candidato | SHA-256 delivery manifest | Intenti (completed/aborted) | Richieste | USD osservati | Grant revocati |
| --- | --- | --- | --- | --- | --- | --- |
| `personal-09` | `553ddb62db53d0b2885721c2b4a8be2d68b87a3e` | `2405a67816fcd1f70c77307ebb141aeb5f080fe4bd6734482e0f12424a8a6e40` | 7 (6/1) | 30 | 0.0064325 | 7 |
| `personal-10` | `a9a9ac52fbaebde0a7be2bc791f2487817e883f6` | `401a2cb5b7ea8bfc346e0ef0351a630a4e162abdf2f6c2c61ad1e646d4590238` | 9 (6/3) | 38 | 0.0103471 | 9 |
| `personal-11` | `038c4c3245170f985de1f8ab108400c20bf4e979` | `738723d78e189a8681d676ae435735345eaaa48d199742ea326e9c59d1f4c854` | 9 (8/1) | 38 | 0.0092392 | 9 |

FR-01 e FR-02 risultano VERIFIED nei tre delivery manifest, con 0 incidenti
aperti, 0 effect expected e 0 approval pendenti in ciascun journal. Il
conteggio di ripetibilita' su `8f051ca` e' 3/3; `personal-06` e `personal-07`
restano evidenze valide per il commit precedente `2ec4e00`.

## Prima prova su un repository reale

Per il primo compito di sviluppo su un repository Go reale e' stato usato un
piccolo bug reale: `github.com/spf13/pflag` al baseline
`c0c50b8b06a4356ae30eb663acf99017bf26d88b`, dove `BoolSlice` accetta valori
booleani con spazi in `Set` ma non in `SliceValue.Append` e
`SliceValue.Replace`. OpenCode ha prodotto in sola lettura la scheda del
compito dal repository; i test di accettazione protetti fallivano sulla
baseline e passavano sul fix a monte. Fixture, policy, test protetti e
profilo fisso sono restati gli stessi con identita' di run e stato nuovi.

| Run | Commit | Esito | Candidato | SHA-256 manifest |
| --- | --- | --- | --- | --- |
| `real-pflag-01` | `e8a37b7` | blocked (fail-closed) | nessuno | nessuno |
| `real-pflag-02` | `6ddca24` | completed | `765f49e93be599e00632f16688aebe56945b053d` | `4a64e2c4337d186dc66e381011be2fdb351de1f69828393d12bc2ca5d6d1da77` |

`real-pflag-01` si e' fermata al gate di approvazione con `proof_tampered
for FR-01: invalid or conflicting evidence binding`: le due review di
approvazione citavano prova e file di test corretti ma riferimenti di
implementazione diversi per FR-01 (`(*boolSliceValue).Append` contro
`boolSliceValue.fromString`), e il controllo salvava entrambe. Il commit
`6ddca24` valida i riferimenti di implementazione sul candidato verificato
del task, inclusi i riferimenti Go con receiver qualificato, e richiede una
sola correzione limitata quando una review di approvazione confligge con la
review indipendente; un conflitto persistente resta bloccato. Il percorso di
correzione e' coperto dalla regressione offline.

`real-pflag-02` e' terminata con un tentativo e 3 manifest di verifica
passed. FR-01 e FR-02 sono VERIFIED sul candidato `765f49e9`; entrambe le
review di approvazione erano gia' concordi sui riferimenti con receiver
qualificato, quindi non e' servita correzione live. Journal: 8 intenti (5
completed, 3 aborted), 34 richieste, costo osservato 0,0173183 USD, 8 grant
revocati, 0 incidenti aperti, 0 effect expected, 0 approval pendenti. Il
diff del candidato e' una riga in `bool_slice.go` piu' due test di
regressione in `bool_slice_test.go`; OpenCode l'ha esaminato in sola lettura
accettandolo per il repository reale. La preparazione dopo il fix ha
richiesto circa 3 minuti e la run 1 minuto 55 secondi (23:08:16-23:10:11).

Un secondo compito reale e' arrivato dal backlog di issue aperte dello stesso
repository (issue #582: valori CSV multi-record persi dopo il primo record).
I test protetti `TestStringSliceMultilineCSVAcceptance` (FR-01) e
`TestIPSliceMultilineCSVAcceptance` (FR-02) fallivano sulla baseline e
passano sul candidato consegnato.

| Run | Commit | Esito | Candidato | SHA-256 manifest |
| --- | --- | --- | --- | --- |
| `real-pflag-03` | `29caf07` | completed | `a5a592435b261fc855ca1f96d627cb5296365635` | `884325ad3a2525e02c535234fcb9d4adda71b12f74dcd54fb4d810dc1ebbf052` |

FR-01 e FR-02 sono VERIFIED sul candidato `a5a59243`; 1 tentativo e 3
manifest di verifica passed. Il candidato modifica `readAsCSV` in
`string_slice.go` per leggere tutti i record CSV e aggiunge test in
`string_slice_test.go` e `ip_slice_test.go`; le due review di approvazione
erano concordi e la review in sola lettura di OpenCode ha accettato il diff.
Journal: 6 intenti (3 completed, 3 aborted), 35 richieste, costo osservato
0,0294 USD, 6 grant revocati, 0 incidenti aperti, 0 effect expected, 0
approval pendenti. L'esecuzione ha richiesto 1 minuto 41 secondi
(23:20:42-23:22:23). Il lavoro attivo attorno alla run circa 10-11 minuti:
selezione issue e test bozza circa 2 minuti, scheda OpenCode circa 1 minuto,
configurazione fixture circa 3,5 minuti, piano e approvazione circa 2 minuti,
verifica della consegna circa 2,5 minuti.

E' stato poi misurato un flusso diretto OpenCode sullo stesso compito: una
sessione nuova e headless su una copia pulita della baseline, con lo stesso
PRD e gli stessi test di accettazione e senza il diff Vibe, ha concluso in
12 secondi end-to-end con test verdi e un fix equivalente in un solo file.
Non ha aggiunto test di regressione perche' il PRD non li chiedeva; il piano
Vibe si'. La preparazione dei test, circa 2 minuti, e' comune a entrambi i
flussi ed e' riportata a parte. Il confronto riguarda flussi con requisiti di
consegna diversi: per piccoli fix come #582 OpenCode diretto e' la scelta
pratica, mentre Vibe si adatta a compiti che richiedono approvazione
esplicita, isolamento e prove di consegna verificabili.

## Evidenze

- `~/VibeTrial-personal-06` — stato, configurazione, delivery manifest e log
  del primo successo (creato originariamente in `~/VibeTrial`).
- `~/VibeTrial-personal-07` — stato, configurazione, delivery manifest e log
  del secondo successo.
- `~/VibeTrial-personal-09`, `~/VibeTrial-personal-10`,
  `~/VibeTrial-personal-11` — stato, configurazione, delivery manifest e log
  completi dei tre successi di ripetibilita' su `8f051ca`.
- `~/VibeTrial-personal-08-failed` — stato e log preservati del rifiuto
  fail-closed, con `SHA256SUMS` per i log archiviati.
- `~/VibeTrial-real-pflag-01-failed`, `~/VibeTrial-real-pflag-02` e
  `~/VibeTrial-real-pflag-03` — stato, configurazione, stages, candidato,
  delivery manifest e log completi delle prove su repository reale, con
  `SHA256SUMS` per i log archiviati.
- `~/VibeTrial-direct-opencode-03` — confronto diretto OpenCode per la issue
  #582: prompt, log della run, diff del candidato e `SHA256SUMS`.
- `~/VibeTrial-personal-attempt1` .. `~/VibeTrial-personal-attempt5` —
  tentativi di avviamento conservati come evidenza; documentano le
  correzioni di configurazione (budget input sopra il cap per richiesta,
  tetto costo che copre le prenotazioni per richiesta, prenotazioni
  worst-case piu' economiche per i modelli).
- `~/VibeTrial-run1`, `~/VibeTrial-run2`, `~/VibeTrial-run3`,
  `~/VibeTrial-negative` — prova verticale precedente `trial-v1` sintetica e
  prova negativa, non toccate.

## Interventi operativi osservati

1. Una fixture appena ricreata richiede il riavvio della VM `vibe-trial-01`
   affinche' il mount `/fence` segua la directory condivisa ricreata.
2. Tra run pulite vanno svuotati il runtime della VM (container e network
   nello storage dedicato) e la directory output di staging
   `stages/.outputs`; stato journal, authority e continuity vengono ricreati
   per ciascuna identita' di run.
3. La chiave provider usata per le run era un file privato temporaneo fuori
   dalla radice condivisa ed e' stato rimosso al termine; nessuna
   configurazione con token e' nel repository.
4. La sessione OpenCode era confinata dal sandbox macOS e non poteva
   scrivere worktree o home; VibeGO ha eseguito direttamente queste run
   operative con il GO dell'owner. Nessun codice di prodotto e' stato
   modificato.
