# Record preparazione M5 R3 — GO finale pendente

Stato: record di preparazione del 2026-12-17 dopo le correzioni R2. **Nessun
run misurato e nessuna iniezione recovery live è autorizzato da questo
record.** Il GO R2 valeva solo per il commit
`73ae650889c957018f7318f93ec32868d63cb068` e non si trasferisce al candidato
corretto. Le campagne storiche `m5-measured` e la parziale `m5-measured-r2`
restano chiuse e immutabili.

## Lavoro registrato

- Le correzioni difetti R2 sono nel candidato codice
  `fc43c3cc529c8ccd1363cdad02c75ae5065cad19`:
  - I150: il baseline dell'intento reviewer segue il baseline parent registrato
    del candidato più recente nei retry; la verifica parent del candidato resta
    rigorosa.
  - I151: i passi di verifica planner restano comandi singoli allowlisted senza
    shell; prompt/errore vietano esplicitamente `=` e flag come `-count=1`,
    senza indebolire il rifiuto degli operatori shell.
  - I152: il ceiling chat normalizzato prospettico misurato arm A/B è 2 MiB
    (lo stream R2 slot 11 superava di 67 byte il vecchio cap di 1 MiB); cap raw
    64 MiB, reservation preventiva 0,25 USD ed esito unknown fail-closed restano.
- Bozza protocollo R3: [M5-PROTOCOL-R3](../en/M5-PROTOCOL-R3.md), SHA-256 body
  `e49d0577978f2459ca7e768bf463ac9273d81b62eb52d0e79c8ecfc28dc62a6f`.
- Bozza freeze R3: [M5-FREEZE-R3](../en/M5-FREEZE-R3.md), SHA-256 file EN
  `b9c81348267dd567f9847d7c341bbd6c7b66a71d52e15e9b8123f327c04dacdf`.
- Manifest config arm C statiche R3: `da66235f014ae2c7aa11fb3f949c1403acb19c92e3cc6b0f225be8a1d55a255a`.
- Iniezioni recovery live `M5-R1`–`M5-R4`: ancora **zero eseguite**; piano in
  [M5-LIVE-RECOVERY-INJECTION-PLAN](M5-LIVE-RECOVERY-INJECTION-PLAN.md).
  L'esecuzione richiede protocollo/freeze owner separato datato, budget/finestra
  dedicati e GO esplicito.

## Decisione ancora richiesta

L'owner deve revisionare commit candidato R3 esatto, digest protocollo/freeze,
binari da checkout pulito, manifest config arm C e piano recovery, poi
registrare un GO o NO-GO finale esplicito per R3 e separatamente per
l'esecuzione recovery live. Fino ad allora sono ammessi solo test ermetici e
preservazione evidenza.
