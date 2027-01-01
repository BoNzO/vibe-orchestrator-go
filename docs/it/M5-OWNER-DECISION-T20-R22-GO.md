# M5-OWNER-DECISION-T20-R22-GO

**APPROVED — owner GO registered 2026-12-29**

Owner GO record: `~/AIorchestrator/m5-t20-diagnostic-r22-owner-go-20261229.json`
(SHA-256 `8f5e52e852897f28fc79f6c6ed29445bffa9aa1c2c76f7eb831d6707ee2905a0`, sidecar `.sha256` 0600).
Owner: Francesco Marconi. Data decisione: 2026-12-29.
Campagna autorizzata: C-only singolo slot mirato P5 (slot 1, blocco P5-R1), cap globale 5,00 USD, cap per slot 1,00 USD,
deadline 5 ore, quota provider obbligatoria TTL 900 s / minimo libero 10%, lock monouso,
launcher launchd Standard QoS, timeout verifier 600 s invariato, quarantena fail-closed
invariata, nessun riavvio automatico. Manifest package `b2cf58273aae497724d3dda490b919e2e7969cf1696618e6fc0c568e5d684d08` invariato.
R8–R21 e verdetti originali preservati e read-only; nessun trasferimento diagnostica→T21.


C-only targeted single slot P5 · USD 5.00 global / 1.00 per slot · 5 h · TTL 900 s · 10% · ADR 0050/0051/0052

R22 è una diagnostica mirata C-only su un singolo slot P5 (slot 1, blocco P5-R1) che preserva R8-R21, le evidenze storiche e i verdetti originali. Il candidato 58eac40 dimensiona il budget prompt della recipe P5 v1.2.0 per requisiti mappati e ID runtime dei task a 10000 byte UTF-8 (da 7700), mantenendo indipendente la riserva separata di 8192 byte per il feedback (I260). Il bridge evaluator corretto materializza il commit candidato del delivery con git archive isolato e lega il risultato firmato al suo digest. Restano invariati cap 5,00/1,00 USD, deadline 5 h, quota obbligatoria TTL 900 s/margine 10%, lock monouso, launcher Standard QoS, timeout verifier 600 s, quarantena fail-closed e nessun riavvio automatico.

- campaign `m5-t20-diagnostic-r22`
- candidate `58eac40a14b95aa69f3323b99c893ab9c5360964`
- package `~/AIorchestrator/m5-t20-package-r22`
- manifest `b2cf58273aae497724d3dda490b919e2e7969cf1696618e6fc0c568e5d684d08`
- configs `9375530075fdcc36d3694c6034545426eb086a4aefe1034e9f61f60a7d445325`
- order `7f491f1f9ec5206c0f2456b8093477b68779edba493480a2ea605c56f96e23e0`
- capacity `b882ed21d8c840e5d222174354d1d64f65527ceda80945642f8affce099bdce2`
- evaluator `fa7eead81fc6e0d2e31ede5ee607aea374ecc3198a3a6148773e79a4ac5776b2`
- isolation `934c925b970b37f57be26030da80c17aba345d8e6b6ad209e36b7f1b18c7a22f`
- launcher `378326e8abdb015095e80937a1db37bf2480c4b9c9f7948b395cf26bb81d4ef1`
- policy `e016feb3b42697234e34401d88412d32e2df2f051555c50ea86e386e251c4448`
- preflight `c7ab33f78d1a0ecc351980bd5f6418b178391f8e7e6f41f276af700b47e140b2`
- protocol `0b05784cd2c903ffd6b46ca4edc4d094e9bc3e24dda950a92d89a950f279ffe2`
- renderer `8bc2c132ae97e343c780bb54f29aad862c21a6905966102b0b96dd06fdc14266`
- runner `71afecf8dd1bd3128762c1f7cb387a6a25ca62873c984fa86f655a573b2c927f`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5`
