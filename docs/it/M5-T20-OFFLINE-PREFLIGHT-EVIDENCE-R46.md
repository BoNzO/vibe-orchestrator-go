# M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R46

`python3 -B scripts/m5/t20_vm_lifecycle.py --preflight`

`python3 -B scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r46`

`python3 -B scripts/m5/run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r46`

Diagnostica completa development C-only su P1-P5 (slot 1-5, blocchi P1-R1..P5-R1) sul candidato congelato e1b1556 (riconciliazione I323 delle descrizioni revisori run-scope senza indebolire i binding di prova; isolamento run-only I322 dei test funzionali v2 protetti dai gate task; verifica integrata dei requisiti I321; I318-I320 mantenuti; ricette P1-P5 congelate), preservando R8-R45 incluse le evidenze fallite R42/R43/R44/R45. R46 introduce nuova identità/digest di package e config con test target v2 in `protected_paths` e `run_only_protected_paths`, gate task che escludono il sorgente v2 protetto, check run integrati che lo ripristinano, descrizioni interfaccia dei revisori run-scope riconciliate con campi strutturati esatti, riepiloghi binding compatti senza sorgente del test e gate locali rossi fail-closed. Le evidenze storiche R8-R45 restano preservate e in sola lettura. Cap standard 5.00 USD globali / 1.00 USD per slot, deadline 5 h, quota obbligatoria TTL 900 s/margine 10%, lock monouso, launcher Standard-QoS, verifier 600 s, quarantena fail-closed e nessun riavvio automatico.
