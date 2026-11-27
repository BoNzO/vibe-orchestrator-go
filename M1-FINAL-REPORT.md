# M1 Final — Accettazione tecnica (28 novembre 2026)

**STATO ATTUALE: M1 Execution Integrity tecnicamente accettata dall'Architect nel perimetro offline personal-first verificato.** Il verdetto è successivo al report e al diff conclusivi del 28 novembre 2026. L'accettazione tecnica della milestone non equivale ad accettazione funzionale dei task, del prodotto o della release hardened v1. D1–D52, ADR 0020–0026, HARDENING-SPEC e RELEASE-ACCEPTANCE restano invariati.

| Limite residuo | Stato dopo l'accettazione M1 |
|---|---|
| Fencing remoto | Non dimostrato; blocker di release dove è obbligatorio recuperare operazioni remote ambigue. ADR 0026 impone quarantena persistente senza sblocco automatico. |
| Journal legacy non registrati | Nessuna adozione automatica; occorre riconciliazione trusted prima di un eventuale ingresso nel dominio. |
| Autorità del dominio | Locale, per controller cooperanti dello stesso account OS; nessuna attestazione remota o garanzia distribuita. |
| Rollback simultaneo | Nessuna garanzia contro rollback simultaneo di tutte le risorse attendibili. |
| M2–M5 | Funzionalità e prove ancora da implementare/validare; release acceptance invariata. |

## Finding della quinta review: confermato e corretto

Il test end-to-end `TestOfflineVerifiedAbortAllowsNextRun` ha riprodotto prima della correzione l'errore `discovery: candidate without verified current output`: dopo SIGKILL in `before.candidate`, il recovery produceva un abort verificato ma `AuditIdle` trattava il candidate effect `expected` storico come un candidato corrente incompleto. La regressione iniziale era quindi **RED**. Dopo la correzione, il test è **PASS**: il controller riapre il journal, ammette una nuova run nello stesso dominio e workspace, conclude la pipeline offline senza rilanciare il vecchio attempt, e conserva checkpoint, staging, output, prova di preservazione e checkout canonico del primo intent. Il test altera poi la prova storica nella propria fixture temporanea e dimostra che una terza ammissione è respinta prima di create/start.

La discovery ora accetta il solo candidate effect storico `expected` senza ref se l'intento è `settled/aborted` nel journal, la receipt durevole è presente, `VerifyAborted` verifica indipendentemente archivio e manifest di preservazione, e il ref candidato atteso è assente. Il normale inventario di Git, filesystem e runtime resta obbligatorio. La prova manomessa fallisce chiusa; gli intent aborted non sono ignorati in modo generico. La fixture Podman locale conserva più container storici con ID immutabili distinti, così la seconda run non sovrascrive l'evidenza della prima.

| Verifica aggiunta | Esito reale | Evidenza |
|---|---|---|
| Abort `before.candidate`, riavvio, nuova run stesso dominio/workspace | PASS | `TestOfflineVerifiedAbortAllowsNextRun`; inizialmente RED con l'errore sopra, poi PASS; intento storico aborted, attempt unknown, task blocked, nuovo intento completed, checkout canonico invariato. |
| Tutte le 11 finestre di abort sicuro | PASS | `TestOfflineProductCrashMatrix`: per ognuna, una nuova run autorizzata completa dopo il recovery; esattamente una nuova create/start e nessun replay dell'attempt interrotto. |
| Tutte le 6 finestre remote-uncertain | PASS per contenimento | Stessa matrice: nuova run respinta, zero nuove create/start; quarantena e operazioni runtime non acknowledged restano bloccanti secondo ADR 0026. |
| Integrità delle evidenze storiche | PASS per rifiuto | Prova di preservazione manomessa nella fixture: nuova admission respinta prima del runtime. |
| Podman rootless reale dopo abort | PASS | `TestLiveCLIOfflineCrashRecovery/before.candidate`: resume abort, nuova run live completata nello stesso dominio, artifact storici invariati; tutti i cinque sottocasi live PASS (57,02 s). Inventario container finale vuoto. |

Precondizioni live verificate prima dei test: `podman-machine-default` rootless `true`, inventario container vuoto, ID locale `sha256:4e274d34fd8019cce58bf0812eec34500f0a1bfa1dd175a56275614eb250e415` esatto. Nessun pull e nessun uso della connessione root. Le cinque fixture conservate sono `vibe-m1-live-crash-951480877` (after.create), `vibe-m1-live-crash-1909007055` (after.start), `vibe-m1-live-crash-2744079755` (before.candidate), `vibe-m1-live-crash-229773098` (before.evidence), `vibe-m1-live-crash-2528892302` (after.completion). Sono stati rimossi soltanto i container creati da questi test, dopo il salvataggio delle evidenze.

La quarantena per effetti remoti ambigui resta indefinita in assenza di fencing verificato. Questo è **contenimento verificato**, non recupero di tali operazioni. La verifica funzionale del task e i criteri di release M2–M5 restano separati. L'owner ha autorizzato esclusivamente il commit locale della baseline; merge, push e deploy restano esclusi.

File toccati da questa regressione: `internal/recovery/discovery/discovery.go`, `internal/recovery/sqlitejournal/journal.go`, `internal/recovery/offline/pipeline.go`, `internal/cli/offline_crash_test.go`, `internal/cli/offline_live_test.go`, `docs/en/INVARIANTS.md`, `docs/it/INVARIANTS.md`, `docs/en/PROJECT-CONTRACT.md`, `docs/it/PROJECT-CONTRACT.md`, `README.md`, `README.it.md`, questo report e il diff cumulativo. Nessuna nuova migrazione. La matrice requisiti/test/evidenze complessiva e l'elenco dei file M1 precedenti seguono nelle sezioni storiche.

**Verdetto tecnico M1: ACCETTATA dall'Architect.** Il gate conclusivo sul codice corrente è **GATE GREEN**, coverage **80,8%** con floor **79%** invariato e nessuna funzione produttiva non eseguita. Questo verdetto riguarda i criteri M1 verificati; non equivale ad accettazione della release, dei task o della recovery di operazioni remote ambigue senza fencing.

Durante il commit della baseline, il pre-commit hook ha riprodotto un errore dei test Git dei worktree: Git aveva passato `GIT_INDEX_FILE` relativo ai repository temporanei. Il test `TestWorktreePreservesChanges` è stato riprodotto RED con quella variabile ed è PASS senza di essa. Il hook ora rimuove la sola variabile ereditata prima di eseguire il gate completo; nessun controllo viene saltato.

### Output completo di `make check` dopo il consolidamento (28 novembre 2026)

```text
./scripts/check

==> gofmt -l
ok: format

==> go mod tidy
ok: modules tidy

==> go build
ok: build

==> go vet
ok: vet

==> golangci-lint
ok: lint

==> staticcheck
ok: staticcheck

==> deadcode
ok: deadcode

==> docs contract
ok: docs

==> dashboard UI
ok: dashboard UI

==> go test -race
ok: tests
ok  	github.com/BoNzO/vibe-boilerplate-go/internal/web	31.387s	coverage: 17.0% of statements in ./...
ok  	github.com/BoNzO/vibe-boilerplate-go/internal/workspace	31.832s	coverage: 6.3% of statements in ./...
ok  	github.com/BoNzO/vibe-boilerplate-go/tests	54.213s	coverage: 0.7% of statements in ./...
ok  	github.com/BoNzO/vibe-boilerplate-go/tests/live	4.061s	coverage: 0.0% of statements in ./...

==> coverage
ok: coverage 80.8% (floor 79%)
ok: no unexecuted production functions

==> coverage floor ratchet
ok: coverage floor ratchet

==> gitleaks
ok: secrets

==> govulncheck
ok: vuln

GATE GREEN
```

## Evidenze della proposta precedente all'accettazione

Il 27 novembre i criteri tecnici M1 erano stati proposti PASS per validazione indipendente. Il gate era GREEN, coverage 80,7% su floor 79% invariato; quello conclusivo del 28 novembre è riportato sopra. Questa sezione conserva le evidenze presentate prima del verdetto dell'Architect e non ne modifica lo stato attuale. La release non è accettata: M2–M5 e il blocker di fencing remoto restano distinti. Il commit della Definition of Done resta pendente per divieto dell'owner.

| Requisito M1 | Stato tecnico verificato | Test / prova | Limite |
|---|---|---|---|
| Abort precoce, audit e bookkeeping | PASS | `TestOfflineProductCrashMatrix`: 11 finestre, intento settled/aborted, manifest di preservazione verificato, attempt unknown, task blocked, due resume idempotenti | Nessun output/candidato o approvazione del task inventati. |
| Riconciliazione di effetti parziali | PASS dove verificabile | Stessa matrice: checkpoint ref osservato direttamente, staging/output preservati, candidato Git verificato contro parent e scope del task dopo import | Se effetti o integrità non sono verificabili, admission resta bloccata. |
| Remote-uncertain | Contenimento PASS | 4 finestre create/start e test `TestOfflineKilledDuringRemoteOperation`, live after.create/after.start | Quarantena indefinita senza fencing (ADR 0026), non recovery automatica. |
| Rollback SQLite nello stesso inode | PASS per prefisso audit confermato | `TestOfflineDomainDetectsInPlaceJournalRollback`: ripristino di un file SQLite precedente nello stesso inode rifiutato | L'impronta sigillata copre eventi confermati; dopo SIGKILL gli eventi più recenti non sigillati richiedono discovery indipendente. Host amministratore ostile o rollback simultaneo di tutte le risorse attendibili non coperti. |
| Due esecuzioni isolate sequenziali | PASS | `TestLiveCLIOfflineScheduler`: `intent_bb3t632e45h23h18k290` candidato `75edadc36f9def1b7e054deb518634b2cec8e9f3`; `intent_mc870g8c6nch2bqskvdg` candidato `012d111d0283aa629c9c0a32cb6b7bd534c44532` | Task acceptance distinta da execution success. |
| Crash live Podman | PASS | `TestLiveCLIOfflineCrashRecovery`: after.create, after.start contenuti; before.evidence, after.completion recuperati. Fixture conservate: `vibe-m1-live-crash-2766426770`, `vibe-m1-live-crash-783491849`, `vibe-m1-live-crash-70089176`, `vibe-m1-live-crash-1956409706` | Inventario container finale vuoto; solo container dei test rimossi. |

Classificazione dei 28 SIGKILL: **A/B verificati e abortiti**: before/after.intent, before/after.checkpoint, before/after.authorization, after.export, before/after.termination, after.output, before.candidate (11). **Risultato verificato e recuperato**: after.candidate e before/after.evidence, settlement, binding, completion, bookkeeping (11). **Ambigui, fail-closed**: before.export, before/after.create, before/after.start, before.output (6). Il test ripete il resume due volte, confronta le chiamate create/start, preserva il checkout canonico e gli stage interrotti. La classificazione dipende da evidenze dirette e dal claim trusted; il test legacy senza claim continua a rifiutare l'assenza dello stage dopo autorizzazione.

La riconciliazione del checkpoint verifica il ref Git prima di registrare un acknowledgment mancante. La riconciliazione del candidato verifica parent commit e file cambiati contro `expected_files` del task prima di associare il risultato. Il watermark dell'autorità è append-only, sincronizzato prima della risposta del comando e verificato prima di usare SQLite a ogni ingresso offline. Il crash fra commit e sigillo non riscrive il watermark: la precedente impronta resta valida mentre discovery verifica gli effetti trattenuti. Nessuna cancellazione o replay automatico.

I criteri H01–H07 e la separazione M1/M2–M5 restano riportati nella sezione storica seguente; H03 gateway, H04 gates/reviewer, H05 budget completi, H06 delivery e H07 benchmark restano milestone successive. L'assenza di fencing per mutazioni remote ambigue resta un blocker di release laddove il recupero sia obbligatorio. Nessun criterio di release è stato modificato. Nessun commit, merge, push o deploy; il Conventional Commit della Definition of Done resta pendente per divieto dell'owner.

## Archivio delle revisioni precedenti — verdetti superati

### Revisione del 27 novembre: NO-GO storico

Data: **2026-11-27**. Questa sezione aggiorna la verifica del 26 novembre riportata più sotto. La missione P0 non è chiusa: P0.1 non ha ancora abort sicuro e bookkeeping per i crash precoci; P0.2 non dimostra il rifiuto del rollback dei contenuti SQLite nello stesso inode. Le prove di contenimento non sono presentate come recovery. Il gate definitivo sul codice corrente è GREEN con coverage 80,9% e floor 79% invariato. Il gate precedente era RED per una regressione nei diagnostici di `offline execute`, corretta prima della ripetizione finale.

| Criterio M1 ROADMAP / HARDENING-SPEC H02 | Stato | Test/evidenza attuale | Limite |
|---|---|---|---|
| Ownership canonica, overlap e alias | PASS nel perimetro offline | `TestOfflineDomainRejectsAlternativeConfigurationAcrossRestart`, suite workspace e crash CLI | Autorità locale dell'account OS; nessuna attestazione distribuita (M2). |
| Worktree separato e checkpoint Git privato | PASS nel perimetro offline | `TestOfflineProductCrashMatrix`, due run live sequenziali | Nessuna approvazione funzionale del task implicita. |
| Intent durevole prima degli effetti; replay vietato | PASS | Matrice 28 crash, `TestOfflineKilledDuringRemoteOperation`, test live after.create/after.start | Operazioni remote senza acknowledgment restano in quarantena ADR 0026. |
| Recovery ripetuta, cambiamenti interrotti preservati | NOT DEMONSTRATED per tutte le fasi | Matrice: recovery tardiva, contenimento precoce; test live before.evidence/after.completion | Manca abort auditato A e riconciliazione B con bookkeeping. |
| Safe restoration o blocco dopo crash | PASS per blocco; NOT DEMONSTRATED per restoration completa | Matrice dei 28 crash, suite discovery/resolver | I casi precoci non vengono automaticamente chiusi. |
| Journal identity e bootstrap conservativo | PASS per perdita/sostituzione file; NOT DEMONSTRATED per rollback in-place | `TestOfflineDomain*` e fixture CLI | Hard link all'inode e manifest privato non attestano la progressione del contenuto SQLite. |
| Release empirica, benchmark e gateway | Fuori M1: M2–M5 | ROADMAP M2/M5, HARDENING-SPEC H03/H07 | Nessun requisito di release è stato modificato. |

La classificazione dei 28 confini è basata sulle evidenze disponibili al momento del crash, non sul solo nome della transizione. **A potenziale**: before/after.intent e before.checkpoint, soltanto dopo prova diretta di assenza di refs, staging, output e runtime. **B potenziale**: after.checkpoint, before/after.authorization, before/after.export, before/after.termination, before/after.output e before/after.candidate, se gli effetti sono identificati e i writer certamente quiescenti. **C obbligatorio**: before/after.create e before/after.start dopo la registrazione della mutazione e prima del suo acknowledgment durevole; anche qualsiasi altro confine con runtime effect `expected` o inventario non conclusivo è C. Before/after.evidence, settlement, binding, completion e bookkeeping seguono il percorso di recovery del risultato già verificato dove candidato e output sono observed. La matrice attuale dimostra la recovery del risultato tardiva e il contenimento degli altri casi; questa classificazione non equivale a implementazione dell'abort A o riconciliazione B. Il test non usa un inventario vuoto come prova della conclusione di una richiesta remota incerta.

| HARDENING-SPEC | Stato M1 | Evidenza e limite | Confine di release |
|---|---|---|---|
| H01 authority/plan lifecycle | PASS nel percorso offline deterministico | `TestLiveCLIOfflineScheduler`, due run; review/accettazione non simulate | Accettazione owner e pipeline agentica completa nelle milestone successive. |
| H02 workspace/checkpoint/recovery | NOT DEMONSTRATED integralmente | Matrice 28 crash; P0.1 A/B e rollback in-place aperti | Sono criteri M1, non rinviati a M5. |
| H03 isolation | PASS soltanto per fixture offline M1 | Test rootless Podman e assenza bypass; gateway e permessi M2 non implementati | M2. |
| H04 verification/outcome | NOT DEMONSTRATED come verifica funzionale | Risultato durevole distinto da task acceptance | M3. |
| H05 resources/failure | PASS per contenimento remote-uncertain, recovery completa NOT DEMONSTRATED | ADR 0026; runtime effect atteso permane dopo SIGKILL | Budget/ceiling completi M4; fencing remoto resta blocker release dove necessario. |
| H06 delivery/integration/deletion | NOT DEMONSTRATED | Nessun merge o cancellazione eseguiti | M4. |
| H07 release policy | NOT DEMONSTRATED | Gate non sostituisce benchmark | M5. |

Il bootstrap crea esclusivamente un journal nuovo mediante O_EXCL, persiste un hard link `journal.anchor` nell'autorità e rifiuta manifest o journal mancanti, sostituiti e preesistenti. Il collegamento richiede lo stesso filesystem. Il test legacy di rifiuto dell'execute diretto viene applicato prima del binding, così un database di fixture preesistente non diventa un'autorità alternativa. Un amministratore ostile, rollback in-place e rollback simultaneo delle risorse attendibili non rientrano nelle garanzie dimostrate. Un journal storico richiede una procedura trusted separata; il prodotto non lo adotta o cancella automaticamente.

La prima esecuzione live dopo il cambiamento ha fallito solo `TestLiveCLIOfflineScheduler`: la fixture creava `state.db` prima del prodotto e il nuovo O_EXCL l'ha rifiutata. La fixture ora lascia creare SQLite al prodotto. La ripetizione live autorizzata, dopo conferma rootless=true, inventario vuoto e SHA immagine esatto, è **PASS**: `TestLiveCLIOfflineScheduler` due intent (`intent_84v772dx7v32dh40h3s0`, `intent_6hth2hee5y109b8v1a6g`) e `TestLiveCLIOfflineCrashRecovery` quattro casi (after.create, after.start, before.evidence, after.completion). I quattro nuovi domini live con evidenze conservate sono `vibe-m1-live-crash-2402254181`, `vibe-m1-live-crash-1413223717`, `vibe-m1-live-crash-3228380410`, `vibe-m1-live-crash-2953248631`. Non sono stati cancellati gli artefatti dei test precedenti. Il test hermetic `TestOfflineProductCrashMatrix` è PASS (28 terminazioni reali, 46.017s); `TestOfflineDomain*` PASS. Nessun commit, merge, push o deploy.

### Evidenze della revisione precedente

### Revisione del 26 novembre: NO-GO storico

Data: **2026-11-26**. Le tre aree di questa continuazione hanno implementazioni e nuove evidenze: autorità locale del dominio, resume offline dal prodotto, crash injection sulle transizioni critiche. **Non dichiaro M1 completata:** la matrice distingue recovery riuscita, assenza di effetti e contenimento; i casi precoci incompleti non sono stati trasformati in una recovery completa. Rimangono inoltre i limiti di adozione dei journal legacy descritti sotto.

Quality gate finale: **GATE GREEN, 80,9%**, floor **79%** invariato, nessuna funzione produttiva a copertura zero. Miglioramento di 0,1 punti rispetto all'80,8% della continuazione precedente. Nessun commit, merge, push, deploy, download di immagini o accesso a database operativi. D1–D52, ADR 0020–0026 e release acceptance invariati. Il Conventional Commit della Definition of Done resta pendente per divieto esplicito dell'owner.

### Implementazione verificata

#### Autorità del dominio locale

`cli/offline_domain.go` vincola una configurazione a un'autorità privata dell'account OS, prima dell'apertura di SQLite. Il percorso del prodotto è `.vibe-execution-domain` nella home ottenuta dall'account OS; non è selezionabile tramite flag o `$HOME`. Il lock della directory copre l'intera operazione. Il manifest, creato esclusivamente e sincronizzato su disco, vincola database, control root, staging, records, proofs, binario Podman, selettore di connessione e immagine. Un manifest parziale, non regolare, non privato o differente blocca. La recovery non cancella né riscrive il vincolo.

Il nome Podman non è usato come attestazione del server: l'identità di autorità è locale e unica. Anche un alias potenzialmente equivalente viene rifiutato conservativamente anziché selezionare un journal alternativo. I test possono iniettare autorità temporanee solo tramite codice compilato nei test; non esiste un flag o variabile d'ambiente di bypass nel prodotto.

#### Resume e autorizzazione

`vibe offline resume --run RUN` usa la stessa configurazione attendibile della run originale. Workspace, baseline, directory run, agent, model, messaggio e candidate scope sono derivati da metadati persistiti; override del chiamante sono rifiutati. `Loop` rimane lo scheduler originale. Il resume rivalida candidato, output, evidenze e risultato durevole anche su un task già verifying.

Quando candidato e output sono già osservati nel ledger, `Pipeline.reconcileResult` può completare discovery/evidenze/settlement e poi binding/completion/bookkeeping, senza eseguire né reimportare un worker. Le run storiche prive dei metadati d'invocazione vengono rifiutate, non ricostruite da parametri arbitrari. Le run parcheggiate dal lifecycle non ricevono un'approvazione implicita.

Una regressione ha dimostrato che il vecchio `offline execute` consentiva a un attempt preregistrato manualmente di autorizzare un writer. È ora dismesso e rifiutato prima del runtime; il ramo di lancio diretto è stato rimosso. Gli ingressi disponibili sono `run-plan`, `resume` e `recover-result`. Le funzionalità model-free restano disponibili; funzioni agentiche/gate che richiedono M2 restano fail-closed. Il test storico `TestLiveCLIOfflineTwoAttempts` è mantenuto e adattato a verificare il rifiuto degli attempt manuali; le due esecuzioni positive sono dimostrate da `TestLiveCLIOfflineScheduler`.

#### Operazioni remote e SIGKILL

Create/start e le mutazioni update/unpause/stop registrano un effetto `runtime` atteso **prima** dell'invio. La registrazione è monouso: una seconda richiesta identica è un conflitto, non un replay. Solo il ritorno della richiesta seguito dalla registrazione dell'esito produce lo stato observed. Una richiesta senza esito registrato resta un blocco durevole anche se SIGKILL impedisce i defer, l'inventario è vuoto o fallisce l'inserimento della quarantena esplicita.

`sqlitejournal.Pending` tenta anche la quarantena persistente; in caso di errore conserva comunque il blocco basato sull'effetto atteso. Prepare, settlement e completion non possono superarlo. Anche la rilettura idempotente di una completion già registrata rifiuta incidenti aperti: il precedente ritorno anticipato che aggirava questa verifica è coperto da regressione rossa/verde.

Le osservazioni dei confini del protocollo sono contestuali e non configurabili da CLI, ambiente o output worker. I test fermano un processo OS reale in questi punti e lo uccidono, senza sostituire la transizione o eseguire cleanup simulato al posto di SIGKILL.

### Migrazioni

| Migrazione | Contenuto | Compatibilità/verifica |
|---|---|---|
| 0005–0008 | Intenti, ledger/incidenti/risultati, output, claim attempt | Preservate; regressioni di upgrade e audit ancora verdi. |
| 0009 | Scope immutabile run/workspace/baseline | Già introdotta nella continuazione precedente. |
| **0010** | Invocazione e run directory immutabili, registrate con la creazione della run | Nessun backfill inventato: vecchie run prive di invocazione non possono usare il nuovo resume. |
| **0011** | Ricostruzione transazionale della tabella effetti con kind runtime aggiuntivo | Righe storiche preservate; upgrade delle fixture da schema 5/6/7 fino alla versione 11 verificati. |

Nessuna migrazione è stata eseguita su database operativi. Il manifest locale è separato dal journal proprio per impedire che un altro `--db` scelga un'altra autorità.

### Matrice integrità del dominio

| Scenario | Esito/evidenza | Limite della dimostrazione |
|---|---|---|
| Due controller concorrenti | `TestOfflineDomainRejectsAlternativeConfigurationAcrossRestart`; secondo ingresso CLI rifiutato mentre il processo figlio detiene l'autorità in `TestOfflineProductCrashMatrix/after.intent` | Controller cooperanti dello stesso account OS locale. |
| Database alternativo | Manifest diverso rifiutato prima di aprire il database | Non si cerca automaticamente ogni journal storico sul filesystem. |
| Control root, staging, records, proofs alternativi | Rifiuto di ogni modifica dopo riapertura dell'autorità | Nessun rebind automatico. |
| Connessione equivalente/alternativa | Alias differente rifiutato | Non viene dichiarata equivalenza o attestazione crittografica del server. |
| Binario/immagine diversi | Rifiutati dal binding | Modifiche ostili ai file attendibili da parte dell'owner OS non rientrano nel modello cooperativo. |
| Workspace identici/sovrapposti | Autorità unica serializza tutti i comandi; primitive workspace conservano i propri test di overlap | I test specifici di overlap del filesystem restano quelli della suite workspace. |
| Alias simbolici | Percorsi sensibili canonici, DB non simbolico, autorità non simbolica, guardie workspace esistenti | Non è protezione contro un amministratore che sostituisce ancestry/mount durante l'operazione. |
| Attempt valido ma scope non autorizzato | `TestOfflinePreRegisteredAttemptCannotAuthorizeWriter`: regressione riprodotta e corretta; `execute` non avvia più worker | Run-plan/resume sono il percorso esecutivo supportato. |
| Scope candidato non delimitato | `TestOfflineSchedulerRejectsUnboundedCandidatePaths`; derivazione dal task persistito | Non equivale a gateway/isolamento dei gate M2. |
| Manifest parziale | `TestOfflineDomainPartialManifestFailsClosed` | Richiede investigazione; nessuna sostituzione automatica. |

### Matrice dei crash: risultati distinti

`TestOfflineProductCrashMatrix` esegue **28 SIGKILL** attraverso il codice CLI e lo scheduler originali, con Git e SQLite reali e RPC Podman simulata. Per ogni caso riapre il journal, prova il resume due volte, verifica che create/start non vengano ripetuti, conserva lo staging disponibile e controlla il checkout canonico. Il test completo è passato (43,362 s nel primo giro dedicato; poi nuovamente nel gate con race/coverage).

| Confine | Prima | Dopo | Risultato verificato |
|---|---|---|---|
| Preparazione intent | SIGKILL | SIGKILL | Prima: nessun effetto esterno avviato, attempt conservato; dopo: intento pendente blocca nuovi writer. Resume incompleto rifiutato. |
| Checkpoint Git | SIGKILL | SIGKILL | Preservazione e blocco; il ref eventualmente creato non viene cancellato. |
| Autorizzazione | SIGKILL | SIGKILL | Preservazione e blocco senza lancio/replay. |
| Export staging | SIGKILL | SIGKILL | Staging assente/parziale/completo conservato; nessuna approvazione inventata. |
| Create | SIGKILL | SIGKILL | Effetto runtime atteso ancora bloccante; nessuna inferenza dall'inventario vuoto. |
| Start | SIGKILL | SIGKILL | Effetto runtime atteso ancora bloccante; nessun riavvio. |
| Conferma terminazione | SIGKILL | SIGKILL | Stato terminale/output incompleto: preservazione e contenimento. Questo seam osserva la verifica dello stato terminale, non il segnale kernel. |
| Persistenza output | SIGKILL | SIGKILL | Output assente/non ancora osservato conservato; nessun risultato fittizio. |
| Import candidato | SIGKILL | SIGKILL | Candidato assente/non ancora osservato preservato; nessuna importazione ripetuta. |
| Pubblicazione evidenze | SIGKILL | SIGKILL | **Recovery riuscita**, risultato e bookkeeping completati senza worker. |
| Settlement | SIGKILL | SIGKILL | **Recovery riuscita**, incluso il lato precedente tramite riconciliazione verificata. |
| Binding risultato | SIGKILL | SIGKILL | **Recovery riuscita**, idempotente. |
| Completion CAS | SIGKILL | SIGKILL | **Recovery riuscita**, idempotente. |
| Bookkeeping attempt/task | SIGKILL | SIGKILL | **Recovery riuscita**, attempt succeeded/task verifying, senza task approval. |

Dieci finestre della matrice hanno recovery riuscita; le altre diciotto dimostrano assenza di effetti o contenimento, **non vengono contate come recovery completa**. In particolare la recovery automatica dei casi precoci recuperabili resta da chiudere/validare prima di dichiarare soddisfatti tutti i criteri M1.

Ulteriori prove:

- `TestOfflineKilledDuringRemoteOperation`: **2 SIGKILL durante create/start**, con effetto remoto simulato che si materializza *dopo* la morte del controller. Il blocco persiste prima e dopo la risposta tardiva; PASS 2,513 s.
- Persistenza della quarantena forzata in errore: effetto runtime atteso continua a impedire nuovi intenti; incluso nella matrice.
- `TestLiveCLIOfflineCrashRecovery`: **4 SIGKILL con Podman reale**, descritti sotto.
- `TestLiveRuntimeStopCrash`: **2 SIGKILL attorno allo stop reale di un worker con heartbeat e restart policy**, descritti sotto. Entrambi dimostrano contenimento persistente, non fencing automatico.
- Restano in suite i precedenti test OS-kill durante admission e post-settlement, i test di replay/CAS, lock, checkpoint alterati, staging/output/evidenze incoerenti, restart e recovery idempotente.

Il totale nuovo è **36 terminazioni reali del processo controller** nei tre gruppi (28 + 2 + 4 + 2); il runtime è simulato nei primi 30 e Podman reale negli ultimi 6.

### Podman reale: configurazione ed esiti

Per ogni test live: connessione esclusiva `podman-machine-default`, rootless=true, inventario container vuoto, immagine locale `localhost/vibe-m164b-fixture:1` con ID esatto `sha256:4e274d34fd8019cce58bf0812eec34500f0a1bfa1dd175a56275614eb250e415`. Nessuna connessione root, pull o nuova immagine. Anche il test storico di stop usa ora questa fixture immutabile, senza fallback Alpine.

| Test | Risultato reale |
|---|---|
| `TestLiveCLIOfflineScheduler` | PASS 14,80 s: due run/attempt automatici nello stesso dominio, due resume per run, nessuna nuova risorsa al resume, checkout invariato. |
| `TestLiveCLIOfflineCrashRecovery/after.create` | PASS: quarantena/contenimento dopo kill prima dell'ack durevole. |
| `.../after.start` | PASS: quarantena/contenimento dopo kill prima dell'ack durevole. |
| `.../before.evidence` | PASS: recovery completa del risultato e bookkeeping, ripetuta senza worker. |
| `.../after.completion` | PASS: recovery del bookkeeping, ripetuta senza worker. |
| `TestLiveCLIOfflineCrashRecovery` complessivo | PASS 15,88 s; package scheduler+crash 30,987 s. |
| `TestLiveOfflineLauncher` | PASS 2,56 s: isolamento, stato/output/operazioni durevoli, checkout invariato. |
| `TestLivePodman` | PASS 7,94 s: stop, restart disabilitato, heartbeat stabile (20 byte). |
| `TestLiveRuntimeStopCrash` | PASS 17,78 s: kill prima e dopo stop, effetto atteso persistente e ammissione negata. Package 18,235 s. |

Candidati/evidenze delle due run scheduler:

| Intento | Commit | Evidenza |
|---|---|---|
| intent_fjampkv8zceh9xvrmhp0 | 6ec9effc7bad5acd992737e73bf8d1bc0b88d981 | 965cabf5a77fd44df74b59904d799d211c0deb742661f87afde4f3d0cabca84a |
| intent_pweraehnet8cjskg7e7g | 0b634b0a70386e16f86e59fbcf36b71b2dfbdd87 | 7eb9a24c38b81513af1ac7b3657aa31cc07c092a0e22effbc50cd82888fbb5fb |

#### Evidenze live conservate

Sono rimaste **sei directory create esclusivamente da questi test**, contenenti journal e modifiche interrotte; non sono dati personali o operativi:

- `vibe-m1-live-crash-1563562037` — dopo create, contenimento.
- `vibe-m1-live-crash-3850156003` — dopo start, contenimento.
- `vibe-m1-live-crash-1660126369` — prima evidenze; candidato `7dac81d8c4be3a0dff1ab1c62b54d00d13906c91`, prova `9ff438b183294cb3f5f7e60f61284b9e98514c0bbc5a36994d6fe11eebe835cf`.
- `vibe-m1-live-crash-2074075306` — dopo completion; candidato `2db0e1f38778f1860da5f8cd6097b478bfb81946`, prova `d27c365d745f6301f8e416c121a89ed550d035d8d02ee2d1b0be33db037eee4a`.
- `vibe-m16b-3952359791` — prima stop, journal e heartbeat.
- `vibe-m16b-3014682576` — dopo stop, journal e heartbeat.

I container rimossi sono esclusivamente le fixture create dai test, identificate dal relativo ID. Nei crash CLI sono state controllate anche label e inattività. Nei crash stop il cleanup esplicitamente autorizzato dei test arresta/rimuove la fixture conosciuta: **non è il protocollo di recovery del prodotto e non risolve la sua quarantena**. Inventario finale riconfermato vuoto. Le directory di crash non sono state cancellate.

### Stato complessivo M1 e limiti residui

| Area | Stato |
|---|---|
| A: ledger effetti, identità container, correlazioni, CAS/audit, risultato durevole | Implementato e verificato nei percorsi testati; esteso alle richieste remote monouso. |
| A: quarantena e blocco persistente | Verificati anche con SIGKILL, risposta tardiva e errore di persistenza della quarantena esplicita. |
| B: discovery diretta e storia nel dominio configurato | Test storici e nuove recovery verdi; effetti incompleti non vengono rimossi o dichiarati inesistenti. |
| B: adozione generale di journal legacy esterni | **Non dimostrata.** L'autorità vincola la prima configurazione attendibile; non ricostruisce la storia di altri DB mai registrati. Non è autorizzato cercare database operativi. |
| C: lifecycle/scheduler/attempt automatico/offline CLI/resume | Implementati; prove hermetic e live PASS. Task acceptance distinta dall'esecuzione. |
| C: percorsi legacy e M2 | Bypass execute rimosso. Planner/Reviewer/gateway/gate M2 restano fail-closed; nessun host fallback. |
| D: matrice di crash | Confini richiesti iniettati; recovery e contenimento separati. La chiusura di tutti i criteri obbligatori di recovery **non è dichiarata** per le finestre precoci. |
| Fencing remoto | Nessun meccanismo verificato introdotto: quarantena indefinita conforme ADR 0026. Non equivale al superamento di ogni criterio di release recovery. |
| Qualità | GREEN 80,9%, floor 79%, nessun controllo indebolito. |

L'autorità è **locale allo stesso account OS** e assume controller cooperanti e directory attendibili stabili. Non è un coordinamento fra host/account diversi, né difesa contro l'owner che distrugge deliberatamente manifest/journal. L'adozione di esecuzioni legacy non registrate e i relativi effetti incerti richiedono una procedura attendibile con inventario/evidenze sufficienti; inventari vuoti o conferma dell'owner da soli non risolvono ADR 0026.

### Test, regressioni e quality gate

- Bypass di attempt preregistrato: test inizialmente rosso con writer effettivamente avviato nella fixture; ora verde e runtime mai raggiunto.
- Replay di runtime operation: test inizialmente rosso, poi verde con registrazione monouso.
- Completion già completata con nuovo incidente: test rosso (`nil` al posto di quarantena), poi verde.
- Package storage/orchestrator/recovery: PASS nei test mirati; intera suite passata nel gate conclusivo con race e coverage.
- Il primo giro gate non era verde: naming del test interno corretto senza cambiare il linter. La prova mirata con race ha riprodotto il timeout del mock RPC: ogni subprocesso aggiungeva il ritardo standard di uscita del race detector. Solo il mock RPC sincrono usa `atexit_sleep_ms=0`; **race detection resta attiva**, il controller e il gate non cambiano opzioni. Il successivo test race+coverage mirato e i gate completi sono passati.
- Skill Qodo Review: CLI non disponibile nella sessione; nessuna review indipendente Qodo dichiarata. Revisione locale del codice effettuata; resta appropriata una nuova revisione dell'Architect.
- `git diff --check`: PASS. Diff cumulativo verificato con `git apply --check --cached` senza modificare l'indice.

### Rischi e rollback

Un binding più conservativo riduce disponibilità: cambiare configurazione o perdere il manifest non consente un nuovo dominio automatico. Il resume di run senza invocazione persistita è rifiutato. Gli effetti runtime incompleti rimangono bloccanti anche quando una richiesta potrebbe non essere stata inviata; la disponibilità non prevale sull'integrità.

Rollback solo selettivo e revisionato, preservando il worktree inizialmente sporco. Non cancellare autorità, journal, staging, ref, output o prove per tornare a una versione precedente. Un database a schema 11 viene rifiutato dai binari precedenti: un eventuale downgrade richiede backup coerente pre-upgrade, writer arrestati/fenced e riconciliazione degli effetti. Nessun rollback eseguito. La rimozione delle sei directory di prova conservate non è stata effettuata.

### File aggiunti e modificati

Inventario **storico del worktree da HEAD**, compilato prima dell'accettazione tecnica e conservato per tracciare la review. Non è il manifesto del commit M1: alcune voci qui riportate (`ADGR/`, `CONTEXT.md`, `PREMIUM_UX_V4.md`, `README-HARDENING.md`) sono state escluse dalla baseline perché estranee o superate. Il manifesto corrente è fornito separatamente all'owner; nessun artefatto escluso viene incluso nel commit.

| Stato | File |
|---|---|
| M | `README.it.md` |
| M | `README.md` |
| M | `docs/en/INVARIANTS.md` |
| M | `docs/en/PROJECT-CONTRACT.md` |
| M | `docs/it/INVARIANTS.md` |
| M | `docs/it/PROJECT-CONTRACT.md` |
| M | `internal/cli/cli.go` |
| M | `internal/cli/cli_test.go` |
| M | `internal/cli/prdcheck.go` |
| M | `internal/orchestrator/developer.go` |
| M | `internal/orchestrator/loop.go` |
| M | `internal/orchestrator/planner.go` |
| M | `internal/storage/migrate.go` |
| M | `internal/web/api.go` |
| M | `internal/web/prdconvert.go` |
| M | `internal/web/runloop_internal_test.go` |
| M | `internal/web/server.go` |
| M | `internal/web/web_test.go` |
| M | `scripts/new-project` |
| M | `tests/tooling_test.go` |
| A | `ADGR/` |
| A | `CONTEXT.md` |
| A | `M1-FINAL-REPORT.md` |
| A | `PREMIUM_UX_V4.md` |
| A | `README-HARDENING.md` |
| A | `docs/en/adr/0020-workspace-checkpoint-authority.md` |
| A | `docs/en/adr/0021-execution-isolation.md` |
| A | `docs/en/adr/0022-verification-authority.md` |
| A | `docs/en/adr/0023-owner-budget.md` |
| A | `docs/en/adr/0024-delivery-lifecycle.md` |
| A | `docs/en/adr/0025-hardening-release.md` |
| A | `docs/en/adr/0026-remote-runtime-fencing.md` |
| A | `docs/en/grill/CONTRACT-CONFLICTS.md` |
| A | `docs/en/grill/DECISIONS.md` |
| A | `docs/en/grill/HARDENING-SPEC.md` |
| A | `docs/en/grill/M1.1-WORKSPACE-LOCK.md` |
| A | `docs/en/grill/M1.2-GIT-WORKTREE.md` |
| A | `docs/en/grill/M1.3-GIT-CHECKPOINT.md` |
| A | `docs/en/grill/M1.4-SAFE-CANDIDATE-IMPORT.md` |
| A | `docs/en/grill/M1.5-EXECUTION-INTENTS.md` |
| A | `docs/en/grill/M1.6-CRASH-RECOVERY.md` |
| A | `docs/en/grill/M1.6B-PODMAN-RECONCILIATION.md` |
| A | `docs/en/grill/M1.6C1-EVIDENCE-STORE.md` |
| A | `docs/en/grill/M1.6C2-EVIDENCE-RESOLVER.md` |
| A | `docs/en/grill/M1.6C3-EXECUTION-ADMISSION.md` |
| A | `docs/en/grill/M1.6C4-ENGINE-BRIDGE.md` |
| A | `docs/en/grill/M1.6C4B-OFFLINE-LAUNCHER.md` |
| A | `docs/en/grill/M1.6C4C-EFFECT-DISCOVERY.md` |
| A | `docs/en/grill/M1.7A-EFFECT-LEDGER.md` |
| A | `docs/en/grill/RELEASE-ACCEPTANCE.md` |
| A | `docs/en/grill/ROADMAP.md` |
| A | `docs/en/grill/STATUS.md` |
| A | `docs/it/adr/0026-remote-runtime-fencing.md` |
| A | `docs/it/grill/M1.1-WORKSPACE-LOCK.md` |
| A | `docs/it/grill/M1.2-GIT-WORKTREE.md` |
| A | `docs/it/grill/M1.3-GIT-CHECKPOINT.md` |
| A | `docs/it/grill/M1.4-SAFE-CANDIDATE-IMPORT.md` |
| A | `docs/it/grill/M1.5-EXECUTION-INTENTS.md` |
| A | `docs/it/grill/M1.6-CRASH-RECOVERY.md` |
| A | `docs/it/grill/M1.6B-PODMAN-RECONCILIATION.md` |
| A | `docs/it/grill/M1.6C1-EVIDENCE-STORE.md` |
| A | `docs/it/grill/M1.6C2-EVIDENCE-RESOLVER.md` |
| A | `docs/it/grill/M1.6C3-EXECUTION-ADMISSION.md` |
| A | `docs/it/grill/M1.6C4-ENGINE-BRIDGE.md` |
| A | `docs/it/grill/M1.6C4B-OFFLINE-LAUNCHER.md` |
| A | `docs/it/grill/M1.6C4C-EFFECT-DISCOVERY.md` |
| A | `docs/it/grill/M1.7A-EFFECT-LEDGER.md` |
| A | `docs/it/grill/STATUS.md` |
| A | `internal/cli/legacy_internal_test.go` |
| A | `internal/cli/offline.go` |
| A | `internal/cli/offline_crash_test.go` |
| A | `internal/cli/offline_domain.go` |
| A | `internal/cli/offline_domain_internal_test.go` |
| A | `internal/cli/offline_fixture_internal_test.go` |
| A | `internal/cli/offline_live_test.go` |
| A | `internal/cli/offline_test.go` |
| A | `internal/orchestrator/attempt_start.go` |
| A | `internal/orchestrator/offline_execution.go` |
| A | `internal/orchestrator/offline_execution_test.go` |
| A | `internal/orchestrator/offline_plan_test.go` |
| A | `internal/recovery/admission/admission.go` |
| A | `internal/recovery/admission/admission_test.go` |
| A | `internal/recovery/discovery/discovery.go` |
| A | `internal/recovery/discovery/discovery_test.go` |
| A | `internal/recovery/enginebridge/bridge.go` |
| A | `internal/recovery/enginebridge/bridge_test.go` |
| A | `internal/recovery/evidence/store.go` |
| A | `internal/recovery/evidence/store_test.go` |
| A | `internal/recovery/finalize/finalize.go` |
| A | `internal/recovery/finalize/finalize_test.go` |
| A | `internal/recovery/offline/crash_test.go` |
| A | `internal/recovery/offline/pipeline.go` |
| A | `internal/recovery/offline/pipeline_live_test.go` |
| A | `internal/recovery/offline/pipeline_test.go` |
| A | `internal/recovery/offline/settlement_crash_test.go` |
| A | `internal/recovery/podmanruntime/effects.go` |
| A | `internal/recovery/podmanruntime/effects_test.go` |
| A | `internal/recovery/podmanruntime/launcher.go` |
| A | `internal/recovery/podmanruntime/launcher_live_test.go` |
| A | `internal/recovery/podmanruntime/launcher_test.go` |
| A | `internal/recovery/podmanruntime/live_test.go` |
| A | `internal/recovery/podmanruntime/runtime.go` |
| A | `internal/recovery/podmanruntime/runtime_test.go` |
| A | `internal/recovery/podmanruntime/testdata/offline/Containerfile` |
| A | `internal/recovery/podmanruntime/testdata/offline/fixture.sh` |
| A | `internal/recovery/recovery.go` |
| A | `internal/recovery/recovery_test.go` |
| A | `internal/recovery/resolver/file_other.go` |
| A | `internal/recovery/resolver/file_unix.go` |
| A | `internal/recovery/resolver/resolver.go` |
| A | `internal/recovery/resolver/resolver_test.go` |
| A | `internal/recovery/sqlitejournal/admission.go` |
| A | `internal/recovery/sqlitejournal/admission_test.go` |
| A | `internal/recovery/sqlitejournal/enginebridge_test.go` |
| A | `internal/recovery/sqlitejournal/journal.go` |
| A | `internal/recovery/sqlitejournal/journal_test.go` |
| A | `internal/recovery/sqlitejournal/settlement.go` |
| A | `internal/recovery/sqlitejournal/settlement_test.go` |
| A | `internal/recovery/transitions.go` |
| A | `internal/recovery/transitions_test.go` |
| A | `internal/storage/domain_incidents.go` |
| A | `internal/storage/effects.go` |
| A | `internal/storage/effects_test.go` |
| A | `internal/storage/intents.go` |
| A | `internal/storage/intents_test.go` |
| A | `internal/storage/migrations/0005_execution_intents.sql` |
| A | `internal/storage/migrations/0006_execution_effects.sql` |
| A | `internal/storage/migrations/0007_execution_output.sql` |
| A | `internal/storage/migrations/0008_execution_attempt_claims.sql` |
| A | `internal/storage/migrations/0009_offline_run_scope.sql` |
| A | `internal/storage/migrations/0010_offline_invocations.sql` |
| A | `internal/storage/migrations/0011_runtime_operations.sql` |
| A | `internal/storage/results.go` |
| A | `internal/web/legacy_internal_test.go` |
| A | `internal/workspace/admission_baseline.go` |
| A | `internal/workspace/baseline_export.go` |
| A | `internal/workspace/baseline_export_internal_test.go` |
| A | `internal/workspace/baseline_export_test.go` |
| A | `internal/workspace/candidate.go` |
| A | `internal/workspace/candidate_other.go` |
| A | `internal/workspace/candidate_test.go` |
| A | `internal/workspace/candidate_unix.go` |
| A | `internal/workspace/candidate_verify.go` |
| A | `internal/workspace/checkpoint.go` |
| A | `internal/workspace/checkpoint_test.go` |
| A | `internal/workspace/effect_inventory.go` |
| A | `internal/workspace/effect_inventory_test.go` |
| A | `internal/workspace/journaled_inventory.go` |
| A | `internal/workspace/lock.go` |
| A | `internal/workspace/lock_other.go` |
| A | `internal/workspace/lock_test.go` |
| A | `internal/workspace/lock_unix.go` |
| A | `internal/workspace/worktree.go` |
| A | `internal/workspace/worktree_test.go` |

### Output integrale di make check conclusivo

```text
./scripts/check

==> gofmt -l
ok: format

==> go mod tidy
ok: modules tidy

==> go build
ok: build

==> go vet
ok: vet

==> golangci-lint
ok: lint

==> staticcheck
ok: staticcheck

==> deadcode
ok: deadcode

==> docs contract
ok: docs

==> dashboard UI
ok: dashboard UI

==> go test -race
ok: tests
ok  	github.com/BoNzO/vibe-boilerplate-go/internal/web	24.594s	coverage: 17.6% of statements in ./...
ok  	github.com/BoNzO/vibe-boilerplate-go/internal/workspace	20.980s	coverage: 6.3% of statements in ./...
ok  	github.com/BoNzO/vibe-boilerplate-go/tests	64.013s	coverage: 0.8% of statements in ./...
ok  	github.com/BoNzO/vibe-boilerplate-go/tests/live	7.752s	coverage: 0.0% of statements in ./...

==> coverage
ok: coverage 80.9% (floor 79%)
ok: no unexecuted production functions

==> coverage floor ratchet
ok: coverage floor ratchet

==> gitleaks
ok: secrets

==> govulncheck
ok: vuln

GATE GREEN
```

### Output live scheduler/resume e crash CLI

```text
=== RUN   TestLiveCLIOfflineScheduler
    offline_live_test.go:67: live fixture: vibe-m1-cli-1548587127
    offline_live_test.go:235: intent_fjampkv8zceh9xvrmhp0 candidate=6ec9effc7bad5acd992737e73bf8d1bc0b88d981 evidence=965cabf5a77fd44df74b59904d799d211c0deb742661f87afde4f3d0cabca84a
    offline_live_test.go:235: intent_pweraehnet8cjskg7e7g candidate=0b634b0a70386e16f86e59fbcf36b71b2dfbdd87 evidence=7eb9a24c38b81513af1ac7b3657aa31cc07c092a0e22effbc50cd82888fbb5fb
--- PASS: TestLiveCLIOfflineScheduler (14.80s)
=== RUN   TestLiveCLIOfflineCrashRecovery
=== RUN   TestLiveCLIOfflineCrashRecovery/after.create
    offline_live_test.go:389: live SIGKILL after.create: recovery=false; preserved fixture vibe-m1-live-crash-1563562037
=== RUN   TestLiveCLIOfflineCrashRecovery/after.start
    offline_live_test.go:389: live SIGKILL after.start: recovery=false; preserved fixture vibe-m1-live-crash-3850156003
=== RUN   TestLiveCLIOfflineCrashRecovery/before.evidence
    offline_live_test.go:366: candidate=7dac81d8c4be3a0dff1ab1c62b54d00d13906c91 evidence=9ff438b183294cb3f5f7e60f61284b9e98514c0bbc5a36994d6fe11eebe835cf
    offline_live_test.go:389: live SIGKILL before.evidence: recovery=true; preserved fixture vibe-m1-live-crash-1660126369
=== RUN   TestLiveCLIOfflineCrashRecovery/after.completion
    offline_live_test.go:366: candidate=2db0e1f38778f1860da5f8cd6097b478bfb81946 evidence=d27c365d745f6301f8e416c121a89ed550d035d8d02ee2d1b0be33db037eee4a
    offline_live_test.go:389: live SIGKILL after.completion: recovery=true; preserved fixture vibe-m1-live-crash-2074075306
--- PASS: TestLiveCLIOfflineCrashRecovery (15.88s)
    --- PASS: TestLiveCLIOfflineCrashRecovery/after.create (1.69s)
    --- PASS: TestLiveCLIOfflineCrashRecovery/after.start (2.09s)
    --- PASS: TestLiveCLIOfflineCrashRecovery/before.evidence (6.30s)
    --- PASS: TestLiveCLIOfflineCrashRecovery/after.completion (5.79s)
PASS
ok  	github.com/BoNzO/vibe-boilerplate-go/internal/cli	30.987s
```

### Output live runtime/launcher

```text
=== RUN   TestLiveOfflineLauncher
    launcher_live_test.go:55: fixture directory: vibe-m164b-3215579919
    launcher_live_test.go:101: effect inventory sha256: eb7d28026acfa67453bd68882dc06bb457b85ce2f44655ff92c4fdc60384692c
    launcher_live_test.go:122: PASS: offline worker stopped, isolated modification preserved, canonical checkout unchanged
--- PASS: TestLiveOfflineLauncher (2.56s)
=== RUN   TestLivePodman
    live_test.go:133: PASS: worker ce3bdf741ac8366095919c63b22721f0e3eed874441ca4ca6d062f093fb5473c stopped, restart disabled, heartbeat stable (20 bytes)
--- PASS: TestLivePodman (7.94s)
PASS
ok  	github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime	11.438s
```

### Output live crash stop

```text
=== RUN   TestLiveRuntimeStopCrash
=== RUN   TestLiveRuntimeStopCrash/before.runtime.stop
    live_test.go:135: live SIGKILL before.runtime.stop: persistent containment, no stop replay; preserved vibe-m16b-3952359791
=== RUN   TestLiveRuntimeStopCrash/after.runtime.stop
    live_test.go:135: live SIGKILL after.runtime.stop: persistent containment, no stop replay; preserved vibe-m16b-3014682576
--- PASS: TestLiveRuntimeStopCrash (17.78s)
    --- PASS: TestLiveRuntimeStopCrash/before.runtime.stop (13.08s)
    --- PASS: TestLiveRuntimeStopCrash/after.runtime.stop (4.70s)
PASS
ok  	github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime	18.235s
```

### Output completo del quality gate conclusivo (27 novembre)

```text
./scripts/check

==> gofmt -l
ok: format

==> go mod tidy
ok: modules tidy

==> go build
ok: build

==> go vet
ok: vet

==> golangci-lint
ok: lint

==> staticcheck
ok: staticcheck

==> deadcode
ok: deadcode

==> docs contract
ok: docs

==> dashboard UI
ok: dashboard UI

==> go test -race
ok: tests
ok  	github.com/BoNzO/vibe-boilerplate-go/internal/web	26.719s	coverage: 17.5% of statements in ./...
ok  	github.com/BoNzO/vibe-boilerplate-go/internal/workspace	26.555s	coverage: 6.3% of statements in ./...
ok  	github.com/BoNzO/vibe-boilerplate-go/tests	53.832s	coverage: 0.8% of statements in ./...
ok  	github.com/BoNzO/vibe-boilerplate-go/tests/live	4.635s	coverage: 0.0% of statements in ./...

==> coverage
ok: coverage 80.9% (floor 79%)
ok: no unexecuted production functions

==> coverage floor ratchet
ok: coverage floor ratchet

==> gitleaks
ok: secrets

==> govulncheck
ok: vuln

GATE GREEN

```

### Output effettivo del quality gate conclusivo di questa missione

```text
./scripts/check

==> gofmt -l
ok: format

==> go mod tidy
ok: modules tidy

==> go build
ok: build

==> go vet
ok: vet

==> golangci-lint
ok: lint

==> staticcheck
ok: staticcheck

==> deadcode
ok: deadcode

==> docs contract
ok: docs

==> dashboard UI
ok: dashboard UI

==> go test -race
ok: tests
ok  	github.com/BoNzO/vibe-boilerplate-go/internal/web	23.997s	coverage: 17.0% of statements in ./...
ok  	github.com/BoNzO/vibe-boilerplate-go/internal/workspace	23.358s	coverage: 6.3% of statements in ./...
ok  	github.com/BoNzO/vibe-boilerplate-go/tests	47.752s	coverage: 0.7% of statements in ./...
ok  	github.com/BoNzO/vibe-boilerplate-go/tests/live	2.029s	coverage: 0.0% of statements in ./...

==> coverage
ok: coverage 80.7% (floor 79%)
ok: no unexecuted production functions

==> coverage floor ratchet
ok: coverage floor ratchet

==> gitleaks
ok: secrets

==> govulncheck
ok: vuln

GATE GREEN

```
