# M5 T20 preflight fallito — inizializzazione client quota (zero slot)

Stato: **T20 PREFLIGHT_FAILED — QUOTA_CLIENT_INITIALIZATION**
Registrato: 2026-12-27 (timestamp tentativo `2026-12-26T23:34:11Z`).

Il GO owner registrato per il freeze T20 iniziale
(`~/AIorchestrator/m5-t20-owner-go-20261227.json`, SHA-256
`9377fe205db35ee0e43d825d0b52e26e612051dc8c2d81270749eabb6cbbd789`) è stato
usato solo per questo tentativo di preflight bloccato sul package precedente e
non viene riutilizzato per candidati o package futuri.

## Identità congelata del tentativo bloccato (preservata, non riscritta)

- Candidato prodotto: `93ceb4b0007e9bf4149cb98e129a3ff62c05272c`
- Package manifest precedente SHA-256: `9f8583388afb7bb59e45f576b8e7ebb62db28b1b8c999dc05dc21dbc51ec5e71`
- Commit documentazione freeze precedente: `6c5e5d8`
- Runner SHA-256: `0349094f12e3ed3712c327c2db41807b704d46cbce1641f8b72409327f40547b`
- Protocollo SHA-256: `b45055de49e6fa186fb4ff59556f9ae7ceb2ed9f2be8d050af64fc85123c24c0`
- Policy SHA-256: `5f27c9770cd0167406290b26c5d5e2db2d876cc76a5e5b0d08ffd6b5f4965016`
- Root nuova prevista: `~/AIorchestrator/m5-t20-diagnostic-20261226T233411Z`
  (**non creata**)
- Log runner: `~/AIorchestrator/m5-t20-diagnostic-run-20261226T233411Z.log`

## Diagnostica

Il runner si è fermato al probe quota pre-init prima dell'inizializzazione:

```json
{
  "errors": ["pre-init quota: quota_unknown probe output invalid"],
  "quota": {"exit": 1, "reason": "probe output invalid", "status": "quota_unknown"},
  "slots": [],
  "status": "STOPPED",
  "verdict": "NO_GO"
}
```

L'esecuzione diretta del precedente `build/m5-quota-probe` con il percorso
credenziale sintetico è terminata con exit 1 e stderr `m5-quota-probe: gateway
initialization failed`; nessun contenuto credenziale o bearer è stato stampato.

Causa: i percorsi quota produttivi chiamavano `gateway.New` con transport nil,
ma `gateway.New` è intenzionalmente riservato ai fixture loopback e rifiuta il
transport nil con `gateway: durable ledger required`. Lo stesso difetto era in
`cmd/m5-quota-probe/main.go` e nell'helper Phase B `newProviderQuotaGateway`.
L'errore avviene prima di qualsiasi richiesta di rete.

## Effetti preservati

- GO owner del tentativo precedente: preservato al percorso/digest sopra.
- Slot eseguiti: **0**
- Chiamate inference provider: **0**
- Spesa: **0**
- Podman/VM create: **0**
- Database campagna creato: **0**
- Root operativa creata: **no**
- R69 storica e tutte le campagne precedenti: intatte.

Nessun documento freeze precedente è stato riscritto. Candidato e package
prospettici corretti sono registrati separatamente e richiedono un nuovo GO
owner esplicito.
