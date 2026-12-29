# M5-OWNER-DECISION-T20-R28-GO

**APPROVED — owner GO registered 2026-12-29**

Owner GO record: `~/AIorchestrator/m5-t20-diagnostic-r28-owner-go-20261229.json`
(SHA-256 `a9d448cf784a10fcfdb3efe31d2505783308c3dfccb89447ef21cb6cada788b1`, sidecar `.sha256` 0600).
Owner: Francesco Marconi. Data decisione: 2026-12-29.
Campagna autorizzata: C-only singolo slot mirato P5 (slot 1, blocco P5-R1), cap globale 5,00 USD, cap per slot 1,00 USD,
deadline 5 ore, quota provider obbligatoria TTL 900 s / minimo libero 10%, lock monouso,
launcher launchd Standard QoS, timeout verifier 600 s invariato, quarantena fail-closed
invariata, nessun riavvio automatico. Manifest package `63470819fa22f2d43f158455a25ed58df4f680ac777ec2399519060a497d7379` invariato.
R8–R27 e verdetti originali preservati e read-only; nessun trasferimento diagnostica→T21.


C-only targeted single slot P5 · USD 5.00 global / 1.00 per slot · 5 h · TTL 900 s · 10% · ADR 0050/0051/0052

R28 è una diagnostica mirata C-only su un singolo slot P5 (slot 1, blocco P5-R1) che preserva R8-R27, le evidenze storiche e i verdetti originali. Il candidato ad88b82 implementa I273: il planner P5 raggruppa porta atomica, implementazione e test, e developer/revisione mantengono controlli espliciti del servizio e richiedono prove transazionali concrete prima di accettare capacità delegata. Il bridge evaluator corretto materializza il commit candidato del delivery con git archive isolato e lega il risultato firmato al suo digest. Restano invariati cap 5,00/1,00 USD, deadline 5 h, quota obbligatoria TTL 900 s/margine 10%, lock monouso, launcher Standard QoS, timeout verifier 600 s, quarantena fail-closed e nessun riavvio automatico.

- campaign `m5-t20-diagnostic-r28`
- candidate `ad88b8255056b768ebf813bb3c9ef25ce81a9e9c`
- package `~/AIorchestrator/m5-t20-package-r28`
- manifest `63470819fa22f2d43f158455a25ed58df4f680ac777ec2399519060a497d7379`
- configs `f5fa1559eee832381d13cf5ee6e9f14aa1892feeaf7bfc9dce9380e4a159c600`
- order `7f491f1f9ec5206c0f2456b8093477b68779edba493480a2ea605c56f96e23e0`
- capacity `2e3877ed1cd1a885e6b3ab6fce25977f1064ceadc35755bbce8ae677ad36bd73`
- evaluator `9a86d0d3850b1e9b2a012175bafcccc35f53c3a8b8af980d1252638a52d06fe9`
- isolation `3f20c637ba976b2368368eda28443a5a684bac9d6fc09e567fb80ebc887e65ac`
- launcher `378326e8abdb015095e80937a1db37bf2480c4b9c9f7948b395cf26bb81d4ef1`
- policy `13a6e92efba78a0537d3c5eb59880efbe387f08ee44d8a3433f4076c9aadc3e5`
- preflight `9b617c07c335af1959076f078d274286b5ada66df456c943e0a2a04c8057b1de`
- protocol `cc23c163d4e4b9fbdad3855844ec337ed17d459801dc467c78144f1bb45e9ebb`
- renderer `6487f7586f7d50efffe2bde0e5e2c9030f02cc603ca51c444a513ed9ce453a95`
- runner `e69b9074f72aade3f9d25295671010a7a7bafb197ed580ac8127aeabb832b32b`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5`
