# Rischi accettati (v1)

Questi sono tradeoff **deliberati**, rivisti e accettati. Non sono bug.
Un finding che cade qui si chiude indicando questa lista; un finding che
non è in lista è un candidato bug e deve nominare un invariante violato.

| Rischio | Perché è accettato | Quando rivederlo |
|---|---|---|
| Il budget wall parte dalla creazione della run, quindi un'approvazione più lunga di `max_wall_time` blocca la run. | Il budget limita l'intera vita della run; il blocco è visibile e recuperabile (`replan`/nuova run). | Gli utenti approvano abitualmente con lentezza; allora far partire il clock al primo `run`. |
| Il reviewer legge tutto il repository come contesto, mentre i finding sono limitati ai file del task. | Il workspace è la fonte di verità e il codice circostante è contesto legittimo; il prompt vieta di riportare path fuori dal task. | Il modello riporta comunque path fuori scope e causa round di rework. |
| La redaction è best-effort su testo libero (regex + riflessione). Segreti ad alta entropia non etichettati nell'output dell'agente non sono rilevati. | Il rilevamento perfetto di segreti in testo arbitrario è irrisolto; chiavi etichettate, bearer token e forme comuni sono coperti. | Si trova un percorso di leak reale. |
| `--json` è onorato dai comandi di lettura, non da `retry/recover/skip/pause/resume/hold`. | Quei comandi stampano una riga umana azionabile e un exit code stabile. | Gli script hanno bisogno di output macchina da essi. |
| Un legacy `.vibe/state.db` continua a essere usato (con warning) invece di essere migrato automaticamente. | Migrare automaticamente lo stato utente è più rischioso di un warning esplicito. | Una release v2 può offrire un `vibe migrate` esplicito. |
| Gli output di build git-ignored (`dist`, `build`, `out`, `coverage`) restano nell'impronta, quindi un gate che ci scrive fa fallire l'attempt. | Gli output di build possono essere deliverable; le sole cache di dipendenze escluse sono `node_modules`, `target`, `vendor`. | Un gate comune scrive output ignorati di grandi dimensioni. |
| Il `retry --force` one-shot concede esattamente un attempt extra e può esaurire il cap run-level per altri task. | Override umano esplicito con audit; l'alternativa (alzare i cap in silenzio) nasconde la deriva del budget. | Gli operatori hanno bisogno di override in blocco. |
| Il contratto wire con la CLI OpenCode reale è fissato da `make check-live` (serve il binario e la rete per il pacchetto del provider), non da `make check`, quindi è un gate di release, non per-commit. | Le run ermetiche per-commit non devono dipendere da un binario scaricato o da npm; l'harness mock-provider (ADR-0015) guida comunque la CLI reale end to end con un cervello scriptato. | La CLI diventa installabile in modo ermetico (binario vendorizzato) o si rompe in produzione tra una release e l'altra. |
| L'esecuzione Windows non è un target di release: il job CI Windows esegue build e vet, compila tutti i test ed esegue i test mirati di identità/continuità, ma non il gate comportamentale completo che dipende da POSIX (ADR 0028). | Il gate completo pinnato e gli E2E girano su Linux; i comportamenti Windows di identità e lock hanno test mirati. La compilazione multipiattaforma non dimostra l'esecuzione supportata. | Windows diventa un target di esecuzione supportato; allora si porta e si esegue lì l'intero gate comportamentale e di sicurezza. |

| I file di run (snapshot PRD, prompt, lock di engine) vivono sotto `.vibe/runs` nel worktree invece che accanto allo state DB. | La run dir nasce accanto al lavoro che descrive; I10 più le esclusioni di snapshot tengono i file di run fuori dai diff dei gate, e `init` mette `.vibe` in git-ignore. | I file di run finiscono in un diff di gate o un agente legge i prompt di un'altra run. |
| Le righe JSONL malformate nell'output dell'agente sono contate (`Result.MalformedLines`) e saltate, mai fatali: un verdetto `stop` con righe malformate resta valido. | Fallire per una riga malformata permetterebbe allo skew di versione della CLI di rompere le run; i tipi di evento ignoti sono ignorati per la stessa forward-compatibility. | Si scopre che righe malformate nascondono contenuto rilevante per il verdetto; allora si espone il conteggio nel report di run. |
| La fedeltà della conversione del PRD non è verificata a macchina: un PRD convertito può perdere o rimodellare un requisito. | La regola degli ID prova che il documento è pianificabile, non che sia fedele; l'operatore rivede il PRD convertito prima del plan. | La fedeltà della conversione causa un piano sbagliato; allora richiedere un'approvazione esplicita della conversione. |
| Un rework che non cambia nulla è accettato quando i file attesi esistono già nel worktree. | Gli attempt sono diffati per attempt, quindi il lavoro di un attempt precedente sembra un no-op; rifiutarlo bloccherebbe i rework di file già corretti. Il gate e il reviewer giudicano comunque il contenuto. | Si scopre che il percorso no-op fa passare agenti inattivi per lavoro mai fatto; allora serve un baseline per task. |
## Freeze

La v1 è feature-complete. Finché gli invarianti di
[INVARIANTS.md](INVARIANTS.md) non restano verdi per un intero ciclo di
release, non entrano feature nuove: solo fix che ripristinano un
invariante, con un test di regressione.

| R-REAL | L'evidenza con provider reale è differita a M3 (ADR 0038): isolamento e budget sono attestati solo contro il provider sintetico. |
| R-MATRIX | Le matrici live H.2–H.5 sono differite a M3 (ADR 0039); la copertura ermetica resta e nessuna invariante è indebolita. |
