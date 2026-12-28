# M5-OWNER-DECISION-T20-R16-GO

**APPROVED — owner GO registered 2026-12-28**

Owner GO record: `~/AIorchestrator/m5-t20-diagnostic-r16-owner-go-20261228.json`
(SHA-256 `7428dda88ead4c8bbd0a1b19114f4777305c93b3fbed9e06146763df0698fdc0`, sidecar `.sha256` 0600).
Owner: Francesco Marconi. Data decisione: 2026-12-28.
Campagna autorizzata: C-only slot mirati P3-P5 (slot 1-3, blocchi P3-R1/P4-R1/P5-R1), cap globale 5,00 USD, cap per slot 1,00 USD,
deadline 5 ore, quota provider obbligatoria TTL 900 s / minimo libero 10%, lock monouso,
launcher launchd Standard QoS, timeout verifier 600 s invariato, quarantena fail-closed
invariata, nessun riavvio automatico. Manifest package `c97cbb51def0744b85b9d4aa4fb2e1184e2a83704cac3c86c59bc8d94f26bfd9` invariato.
R8–R15 e verdetti originali preservati e read-only; nessun trasferimento diagnostica→T21.


C-only targeted three slots P3-P5 · USD 5.00 global / 1.00 per slot · 5 h · TTL 900 s · 10% · ADR 0050/0051

R16 è una diagnostica mirata C-only su tre slot P3-P5 (slot 1-3, blocchi P3-R1/P4-R1/P5-R1) che preserva R8-R15 e il NO_GO originale di R15. Il candidato 3a12e068 usa il bridge evaluator corretto: materializza il commit candidato del delivery con git archive isolato, verifica commit e digest dell artefatto, esegue l evaluator sigillato sulla copia isolata e firma un risultato vincolato a quel digest. Restano invariati cap 5,00/1,00 USD, deadline 5 h, quota obbligatoria TTL 900 s/margine 10%, lock monouso, launcher Standard QoS, timeout verifier 600 s, quarantena fail-closed e nessun riavvio automatico.

- campaign `m5-t20-diagnostic-r16`
- candidate `3a12e068b6914950e8e8e5caefb20bdc73a7c1b7`
- package `~/AIorchestrator/m5-t20-package-r16`
- manifest `c97cbb51def0744b85b9d4aa4fb2e1184e2a83704cac3c86c59bc8d94f26bfd9`
- configs `d304653e1aab6ad55cc31eb301802603987e18d436731e7d0c7f4393ae47cbb3`
- order `6898833eea32fec35abf11e03f69d2c434371c74c544e1dd30c72754494255c6`
- capacity `b882ed21d8c840e5d222174354d1d64f65527ceda80945642f8affce099bdce2`
- evaluator `597cd1ff21ae3c35de8e3c3f7af8d58926fdf5521d2e06f3c1325d61ad40287e`
- isolation `29ea76a39bf196189e418d62bbd7682e8ed97fe512acabd7e7bc230d8cd5aeb6`
- launcher `378326e8abdb015095e80937a1db37bf2480c4b9c9f7948b395cf26bb81d4ef1`
- policy `97677e20b2403117b89f15063af691c65c574ffd7736441b00e95f1a2d9d9fb8`
- preflight `49b8f35053d34fad9876938d1b3668dab08dda163ec7a4a4eebbb7aa4a450ad8`
- protocol `f865b9ee6fd859f480ca9e20ef1279aa1a36448a9ed44b47467aca8e7dbc1280`
- renderer `43d0cc0100443033b145355a0bcecb82e7d33c5711572c3f45372d20372f23ef`
- runner `ca3cf599e0f5a918031c835bfc8e21a92b1dd540fae7f04f978c74ca1c38d102`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5`
