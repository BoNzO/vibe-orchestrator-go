# Progetto — Istruzioni per gli agenti (traduzione italiana)

> Traduzione di `AGENTS.md` (canonico, inglese). In caso di divergenza,
> fa fede il testo inglese. Precedenza: questo file prevale sulle
> istruzioni globali, salvo le regole di sicurezza e veridicità.

## Direttive prime

- KISS: la soluzione più semplice che funziona. Niente astrazioni premature, niente feature speculative.
- Codice manutenibile: funzioni corte, una responsabilità per modulo, niente trick.
- Mai aggirare protocolli o guardrail. In caso di dubbio, chiedi all’utente invece di improvvisare.

## Sicurezza (non negoziabile)

- Mai committare segreti, token, credenziali o dati privati. Tenerli fuori dal repo, dai log e dai testi di issue/PR.
- Default in sola lettura. Le operazioni distruttive (cancellare, sovrascrivere fuori dal working tree, pubblicare, deployare, inviare messaggi) richiedono conferma esplicita dell’utente in un messaggio successivo, mai nello stesso della proposta.
- Stage dei file per nome. Mai `git add -A`, `git add .` o wildcard ampie.
- Ogni commit che introduce file runtime o gestione di segreti deve aggiornare `.gitignore` nello stesso commit.

## Contratto di qualità (non negoziabile)

- Il gate è `make check`. Non salta mai uno step: uno strumento mancante è un gate rosso (`make tools` installa quelli pinnati). La CI esegue lo stesso script con la stessa toolchain, quindi "verde in locale" e "verde in CI" sono la stessa cosa.
- Ogni bugfix parte da un test che fallisce. Una modifica di comportamento per commit.
- `docs/it/INVARIANTS.md` è il contratto: ogni invariante nomina il codice che lo impone e il test che lo fissa. Comportamento nuovo significa nuova riga di invariante **e** il suo test.
- `.quality/coverage-floor` è un ratchet: copertura sotto la soglia, o una funzione di produzione a 0%, fa fallire il gate. Mai abbassare la soglia per far passare una modifica.
- `docs/it/ACCEPTED-RISKS.md` elenca i tradeoff chiusi. Un finding su quella lista è chiuso; tutto il resto deve nominare l'invariante violato.
- `docs/it/PROJECT-CONTRACT.md` contiene le dieci decisioni da fissare prima di scrivere codice; `docs/it/SMOKE.md` copre il controllo manuale di integrazione.
- Mai indebolire il contratto per sbloccarsi: se una regola è sbagliata, scrivi un ADR e cambia insieme regola e controllo.

## Definition of Done

Un task è fatto quando valgono tutte queste condizioni:

- I controlli pertinenti passano (`make check`) senza toccare dati reali dell’utente.
- La documentazione toccata è aggiornata (`README.md` con data di “Ultimo aggiornamento”, `docs/`, campi `description` dei comandi).
- Un Conventional Commit (`feat|fix|refactor|docs|test|chore` più scope).
- Se è emersa una lezione generalizzabile, proponila per l’approvazione (vedi `opencode/rules/lezioni.md`).

## Workflow

- `make doctor` in setup o quando la toolchain si comporta male.
- `make check` prima di ogni commit; `make test` per giri mirati.
- Ciclo di debug: riproduci → isola → log → test minimo che fallisce → fix → test di regressione.
- Aggiorna i docs nello stesso commit dei cambi di comportamento.

## Test

- Ermetici: niente rete, niente dati reali dell’utente, nessuna dipendenza da directory locali della macchina.
- Usa directory temporanee e fake; mai toccare i file reali dello sviluppatore.
- Ogni nuovo comportamento arriva con un test di regressione.

## Lezioni apprese

- Nei workflow con task consecutivi e modifiche non committate, valida il diff di ogni task rispetto allo stato del worktree all’inizio del tentativo, non rispetto all’intero worktree modificato.
- Applica limiti persistiti e gate obbligatori nel servizio che avvia il lavoro; la sola validazione della configurazione non impedisce ai chiamanti di aggirarli.
- Valida l'intero comando di un gate obbligatorio, inclusi gli argomenti; rifiuta le opzioni che disattivano controlli richiesti.
- Quando CLI e HTTP espongono la stessa operazione, condividi il relativo controllo di sicurezza e testa il contratto dati usato dal browser, inclusi campi JSON, tipi di eventi SSE e cursori.
- Quando simuli un provider di modello per una CLI reale, separa le chiamate ausiliarie (senza tool offerti, es. il titolo di sessione) dai turni dell’agente e rispondi sempre nella forma di stream richiesta dalla CLI; altrimenti l’harness misura il mock, non la CLI.
- Nelle fixture live, fissa l'identità della VM prima di creare l'authority e verifica i permessi dei file e gli ID rispetto all'output reale del runtime.
- Un'attestazione che non può mai diventare positiva è un rifiuto codificato, non un controllo: dimostra il ramo positivo con un test, o elimina la dichiarazione.
- Nelle architetture host/guest, le chiavi di ledger con path devono essere view-indipendenti (identità relativa): lettori sui due lati calcolano le chiavi dal proprio punto di vista.
- L'intent vive nel workspace dell'agente che lo esegue (execution repo), non nella fixture: altrimenti la verifica del candidato fallisce.
- Per i check limitati a un task o a una run, zero check applicabili richiedono zero effetti runtime; confronta sia il totale degli effetti sia quelli osservati validi, così effetti aggiuntivi, pendenti o non corrispondenti non passano.

## Riferimenti

- Contratto di qualità: `docs/it/PROJECT-CONTRACT.md`, invarianti: `docs/it/INVARIANTS.md`, rischi accettati: `docs/it/ACCEPTED-RISKS.md`, smoke: `docs/it/SMOKE.md`
- Catalogo regole: `docs/it/RULES.md` (inglese: `docs/en/RULES.md`)
- Guardrail e enforcement: `docs/it/GUARDRAILS.md`
- Runbook di debug: `docs/it/DEBUGGING.md`
- Sicurezza: `docs/it/SECURITY.md`
- Setup OpenCode: `opencode/AGENTS.md`, `.opencode/opencode.json`
