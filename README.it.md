# Vibe

[English](README.md) · Ultimo aggiornamento: 2027-01-01

Vibe è una piattaforma locale sperimentale per orchestrare agenti di sviluppo.
Un architect trasforma un documento di requisiti di prodotto (PRD) in un
piano, un developer svolge i task e un reviewer controlla le modifiche e
le prove di verifica. L’owner approva il piano prima dell’implementazione.

Per un compito con domande aperte sul perimetro usa il [modello facoltativo di intento pre-plan](docs/it/INTENT-PRE-PLAN.md).

## Cosa funziona oggi

- **Strumenti locali.** Puoi controllare un PRD Markdown, consultare run ed
  evidenze registrate o aprire la dashboard con `vibe serve`. La dashboard
  accetta solo `localhost`, `127.0.0.1` o `[::1]` sulla porta di ascolto.
  Le letture sono accessibili ai client locali. Le modifiche richiedono il
  bearer token `VIBE_AUTH_TOKEN` e, dal browser, la stessa origine.
- **Lifecycle hardened.** `vibe offline run-plan` esegue in isolamento un
  piano deterministico approvato dall’owner. L’ingresso agentico sperimentale
  è `vibe lifecycle --config FILE`. Usa `--check` per verificare l’ambiente
  predisposto, `--plan` per fermarti all’approvazione dell’owner e `--run`
  per eseguire il piano approvato. Il percorso agentico richiede un runtime,
  un’autorità, un provider e una policy di verifica configurati.
- **Comandi legacy disabilitati.** Il dispatcher di prodotto rifiuta
  `plan`, `run`, `resume`, `recover` e `prd convert` con
  `isolation unavailable`. Anche la dashboard rifiuta le operazioni
  agentiche legacy.

## Compila e prova in locale

Parti dalla radice del repository con **Go 1.25.0 o successivo**. Sviluppo e
CI usano **Go 1.27.5**. Per lavorare offline, installa prima l’SDK e popola
la cache dei moduli Go. Con rete disponibile puoi predisporre le dipendenze
esplicitamente con `go mod download`. L’esempio usa una shell POSIX e un
PRD temporaneo.

```sh
export GOTOOLCHAIN=local GOPROXY=off
go run ./cmd/vibe version
(
  prd=$(mktemp) || exit 1
  trap 'rm -f "$prd"' EXIT
  cat > "$prd" <<'PRD'
# Saluto

| ID | Priority | Requirement | Acceptance |
| --- | --- | --- | --- |
| FR-01 | P0 | Aggiungere greeting.txt | Il file contiene una riga con hello. |
PRD
  go run ./cmd/vibe prd check --strict --prd "$prd"
)
```

Il controllo restituisce un requisito, `FR-01`, senza un account provider.
Una run completa dal PRD alla consegna richiede ancora la preparazione
dell’ambiente e l’approvazione dell’owner. La [guida ai primi passi](docs/it/GETTING-STARTED.md)
descrive il setup del workspace e l’uso della dashboard.

Per contribuire, il gate completo `make check` richiede Git, Make, Node 22,
Python 3 e gli strumenti a versione fissa installati da `make tools` nel
`PATH` (golangci-lint, staticcheck, deadcode, gitleaks e govulncheck). Installali
prima di lavorare offline. Lo scanner di vulnerabilità può richiedere
accesso al proprio database.

## Limiti e stato del progetto

L’isolamento limita esecuzione e accessi secondo la configurazione del
runtime ammesso. La correttezza dell’output degli agenti va verificata. I
dati montati nel runtime o inviati al provider sono accessibili a quei
destinatari. Mantieni la dashboard in locale e controlla mount, credenziali
e accessi del provider prima di una run live. Il repository è ancora privo
di una licenza di progetto.

Il [modello di sicurezza](docs/it/SECURITY.md) e il
[contratto del progetto](docs/it/PROJECT-CONTRACT.md) descrivono i controlli
e i relativi test. La cronologia di milestone e campagne è in Git e nei
[archivio storico](docs/it/HISTORY.md).

Vedi il [runbook del pilot privato](docs/it/PILOT-RUNBOOK.md) per preparazione e gate di rilascio.
