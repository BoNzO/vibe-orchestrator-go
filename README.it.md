# vibe-boilerplate-go

Boilerplate Go per sviluppo assistito da AI con OpenCode.
Default: `go.mod`, `gofmt`, `go vet`, `golangci-lint`, `go test -race`, pre-commit gate,
test ermetici, docs bilingui (EN/IT).

[English](README.md) · Ultimo aggiornamento: 2026-12-30

Ogni gate indica la directory privata dei log. In /tmp restano gli ultimi cinque gate conclusi, inclusi quelli falliti. Le directory attive o prive del marcatore restano intatte.

Il rework parte in un ambiente nuovo dal candidato precedente idoneo. Il checkpoint originale resta la base per la verifica e l’approvazione. Vedi I232 e I233.

I prompt developer riservano 8192 byte UTF-8 al feedback di revisione separatamente dalla base di progetto. I rilievi comuni ai due reviewer mantengono le attribuzioni e le evidenze discordanti. (I231) Tra 67 journal M5 e T20 fino a R8, 48 tentativi avevano almeno un REWORK. I campi dei reviewer insieme misuravano 6225 byte al 95° percentile e 7075 al massimo. Dopo la composizione strutturata i valori sono 6518 e 7378 byte. La riserva arrotonda il massimo al KiB superiore. Gli estratti dei gate condividono la riserva. Un blocco troppo grande ferma il lancio.

Prima di registrare il candidato il worker deve fornire i file richiesti e almeno una modifica autorizzata. Solo un arresto verificato consente un nuovo tentativo entro i limiti. Letture non sicure ed effetti incerti restano bloccanti. (I229)

Il [corpus candidato M5](docs/en/grill/M5-CORPUS-REGISTER.md) ha cinque test pubblici sui gap delle baseline e un [protocollo owner](docs/en/M5-PROTOCOL.md) ([proposta storica](docs/en/grill/M5-PROTOCOL-PROPOSAL.md)) e il piano di controllo `vibe m5 init|run|report` con report Markdown; la valutazione protetta e l'approvazione del proprietario sono ancora da completare.

Phase B agentica usa il modello planner per X e quello developer per Y, conservando la separazione fra agente reviewer e supervisore (I131).

Gli audit arm C degli effetti storici di campagna fidano solo righe durevoli root/identità registrate atomicamente per la stessa campagna e mappano ogni intento storico attraverso il root del proprio run; i risultati immutabili di `m5-measured` restano invariati (I149, [rimedio](docs/it/M5-CAMPAIGN-ROOT-REGISTRY.md) e [scheda difetto](docs/it/M5-C-ROOT-ADMISSION-DEFECT.md)).

Il prospettico [protocollo M5 R2](docs/en/M5-PROTOCOL-R2.md), [freeze](docs/en/M5-FREEZE-R2.md), [GO finale owner](docs/en/M5-OWNER-DECISION-R2.md) e [piano recovery live](docs/it/M5-LIVE-RECOVERY-INJECTION-PLAN.md) registrano GO per la campagna misurata R2; l'esecuzione recovery live resta solo preparazione e non autorizzata.

Il [protocollo M5 R3](docs/en/M5-PROTOCOL-R3.md), [freeze](docs/en/M5-FREEZE-R3.md) e [GO finale owner](docs/en/M5-OWNER-DECISION-R3.md) restano storici; `m5-measured-r3` è chiusa come bloccata allo slot 7 (disco pieno, slot 7 expected/reservation preservati) e i sei verdetti firmati sono immutabili. Le tre correzioni follow-up R3 (I153-I155: validazione path in piano, validazione candidato prima degli effetti/regressione pausa wall globale, guardia spazio disco e rollback contabile su errore di scrittura) sono in [M5 R3 remediation](docs/it/M5-R3-REMEDIATION.md). Protocollo/freeze e risultati firmati recovery live sono in [protocollo recovery](docs/it/M5-RECOVERY-PROTOCOL-R1.md), [freeze](docs/it/M5-RECOVERY-FREEZE-R1.md) e [risultati](docs/it/M5-RECOVERY-R1-RESULTS.md) (M5-R1-R4 4/4 PASS sui criteri approvati; spesa recovery reale 0,00 USD del cap owner 3,21/1,00 USD; R2 solo costo sintetico/mock). La remediation è chiusa formalmente in [chiusura remediation](docs/it/M5-REMEDIATION-CLOSURE.md) con il [piano capacità 45 slot](docs/it/M5-CAPACITY-PLAN.md); la misura M5 non è passata; R5 ha eseguito 45 slot ma C è stata bloccata, e la designazione release resta trattenuta in attesa della misura completa R6. L’owner ha approvato una nuova campagna completa A/B/C: [protocollo R4](docs/it/M5-PROTOCOL-R4.md), [freeze](docs/it/M5-FREEZE-R4.md) e [GO finale](docs/it/M5-OWNER-DECISION-R4.md) sono congelati sul commit pulito `adc637f` con gate verde su checkout pulito e piano capacità 45 slot; La campagna `m5-measured-r4` è stata interrotta in preparazione prima di completare alcuno slot (difetto prefisso run-id nel runner; evidenza preservata, mai usata per lo scoring); [protocollo R5](docs/it/M5-PROTOCOL-R5.md), [freeze](docs/it/M5-FREEZE-R5.md) e [GO finale](docs/it/M5-OWNER-DECISION-R5.md) sono congelati sullo stesso commit pulito `adc637f` e `m5-measured-r5` ha completato 30 slot A/B ma C è stata bloccata dal difetto di quarantena invalid-stream; evidenza preservata, mai usata per lo scoring. [Protocollo R6](docs/it/M5-PROTOCOL-R6.md), [freeze](docs/it/M5-FREEZE-R6.md) e [GO finale](docs/it/M5-OWNER-DECISION-R6.md) sono congelati sul commit pulito `a675879` con gate verde; `m5-measured-r6` è l’unica nuova misura autorizzata.

La verifica Podman richiede un runtime osservato per ogni check applicabile; uno scope senza check non richiede effetti runtime (I125).

La [revisione 1.2 del disegno di hardening](docs/en/grill/README-HARDENING.md) aggiunge le decisioni obiettivo D53–D65 e i requisiti H08–H20. La [verifica di compatibilità](docs/en/grill/V1.2-INTEGRATION.md) documenta la rinumerazione degli ADR e le modifiche potenzialmente incompatibili; questi documenti non estendono l'accettazione M1 né attestano l'implementazione runtime.

M2 Security Isolation è in corso. Il percorso provider reale OpenCode Go è implementato, disabilitato di default e verificato per una run bounded il 2026-12-01 (3 richieste, allowance inclusa, candidato ed evidenza); il [report M2](M2-FINAL-REPORT.md) registra evidenze, deviazioni di protocollo e gap residui. La release M2 resta NO-GO per traffico non ristretto. Un registro di continuità a livello account applica ADR 0026: reset del dominio, nuova directory o nuovo journal non possono aggirare incidenti irrisolti, e `vibe offline contain --db JOURNAL` registra il contenimento senza risolverlo. Gli ingressi agentici generali CLI/Web restano fail-closed.

Il recovery Phase B di rete e relay ora controlla l'autorità `recovery_hold` con fencing e l'incarnazione VM corrente prima di riconciliare un incidente nel journal, e conserva ogni osservazione in una prova privata distinta. Sono disponibili solo test di regressione ermetici; gli incidenti storici e l'intera matrice ostile M2 restano aperti.

M3 Verification Integrity è implementata nel perimetro ermetico autorizzato dall'owner: classificazione esplicita e immutabile `runs.hardened` (migrazione 0014), CLI owner-side `vibe verify`, criteri di accettazione e policy trusted versionati dall'owner, verifica su copia disposable con admission attestata e test protetti ripristinati sopra quelli modificati dall'agente, hash canonici di manifest/evidenza, applicabilità completa attestata per l'approvazione hardened, controlli atomici nel lifecycle, seam di crash consistency e proiezioni read-only bounded Changes/Evidence/Timeline. Vedi [docs/it/M3-VERIFICATION-INTEGRITY.md](docs/it/M3-VERIFICATION-INTEGRITY.md). Una run live sintetica Linux ARM64 si è completata con due manifest di verifica trusted il 2026-12-05; la sua autorità usava ID VM placeholder, quindi il binding all'incarnazione reale richiede una nuova run live. Vedi il [report M2-V1.4](M2-V1.4-CLOSURE-REPORT.md). La matrice ostile M2 e il fencing ADR 0026 restano aperti; tre journal storici restano contenuti. M2 non è accettata e non è stata fatta alcuna chiamata a un provider reale. L'accettazione completa di M3 resta in attesa.

La CI Windows controlla compilazione, identità file e lock specifici di Windows; il gate di sicurezza del runtime resta Unix. Vedi [ADR 0028](docs/it/adr/0028-windows-compatibility-boundary.md).

M1 Execution Integrity è stata accettata tecnicamente il 2026-11-28 nel perimetro offline personal-first verificato. Il [report finale M1](M1-FINAL-REPORT.md) registra evidenze e limiti; [STATUS.md](docs/it/grill/STATUS.md) segue le milestone successive. Non è l'accettazione della release hardened v1: fencing remoto e M2–M5 restano aperti.

Il prodotto espone `vibe offline run-plan`, `vibe offline resume`, `vibe offline recover-result` senza replay e `vibe offline contain --db JOURNAL` per il contenimento ADR 0026. Gli ingressi hardened supportati sono `vibe offline run-plan`, `vibe offline resume`, `vibe offline recover-result` e `vibe offline contain`. `vibe-phaseb` è la composizione Phase B **test-only** (lifecycle agentico hardened, validato in fixture, non incluso in `make dist`); l'ingresso agentico di prodotto resta fail-closed; `plan`, `prd convert`, `run`, `resume` e `recover` sono rifiutati dal dispatcher di prodotto. `offline execute` diretto è dismesso: un attempt preregistrato non autorizza lo scope. Planner/Reviewer/PRD Convert ed esecuzione agentica generale CLI/Web restano fail-closed fino a M2; le utility model-free restano disponibili.

`vibe offline run-plan` usa ora lifecycle del planner e scheduler seriale esistenti: richiede `--plan` (JSON deterministico), `--prd`, una nuova `--run`, `--run-dir` privata esistente, `--workspace`, `--baseline`, `--approve-plan` esplicito e gli stessi flag attendibili di runtime/stato e agent/model/message offline. Non fornire `--attempt`, `--intent` o `--change`: lo scheduler crea l'attempt e deriva i percorsi candidati dagli `expected_files` persistiti del task (percorsi di file espliciti). La migrazione SQLite 0009 conserva lo scope immutabile della run. Il comando si ferma a `verifying`; review, gate e accettazione restano indisponibili fino a M2. Il successo esecutivo non completa la run. Il recupero della registrazione nello scheduler rivalida il risultato senza rilanciare il container. L’autorità locale dell’account OS è indipendente dai flag dei percorsi. La suite termina controller reali prima/dopo 14 confini del protocollo, distinguendo recovery e contenimento.


## Vibe Development Platform — PRD (progettazione)

La piattaforma di orchestrazione X/Y/R con CLI + dashboard web e autonomia controllata è **specificata, con la foundation già implementata come librerie**. Consulta [PRD italiano](docs/it/PRD.md), [PRD inglese](docs/en/PRD.md) e [configurazione proposta](config/orchestrator.example.yaml). Implementati e testati ermeticamente: contratti agente tipizzati, config `vibe.yaml` validata, stato SQLite con migrazioni e lease con fencing, state machine deterministiche e scheduler, adapter OpenCode CLI con fake CLI, servizio planner X con approvazione piano, executor Y con diff per tentativo e gate, e loop di review R/X con rework limitato e replan versionati. Gli ID dei task sono unici tra run; la chiusura esegue un gate finale sul piano attivo. Il controllo engine è implementato: start/pause/resume, verifica della run, recovery dai crash che marca unknown gli attempt incerti, budget di attempt/replan/wall a livello run con registrazione dell'uso, e richieste di skip con scadenza. La CLI `vibe` implementa init/doctor/plan/prd check/prd convert/run/status/tasks/logs/pause/hold/resume/recover/retry/approve/reject/skip/report/serve/version con exit code stabili (0 ok, 1 errore, 2 decisione umana in attesa); `serve` avvia la dashboard embedded (solo loopback, bearer `VIBE_AUTH_TOKEN` per le mutazioni, nessun CDN). Hardening E11 fatto: `vibe version`, `run` signal-safe, CI Windows, `make dist` con checksum e processo di release bilingue (`docs/it/RELEASE.md`). Le decisioni architetturali sono in [docs/it/adr/](docs/it/adr/).

I servizi di esecuzione controllano i limiti persistiti di attempt, replan e durata prima di avviare lavoro. I gate di task e run richiedono `scripts/check`; il recovery preserva i lease più recenti e un verdetto REPLAN blocca la run prima di ripianificare.

La CLI mantiene gli artefatti in `.vibe/runs`, applica gli skip approvati ai task (uno skip pendente parcheggia la run, così l’engine non esegue il lavoro invalidando la decisione; decidi, poi `resume`) e consente di riprendere il lavoro interrotto: `vibe recover --run ID` riconcilia gli attempt andati in crash (parcheggiando come paused le run senza nulla da riconciliare, resettando il planning interrotto a created/blocked e rifiutando se un altro engine tiene il lock della run), `vibe retry --run ID --task ID` riprova un attempt incerto e riavvia una run bloccata (`--force` aggira un budget esaurito per esattamente un ulteriore attempt, con audit sull'evento), mentre `vibe resume --run ID` riavvia le run parcheggiate — e rifiuta quelle bloccate con lavoro stranded finché non vengono recuperate. `vibe hold` mette in pausa una run in attesa di una decisione umana, diversamente da una pausa operatore. Un solo engine alla volta esegue una run (lock esclusivo su `.vibe/runs/<id>/.engine.lock`, tenuto da `run`, `plan` e `replan`). Lo state database vive fuori dal worktree di default (`XDG_STATE_HOME/vibe/...`), così lo stato dell'engine non invalida mai un diff. L'esaurimento dei replan consentiti non impedisce di lavorare sul piano approvato.

L'API web applica lo stesso controllo delle directory delle run usato dalla CLI. L'endpoint eventi e lo stream SSE usano un cursore basato sull'ID evento, così la dashboard segue anche le run lunghe; `serve` accetta indirizzi loopback IPv4 e IPv6. Gli schemi agente sono generati in una directory temporanea fuori dal worktree, così il loro aggiornamento non invalida mai un diff durante una run. La shell Mission Control embedded su `/v2` legge la stessa API v1 (board, chronology, evidence) e non aggiunge alcun percorso di scrittura.

Le esecuzioni di developer e reviewer fotografano i file ignorati da Git, inclusa `.vibe/`, subito prima di ogni chiamata all'agente (le directory di dipendenze come `node_modules` sono escluse: non sono mai lavoro dell'agente). Le modifiche dell'agente a file utente ignorati o allo stato del servizio vengono rifiutate, e i task che dichiarano expected files devono lasciare almeno una modifica al worktree. Durante la navigazione la dashboard disabilita i controlli della run e ignora le risposte delle route precedenti.

## Avvio rapido

```bash
git clone <questo-repo> mio-progetto
cd mio-progetto
make setup     # go mod download + git hooks
make doctor    # verifica toolchain
make check     # format, build, vet, test; lint/scan locali opzionali
make test      # giro test veloce
```

Rinomina il modulo: cambia `module` in `go.mod` e gli import.
`make doctor` avvisa se il nome di default è ancora presente.

Per avviare l'app (init → plan → approve → run → dashboard), segui
[Primi passi](docs/it/GETTING-STARTED.md).

## Struttura

```text
.
├── AGENTS.md / AGENTS.it.md   istruzioni per gli agenti (EN canonico + IT)
├── cmd/         entrypoint applicativi
├── internal/  package privati
├── tests/       test di contratto (`go test ./...`)
├── scripts/                   check, doctor, logs, bench, support-bundle
├── opencode/                  convenzioni, regole, comandi, agenti
├── .opencode/                 config OpenCode di progetto (LSP, agenti, comandi)
├── docs/en|it/                regole, guardrail, debug, sicurezza, DoD
└── .github/workflows/         CI (lint, tipi, test, sicurezza)
```

## Comandi quotidiani

| Comando          | Cosa fa                                        |
| ---------------- | ---------------------------------------------- |
| `make setup`     | scarica moduli, installa hook                   |
| `make doctor`    | verifica toolchain, hook, env, placeholder     |
| `make tools`     | installa i linter pinnati richiesti dal gate   |
| `make check`     | il gate obbligatorio completo (vedi sotto)     |
| `make check-live`| CLI reale vs mock provider (gate di release, ADR-0015) |
| `make test`      | go test ./...                                 |
| `make lint`      | fallisce per file Go non formattati; esegue go vet |
| `make format`    | gofmt -w                       |
| `make typecheck` | go vet                                            |
| `make logs`      | coda dei log locali (se presenti)              |
| `make bench`     | baseline dei tempi della suite                 |
| `make clean`     | rimuove cache e build                           |

Prima di scrivere codice, compila [docs/it/PROJECT-CONTRACT.md](docs/it/PROJECT-CONTRACT.md)
(dieci decisioni: gate, toolchain, invarianti, soglia di copertura,
rischi accettati, smoke, protocollo di review, freeze, strumenti,
proprietà). `make doctor` blocca finché contiene placeholder.

`make check` è obbligatorio, non consultivo: format, build, vet,
`golangci-lint`, `staticcheck`, `deadcode`, contratto docs, dashboard UI,
`go test -race`, il ratchet della soglia di copertura, `gitleaks` e `govulncheck`. Uno strumento mancante fa
fallire il gate invece di essere saltato; `make tools` installa le
versioni pinnate e la CI esegue lo stesso script. Il contratto di qualità
vive in [docs/it/INVARIANTS.md](docs/it/INVARIANTS.md) (322 invarianti,
ognuno fissato da test), [docs/it/ACCEPTED-RISKS.md](docs/it/ACCEPTED-RISKS.md)
(tradeoff chiusi, non bug) e [docs/it/SMOKE.md](docs/it/SMOKE.md) (il
controllo manuale con agente reale che la suite ermetica non può coprire).

Con OpenCode: `/menu` elenca i comandi, `/review` revisiona il diff,
`/check` lancia il gate e riporta l’esito.

## Convenzioni

- Conventional Commits: `feat|fix|refactor|docs|test|chore` + scope.
- I docs viaggiano col codice (`README.md`, `docs/`, `description` dei comandi).
- Test ermetici: temp dir, fake, niente rete, niente dati reali.
- Mai segreti nel repo. Vedi `docs/it/SECURITY.md`.

### Resume offline e autorità del dominio (M1)

Usare `vibe offline resume --run RUN` con gli stessi flag `--db`, `--control`, `--stages`, `--records`, `--proofs`, `--podman`, `--connection`, `--image-id` della run originale. Workspace, baseline, directory run, agent, model, message e percorsi candidati non sono accettati come override: la migrazione 0010 conserva l’invocazione approvata alla creazione della run. Le run storiche senza questi metadati vengono rifiutate.

Il prodotto vincola un dominio offline per account OS locale in `.vibe-execution-domain` nella home dell’account, senza override da `$HOME` o CLI. Un manifest privato durevole vincola percorsi dello stato, binario runtime, selettore della connessione e immagine; il lock copre tutta l’operazione. Ogni modifica, anche verso un alias equivalente, è rifiutata. È una politica locale conservativa, non attestazione del server o fencing distribuito. Solo il codice compilato nei test può iniettare autorità temporanee. Il bootstrap vincola la prima configurazione attendibile; la recovery non cancella né modifica questo vincolo. Journal storici esterni richiedono riconciliazione attendibile esplicita prima dell’adozione; non viene dichiarata discovery di qualunque vecchio journal configurato.

La migrazione 0011 registra le operazioni remote come effetti durevoli monouso. Kill o risposta ambigua prima della registrazione dell’esito impediscono nuovi writer anche con inventari vuoti o errore nella scrittura della quarantena esplicita. ADR 0026 vieta lo sblocco senza fencing verificato. Il resume completa evidenze, settlement, binding, completion e bookkeeping quando candidato/output sono già durevoli; le esecuzioni precedenti incomplete conservano gli artefatti e restano bloccate. Resume riuscito non significa approvazione del task, completamento della run o release acceptance.

Il bootstrap crea esclusivamente un journal nuovo. L’autorità conserva un testimone dell’identità del file tramite hard link (`journal.anchor`), mai aperto come database SQLite; la riapertura richiede la stessa identità. Journal mancanti o sostituiti e manifest mancanti/parziali bloccano senza riparazione automatica. Autorità e journal devono risiedere sullo stesso filesystem. Non vengono adottati automaticamente journal esistenti. Conservare gli artefatti per la riconciliazione attendibile; cancellare l’autorità non è una procedura di recovery. L'hard link rileva la sostituzione del file; il watermark separato degli eventi audit rileva il rollback del contenuto SQLite confermato nello stesso file. Nessuno dei due protegge da un amministratore ostile o dal rollback simultaneo di tutte le risorse attendibili. Resta necessaria la verifica rispetto alle evidenze conservate.

Il percorso di recovery registra un abort con evidenza di preservazione verificata per i crash precoci e marca attempt unknown e task blocked; non inventa candidato né approvazione del task. Un prefisso durevole degli eventi audit nell’autorità privata rileva rollback di eventi SQLite confermati anche se l’inode è invariato. Gli eventi committati dopo l’ultimo sigillo durante un crash richiedono ancora discovery diretta degli effetti; il watermark da solo non ne prova la storia. Operazioni remote senza acknowledgment durevole restano in quarantena secondo ADR 0026.

Un effetto candidato atteso in un abort verificato resta controllato nelle run successive. L’admission offline verifica receipt di abort, archivio di preservazione e assenza del ref Git atteso mentre inventaria tutti gli effetti conservati. Una nuova run può usare lo stesso dominio e workspace dopo l’abort verificato; una prova storica mancante o alterata la blocca.

I prompt di review fissano il task ID canonico e usano un nome neutro nel guest (I235).

Il binding delivery R11 è coperto da I238.

La patch di riferimento fileInfo P3 R11 è vincolata da I239.
