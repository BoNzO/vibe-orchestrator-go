# M5-OWNER-DECISION-T20-R20-GO

**APPROVED — owner GO registered 2026-12-28**

Owner GO record: `~/AIorchestrator/m5-t20-diagnostic-r20-owner-go-20261228.json`
(SHA-256 `1e3d45969214c2fb4f2192e4d540250afa309fb7476af4db919cfa7c5b823f6e`, sidecar `.sha256` 0600).
Owner: Francesco Marconi. Data decisione: 2026-12-28.
Campagna autorizzata: C-only singolo slot mirato P5 (slot 1, blocco P5-R1), cap globale 5,00 USD, cap per slot 1,00 USD,
deadline 5 ore, quota provider obbligatoria TTL 900 s / minimo libero 10%, lock monouso,
launcher launchd Standard QoS, timeout verifier 600 s invariato, quarantena fail-closed
invariata, nessun riavvio automatico. Manifest package `9a6dc3e18e821b476cbc1d54cd01200d65fc35be845ae34103e1c1f3e5749e59` invariato.
R8–R19 e verdetti originali preservati e read-only; nessun trasferimento diagnostica→T21.


C-only targeted single slot P5 · USD 5.00 global / 1.00 per slot · 5 h · TTL 900 s · 10% · ADR 0050/0051/0052

R20 è una diagnostica mirata C-only su un singolo slot P5 (slot 1, blocco P5-R1) che preserva R8-R19, le evidenze storiche e i verdetti originali. Il candidato c2c5f45 implementa I256: guida progressiva 3/2/1 letture mirate legata a workerLengthStreaks durevoli e al journal dopo abort per lunghezza comprovati, prompt developer che vieta di ripetere chiamate rifiutate e nessun aumento di limiti prompt, token o tentativi. Il bridge evaluator corretto materializza il commit candidato del delivery con git archive isolato e lega il risultato firmato al suo digest. Restano invariati cap 5,00/1,00 USD, deadline 5 h, quota obbligatoria TTL 900 s/margine 10%, lock monouso, launcher Standard QoS, timeout verifier 600 s, quarantena fail-closed e nessun riavvio automatico.

- campaign `m5-t20-diagnostic-r20`
- candidate `c2c5f459d7be1e91dc9e224304dade1dc94c9e09`
- package `~/AIorchestrator/m5-t20-package-r20`
- manifest `9a6dc3e18e821b476cbc1d54cd01200d65fc35be845ae34103e1c1f3e5749e59`
- configs `8e6f335c9bdf208f66d592501a5869b429d737507f7242b0360c9278c5c9d11b`
- order `7f491f1f9ec5206c0f2456b8093477b68779edba493480a2ea605c56f96e23e0`
- capacity `b882ed21d8c840e5d222174354d1d64f65527ceda80945642f8affce099bdce2`
- evaluator `720b5a01fea269242005a819856598d0f1840a1b18c9de6c28123e167fe014de`
- isolation `f161a6069d07ace5124960465cae2a72f8633a2a78e734a62b1f696075f5ab68`
- launcher `378326e8abdb015095e80937a1db37bf2480c4b9c9f7948b395cf26bb81d4ef1`
- policy `2c32ca75024fece2c0f41f071896fbc5741d94f4b10888cb489a758c5bd8252d`
- preflight `3c63e3584cbcb989b322ae770e52e49d01e06c72f095a8c2ff49534acfd7ac1a`
- protocol `92a30fc42510a7dfc7b595ab01a309e6628a2e070720fd6521bcdfa34b73587b`
- renderer `8bc2c132ae97e343c780bb54f29aad862c21a6905966102b0b96dd06fdc14266`
- runner `10c94a612a17306ec76ed98b2986b75ed480076086d460e54aa377aead6f6bca`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5`
