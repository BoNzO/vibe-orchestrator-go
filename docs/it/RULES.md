# Catalogo regole

ID canonici. `AGENTS.it.md` esprime i principi; qui la meccanica. Ogni
regola ha almeno un enforcement automatico (vedi `GUARDRAILS.md`).

## Convenzioni

- `G1` — **Unica fonte di verità.** ID, chiavi, formati, validatori,
  filtri, path e segreti vivono in un unico modulo. Niente copie, niente
  re-parsing, niente costanti omonime.
- `G2` — **Prima il testo semplice.** L’output strutturato va validato;
  vietato il matching su stringhe di eccezioni, URL o path.
- `G3` — **Le date si confrontano, non si guardano.** Parse in datetime con
  timezone; le finestre hanno sempre entrambi gli estremi (`(inizio, fine]`);
  timestamp futuri rifiutati salvo casi espliciti.
- `G4` — **Niente staging ampio.** `git add -A`, `git add .` e wildcard
  nude sono vietati. Stage dei file per nome.
- `G5` — **Conventional Commits.** `feat|fix|refactor|docs|test|chore` più
  scope. Mai riscrivere la storia pubblicata.
- `G6` — **Docs insieme al codice.** `README.md` (con data di
  “Ultimo aggiornamento”), `docs/` e i campi `description` dei comandi
  cambiano nello stesso commit del comportamento.
- `G7` — **Exit code veritieri.** Exit 0 solo se il job ha fatto ciò che
  dichiara. I no-op attesi (input vuoto, niente da fare) sono successo,
  mai fallimenti finti — e mai successi finti.
- `G8` — **Niente errori silenziosi.** Ogni errore è tipizzato, loggato e
  gestito oppure mostrato. I warning si aggregano; la housekeeping non fa
  mai fallire un gate.
- `G9` — **Scritture solo esplicite.** Lettura di default; creare,
  modificare, cancellare, pubblicare, deployare o scrivere a qualcuno solo
  dopo conferma esplicita dell’utente in un messaggio successivo.
- `G10` — **Output degli agenti validato.** Il JSON degli LLM passa per un
  unico validatore di schema in ingresso; in caso di mismatch, errore
  esplicito con la forma attesa.
- `G11` — **Test ermetici.** Niente rete, niente dati reali, nessuna
  dipendenza dallo stato locale della macchina. Temp dir e fake; i
  fallimenti devono riprodursi su qualunque macchina.
- `G12` — **Niente binari esterni nei test.** I test girano solo con la
  toolchain del repo; i binari che potrebbero mancare vanno stubbati o
  saltati esplicitamente, mai dati per scontati.

## Regole di progetto

Aggiungi qui le regole di progetto con il primo ID libero, una riga di
motivazione e il puntatore al test o hook che le impone.
