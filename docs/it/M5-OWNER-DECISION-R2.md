# Decisione finale owner M5 R2 — GO

Stato: decisione finale owner registrata il 2026-12-17. Questa decisione
registra **GO** per la campagna misurata R2 `m5-measured-r2` contro il commit
codice esatto `73ae650889c957018f7318f93ec32868d63cb068` e i digest
protocollo/freeze R2 sotto. Le iniezioni recovery live `M5-R1`–`M5-R4` restano
solo preparazione e non sono autorizzate da questo GO. Nessuno slot misurato è
stato avviato registrando questa decisione. La campagna storica `m5-measured`
resta chiusa e immutabile.

## Decisioni owner registrate

1. **Parametri nuovo benchmark:** corpus PRD P1–P5, rubrica a 50 criteri,
   identità evaluator Francesco Marconi, modelli Y/X/R, trattamento
   provider-default per impostazioni non esposte, ordine congelato dei 45 slot,
   cap campagna `10,70 USD`, cap per-run `3,21 USD` e deadline di dodici ore
   restano identici. La campagna usa nuova identità `m5-measured-r2` e nuovi
   run ID `r2-s<slot>-<project>-r<repetition>-<arm>`.
2. **GO finale:** GO per i 45 slot misurati su `m5-measured-r2` con protocollo,
   freeze, commit candidato, binari, manifest config arm C e script runner
   esatti sotto.
3. **Recovery live:** solo preparazione per `M5-R1`–`M5-R4`; nessuna iniezione
   live è approvata finché non esiste protocollo/freeze separato,
   budget/finestra dedicati e GO esplicito owner.
4. **Evidenza storica:** `m5-measured` al commit
   `b332a0b7bcf58095c2a52da71a21e710de723d7d` non viene mai riaperta,
   sostituita o riusata; i suoi 45 slot, verdetti firmati e metriche restano il
   record storico del benchmark.

## Commit, protocollo e digest R2 approvati

| Artefatto | Valore |
|---|---|
| Commit candidato codice | `73ae650889c957018f7318f93ec32868d63cb068` |
| SHA-256 body protocollo (riga digest omessa) | `9d9e881a5cedfee196e7000ded33e61a9bc0ec9557b37b78e235772fac4110af` |
| SHA-256 file protocollo EN | `75a454c4fa3359773c62096a2951b6cec46ff90e000fdf05d2abb9adb51b359b` |
| SHA-256 file freeze EN | `b5f70f0150bbb5d5cc82dba1250c2e248c523ccc35562ba847bfa1b2bd17d5c7` |
| SHA-256 manifest config arm C R2 | `b01d5b0de395a8579fd53128ba6d4baaabff80c0cf02bd098b5dd0a82c09d59a` |
| SHA-256 runner `scripts/m5/run-measured-r2.py` | `a625a8d64f01a7c6cd6ba1a0463a2860660ad3ee4f164bf0dbcbd535f122f136` |
| SHA-256 host `vibe` | `9bfce49a129799d79622b56dd81dadd2e22077e475ea4f3f776c85bdb8e7c175` |
| SHA-256 controller guest | `4112665ea8f7487d79ee159e79785dd744c970e7ef626771986350a0918851e1` |
| SHA-256 relay | `4fd60fa434315db64da1725f34f1be7f3fd0f44ec5fab62bae0b72e7b8c7ac02` |
| Gate checkout pulito | `GOTOOLCHAIN=go1.27.5 make check` → GATE GREEN, coverage `79,7%` (floor `79%`) |
| Campaign / run ID | `m5-measured-r2` / `r2-s<slot>-<project>-r<repetition>-<arm>` |

## Record di preparazione

- Protocollo: [M5-PROTOCOL-R2](../en/M5-PROTOCOL-R2.md), SHA-256 body
  `9d9e881a5cedfee196e7000ded33e61a9bc0ec9557b37b78e235772fac4110af`.
- Freeze: [M5-FREEZE-R2](../en/M5-FREEZE-R2.md), SHA-256 file EN
  `b5f70f0150bbb5d5cc82dba1250c2e248c523ccc35562ba847bfa1b2bd17d5c7`
  (IT `91e26f4d044b2e540312f5b0f809d57d03a5372ba8c5511a8928e18f96e78d23`).
- Piano recovery live:
  [M5-LIVE-RECOVERY-INJECTION-PLAN](M5-LIVE-RECOVERY-INJECTION-PLAN.md).
- Le tre suite baseline e l'evaluator protetto sono stati riverificati come
  registrato nel freeze; log baseline e digest binari/config sono conservati in
  `~/AIorchestrator/m5-remediation/20261217-campaign-roots/`.

## Limiti mantenuti

- Database, log, snapshot, report e verdetti firmati originali `m5-measured`
  restano intatti.
- L'ammissione slot arm C deve usare il registry durevole
  `campaign_authorized_roots` (I149); gli audit storici mappano solo root
  registrati per la stessa campagna/run.
- Casi protetti evaluator e credenziali restano fuori dai contesti worker.
- La designazione release resta separata dai risultati benchmark.
