# M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R44

`python3 -B scripts/m5/t20_vm_lifecycle.py --preflight`

`python3 -B scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r44`

`python3 -B scripts/m5/run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r44`

Diagnostica completa development C-only su P1-P5 (slot 1-5, blocchi P1-R1..P5-R1) sul candidato congelato 885e807 (verifica funzionale a livello requisito sul candidato integrato I321; I318-I320 mantenuti; ricette P1-P5 congelate; fix packaging 0bee080 rimuove dai config renderizzati i blocchi legacy Go con sorgente del test pubblico e applica il budget prompt di 10000 byte), preservando R8-R43 incluse le evidenze fallite R42/R43. R44 introduce nuova identità/digest di package e config con binding a livello requisito task-/run-scope, file protetti `*_functional_v2_test.go` e riepiloghi compatti senza sorgente del test incorporato. Le evidenze storiche R8-R43 restano preservate e in sola lettura. Cap standard 5.00 USD globali / 1.00 USD per slot, deadline 5 h, quota obbligatoria TTL 900 s/margine 10%, lock monouso, launcher Standard-QoS, verifier 600 s, quarantena fail-closed e nessun riavvio automatico.
