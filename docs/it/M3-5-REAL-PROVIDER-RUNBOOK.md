# Runbook M3.5 real provider (gated dall'owner)

Stato: **preparato, non eseguito.** Nessun passo di questo documento effettua
chiamate pagate. L'esecuzione richiede gli input owner-only sotto indicati;
l'ADR 0038 resta in vigore finché l'evidenza prodotta non viene revisionata.

## Input solo-owner

1. Key file del provider: file regolare privato, assoluto e canonico (0600,
   owner-only, senza symlink, 1..4096 byte stampabili). Letto e azzerato da
   `readProviderKeyFile`.
2. Evidenza di budget: allowance di spesa 0 USD scoped all'identità della key,
   registrata dall'owner, più i cap espliciti per run (`--m2-max-requests`,
   `--m2-max-cost-usd`).
3. Flag di presa d'atto `--m2-real-ack owner-authorized-real-provider`.

Se manca un input è rifiuto duro; nessun fallback al servizio reale.

## Dry run (gratuita, obbligatoria prima della run pagata)

Lo stesso profilo di produzione può puntare a un upstream sintetico in loopback
(diagnostica documentata): `--m2-provider-upstream http://127.0.0.1:PORT`.
L'upstream non-loopback è rifiutato. Prova plumbing, allowlist e budget guard
senza traffico provider; è già pinnata da `internal/cli/offline_m2_live_test.go`.

Sequenza:

```
vibe offline run-plan ... \
  --m2-real-provider \
  --m2-provider-upstream http://127.0.0.1:<port> \
  --m2-provider-key-file <key-temp> \
  --m2-real-ack owner-authorized-real-provider \
  --m2-max-requests 4 --m2-max-cost-usd 0.50
```

Atteso: run completata, usage osservato sul gateway locale, grant tutti
revocati, nessun egress pubblico.

## Run pagata (solo dopo che l'owner fornisce gli input)

- Modello: solo l'ID esatto in allowlist (`deepseek-v4.1-flash`, I85); gli alias
  mock sono rifiutati.
- Cap: richieste e USD per run; il bound worst-case deve stare sotto il cap o il
  profilo rifiuta di partire.
- Evidenza da raccogliere: ledger richieste/usage, revoca grant, hash candidate
  e output, delivery manifest della run (digest I100/I104), costo lato provider
  per la key.
- Condizioni di stop: rifiuto allowlist, sforamento budget, grant non revocato o
  effetto incerto → stop, quarantena, report; mai retry cieco.

## Copertura matrice sbloccata

FM-14, FM-15, FM-16, FM-17, FM-23, FM-24 (`docs/en/M4-OPERATIONAL-MATURITY.md`).
Fino ad allora restano PENDING; le prove sintetiche non sono un sostituto.
