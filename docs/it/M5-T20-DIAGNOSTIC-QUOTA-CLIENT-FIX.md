# M5 T20 diagnostico — fix client quota (sintesi IT)

Stato: package prospettico congelato offline; **nessun nuovo GO owner
registrato**, il precedente GO resta solo per il tentativo bloccato
(`T20 PREFLIGHT_FAILED — QUOTA_CLIENT_INITIALIZATION`) e non viene riutilizzato.

- Candidato prodotto completo: `eca7fbbec72b638974c0f60c4083697702679e21`
- Package manifest: `5d2ed80d6d7bc7442cae4ba1be7e3dc5e3d9f7a64216549fdba56674fe68c1ba`
- Configs manifest: `3032a4c654ece14985295874b8463ad5cc1693ad28594475a6afcc97f1fa1fa4`
- Protocollo: `d5612759c42f64a9a7f9c2799768a8fab77ccc806637bcdb085ade8f1d123fcc`
- Runner: `57d1675ee7075568eb00df895f29b67f80581ac39bc40b6d1136695c69f38568`
- Policy effettiva invariata: `5f27c9770cd0167406290b26c5d5e2db2d876cc76a5e5b0d08ffd6b5f4965016`
- Relay hash: `9d02e089c60475823861efc366d43eb7d3d9956226c0bda52975865f236dfa47`
- Quota probe helper: `85f88e01089397fffd3afd090965f5fd653ded074467c624351cc6e645b9fd85`

Il client read-only condiviso `gateway.NewUsageClient` espone solo
`ProbeUsage` (GET `/v1/usage`) e `Close`, riusa validazione endpoint/
credenziali/transport/TLS/redirect/timeout/parsing/classificazione e non
consente inferenza o mutazioni ledger. `gateway.New` continua a rifiutare
produzione con transport nil; Phase B e comando quota usano il nuovo client.
Diagnostica probe JSON sanificata e fail-closed con classi strutturate; test
ermetici loopback esercitano comando Go reale, Phase B, ledger SQLite e
`AdmitRunWithRoot` (pre-init -> init -> Phase B -> ammissione) con percorsi
negativi. Clean clone `make check` verde, coverage 79.6%, 209 invarianti;
prova GO sintetica `GO_SCHEMA_VALIDATION_PASS` con 22 mutazioni rifiutate.
Nessuna chiamata provider reale, probe live, VM o campagna eseguita.
