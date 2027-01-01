# M5-OWNER-DECISION-T20-R27-GO

**APPROVED — owner GO registered 2026-12-29**

Owner GO record: `~/AIorchestrator/m5-t20-diagnostic-r27-owner-go-20261229.json`
(SHA-256 `76b7389a2be5dc9a87904ae93355ef107c51513a0d4dfd955dd225d484b1d7ae`, sidecar `.sha256` 0600).
Owner: Francesco Marconi. Data decisione: 2026-12-29.
Campagna autorizzata: C-only singolo slot mirato P5 (slot 1, blocco P5-R1), cap globale 5,00 USD, cap per slot 1,00 USD,
deadline 5 ore, quota provider obbligatoria TTL 900 s / minimo libero 10%, lock monouso,
launcher launchd Standard QoS, timeout verifier 600 s invariato, quarantena fail-closed
invariata, nessun riavvio automatico. Manifest package `e1e11c794f1a8a7c9e0ef6668f1cf1d89eb0853f81b2ab963bc0928efd69ca1f` invariato.
R8–R26 e verdetti originali preservati e read-only; nessun trasferimento diagnostica→T21.


C-only targeted single slot P5 · USD 5.00 global / 1.00 per slot · 5 h · TTL 900 s · 10% · ADR 0050/0051/0052

R27 è una diagnostica mirata C-only su un singolo slot P5 (slot 1, blocco P5-R1) che preserva R8-R26, le evidenze storiche e i verdetti originali. Il candidato c8a2a7c implementa I271: i rifiuti di budget del gateway sono preservati attraverso il relay come JSON sanificato HTTP 403 campaign_budget_exhausted, con soglia di prenotazione worst-case e nessun traffico upstream, riserva pendente o costo incerto. Il bridge evaluator corretto materializza il commit candidato del delivery con git archive isolato e lega il risultato firmato al suo digest. Restano invariati cap 5,00/1,00 USD, deadline 5 h, quota obbligatoria TTL 900 s/margine 10%, lock monouso, launcher Standard QoS, timeout verifier 600 s, quarantena fail-closed e nessun riavvio automatico.

- campaign `m5-t20-diagnostic-r27`
- candidate `c8a2a7c9c1348dc7a75f9b1eca3d9fb5531c4c8b`
- package `~/AIorchestrator/m5-t20-package-r27`
- manifest `e1e11c794f1a8a7c9e0ef6668f1cf1d89eb0853f81b2ab963bc0928efd69ca1f`
- configs `6e993722d15f387f59e180cae948015c18be107f4152623af07adf9220bd93ed`
- order `7f491f1f9ec5206c0f2456b8093477b68779edba493480a2ea605c56f96e23e0`
- capacity `2e3877ed1cd1a885e6b3ab6fce25977f1064ceadc35755bbce8ae677ad36bd73`
- evaluator `642e4612135dd9bb808db529ab216a30f6a83728fcb3f5ede1da3bd7ab1a9e96`
- isolation `3537b0c311086b25e7a16404a109cdf896d087aa149626ee4be4f1ff4f33b880`
- launcher `378326e8abdb015095e80937a1db37bf2480c4b9c9f7948b395cf26bb81d4ef1`
- policy `8f0adbe77437dcde6accf0752e024e1d412036b1e8d71f9fd0a5e78b15cbe0fc`
- preflight `e4c675ba23ba2da80bf9cd2134383044b9a1132d814f6de04cad2457f715a03a`
- protocol `3e8261f43c24b6b99a91f1c1bb20abc8e273b2b737085a9ea4a785ff364c1970`
- renderer `6487f7586f7d50efffe2bde0e5e2c9030f02cc603ca51c444a513ed9ce453a95`
- runner `7bcaccf33ec7a28e5aab9c82dd2508398bb0ebce627c6e4b04ff2ef7bc5847aa`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5`
