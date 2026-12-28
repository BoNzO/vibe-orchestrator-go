# M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R14

`python3 scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r14`

`python3 scripts/m5/run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r14`

R14 uses an independent campaign and preserves R8-R13. Planner output is validated against the schema requested for the exact stage, and bounded staged retries use sanitized allowlisted correction guidance. The extended R14 P1-P5 matrix and boundary checks pass: 12-task limit, 400/401 description, 1-4/5 criteria, 160/161 criterion, 900/901 total and exact retry exhaustion. No automatic campaign restart.

Extended matrix tests: `TestR14PlannerMatrixP1P5`, `TestR14PlannerStagedBoundaryValues`.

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
