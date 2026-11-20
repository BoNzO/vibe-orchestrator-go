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
- Quando CLI e HTTP espongono la stessa operazione, condividi il relativo controllo di sicurezza e testa il contratto dati usato dal browser, inclusi campi JSON, tipi di eventi SSE e cursori.

## Riferimenti

- Catalogo regole: `docs/it/RULES.md` (inglese: `docs/en/RULES.md`)
- Guardrail e enforcement: `docs/it/GUARDRAILS.md`
- Runbook di debug: `docs/it/DEBUGGING.md`
- Sicurezza: `docs/it/SECURITY.md`
- Setup OpenCode: `opencode/AGENTS.md`, `.opencode/opencode.json`
