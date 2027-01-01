# M5-T20-DIAGNOSTIC-R26

R26 è una diagnostica mirata C-only su un singolo slot P5 (slot 1, blocco P5-R1) che preserva R8-R25, le evidenze storiche e i verdetti originali. Il candidato afa0616 implementa I269: la recipe P5 v1.4.0 applica il contratto saldo stock detail con campi numerici capacity/occupied/reserved/remaining mantenendo legacy used_capacity, tramite check run-only cmd/api/m5_public_test.go vincolato al digest e iniettato a livello run. Il bridge evaluator corretto materializza il commit candidato del delivery con git archive isolato e lega il risultato firmato al suo digest. Restano invariati cap 5,00/1,00 USD, deadline 5 h, quota obbligatoria TTL 900 s/margine 10%, lock monouso, launcher Standard QoS, timeout verifier 600 s, quarantena fail-closed e nessun riavvio automatico.

[Protocol](../en/M5-PROTOCOL-T20-DIAGNOSTIC-R26.md) · [R25](M5-T20-DIAGNOSTIC-R25.md)
