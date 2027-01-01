# M5-OWNER-DECISION-T20-R18-GO

**APPROVED — owner GO registered 2026-12-28**

Owner GO record: `~/AIorchestrator/m5-t20-diagnostic-r18-owner-go-20261228.json`
(SHA-256 `3a639472abe9eb7148ffd36e8d9d3ce37ca687b5a0deecbacb119ed974306f5a`, sidecar `.sha256` 0600).
Owner: Francesco Marconi. Data decisione: 2026-12-28.
Campagna autorizzata: C-only singolo slot mirato P5 (slot 1, blocco P5-R1), cap globale 5,00 USD, cap per slot 1,00 USD,
deadline 5 ore, quota provider obbligatoria TTL 900 s / minimo libero 10%, lock monouso,
launcher launchd Standard QoS, timeout verifier 600 s invariato, quarantena fail-closed
invariata, nessun riavvio automatico. Manifest package `5c5694fc3c3bfaaec59a417fd734490f4518d78a38e25886763828189aa32c83` invariato.
R8–R17 e verdetti originali preservati e read-only; nessun trasferimento diagnostica→T21.


C-only targeted single slot P5 · USD 5.00 global / 1.00 per slot · 5 h · TTL 900 s · 10% · ADR 0050/0051

R18 è una diagnostica mirata C-only su un singolo slot P5 (slot 1, blocco P5-R1) che preserva R8-R17, le evidenze storiche e i verdetti originali. Il candidato d1a66387 include il reference repair P3 e il controllo P3 run-scope; il bridge evaluator corretto materializza il commit candidato del delivery con git archive isolato e lega il risultato firmato al suo digest. Restano invariati cap 5,00/1,00 USD, deadline 5 h, quota obbligatoria TTL 900 s/margine 10%, lock monouso, launcher Standard QoS, timeout verifier 600 s, quarantena fail-closed e nessun riavvio automatico.

- campaign `m5-t20-diagnostic-r18`
- candidate `d1a66387ce2ae38381e0c8272e84179d38db5c9d`
- package `~/AIorchestrator/m5-t20-package-r18`
- manifest `5c5694fc3c3bfaaec59a417fd734490f4518d78a38e25886763828189aa32c83`
- configs `32e2bad786db427367635e7e204791bee78ab7615e7b8f10932e3b2dd00036b8`
- order `7f491f1f9ec5206c0f2456b8093477b68779edba493480a2ea605c56f96e23e0`
- capacity `b882ed21d8c840e5d222174354d1d64f65527ceda80945642f8affce099bdce2`
- evaluator `3db40f9e9145a51b85a4b0d7db15d872162b94392fb038d043bbab8e75c62280`
- isolation `ca3643c3be7cafba52e7e50c06918e15d156926483a35f8fab88589ed63d4436`
- launcher `378326e8abdb015095e80937a1db37bf2480c4b9c9f7948b395cf26bb81d4ef1`
- policy `bbfacbea40fae2d45b49c4285ac96a24fc23805fe02441f5353cb59e37157006`
- preflight `6fb9a1d20608053c9a6632151d54d6b8f954ed5941f3d70a622efd8c451769f6`
- protocol `e36cb251eabe7f292740c94c73c2becd9aa5dc1092e090d67434fda36e4a949d`
- renderer `8bc2c132ae97e343c780bb54f29aad862c21a6905966102b0b96dd06fdc14266`
- runner `177e1548b9b93fa582edf485a3ac2a07c748299150441318348a1af2c9e14b22`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5`
