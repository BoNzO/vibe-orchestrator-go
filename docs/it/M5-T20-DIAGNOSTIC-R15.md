# M5-T20-DIAGNOSTIC-R15

R15 è una diagnostica mirata C-only su un solo slot P2 (slot 1, blocco P2-R1) che preserva R8-R14. Il candidato 127b51a3 usa campi criterio nominati fissi first-fourth per i retry dei dettagli planner, ricostruzione deterministica, rifiuto di quinto/duplicati/salti/criteri vuoti o lunghi e budget tentativi esistenti. Restano invariati cap 5,00/1,00 USD, deadline 5 h, quota obbligatoria TTL 900 s/margine 10%, lock monouso, launcher Standard QoS, timeout verifier 600 s, quarantena fail-closed e nessun riavvio automatico.

[Protocol](../en/M5-PROTOCOL-T20-DIAGNOSTIC-R15.md) · [R14](M5-T20-DIAGNOSTIC-R14.md)
