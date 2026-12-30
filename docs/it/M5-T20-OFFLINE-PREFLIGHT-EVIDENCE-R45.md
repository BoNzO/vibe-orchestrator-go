# M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R45

`python3 -B scripts/m5/t20_vm_lifecycle.py --preflight`

`python3 -B scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r45`

`python3 -B scripts/m5/run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r45`

Diagnostica completa development C-only su P1-P5 (slot 1-5, blocchi P1-R1..P5-R1) sul candidato congelato d8bbd18 (I322 isolamento run-only dei test funzionali v2 protetti dai gate task; I321 verifica integrata dei requisiti; I318-I320 mantenuti; ricette P1-P5 congelate), preservando R8-R44 incluse le evidenze fallite R42/R43/R44. R45 introduce nuova identità/digest di package e config con test target v2 in `protected_paths` e `run_only_protected_paths`, gate task che escludono il sorgente v2 protetto, check run integrati che lo ripristinano, riepiloghi binding compatti senza sorgente del test e gate locali rossi fail-closed. Le evidenze storiche R8-R44 restano preservate e in sola lettura. Cap standard 5.00 USD globali / 1.00 USD per slot, deadline 5 h, quota obbligatoria TTL 900 s/margine 10%, lock monouso, launcher Standard-QoS, verifier 600 s, quarantena fail-closed e nessun riavvio automatico.
