# M5-OWNER-DECISION-T20-R19-GO

**APPROVED — owner GO registered 2026-12-28**

Owner GO record: `~/AIorchestrator/m5-t20-diagnostic-r19-owner-go-20261228.json`
(SHA-256 `f5cdc8924679a56650109878d5874b7e8e32c3a40910c256a888f1277bcb285c`, sidecar `.sha256` 0600).
Owner: Francesco Marconi. Data decisione: 2026-12-28.
Campagna autorizzata: C-only singolo slot mirato P5 (slot 1, blocco P5-R1), cap globale 5,00 USD, cap per slot 1,00 USD,
deadline 5 ore, quota provider obbligatoria TTL 900 s / minimo libero 10%, lock monouso,
launcher launchd Standard QoS, timeout verifier 600 s invariato, quarantena fail-closed
invariata, nessun riavvio automatico. Manifest package `68d9f297baab9d4d9cb1ef35134a3b719ee39125ed51fc6bfe915ac48f594ba7` invariato.
R8–R18 e verdetti originali preservati e read-only; nessun trasferimento diagnostica→T21.


C-only targeted single slot P5 · USD 5.00 global / 1.00 per slot · 5 h · TTL 900 s · 10% · ADR 0050/0051/0052

R19 è una diagnostica mirata C-only su un singolo slot P5 (slot 1, blocco P5-R1) che preserva R8-R18, le evidenze storiche e i verdetti originali. Il candidato ad3b737 implementa ADR 0052/I254: i limiti dei dettagli del piano contano i punti di codice Unicode, le descrizioni ammettono 512 caratteri entro il budget totale invariato di 900 con 1-4 criteri di massimo 160 ciascuno, e i retry usano feedback nominato con indicazioni fidate. Il bridge evaluator corretto materializza il commit candidato del delivery con git archive isolato e lega il risultato firmato al suo digest. Restano invariati cap 5,00/1,00 USD, deadline 5 h, quota obbligatoria TTL 900 s/margine 10%, lock monouso, launcher Standard QoS, timeout verifier 600 s, quarantena fail-closed e nessun riavvio automatico.

- campaign `m5-t20-diagnostic-r19`
- candidate `ad3b737f4619946f5a29ce2768e7fcd5931512f7`
- package `~/AIorchestrator/m5-t20-package-r19`
- manifest `68d9f297baab9d4d9cb1ef35134a3b719ee39125ed51fc6bfe915ac48f594ba7`
- configs `d7cd06819fb7c400c1f3b87cdc308be77f99a67c566c9c66e9f2280bcdee14c4`
- order `7f491f1f9ec5206c0f2456b8093477b68779edba493480a2ea605c56f96e23e0`
- capacity `b882ed21d8c840e5d222174354d1d64f65527ceda80945642f8affce099bdce2`
- evaluator `955cacb68cf06c93330fdb91e353e198cc841686b9f2334db4fa5c6e3ba55d6b`
- isolation `4e8df57f8bfee501c5b67d1b34438bd86ddb554ea5b30489f2c5793d971b5f4a`
- launcher `378326e8abdb015095e80937a1db37bf2480c4b9c9f7948b395cf26bb81d4ef1`
- policy `63741d5684635876358b1563122b9450c57c13a640741c150e8c54ed6f1de422`
- preflight `aa89744dfc5bded4ddfbcc645f74cd3c8cc2e9723b5ba2f4a78cd29ae9c57025`
- protocol `20c089627b6243ca0d68369635de5a44302a1ee549f2aa79c2db92c74e8dc90c`
- renderer `8bc2c132ae97e343c780bb54f29aad862c21a6905966102b0b96dd06fdc14266`
- runner `8fcd06bed433537ebca31d2a5363dc39ed7f806c1d1e12b843480817f7e2e4b5`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5`
