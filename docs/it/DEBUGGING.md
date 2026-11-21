# Runbook di debug

1. **Riproduci.** Prima il caso minimo che fallisce. Se non si riproduce
   a comando, non è ancora capito.
2. **Isola.** Riduci il raggio: un test, un modulo, un flag.
   `go test -run <Nome> ./...` per i giri mirati.
3. **Osserva.** Esegui con i log: `./scripts/logs` per i log applicativi,
   `go test -v` per i traceback completi. Correla per timestamp.
4. **Formula ipotesi ad alta voce.** Dichiara la causa sospetta prima di
   toccare il codice. Se il primo tentativo fallisce, dillo e formula
   una nuova ipotesi.
5. **Fix minimo + regressione.** Il test che riproduce il bug viaggia
   nello stesso commit del fix.
6. **Bisezione quando serve.** `git bisect` per le regressioni; `git stash`
   vietato come strumento diagnostico (nasconde lo stato).
7. **Escalation con evidenza.** Quando chiedi aiuto (umano o agente),
   allega: comando eseguito, testo completo dell’errore, cosa hai già
   provato.

## Strumenti

- `make doctor` — toolchain, hook, env, placeholder e versione della CLI OpenCode (più vecchia di `1.18.0` viene rifiutata: protocollo sconosciuto).
- `make logs` — log locali, segreti redatti.
- `scripts/support-bundle [dir]` — versioni, stato git, log recenti,
  redatti, pronti da incollare.
- `make bench` — baseline wall-clock della suite; confronta prima/dopo
  in caso di rallentamenti sospetti.
- UI/timing flaky: mai `sleep` a durata fissa; aspetta una condizione
  osservabile con deadline (vedi helper nei test).

## Postmortem

Dopo un bug vero o una sessione dolorosa, proponi una lezione
generalizzabile per approvazione (`opencode/rules/lezioni.md`). Tieni
l’elenco corto; le lezioni stabili finiscono nelle direttive prime.
