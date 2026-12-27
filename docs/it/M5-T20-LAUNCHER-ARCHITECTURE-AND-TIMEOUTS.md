# Catena di esecuzione T20, timeout e launcher R4 indipendente dalla sessione

Data: 2026-12-27. Ambito: infrastruttura di lancio strutturale per R4; il
candidato prodotto `d953a792994a3dcd1a816f4cebcf2b3e8061e21d` resta invariato.

## Gerarchia dei processi

`Sessione OpenCode -> harness shell/comando background -> runner Python congelato (run_t20_diagnostic.py) -> vibe m5 run (coordinatore Go) -> host controller vibe-phaseb-linux-arm64 via podman machine ssh -> controller guest vibe-phaseb --guest -> worker OpenCode CLI / container verifica / evaluator sigillato`.

In R3 girava `caffeinate -> python run_t20_diagnostic.py -> vibe m5 run ->
podman machine ssh vibe-phaseb --guest -> worker OpenCode CLI` ed è stato
terminato nel runner Python host dal SIGTERM dell'harness shell/background
esterno dopo 600 s, mentre il container di verifica guest eseguiva `go test`.

## Timeout prima di R4 (osservati o definiti nel codice)

| Livello / timeout | Valore effettivo | Stato/effetto R3 |
|---|---|---|
| Sessione/tool OpenCode / comando background | 600 s nell'harness di lancio R3 (timeout comando `background`) | **Causa primaria effettiva R3**: SIGTERM al process group runner; campagna lasciata `open`/slot1 `running`/task `verifying`; nessuna ripresa |
| Timeout attempt agente OpenCode | Planner default 10 min (`DefaultPlannerTimeout`); developer default 45 min (`DefaultAttemptTimeout`); gate default 10 min; Phase B propaga la deadline coordinatore all'invocazione offline | Non raggiunto nello stop verifica R3 |
| Default comandi esterni Python | `t20_subprocess.run_external` default 120 s; `_ext` runner default 300 s | Comandi infrastrutturali limitati; arm C esplicitamente sovrascritto |
| `go mod download` | 600 s per slot | Non fallito in R3 |
| Probe quota | 60 s | Completato prima init R3 |
| Caricamento immagini VM / lifecycle | Podman ssh image load 300 s; comandi VM default 120 s | Completato per slot 1 R3 |
| Deadline coordinatore | Deadline assoluta campagna 5 h fissata a init; `arm_c_timeout_seconds(deadline_at)` = rimanente + 30 s grazia, rifiuta se scaduta; guest riceve `--deadline` RFC3339Nano | Non raggiunta; deadline R3 era 13:19:19Z |
| Deadline guest / Phase B | Eredita deadline assoluta coordinatore; default standalone 15 min (`defaultCommandTimeout`); parent più corto vince, mai esteso | Non raggiunta |
| Timeout gateway/provider | Deadline request gateway/limiti route (`Limits.Timeout`), regole streaming provider; cap richiesta reale M2 300 s per stream lenti | Non raggiunto nella verifica R3 |
| Timeout review/attempt/verifica | Derivati da config/deadline campagna; fallimenti contenuti preservano reservation unknown | Non raggiunti |
| Propagazione segnali | Il runner Python non ha signal handler: SIGTERM/SIGHUP/SIGINT default terminano il runner; guest Go gestisce solo `os.Interrupt`; terminazione CLI contenuta escala a SIGKILL process group | SIGTERM esterno R3 ha ucciso il runner; nessun teardown grazioso; VM `vibe-m5t20-r3-s01` rimasta ferma e rimossa manualmente |

I timeout di supervisione **non** sono la deadline autorizzata della campagna.
R4 mantiene invariata la deadline assoluta di 5 ore e rimuove il lifetime
caller/sessione dal percorso di esecuzione: il wrapper supervisionato da
launchd non ha limite esterno di 600 s, non dipende dal TTY e non ha il processo
chiamante nella catena parent.

## Architettura launcher R4 (`scripts/m5/t20_launcher.py`)

- `start` è un comando breve: valida GO/package/integrità offline e root fresca
  prima di qualsiasi effetto live, acquisisce atomicamente il lock monouso con
  `O_CREAT|O_EXCL` modo `0600`, scrive un plist launchd one-shot nella directory
  stato del tentativo (mai `~/Library/LaunchAgents`), invoca
  `launchctl bootstrap gui/<uid> <plist>` e termina.
- launchd (dominio utente GUI, `RunAtLoad=true`, `KeepAlive=false`, nessun
  intervallo/calendario, nessuna persistenza login/reboot) esegue
  `run-supervised` in sessione separata con percorsi assoluti, working directory
  esplicita e ambiente minimale (`HOME`, `PATH` sanificato, `PYTHONUNBUFFERED`,
  `GOTOOLCHAIN`, locale, `TMPDIR` opzionale; nessuna credenziale).
- `run-supervised` scrive heartbeat/stato atomici 0600, esegue
  `caffeinate -dimsu` attorno al runner congelato, redirige stdout/stderr su
  file persistente (nessuna pipe, nessun deadlock, Python non bufferizzato),
  registra PID wrapper/child, ultimo aggiornamento, exit code, segnale e motivo,
  inoltra SIGTERM/SIGINT/SIGHUP al process group child, preserva il lock e
  scarica il job launchd one-shot dopo lo stato finale. Non cancella mai il lock
  e non riavvia mai il runner.
- `status` è il monitor read-only: legge stato launcher, metadati lock e DB
  SQLite autorevole in `mode=ro`, riporta campagna/slot/task/attempt/fase/
  review/verifica, chiamate observed/expected/unknown, costo osservato,
  reservation aperte, budget residuo, deadline rimanente, quota, incidenti
  aperti, intent pending, disco, stato VM e liveness processi. Chiudere il
  monitor non ha effetto su launchd/runner. Un processo completed senza
  runner-result ed evidence-manifest finali è esplicitamente
  `completed_unverified`, mai `completed`.
- Il rehearsal usa solo identità, lock, directory stato e heartbeat canary
  temporanei; non tocca il lock R4 né campagna/VM/provider reali.

## Elementi non dimostrabili

- Il meccanismo esatto di consegna del segnale dell'harness esterno R3 non è
  dimostrabile dal DB campagna; l'incident file e l'errore di timeout harness
  sono l'evidenza disponibile.
- I timeout interni OpenCode/CLI non raggiunti in R3 non sono caratterizzabili
  da evidenza live R3; i valori sopra derivano da codice/configurazione.
