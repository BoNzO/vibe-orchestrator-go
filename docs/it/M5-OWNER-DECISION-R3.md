# Decisione finale owner M5 R3 — GO

Stato: decisione finale owner registrata il 2026-12-17. Questa decisione
registra **GO** per la campagna misurata R3 `m5-measured-r3` contro il commit
codice esatto `fc43c3cc529c8ccd1363cdad02c75ae5065cad19` e i digest
protocollo/freeze R3 sotto. Registra anche una separata approvazione owner per
preregistrare ed eseguire le iniezioni recovery live `M5-R1`–`M5-R4` con cap
totale `3,21 USD` e cap per caso `1,00 USD`, secondo protocollo/freeze recovery
separato preparato prima dell'esecuzione. Nessuno slot misurato R3 o iniezione
live è stato avviato registrando questa decisione.

Le campagne storiche `m5-measured` e la parziale `m5-measured-r2` restano
chiuse e immutabili; il GO R2 non si trasferisce al candidato corretto.

## Decisioni owner registrate

1. **Benchmark R3:** stessi PRD P1–P5, rubrica a 50 criteri, evaluator
   Francesco Marconi, modelli Y/X/R, trattamento provider-default, ordine
   congelato dei 45 slot, cap campagna `10,70 USD`, cap per-run `3,21 USD` e
   deadline di dodici ore. Nuova identità `m5-measured-r3` e run ID
   `r3-s<slot>-<project>-r<repetition>-<arm>`.
2. **GO finale R3:** GO per tutti i 45 slot misurati su `m5-measured-r3` con
   protocollo, freeze, commit candidato, binari da checkout pulito, manifest
   config arm C e runner script esatti sotto.
3. **Recovery live:** approva protocollo/freeze separato ed esecuzione di
   `M5-R1`–`M5-R4` con cap totale `3,21 USD`, cap per caso `1,00 USD`, nuovo
   namespace fixture `m5-recovery-r1`, nessun riuso di slot misurati e hard
   stop su costo unknown. Ogni esito è valutato in modo indipendente; un
   fallimento si corregge con test fallente e si ripete solo con nuovo ID.
4. **Evidenza storica:** non riaprire, sostituire o riusare `m5-measured` o
   `m5-measured-r2`; verdetti firmati e slot pending restano intatti.

## Commit, protocollo e digest R3 approvati

| Artefatto | Valore |
|---|---|
| Commit candidato codice | `fc43c3cc529c8ccd1363cdad02c75ae5065cad19` |
| SHA-256 body protocollo (riga digest omessa) | `e49d0577978f2459ca7e768bf463ac9273d81b62eb52d0e79c8ecfc28dc62a6f` |
| SHA-256 file protocollo EN | `e6547695e7e327f73a39816766df70b839a51847a93963d5efe5743df8717075` |
| SHA-256 file freeze EN | `200a83231796cf46e64f8faab1b2d71da3e9a82f190ed16753af6bb0292c78df` |
| SHA-256 manifest config arm C R3 | `da66235f014ae2c7aa11fb3f949c1403acb19c92e3cc6b0f225be8a1d55a255a` |
| SHA-256 runner `scripts/m5/run-measured-r3.py` | `5ee147f16a48d9086afddb1cd4699fde9f337adf76c5f3879aabf3a38f0496bc` |
| SHA-256 host `vibe` | `e2c03e51d4ae01daf056df697d384ee79736b2b2301096a1f743c618fab43a9b` |
| SHA-256 controller guest | `cbf3d39d0d2fdd6c72e7d6e5193de258dc5678004b0f7d1219c17a77f8e7f77c` |
| SHA-256 relay | `4fd60fa434315db64da1725f34f1be7f3fd0f44ec5fab62bae0b72e7b8c7ac02` |
| Gate checkout pulito | `GOTOOLCHAIN=go1.27.5 make check` -> GATE GREEN, coverage `79,7%` (floor `79%`) |
| Campaign / run ID | `m5-measured-r3` / `r3-s<slot>-<project>-r<repetition>-<arm>` |
| Budget recovery | totale `3,21 USD`, per caso `1,00 USD`, namespace `m5-recovery-r1` |

## Record di preparazione

- Protocollo: [M5-PROTOCOL-R3](../en/M5-PROTOCOL-R3.md).
- Freeze: [M5-FREEZE-R3](../en/M5-FREEZE-R3.md), SHA-256 file EN
  `200a83231796cf46e64f8faab1b2d71da3e9a82f190ed16753af6bb0292c78df`
  (IT `b9c81348267dd567f9847d7c341bbd6c7b66a71d52e15e9b8123f327c04dacdf`).
- Piano recovery:
  [M5-LIVE-RECOVERY-INJECTION-PLAN](M5-LIVE-RECOVERY-INJECTION-PLAN.md).

## Limiti mantenuti

- Database, log, snapshot, report e verdetti originali `m5-measured` e
  `m5-measured-r2` restano intatti.
- L'ammissione slot arm C usa il registry durevole `campaign_authorized_roots`
  (I149); i retry reviewer usano il baseline parent candidato (I150); la
  verifica planner resta shell-free e rifiuta `=`/flag come `-count=1` (I151);
  il ceiling chat normalizzato misurato A/B è 2 MiB con cap raw 64 MiB e
  reservation/unknown invariati (I152).
- Casi protetti evaluator e credenziali restano fuori dai contesti worker.
- La designazione release resta separata dai risultati benchmark e recovery.
