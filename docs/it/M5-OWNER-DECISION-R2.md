# Decisione di pianificazione owner M5 R2

Stato: decisione di pianificazione owner registrata il 2026-12-17. **GO/NO-GO
finale per la campagna misurata R2 e per le iniezioni recovery live resta
pendente.** Nessun run misurato, chiamata provider o iniezione live è stato
avviato registrando questa decisione. La campagna storica `m5-measured` resta
chiusa e immutabile.

## Decisioni owner registrate

1. **Parametri nuovo benchmark:** mantenere identici corpus PRD P1–P5, rubrica
   a 50 criteri, identità evaluator Francesco Marconi, modelli Y/X/R,
   trattamento provider-default per impostazioni non esposte, ordine congelato
   dei 45 slot, cap campagna `10,70 USD`, cap per-run `3,21 USD` e deadline di
   dodici ore. Usare nuova identità campagna `m5-measured-r2`, nuovi run ID
   `r2-s<slot>-<project>-r<repetition>-<arm>`, commit candidato codice
   `73ae650889c957018f7318f93ec32868d63cb068` (registry root autorizzati I149),
   nuovi binari/digest da checkout pulito e nuovo protocollo/record freeze
   datato.
2. **Recovery live:** solo preparazione per `M5-R1`–`M5-R4`; nessuna iniezione
   live è approvata finché l'owner non registra protocollo/freeze separato,
   budget/finestra dedicati e GO esplicito.
3. **Evidenza storica:** `m5-measured` al commit
   `b332a0b7bcf58095c2a52da71a21e710de723d7d` non viene mai riaperta,
   sostituita o riusata; i suoi 45 slot, verdetti firmati e metriche restano il
   record storico del benchmark.

## Record di preparazione

- Bozza protocollo: [M5-PROTOCOL-R2](../en/M5-PROTOCOL-R2.md), SHA-256 body
  `9d9e881a5cedfee196e7000ded33e61a9bc0ec9557b37b78e235772fac4110af`.
- Bozza freeze: [M5-FREEZE-R2](../en/M5-FREEZE-R2.md), SHA-256 file EN
  `b5f70f0150bbb5d5cc82dba1250c2e248c523ccc35562ba847bfa1b2bd17d5c7`
  (IT `91e26f4d044b2e540312f5b0f809d57d03a5372ba8c5511a8928e18f96e78d23`).
- Piano recovery live: [M5-LIVE-RECOVERY-INJECTION-PLAN](M5-LIVE-RECOVERY-INJECTION-PLAN.md).

L'owner deve revisionare commit candidato esatto, digest protocollo/freeze,
digest binari, nuovo manifest config arm C statiche e piano recovery, poi
registrare un GO o NO-GO finale esplicito prima di qualsiasi chiamata live.
