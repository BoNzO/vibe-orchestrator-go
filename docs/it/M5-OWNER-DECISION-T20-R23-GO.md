# M5-OWNER-DECISION-T20-R23-GO

**APPROVED — owner GO registered 2026-12-29**

Owner GO record: `~/AIorchestrator/m5-t20-diagnostic-r23-owner-go-20261229.json`
(SHA-256 `2cf0aa3943a97ef7361ff5eb6fd6e0faa744543079507b9e960de25b5d52ce0a`, sidecar `.sha256` 0600).
Owner: Francesco Marconi. Data decisione: 2026-12-29.
Campagna autorizzata: C-only singolo slot mirato P5 (slot 1, blocco P5-R1), cap globale 5,00 USD, cap per slot 1,00 USD,
deadline 5 ore, quota provider obbligatoria TTL 900 s / minimo libero 10%, lock monouso,
launcher launchd Standard QoS, timeout verifier 600 s invariato, quarantena fail-closed
invariata, nessun riavvio automatico. Manifest package `9d9a270729a838346b2940821f1b20b52fb9826f255a8ef14b8e3cb163565604` invariato.
R8–R22 e verdetti originali preservati e read-only; nessun trasferimento diagnostica→T21.


C-only targeted single slot P5 · USD 5.00 global / 1.00 per slot · 5 h · TTL 900 s · 10% · ADR 0050/0051/0052

R23 è una diagnostica mirata C-only su un singolo slot P5 (slot 1, blocco P5-R1) che preserva R8-R22, le evidenze storiche e i verdetti originali. Il candidato a7259c8 implementa I262: la recipe P5 v1.3.0 richiede test di servizio a stock pieno e risolve replay e conflitti del payload prima di rifiutare nuove scritture per capacità insufficiente, senza modificare lo stock. Il bridge evaluator corretto materializza il commit candidato del delivery con git archive isolato e lega il risultato firmato al suo digest. Restano invariati cap 5,00/1,00 USD, deadline 5 h, quota obbligatoria TTL 900 s/margine 10%, lock monouso, launcher Standard QoS, timeout verifier 600 s, quarantena fail-closed e nessun riavvio automatico.

- campaign `m5-t20-diagnostic-r23`
- candidate `a7259c8c391a31ec17f24c2e07d905117d8456e9`
- package `~/AIorchestrator/m5-t20-package-r23`
- manifest `9d9a270729a838346b2940821f1b20b52fb9826f255a8ef14b8e3cb163565604`
- configs `758ec433f26e9b8c45fb7bb4ab3b2f301f15a0472853719cfa32505bb2c394c4`
- order `7f491f1f9ec5206c0f2456b8093477b68779edba493480a2ea605c56f96e23e0`
- capacity `b882ed21d8c840e5d222174354d1d64f65527ceda80945642f8affce099bdce2`
- evaluator `f1d31998b5e5f3485370ea63cd036276651b20119a078e52d38739f6609e956b`
- isolation `445ad8fcf2b1f725db702b214beebbf5b878eaf96e9387170d2251fcf89068b7`
- launcher `378326e8abdb015095e80937a1db37bf2480c4b9c9f7948b395cf26bb81d4ef1`
- policy `c1d1d679bbe7bc7ace92a44e1cc85ad294b0d4cdbe067b9c80c90352c8893357`
- preflight `29231019288b7e0d67c7ae28360fac99937d8e0951457f0f12da72bbfbdb5a1c`
- protocol `3ff50c15e436fe3e5257c6ea67bfc8de76c672532fde3fe6c91967bc19ef4fe4`
- renderer `8bc2c132ae97e343c780bb54f29aad862c21a6905966102b0b96dd06fdc14266`
- runner `53a41113e7a431ca626c36937a5c6a299649aa9cc34c224728d370231e088f5e`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5`
