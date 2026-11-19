# Sicurezza

- **Niente segreti nel repo.** Non nel codice, non nei test, non nei docs,
  non nei messaggi di commit. `.env` e i file con valori sono git-ignored;
  si committa solo `.env.example` con placeholder.
- **Minimo privilegio.** Token e chiavi con lo scope minimo che funziona;
  meglio credenziali a breve scadenza.
- **Segreti nei log.** `scripts/logs` e `scripts/support-bundle` redigono
  i pattern `token|secret|password|api[_-]key` prima di stampare o salvare.
- **Dipendenze.** Audit a ogni gate dove esiste il tool
  (`pip-audit`, `npm audit`, `govulncheck`, `cargo audit`). Versioni
  pinnate nei lockfile; gli update si revisionano, mai blind upgrade.
- **Supply chain.** Pinna le GitHub Actions agli SHA dove possibile;
  abilita Dependabot; tratta le PR di `update` come codice.
- **Operazioni distruttive.** Tutto ciò che è irreversibile richiede
  conferma esplicita dell’utente in un messaggio successivo. Gli agenti
  girano in sola lettura di default (`permission: "*": deny` salvo
  necessità del task).
- **Incident.** In caso di sospetta esposizione: revoca prima la
  credenziale, eliminala dalla storia se è arrivata su un remote, poi
  ruota le credenziali dipendenti.
