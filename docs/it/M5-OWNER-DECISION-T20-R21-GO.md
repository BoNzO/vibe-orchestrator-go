# M5-OWNER-DECISION-T20-R21-GO

**APPROVED — owner GO registered 2026-12-29**

Owner GO record: `~/AIorchestrator/m5-t20-diagnostic-r21-owner-go-20261229.json`
(SHA-256 `8719c6a725ffb96c6b79bc81081c1f9512aa3ce9877206268e1e1e95c1157f52`, sidecar `.sha256` 0600).
Owner: Francesco Marconi. Data decisione: 2026-12-29.
Campagna autorizzata: C-only singolo slot mirato P5 (slot 1, blocco P5-R1), cap globale 5,00 USD, cap per slot 1,00 USD,
deadline 5 ore, quota provider obbligatoria TTL 900 s / minimo libero 10%, lock monouso,
launcher launchd Standard QoS, timeout verifier 600 s invariato, quarantena fail-closed
invariata, nessun riavvio automatico. Manifest package `3d3622b5650dbf6ba133e3f5aaafd220afd4703556587f4d8509cc8644e9323e` invariato.
R8–R20 e verdetti originali preservati e read-only; nessun trasferimento diagnostica→T21.


C-only targeted single slot P5 · USD 5.00 global / 1.00 per slot · 5 h · TTL 900 s · 10% · ADR 0050/0051/0052

R21 è una diagnostica mirata C-only su un singolo slot P5 (slot 1, blocco P5-R1) che preserva R8-R20, le evidenze storiche e i verdetti originali. Il candidato b2d881b implementa I258: i retry limitati del planner variano le indicazioni di ricerca/compressione e gli errori contenuti dello stream read-only sono classificati senza dati grezzi, nessun piano parziale è accettato e nessun limite di prompt, token o tentativi è aumentato. Il bridge evaluator corretto materializza il commit candidato del delivery con git archive isolato e lega il risultato firmato al suo digest. Restano invariati cap 5,00/1,00 USD, deadline 5 h, quota obbligatoria TTL 900 s/margine 10%, lock monouso, launcher Standard QoS, timeout verifier 600 s, quarantena fail-closed e nessun riavvio automatico.

- campaign `m5-t20-diagnostic-r21`
- candidate `b2d881b533e928e1fad98fec3504b46fe791bf99`
- package `~/AIorchestrator/m5-t20-package-r21`
- manifest `3d3622b5650dbf6ba133e3f5aaafd220afd4703556587f4d8509cc8644e9323e`
- configs `588c88dd3e70c1a1ed6ec461aa7695227f05bb92e1543d619e995b3424db332f`
- order `7f491f1f9ec5206c0f2456b8093477b68779edba493480a2ea605c56f96e23e0`
- capacity `b882ed21d8c840e5d222174354d1d64f65527ceda80945642f8affce099bdce2`
- evaluator `d99c24d0cdba113903ad067cf68f09551c29ce5e4cbc872937210f3d1188e273`
- isolation `0c3bd4b928a24f4886aa6624a9b74842b6ec7663d376038812f64345481defaa`
- launcher `378326e8abdb015095e80937a1db37bf2480c4b9c9f7948b395cf26bb81d4ef1`
- policy `e4cad5e851aba1531d68b8c264f9d22d33451c2fcfbab6b9788a6e64fbe3a52a`
- preflight `403e40943e36dad775394c94980f544945d2dd0ea840b8e45f5ea50bc6639af2`
- protocol `4309f8dff8a0c08d36e17f0f4aed4b356261b7582b92457cd78448940d2dbd40`
- renderer `8bc2c132ae97e343c780bb54f29aad862c21a6905966102b0b96dd06fdc14266`
- runner `be7b28b4f8ac866459ef36876b3bab71f0d8e6c8631c6d3caa352c09a2fc1ac4`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5`
