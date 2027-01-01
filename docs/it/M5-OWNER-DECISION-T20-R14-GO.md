# M5-OWNER-DECISION-T20-R14-GO

Record GO owner: `~/AIorchestrator/m5-t20-diagnostic-r14-owner-go-20261228.json`
(SHA-256 `fe05ef013ff5023442620e54796b658457553d20508d4ff8fd257e9d4117e6f2`, sidecar `.sha256` 0600).
Owner: Francesco Marconi. Data decisione: 2026-12-28.
Campagna autorizzata: C-only P1–P5 × 1, cap globale 5,00 USD, cap per slot 1,00 USD,
deadline 5 ore, quota provider obbligatoria TTL 900 s / margine minimo 10%, lock monouso,
launcher launchd Standard QoS, timeout verifier 600 s invariato, quarantena fail-closed
invariata, nessun riavvio automatico. Manifest package `2595ce72110e5ee1d7059addefa617d6234d7d2f9bb8ebedf98291e8f1aeba7d` invariato.
R8–R13 preservate e in sola lettura; nessun trasferimento diagnostica a T21.

**APPROVED — GO owner registrato il 2026-12-28**

C-only P1–P5 × 1 · USD 5.00 / 1.00 · 5 h · TTL 900 s · 10% · ADR 0050/0051

R14 usa una campagna indipendente e preserva R8-R13. L’output planner è validato contro lo schema richiesto per la fase esatta e i retry bounded usano indicazioni correttive sanificate e ammesse. La matrice estesa R14 P1-P5 e i controlli limite passano: 12 task, descrizione 400/401, 1-4/5 criteri, criterio 160/161, totale 900/901 ed esaurimento esatto dei retry. Nessun riavvio automatico della campagna.

- campaign `m5-t20-diagnostic-r14`
- candidate `5db68e61244309cebd09a55190f5a1b8b94ce92d`
- package `~/AIorchestrator/m5-t20-package-r14`
- manifest `2595ce72110e5ee1d7059addefa617d6234d7d2f9bb8ebedf98291e8f1aeba7d`
- configs `85a7f1eaa8989170c423b994c28319bd74b533a2399bd05ca023304f77b04b47`
- order `7e9284f800c0cf7e5e6bb41e1b8b0ec0f7d746e619159779ac2c7351aabbdb81`
- capacity `b882ed21d8c840e5d222174354d1d64f65527ceda80945642f8affce099bdce2`
- evaluator `56450ad59a1e4f0c91ba702939462dc4132e7043b008e67eb03d68604afd3b38`
- isolation `36b9999dcaf50a5b0b04da1b6a963316d7b98a5f32508149ba6cdfd460d87085`
- launcher `378326e8abdb015095e80937a1db37bf2480c4b9c9f7948b395cf26bb81d4ef1`
- policy `8c51974937783cfb0a547990adfe3fe79e061cce98da506edcff7b0f1e604869`
- preflight `65bc8a08708e90e32d8be349970f56ad0c1a2888ce710f66a78e43004f37ab6a`
- protocol `7aadc7c0687c46744ef77416357659abe03ca1ea2e14f3249c8f849268e9d4fb`
- renderer `43d0cc0100443033b145355a0bcecb82e7d33c5711572c3f45372d20372f23ef`
- runner `a6f91238b103253b88efde77d6a0794acdff2d561a78ae461c7873fbe608f375`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5`
