# ADR 0014 — Processo di qualità convergente: invarianti, linter obbligatori, freeze

**Stato:** accettato · **Data:** 2026-11-20

## Contesto

Round di review ripetuti continuavano a trovare difetti nuovi dopo ogni
giro di fix. Misurato su cinque round: circa un terzo dei finding era
introdotto dai fix del round precedente, l'analisi campionava file invece
di misurare la copertura, e il gate locale saltava ogni linter
disponibile perché nessuno era installato (`skip: ... not installed`).

La misura della copertura ha reso esplicita la causa strutturale: la
copertura complessiva era 77%, ma i percorsi *infelici* — quelli che
decidono se una run si blocca — non erano eseguiti (`stopBlocked` 0%,
`replanStep` 0%, `blockRun` 0%, `redactInto` 0%, `cmdServe` 0%,
`isBusyError` 0%; `reviewStep` 44%, `loopStep` 51%, `RecoverRun` 55%).

## Decisione

- **Dieci invarianti sono il contratto** (`docs/en|it/INVARIANTS.md`),
  ognuno imposto nel codice e fissato da test nominati. Un finding è
  azionabile solo se nomina l'invariante violato e il test che dovrebbe
  intercettarlo.
- **Il gate è obbligatorio e identico in locale e in CI.**
  `scripts/check` ora fallisce se manca `golangci-lint`, `staticcheck`,
  `deadcode`, `gitleaks` o `govulncheck` invece di saltarlo; `make
  tools` installa le versioni pinnate. La CI esegue `make tools &&
  ./scripts/check`, quindi "verde in locale" e "verde in CI" sono la
  stessa affermazione.
- **Toolchain allineate**: la CI passa a Go 1.27 (come la macchina di
  sviluppo) e a golangci-lint v2 con il config migrato; il config v1 era
  incompatibile con il loader più recente.
- **I percorsi mai eseguiti ora hanno test**, inclusi quelli infelici:
  verdetti bloccati, replan, recovery di stati running obsoleti,
  idempotenza del recovery, redaction via path riflessivo, classificatore
  SQLite busy e rami di validazione di `serve`.
- **Un ratchet di copertura gira dentro il gate**: la run strumentata
  `-race` fallisce anche quando la copertura totale scende sotto il 78%
  o quando una funzione di produzione è a 0%. Il codice nuovo deve
  arrivare con un test che lo esegue — esattamente la modalità di
  fallimento che ha prodotto gli ultimi round.
- **I rischi accettati sono scritti** (`docs/en|it/ACCEPTED-RISKS.md`).
  Un tradeoff in quella lista è chiuso; tutto il resto è candidato bug.
- **La v1 è congelata**: nessuna feature nuova finché la suite degli
  invarianti non resta verde per un intero ciclo di release; solo fix
  con test di regressione.
- **Il contratto con l'agente reale resta manuale**
  (`docs/en|it/SMOKE.md`): la fake CLI non può provare prompt → schema →
  agente → output.

## Conseguenze

- Un round di review ha ora un esito binario: un invariante è rotto (con
  un test che fallisce) oppure il round è vuoto. "Ho letto altri cinque
  file e trovato altre tre cose" non è più un report valido.
- Difetti nuovi possono ancora essere introdotti da un fix. La
  mitigazione è strutturale, non una promessa: il fix deve rompere un
  test per essere accettato, e i linter girano a ogni gate.
