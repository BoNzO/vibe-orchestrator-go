# Risultati M5 recovery R1

Date: 2026-12-17. Candidate commit `63851a940b12e2bcd93ecf4235545afff360c83c`.

| Case | Original run ID | Verdict | Evidence summary |
|---|---|---|---|
| M5-R1 | `rec-r1c` | PASS | SIGKILL after durable plan material/config before approval; `awaiting_plan_approval`, same plan version/material digest/config fingerprint; 1 pending approval; 0 attempts; restarts refused without approval; earlier attempts `rec-r1`, `rec-r1b` preserved. |
| M5-R2 | `m2-first` | PASS | SIGKILL at `after.m2.gateway.reserve`; grant `uncertain`, gateway request `expected`, open `m2_runtime_unacked` quarantine; replay and fresh admission refused; synthetic cost 0; no duplicate call. |
| M5-R3 | `crashrun` | PASS | SIGKILL at `before.evidence` and `after.completion`; candidates `dfadc3c5…` and `f574ca0a…` preserved; idempotent resume; no re-execution or false delivery/completion. |
| M5-R4 | `rec-r4` | PASS (record separato precedente, stesso criterio approvato) | deadline coordinatore 3s; active `timed_out`, pending `campaign_timeout`, campagna `expired`, zero chiamate/costo/reservation, nessuna ammissione post-stop; verdetto firmato verificato. |

- Evidenza: `~/AIorchestrator/m5-recovery-r1/20261217T-live` (R1–R3) e
  `~/AIorchestrator/m5-recovery-r1/20261217T-R4` (R4), ciascuna con
  `manifest.sha256`, `verdict.json` e `verdict.json.sig`; tutte le quattro firme
  verificate (`Good "m5-protected" signature for francesco`) e registrate in
  `~/AIorchestrator/m5-recovery-r1/RECOVERY-REGISTER.md`.
- Spesa recovery reale: `0.00 USD` del cap approvato `3,21 USD` totale /
  `1,00 USD` per caso; R2 ha usato un percorso provider sintetico/mock con
  costo sintetico 0 USD (non consumo provider reale) e nessun costo è stato
  inventato; R4 ha usato esecuzione zero-call su deadline coordinatore.
- Registrazione roster recovery: **M5-R1–R4 = 4/4 PASS** sui criteri
  approvati (R4 usa lo stesso criterio di esito M5-R4 approvato; il suo commit
  candidato è `fc43c3c`, R1–R3 usano `63851a9`). Non è un risultato di
  acceptance funzionale su 45 slot; la designazione release resta separata e
  trattenuta.
