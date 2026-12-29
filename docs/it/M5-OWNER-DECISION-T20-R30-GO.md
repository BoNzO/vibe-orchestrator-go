# M5-OWNER-DECISION-T20-R30-GO

**APPROVED — owner GO registered 2026-12-29**

Owner GO record: `~/AIorchestrator/m5-t20-diagnostic-r30-owner-go-20261229.json`
(SHA-256 `c8de23c73c1f81961645906ac3a4ea3f04345fc856dddeaf62cc7fb0d18ea8dd`, sidecar `.sha256` 0600).
Owner: Francesco Marconi. Data decisione: 2026-12-29.
Campagna autorizzata: C-only singolo slot mirato P5 (slot 1, blocco P5-R1), cap globale 5,00 USD, cap per slot 1,00 USD,
deadline 5 ore, quota provider obbligatoria TTL 900 s / minimo libero 10%, lock monouso,
launcher launchd Standard QoS, timeout verifier 600 s invariato, quarantena fail-closed
invariata, nessun riavvio automatico. Manifest package `1b1a6ff09132d96c1e0d72dd6828570e9e48681667f98f0a1fe98638f109533e` invariato.
R8–R29 e verdetti originali preservati e read-only, inclusa l’esposizione unknown separata di R29; nessun trasferimento diagnostica→T21.


C-only targeted single slot P5 · USD 5.00 global / 1.00 per slot · 5 h · TTL 900 s · 10% · ADR 0050/0051/0052

R30 è una diagnostica mirata C-only su un singolo slot P5 (slot 1, blocco P5-R1) che preserva R8-R29, le evidenze storiche e i verdetti originali, mantenendo separata l’esposizione unknown di R29. Il candidato 68502b9 (incluso 2e77011) implementa I277: le chat in streaming della campagna richiedono i consumi finali prima della prenotazione entro opzioni limitate, i consumi intermedi sono solo diagnostici e la contabilità finale mancante mantiene la riserva unknown e vieta il replay. Il bridge evaluator corretto materializza il commit candidato del delivery con git archive isolato e lega il risultato firmato al suo digest. Restano invariati cap 5,00/1,00 USD, deadline 5 h, quota obbligatoria TTL 900 s/margine 10%, lock monouso, launcher Standard QoS, timeout verifier 600 s, quarantena fail-closed e nessun riavvio automatico.

R29 unknown exposure preserved separately; R30 uses independent package and GO.

- campaign `m5-t20-diagnostic-r30`
- candidate `68502b9952a23dbb36ed8de7a1b06ab80b3ef648`
- package `~/AIorchestrator/m5-t20-package-r30`
- manifest `1b1a6ff09132d96c1e0d72dd6828570e9e48681667f98f0a1fe98638f109533e`
- configs `7a0fe848ad103b165d9f9a9e96e380fdcf34aacbbe31c04715f57fb38e3893b6`
- order `7f491f1f9ec5206c0f2456b8093477b68779edba493480a2ea605c56f96e23e0`
- capacity `2e3877ed1cd1a885e6b3ab6fce25977f1064ceadc35755bbce8ae677ad36bd73`
- evaluator `1b23446294031629fbf23447422fb64a32cbbf209926bb45712543ba5fafda3f`
- isolation `1079ecb81e03de0f2547898b2c74d79eeaf0454dc8a844307b0985f03daee908`
- launcher `378326e8abdb015095e80937a1db37bf2480c4b9c9f7948b395cf26bb81d4ef1`
- policy `5c3e0162721bf09d20514691b94a8c6071775d9fbdaef01272be13178822bb29`
- preflight `658a59735c71a1be19c01133919d74f4dd2b448216b495a0aef2b7de0c909710`
- protocol `cca5369112ff14a7011fd3ff3cdf48488caa97f895e06b6ca9a00612a2ae99e9`
- renderer `6487f7586f7d50efffe2bde0e5e2c9030f02cc603ca51c444a513ed9ce453a95`
- runner `6376d5bb91282dc36f2db10b9ea70324eae839e877337de5017f3c96f3cabf43`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5`
