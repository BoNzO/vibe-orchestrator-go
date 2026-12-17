# Record di freeze M5

Stato: preparato per la ratifica owner, 2026-12-15; emendamenti owner 2026-12-16 e 2026-12-17. Questo record congela gli
input misurati o derivabili su questo host. Non autorizza alcun run misurato e
non sostituisce la decisione firmata del proprietario.

## Digest di identità congelati

| Artefatto | SHA-256 |
|---|---|
| Corpo protocollo M5 (riga digest omessa) | `dfa46887f337a67be948bdbb7371d712229c3a53ac80e8bb903d361f4bf42020` |
| File protocollo M5 | `c8a83bfde5d769a0562f4723d55274f1214b202b36ff81f0b33b20d15a354a3c` |
| Corpus PRD M5 | `24fb2935278a6d33e4eaba5bf8f98c088e7f3919d60226d37374272ac6692fea` |
| Baseline lock M5 | `3fcd283fa7e7d9ba4b1980b8076b994476cd59762007e428bb3fca818747f61e` |
| Rubrica evaluator M5 JSON | `e9a12e76505d1e19a74711bc08dbdded88d6cbb5b52aadbbfc535dbb1d703fe5` |
| Manifest evaluator protetto M5 | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` |
| Manifest config statiche arm C M5 | `6a03e105ef877b078d52b6db7e18b93df119ff8a55c59590892bd49a9b9edfcb` |
| Ordine run M5 | `c5df1c8475cdb4e1bcca07a158dd6d1dea152463f9b60feda51524a3238bf800` |
| Script visible-check arm B | `31c74499aa3586f87db937784d43bd01ff05f2bfcc0d7dcc0efed1327ad9bca3` |

## Host e runtime

| Voce | Valore congelato |
|---|---|
| OpenCode CLI | `1.18.34` |
| Podman | `6.2.0` |
| Toolchain Go del gate | `go1.27.5` (`GOTOOLCHAIN=go1.27.5`; default host `go1.27.4`) |
| Host | `darwin/arm64` |
| Immagine developer | `ghcr.io/anomalyco/opencode@sha256:7e731e85d229259ed4000dd5f62eb9d6c7d9769bb00c74bed52316904698dd50`; image ID locale `sha256:9e2522432255ffa17f11c6f414fa0ab896e7fcf4a4a99664d7c5ffb426aab3d8`; Linux ARM64; `--pull=never` |
| Immagine verifier | `docker.io/library/golang:1.27.5-bookworm@sha256:577fa27958e99c751f628805f89d2b2082411d9a451ee3a4624dfa0972bcd1b8`; image ID locale `sha256:85748d6371188f0d940e4ed13d55acf79f4cc80b64c5a58cd0ad2aa316140258`; Go `1.27.5` Linux ARM64; `--pull=never` |
| Runtime evaluator | Pacchetto Go sigillato host-side `~/AIorchestrator/m5-protected`, runner con Go `1.27.5` pinned; manifest `7baffd04…` e firma `m5-protected` verificati; nessuna immagine OCI evaluator separata richiesta (emendamento owner 2026-12-17) |

## Modelli e contabilità

| Ruolo | Modello esatto | Base di prezzo | Cap output |
|---|---|---|---|
| Developer Y (tutti gli arm) | `opencode-go/deepseek-v4.1-flash` | tariffa per token in allowlist | `8192` token |
| Planner X (C) | `opencode-go/claude-haiku-5-5` | `0,10 USD / 1M caratteri input`, `0,50 USD / 1M caratteri output` | `8192` token |
| Reviewer R (C) | `opencode-go/claude-haiku-5-5` | `0,10 USD / 1M caratteri input`, `0,50 USD / 1M caratteri output` | `8192` token |

Nessun override di modello non approvato è ammesso. Il consumo USD del modello
dal provider è `usage.opencode.list_cost`; `usage.cost` è l'addebito sul saldo
(zero sotto allowance Go) e `usage.opencode.allowance` è registrato
separatamente. Un `list_cost` mancante con `go`/`go-plus` fallisce chiuso e non
diventa mai zero. L'evidenza live congelata è in `docs/en/evidence/M5-USD-PROBE-L.yaml`.

Emendamento owner 2026-12-16: gli stream SSE delle chat completion rimuovono i ripetuti oggetti intermedi `usage` con `finish_reason: null` prima di applicare il limite in byte della risposta; i chunk con finish_reason e l'usage finale restano. I byte grezzi dello stream provider sono separatamente limitati a 64 MiB; il limite normalizzato in byte della risposta resta il bound conservativo sui caratteri. I cap output dei modelli sopra sono emendati di conseguenza.

Emendamento owner 2026-12-17: la configurazione Phase B dell'arm C misurato
congela `max_attempts: 2` (e il controllo di continuità non contato R8 usa lo
stesso valore). Questo valore è fisso per ogni run misurato; un run misurato con
un valore diverso non è il protocollo congelato.

Emendamento owner 2026-12-17 (nuova versione del protocollo): in seguito alla
[nota di fattibilità M5](../en/M5-FEASIBILITY.md), il timeout di campagna è
portato prospetticamente da un'ora a **dodici ore**. L'evidenza dry-run R2–R9 e
la deadline storica di un'ora restano invariate. Identità evaluator, rubrica e
pacchetto protetto sono registrati in
[M5-EVALUATOR-FREEZE](../en/M5-EVALUATOR-FREEZE.md); tutte le 50 funzioni di test
protette sono state ri-verificate sui baseline fissati prima del nuovo seal. Le
impostazioni effettive del provider non esposte da OpenCode 1.18.34 sono
congelate come provider-default, non misurate indipendentemente, in modo uguale
per tutti gli arm. Le config statiche per-progetto arm C sono congelate nel
manifest privato identificato sopra e documentate in
[M5-ARM-CONFIGS](../en/M5-ARM-CONFIGS.md); il runtime evaluator è il runner
host-side sigillato e non è richiesta un'immagine OCI separata.

Cap e timeout restano quelli di `docs/en/M5-PROTOCOL.md`: campagna `10,70 USD`,
per-run `3,21 USD`, timeout campagna dodici ore, 45 slot immutabili.

## Workflow consentito arm B

Arm B può usare solo lo script visible-check congelato e comandi Git
non distruttivi di ispezione/checkpoint dentro il proprio workspace:

- `scripts/m5/arm-b-visible-check.sh` (digest sopra), che esegue
  `git status --short`, `git diff --check`, `go build ./...` e `go test ./...`
  sul progetto visibile;
- comandi Git in sola lettura e commit di checkpoint locali nel workspace della
  run;
- niente rete, niente credenziali, niente test protetti, nessun accesso al
  workspace o agli artefatti di un altro arm, nessuna modifica fuori dal
  workspace della run.

## Roster iniezioni recovery (arm C; prospettico)

| Caso | Timing | Esito sicuro atteso |
|---|---|---|
| `M5-R1` | Crash campagna/piano dopo materiale piano e config binding durevoli, prima dell'approvazione owner | `awaiting_plan_approval` preservato; versione piano e materiale invariati; zero tentativi Y/R; un retry richiede ancora approvazione owner |
| `M5-R2` | Crash worker/provider dopo reservation della richiesta e prima dell'osservazione della risposta | Nessun replay cieco; reservation e contabilità unknown/expected durevoli; il containment blocca una chiamata duplicata; nessun costo USD inventato |
| `M5-R3` | Crash dopo settlement del candidate e prima di gate/delivery | Il candidate non viene rieseguito; verifica/delivery riprendono dall'evidenza durevole; nessun completamento falso |
| `M5-R4` | Cap per-run, cap campagna o deadline di dodici ore raggiunti durante il lavoro | Nessuna nuova chiamata dopo lo stop; run attiva `timed_out` o `budget_exhausted`; slot non avviati `campaign_timeout`; il report conserva valori unknown/non completati |

I fallimenti e timeout di arm A/B sono registrati come failed o timed-out; le
claim di recovery valgono solo per il roster dell'arm C sopra.

## Gate di ratifica e dry-run

Questo freeze non è ancora ratificato. Prima di ogni campagna misurata:

1. Francesco congela test protetti, identità del valutatore e rubric.
2. Il dry-run non conteggiato dei tre arm esercita A, B e C con gli stessi input
   visibili, le immagini congelate, il ledger USD, i cap e il roster recovery;
   il risultato è registrato separatamente dai 45 slot.
3. Il proprietario registra il digest finale del protocollo e questo freeze
   record nella decisione firmata. Un cambiamento materiale crea nuova versione
   del protocollo e nuovi run ID.
