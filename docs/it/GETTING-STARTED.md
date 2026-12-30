# Primi passi con vibe

`vibe` è una piattaforma di orchestrazione X/Y/R locale: un **architect
(X)** trasforma un PRD in un piano, un **developer (Y)** lo implementa
task per task dietro quality gate, e un **reviewer (R) più un supervisore
(X)** giudicano ogni attempt prima di qualsiasi approvazione. Un unico
engine seriale porta una run a completamento; i piani e i tagli di scope
li decidono gli umani, mai gli agenti. Questa guida ti porta da zero a
una run completata e a una dashboard live.

> **Nota di release (2026-12-09).** Il dispatcher di prodotto rifiuta gli
> ingressi generali X/Y/R (`plan`, `prd convert`, `run`, `resume`, `recover`).
> Il percorso hardened supportato è il lifecycle offline deterministico
> (`vibe offline run-plan|resume|recover-result|contain`). Il lifecycle
> agentico hardened vive nella composizione Phase B **test-only**
> (`vibe-phaseb`, non incluso in `make dist`); gli ingressi fixture/test-only
> sono quei tool e gli script di fixture. Le sezioni 5–7 descrivono il loop
> legacy usato da fixture e test; non è raggiungibile dal binario di prodotto
> e gli ingressi agentici generali restano fail-closed.


Convenzioni: `go run ./cmd/vibe …` esegue la CLI dalla root del repo.
Compila un binario con `go build -o vibe ./cmd/vibe` e usa `./vibe …`.
(`make build` fa solo type-check; `make run` senza argomenti stampa
l'help ed esce con 1.)

## 1. Prerequisiti

- **Go 1.27.5** è il riferimento di sviluppo e CI. Il prodotto richiede almeno Go 1.25.0 per i link simbolici in `os.CopyFS`. Installa l’SDK nel `PATH` e prepara le dipendenze prima dei test offline. Usa `GOTOOLCHAIN=local` per evitare download impliciti dell’SDK. T20 congela separatamente Go 1.27.5. Build del pacchetto e preparazione dei moduli richiedono quella versione esatta nei rispettivi percorsi, incluso il percorso ristretto del launcher.
- **CLI OpenCode installata e autenticata**: `opencode --version`
  deve funzionare. `vibe doctor` la sonda e rifiuta versioni sotto il
  minimo supportato.
- **Un repository git** in cui lavorare. I gate leggono `git status`,
  quindi il workspace deve essere un worktree git con
  `./scripts/check` verde (quello script è il quality gate obbligatorio
  che l'engine esegue).
- **Un modello per ogni ruolo** (`architect`, `developer`, `reviewer`
  in `vibe.yaml`). Per la prima run vanno bene modelli economici.

Per sviluppare vibe servono anche Node 22 (`make check` esegue i test
UI della dashboard); per usare l'app non serve Node.

## 2. Setup iniziale

```bash
git clone <this-repo> my-project
cd my-project
make setup     # scarica i moduli, installa i git hooks
make doctor    # controlla toolchain, hooks, env e placeholder
make tools     # installa i linter pinnati richiesti dal gate
make check     # il gate completo obbligatorio (deve essere verde)
```

Scorciatoia per un nuovo progetto da un nome — directory, repo git,
README, regole agente, un PRD demo eseguibile, un gate di qualità reale per
stack, init, modelli e doctor finale in un colpo solo
(pianificazione ed esecuzione restano manuali). Si lancia da ovunque;
un nome nudo crea `./<nome>` nella directory corrente:

```bash
/path/to/vibe-repo/scripts/new-project ~/progetti/my-app \
  --architect-model <id-economico> --developer-model <id-economico> --reviewer-model <id-economico> [--prd-model <id-economico>] \
  [--stack go] [--prd prd-esistente.md] [--convert] [--no-suggest]
```

Ometti i valori obbligatori su un terminale (o imposta
`NEW_PROJECT_WIZARD=1`) per un wizard guidato: chiede il path, lo
stack, i tre modelli (per numero da `opencode models` o ID esatto —
Invio ripete la scelta precedente), un path PRD opzionale e il
toggle del consiglio architect, poi mostra un riepilogo e chiede
conferma prima di creare qualsiasi cosa. Ogni validazione del
percorso con flag resta valida. Senza terminale e senza la
variabile, i valori mancanti falliscono subito con l'usage invece
di restare in attesa di input.

- `--stack` vale `go` di default (`go.mod`, placeholder `main.go`,
  gate con `go vet`/`build`/`test`); `node` e `python` generano gate e
  manifest propri, `none` lascia uno stub che passa — va detto
  esplicitamente, e sostituito prima di fidarsi di una run.
- Gli ID modello sono validati contro `opencode models` prima di
  scrivere qualsiasi cosa; un refuso fallisce subito, non al plan.
- Lo scaffold scrive anche `.opencode/agents/` (vedi sezione 3).
- Di default ottieni un `prd.md` demo eseguibile (un requisito,
  `FR-01`: un file `greeting.txt`): sostituiscilo con il PRD vero,
  oppure lancia subito `vibe plan --prd prd.md --run r1` per provare
  il ciclo completo. `--with-prd` è un alias deprecato dello stesso
  demo. `--prd PATH` copia invece un file esistente come `prd.md` —
  l'originale resta intatto, e un path sbagliato fallisce prima di
  creare qualsiasi cosa.
- `--convert` riscrive il PRD sorgente nel formato della piattaforma con
  il modello converter prima di scrivere `prd.md`; se la conversione
  fallisce, il PRD grezzo viene copiato e stampato un warning (lo
  scaffold non si blocca mai).
- Un PRD copiato viene controllato con la stessa regola che impone
  `plan`: se mancano gli ID requisito, una chiamata architect propone
  la tabella da aggiungere (saltala con `--no-suggest`). Anche il demo
  integrato viene sempre controllato (gratis, mai con `--suggest`):
  un demo rosso è un bug dello scaffold, non un PRD mancante.
  Lo scaffold si completa sempre; un doctor verde alla fine significa
  che il progetto può procedere alla sezione 5.
- Gli step di verifica sono allowlisted per comandi Go (`go test`,
  `./scripts/check`, …): il demo punta allo `--stack go` di default.
  Con altri stack il gate verifica comunque il lavoro, ma l'architetto
  potrebbe aver bisogno di una guida se emette un check non allowlisted.

## 3. Inizializza un workspace

Dentro il progetto su cui devono lavorare gli agenti:

```bash
vibe init
```

Scrive `vibe.yaml` (dall'esempio embedded; non sovrascrive mai un file
esistente) e crea `.vibe/` più `.vibe/runs/`. Poi **modifica
`vibe.yaml`** — i tre ID modello sono placeholder e la pianificazione
fallisce finché non li sostituisci:

```yaml
opencode:
  executable: opencode        # binario CLI invocato da `vibe`
  timeout: 45m                # tetto per singola chiamata agente
  max_output_bytes: 10485760
  env_allowlist: ["PATH", "HOME", "TMPDIR", "LANG", "OPENCODE_*"]
  # Solo allowlist esplicita: l'ambiente del figlio è costruito SOLO da
  # queste. Mai "*": perderebbe ogni secret. Aggiungi credenziali del
  # provider (es. OPENCODE_API_KEY) solo dove servono al modello.
agents:
  architect:  {name: architect, model: <tuo-modello>, read_only: true}
  developer:  {name: developer, model: <tuo-modello>, read_only: false}
  reviewer:   {enabled: true, name: code-reviewer, model: <tuo-modello>, read_only: true}
  converter:  {name: prd-converter, model: <tuo-modello>, read_only: true}  # opzionale
execution:
  max_parallel_tasks: 1      # la v1 è seriale; deve restare 1
  max_attempts_per_task: 3
  max_replans: 3
  max_wall_time: 4h           # il budget parte dalla creazione della run
  require_plan_approval: true # ogni piano richiede approvazione umana
  auto_commit: false          # auto commit/push/deploy vietati in v1
  auto_push: false
  auto_deploy: false
  require_quality_gate: true  # non disattivabile
  quality_gate_command: ["./scripts/check"]  # il gate obbligatorio
web:
  bind: 127.0.0.1            # solo loopback: 127.0.0.1, ::1, localhost
  port: 8787
  require_auth_for_mutations: true  # obbligatorio in v1
# storage.path è opzionale e vuoto di default: il database di stato
# sta fuori dal worktree (vedi sezione 10).
```

La validazione è rigida e fail-closed: chiavi ignote, secondo
documento YAML, `env_allowlist: ["*"]`, architect scrivibile,
reviewer leggibile, `max_parallel_tasks != 1` o bind non loopback
sono tutti rifiutati con errore per campo. Controlla con:

```bash
vibe doctor            # config, sonda opencode, repo git, path di stato
vibe doctor --json     # leggibile dalle macchine
```

`doctor` verifica anche che la CLI OpenCode parli il protocollo
(`--format json`) e rispetti la versione supportata.

`init` scrive anche `.opencode/agents/` (architect, developer,
code-reviewer) con permessi espliciti per i tool di sola lettura nelle
run non interattive; senza di essi ogni chiamata tool dell'agente viene
negata e il plan fallisce. I file agente mancanti non vengono mai
sovrascritti, e un workspace già inizializzato può aggiungerli dopo con:

```bash
vibe init --agents       # modalità riparazione: scrive solo i file agente mancanti
vibe init --agents --force  # aggiorna scaffold obsoleti (sovrascrive)
```

`init --agents` scrive i file con i nomi configurati in `vibe.yaml`,
quindi ripara anche gli agenti rinominati. Queste definizioni sono del
motore: non confonderle con i file subagent interattivi, che usano
`mode: subagent` e sono ignorati da `opencode run`.

`vibe doctor` controlla che le tre definizioni esistano **e** dichiarino
`mode: primary` (un file `subagent` fa ricadere `opencode run` su un
agente di default i cui tool sono negati).

## 4. Scrivi un PRD

Il PRD è Markdown. Le tabelle dei requisiti sono la forma normativa:
la prima cella di ogni riga è l'ID del requisito, e i piani devono
coprire esattamente quegli ID — né più, né meno.

```markdown
| FR-01 | P0 | Aggiungi greeting.txt con una riga "hello" | greeting.txt esiste con una riga |
```

Regole degli ID (applicate prima che parta qualsiasi agente):

- Formato `FR-01` o `NFR-12` (due o più cifre). I due schemi possono
  coesistere in una tabella; ciò che viene rifiutato è uno schema non
  canonico in una tabella dei requisiti (es. `REQ-02`, `fr-01` o
  `FR-1` accanto a ID canonici).
- ID ignoti o spuri (es. una cella di tabella che sembra un ID ma non
  è un requisito) sono rifiutati; token tecnici come `SHA-256` non
  vengono scambiati per ID.

## 5. Pianifica (`vibe plan` — percorso legacy di fixture)

Controlla prima il PRD — la stessa regola ID che `plan` impone,
senza spendere una chiamata al modello:

```bash
vibe prd check --prd prd.md            # exit 0: presenti ID canonici FR-##/NFR-##
vibe prd check --prd prd.md --suggest  # niente ID? una chiamata architect propone
                                       # la tabella da inserire e dove;
                                       # il PRD non viene mai riscritto
```

- `prd check` è read-only: non scrive mai nel workspace e non chiama
  mai un modello salvo `--suggest`.
- Output `--json`: `prd`, `requirements`, `stray`, `ok`.

Per riscrivere un PRD non ottimizzato invece di controllarlo soltanto:

```bash
vibe prd convert --prd raw.md            # scrive raw.vibe.md
vibe prd convert --prd raw.md --out prd.md
vibe prd convert --prd raw.md --verbose # tool call su stderr
```

- Una chiamata al converter (`agents.converter`; senza, il **modello**
  dell'architetto con le istruzioni del converter, dichiarato in output).
  Il PRD viaggia inline in una directory temporanea, quindi il modello
  non tocca mai il workspace.
- L'output viene scritto **solo** se passa la stessa regola degli ID; una
  risposta rifiutata è salvata come `<out>.rejected.md` ed esce 1.
- `--out` vale `<prd>.vibe.md` e non può essere un alias dell'input.
- Output `--json`: `input`, `output`, `model`, `fallback`,
  `requirements`, `ok`; `--verbose` racconta le tool call su stderr (lo
  stdout tiene il verdetto, o JSON).

```bash
vibe plan --prd prd.md --run r1
```

- `--run` è obbligatorio e deve essere un singolo componente di path
  (niente `/`).
- L'architect (X) produce un piano versionato; i task ricevono ID
  runtime unici e ogni task mappa almeno un requisito.
- Output leggibile: `plan v1 ready: N tasks`, più
  `approval pending: <id>` quando serve l'approvazione (il default).
- Output `--json`: `run`, `plan_version`, `plan_version_id`,
  `approval` (vuoto se l'approvazione è spenta), `tasks` (ID in
  ordine).
- Un piano rifiutato (violazione di schema, copertura, DAG o verifica)
  blocca la run con la motivazione; niente viene schedulato. Exit code
  `1` in errore, `2` quando serve una decisione umana.
- Gli step di verifica girano senza shell, eseguiti alla lettera
  dall'engine: ognuno deve essere un solo comando dalla allowlist
  (`go build`, `go list`, `go test`, `go vet`, `go version`, `gofmt`
  senza `-w`, `./scripts/check`), senza prosa, backtick, pipe, `&&`
  o `;`. Prosa tipo "run the tests" viene rifiutata al plan, prima
  che possa bloccare un task a metà run.
- `terminal="tool-calls"` significa che l'architetto non ha potuto
  leggere ciò che gli era stato indicato: le sue chiamate tool sono
  state negate. È sempre una definizione `.opencode/agents/` mancante
  — lancia `vibe init --agents` nel progetto, poi `vibe doctor` (il
  check `agents` deve essere verde).
- Un piano rifiutato salva il testo grezzo dell'agente in
  `.vibe/runs/<id>/prompts/plan.result.txt` accanto al prompt, così un
  blocco `not valid JSON` si ispeziona senza riprodurre la run. Prosa
  o un singolo fence markdown attorno all'unico documento JSON sono
  tollerati; due documenti (o nessuno) sono rifiutati, mai indovinati.

## 6. Approva il piano

```bash
vibe approve --approval <id> [--reason "..."] [--actor owner]
vibe reject  --approval <id> [--reason "..."] [--actor owner]
```

- Approve porta la run a `ready`; reject la porta a `blocked`, da
  cui si può fare replan (vedi sezione 9).
- Le approvazioni scadono dopo 24 ore. Decidere un'approvazione
  scaduta la fa scadere rumorosamente e blocca la run, invece di
  applicare un giudizio umano vecchio.

## 7. Esegui (`vibe run` — percorso legacy di fixture)

```bash
vibe run --run r1
```

L'engine seriale ripete: prende il prossimo task eleggibile, lo tenta
sotto lease, esegue gli step di verifica più il gate obbligatorio,
raccoglie le review (R, poi il supervisore X) e applica il verdetto —
approva, rework entro budget, replan, oppure blocca. Ctrl-C ferma il
loop tra un task e l'altro: ogni attempt committa in modo atomico.
Flag: `--corr` (correlation id) e `--max-iterations` (paracadute del
loop, default 1000).

Exit code:

- `0` — run completata: ogni task in scope approvato o skippato e
  gate finale verde.
- `2` — serve una decisione umana (approvazione piano o skip, oppure
  run parcheggiata).
- `1` — errore o run bloccata. La riga leggibile termina con la
  motivazione (es. `run blocked after 3 iterations: task … blocked`).

I budget limitano il lavoro nuovo, mai la chiusura contabile: gli
attempt sono limitati a `max_attempts_per_task × task` (alzati in modo
additivo dai replan, mai abbassati), i replan a `max_replans`, e il
wall clock parte dalla creazione della run. Un budget esaurito blocca
la schedulazione con un messaggio esplicito invece di fermarsi in
silenzio.

## 8. Segui l'avanzamento

```bash
vibe status --run r1              # stato, versione piano, task fatti/totali,
                                  # approvazioni pendenti, eventi, riga budget
vibe tasks  --run r1              # una riga per task: id [stato]
                                  # attempts=N verdict=… gates=green|red — titolo
vibe logs   --run r1 [--limit N]  # audit trail degli eventi, i recenti per ultimi (default 100)
vibe report --run r1 [--format md|json] [--out PATH]
                                  # tracciabilità dei requisiti ed evidenze
```

Tutti e quattro accettano `--json` (per `report`, `--json` implica
formato JSON) e, come ogni comando, `--config PATH` per puntare a un
altro `vibe.yaml`.

## 9. Dashboard (`vibe serve`)

```bash
export VIBE_AUTH_TOKEN="$(openssl rand -hex 32)"
vibe serve [--port 8787] [--bind 127.0.0.1]
# vibe dashboard on http://127.0.0.1:8787 (mutations require VIBE_AUTH_TOKEN bearer)
```

Il token te lo inventi tu: va bene qualsiasi stringa casuale robusta
(es. la riga `openssl` qui sopra). Non viene da nessun servizio: è un
segreto condiviso tra te e la dashboard. Serve perché nessun altro
processo locale o sito web possa premere i bottoni della dashboard al
posto tuo: le letture su loopback sono libere, ma ogni mutazione
richiede l'header bearer più una richiesta same-origin.

- Solo loopback: qualsiasi altro bind è rifiutato. Una porta occupata
  fallisce rumorosamente invece di servire altrove.
- Senza `VIBE_AUTH_TOKEN` il comando rifiuta di partire. Il token serve
  per avviare il server; una volta avviato, le letture sono libere e
  solo le mutazioni richiedono il bearer token. Il token non vive mai
  nello YAML (né in script committati). Se lo perdi, generane uno nuovo
  e riavvia `serve`: nessuno stato dipende da esso.
- Apri l'URL stampato e incolla il token (resta in `sessionStorage`).
  Il campo è mascherato con un toggle Mostra/Nascondi, e il salvataggio
  prima verifica il token contro il server: `token valido` lo salva,
  `token non valido` significa ridigitarlo (in caso di fallimento non
  viene salvato nulla).
  Le letture sono libere; ogni mutazione invia l'header bearer e deve
  arrivare dalla stessa origin. Niente CDN, niente richieste esterne.
- La pagina iniziale crea le run: incolla il markdown del PRD (o carica
  un file `.md`, che riempie solo la casella) con un id di run
  opzionale — vuoto significa generato dal client. Creare una run la
  pianifica soltanto, e la pagina naviga subito: lo stream degli eventi
  racconta il planning in background in tempo reale (`run.created` →
  `run.planning` → `agent.started` → `agent.finished` →
  `run.plan_ready` o `run.blocked`), così un plan bloccato è visibile
  invece di un bottone congelato.
- Il pannello pre-volo rispecchia `vibe doctor` (config, sonda
  OpenCode, repo, database di stato): controllalo prima del primo
  piano, così modelli sbagliati o CLI assente emergono qui e non a
  metà run.
- La pagina di dettaglio richiede gli skip di scope: scegli un task
  pending, ready o blocked, imposta risk (default `scope`) e una reason
  opzionale, e decidi l'approvazione risultante in Approvals. Gli skip
  chiesti qui usano sempre il TTL di default di 24 h; TTL custom solo
  da CLI. L'engine parcheggia invece di schedulare scope indeciso.
- La dashboard segue le run via server-sent events (con fallback a
  polling). Osserva e decide, e può anche avviare una run approvata:
  il bottone **Run** (abilitato quando la run è `ready`) avvia il loop
  del motore in background, raccontato dal log dell'agente. Può esistere
  un solo loop per run — avviarne due, o mentre un altro `vibe run` lo
  tiene altrove, viene rifiutato — e Ctrl-C su `serve` cancella e drena
  ogni loop prima che la porta si chiuda.
- La pagina di dettaglio ha un **log dell'agente**: cosa è stato scritto
  all'agente (il bottone Prompt mostra il prompt esatto, PRD i requisiti)
  e cosa fa l'agente in tempo reale — chiamate tool con target e stato,
  testo del modello aggregato per step, errori. Il testo del modello è
  redatto e troncato, il log arriva al massimo a 200 eventi per
  invocazione più un marcatore di troncamento (la tabella eventi è
  append-only), e il DOM tiene le 500 righe più recenti.
- **Files** mostra cosa ha prodotto la run: i file attesi del piano
  attivo che esistono nel worktree, con il contenuto (limitato, binari
  segnalati, mai path fuori dal piano). **Rejected plan** mostra il testo
  grezzo dell'architetto per un piano rifiutato dall'engine — esiste solo
  in quel caso, quindi su una run riuscita lo dice inline. L'evidenza dei
  requisiti registrata dai reviewer compare sotto **Evidence**.
- Il dettaglio run mostra una tabella **Execution** con una riga per task:
  riepilogo completo, stato e azioni (approve/reject sulle approval dei
  requisiti mappati, skip per quelli pending). Creare una run passa dal
  gate **Review PRD** di default: `Create run` apre prima Adapt e solo
  **Approve & run** crea la run; togli la spunta per creare subito.
- **Delete** elimina una run per sempre dalla tabella (colonna Actions)
  o dal menu della pagina di dettaglio, dopo un dialog con id e stato
  della run: riga, storia e `.vibe/runs/<id>` spariscono, i file del
  workspace restano, e una run lavorata da un engine viene rifiutata —
  prima fermalo. L'event log append-only sopravvive per scelta (ADR 0019).
- **Adapt PRD** (nella pagina iniziale) esegue il converter come job in
  background: il click ritorna subito, il pannello mostra il log live
  (tool call, testo, errori) con modello, durata e conteggio eventi, e
  a successo il documento adattato in una casella **modificabile** con il
  conteggio requisiti. **Approve & run** copia la tua versione editata
  nel campo PRD e crea la run; **Discard** la scarta e tiene l'originale.
  Un fallimento mostra l'errore con l'output rifiutato. I job sono in
  memoria: un restart li perde, mai il PRD.

## 10. L'umano nel loop

Tagli di scope, parcheggi, crash e retry:

```bash
vibe skip --run r1 --task <id> [--risk "…"] [--reason "perché lo scope cade"] [--ttl 24h]
vibe approve --approval <id>   # applica lo skip
vibe reject  --approval <id>   # lascia il task intatto
vibe pause  --run r1           # stop dell'operatore (parcheggio)
vibe hold   --run r1           # parcheggia in attesa di una decisione umana
vibe resume --run r1           # torna a running (rifiuta le bloccate con lavoro in sospeso)
vibe recover --run r1          # riconcilia dopo lo stop dell'engine:
                               # gli attempt running diventano unknown, le run
                               # pulite si parcheggiano, la pianificazione
                               # interrotta si azzera; rifiuta mentre un altro
                               # engine tiene il lock della run
vibe retry --run r1 --task <id> [--force]
                               # riprova un task incerto dopo recovery;
                               # --force scavalca un budget esaurito per
                               # esattamente un attempt in più (auditato)
vibe delete --run r1 --yes    # elimina run e .vibe/runs/r1 per sempre
                               # (rifiuta le run vive; --yes obbligatorio)
```

Regole che contano:

- Uno skip si chiede solo per task pending, ready o blocked, e si
  decide solo mentre è pending e non scaduto (TTL default 24 ore).
  L'applicazione controlla insieme id esatto del task, stato approved
  e scadenza.
- Mentre uno skip è indeciso, l'engine parcheggia invece di
  schedulare il task; un attempt che perde la corsa rifiuta di
  partire.
- `retry` riporta a running una run bloccata così il prossimo
  `vibe run` la continua; `resume` riavvia le run parcheggiate.

## 11. Dove sta lo stato

- **Database di stato** (default): fuori dal worktree, in
  `XDG_STATE_HOME/vibe/<workspace>-<hash>/state.db`, così lo stato
  dell'engine non può mai invalidare un diff del worktree. Imposta
  `storage.path` per cambiarlo; un path relativo mantiene il layout
  legacy dentro il worktree con un warning.
- **Directory di run**: `.vibe/runs/<id>/` contiene snapshot del PRD,
  prompt e `.engine.lock`. Un solo engine per run: un secondo `run`,
  `plan`, `replan` o `recover` sulla stessa run fallisce subito
  invece di correre in parallelo. Il lock si rilascia alla morte del
  processo, quindi la recovery dopo crash funziona sempre.
- **Tabella eventi** append-only (UPDATE/DELETE rifiutati dai
  trigger): l'audit trail è la fonte di verità.

### Progetto vs piattaforma: cosa committare

Quando usi vibe come strumento — compili il binario una volta sola,
`vibe init` in un repository qualsiasi — un commit contiene solo il
tuo progetto: i suoi file più `vibe.yaml`. Tutto il resto resta fuori
per disegno:

- `.vibe/` (run dir, prompt, snapshot, lock, stato legacy) è reso
  git-ignored da `vibe init` stesso.
- Il database di stato sta fuori dal worktree di default; gli schemi
  degli agenti vanno in una temp dir.
- I segreti non finiscono mai nei file: chiavi dei provider e
  `VIBE_AUTH_TOKEN` viaggiano solo via ambiente, e `vibe.yaml`
  contiene nomi, non valori.

Regola pratica: `git status` deve mostrare i file di progetto e
`vibe.yaml` — nient'altro. (Se sviluppi *dentro* un clone di questo
boilerplate, piattaforma e progetto condividono un unico repo per
costruzione.)

## 12. Risoluzione problemi

| Sintomo | Causa | Cosa fare |
|---|---|---|
| `plan rejected: …` (schema/copertura/DAG) | PRD o piano viola il contratto | Leggi la motivazione, correggi il PRD (ID, copertura, dipendenze), pianifica di nuovo; la run resta pianificabile |
| Gate rosso, `gates=red` su un task | Verifica o `./scripts/check` falliti | Guarda l'excerpt in `logs`, correggi, il task fa rework entro budget poi si blocca |
| `attempt budget exhausted (n/m)` | Allowance per task esaurita | `retry --force` per un attempt auditato, oppure replan (più task, cap più alto) |
| `skip approval expired` | Decisione oltre il TTL | La run si blocca rumorosamente; chiedi un nuovo skip |
| `plan approval expired` | Decisione oltre le 24h | La run si blocca; replan da `blocked` |
| `is already running under another engine` | Un engine vivo possiede la run | Ferma quell'engine prima, poi `recover`/`run` |
| `refusing non-loopback bind` | `--bind` fuori da 127.0.0.1/::1/localhost | Bind loopback; la dashboard è locale per disegno |
| `mutating API requires auth` | `VIBE_AUTH_TOKEN` non impostato | Esportalo prima di `serve` |
| `opencode … older than supported` | CLI troppo vecchia | Aggiorna OpenCode (>= 1.18.0); `doctor` riporta la versione |
| `run left …` / `no eligible tasks` | Un task è morto fuori dallo scheduler | `recover`, poi `retry`/`skip` del task in sospeso, poi `resume` + `run` |
| `task … is …, an attempt requires ready or rework` | Stato toccato a mano o corsa | `recover` per riconciliare, poi procedi |

## 13. Prossimi passi

- `docs/it/SMOKE.md` — il controllo end-to-end con agente reale che
  la suite ermetica non può coprire; eseguilo prima di una release e
  dopo aver toccato prompt, schemi, config degli agenti o l'adapter.
- `docs/it/DEBUGGING.md` — log, bundle e loop di debug.
- `docs/it/SECURITY.md` — modello delle minacce, secret, auth.
- `docs/it/INVARIANTS.md` — i dodici invarianti applicati e i test
  che li fissano.
- `docs/it/PROJECT-CONTRACT.md` — le dieci decisioni pinnate.
- `docs/it/adr/` — architecture decision records.
- `internal/cli/example.yaml` — il riferimento annotato della config
  che `vibe init` copia.
