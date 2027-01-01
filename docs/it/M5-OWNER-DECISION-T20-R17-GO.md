# M5-OWNER-DECISION-T20-R17-GO

**APPROVED — owner GO registered 2026-12-28**

Owner GO record: `~/AIorchestrator/m5-t20-diagnostic-r17-owner-go-20261228.json`
(SHA-256 `31acde85ef762b67fa71d1e293d8cc9ffd591c7e7ac588bf79b2be6f945141ea`, sidecar `.sha256` 0600).
Owner: Francesco Marconi. Data decisione: 2026-12-28.
Campagna autorizzata: C-only slot mirati P4-P5 (slot 1-2, blocchi P4-R1/P5-R1), cap globale 5,00 USD, cap per slot 1,00 USD,
deadline 5 ore, quota provider obbligatoria TTL 900 s / minimo libero 10%, lock monouso,
launcher launchd Standard QoS, timeout verifier 600 s invariato, quarantena fail-closed
invariata, nessun riavvio automatico. Manifest package `43ef18ea0d3b62e12db820ee195644245af99457fda2ab9fda256e2247b588dd` invariato.
R8–R16 e verdetti originali preservati e read-only; nessun trasferimento diagnostica→T21.


C-only targeted two slots P4-P5 · USD 5.00 global / 1.00 per slot · 5 h · TTL 900 s · 10% · ADR 0050/0051

R17 è una diagnostica mirata C-only su due slot P4-P5 (slot 1-2, blocchi P4-R1/P5-R1) che preserva R8-R16, le evidenze storiche e i verdetti originali. Il candidato d1a66387 include il reference repair P3 e il controllo P3 run-scope; il bridge evaluator corretto materializza il commit candidato del delivery con git archive isolato e lega il risultato firmato al suo digest. Restano invariati cap 5,00/1,00 USD, deadline 5 h, quota obbligatoria TTL 900 s/margine 10%, lock monouso, launcher Standard QoS, timeout verifier 600 s, quarantena fail-closed e nessun riavvio automatico.

- campaign `m5-t20-diagnostic-r17`
- candidate `d1a66387ce2ae38381e0c8272e84179d38db5c9d`
- package `~/AIorchestrator/m5-t20-package-r17`
- manifest `43ef18ea0d3b62e12db820ee195644245af99457fda2ab9fda256e2247b588dd`
- configs `20be5427dcbff8d1bdf58012ff48c5352cb427fa7fb983c19740a56ef15ba181`
- order `d006385330fb86cbe41254097611f0ad842be67b3df66f8fe81962ee8cef54f5`
- capacity `b882ed21d8c840e5d222174354d1d64f65527ceda80945642f8affce099bdce2`
- evaluator `a50bd161786c1f551ee1fccae233fe15d539b5b26918ef5ba7adc23e7f49315f`
- isolation `d88451981ecb325a5e0e10e767341f98ab0791ffd32ec115e04367fa7f1ba7c3`
- launcher `378326e8abdb015095e80937a1db37bf2480c4b9c9f7948b395cf26bb81d4ef1`
- policy `386806cd7daaca59ef29c94ccc9c930399b131f1e59a2e1c3c11c5d41a2502b6`
- preflight `1bd1d893c51e99c9ee3f45cc247c2d3c22a73816f25a92edec81a9fc37ad0d30`
- protocol `1ccaf04a40a2f40b525087a15ee08aca49671b60e7cc907bbd3517f2f761a1fd`
- renderer `8bc2c132ae97e343c780bb54f29aad862c21a6905966102b0b96dd06fdc14266`
- runner `64e62d01413fe12189f3b4ba5cac7732971955255cd6ae0dced4c22d8633c9a1`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5`
