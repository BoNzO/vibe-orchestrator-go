# M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R16

`python3 scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r16`

`python3 scripts/m5/run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r16`

R16 is a targeted three-slot C-only diagnostic on P3-P5 (slots 1-3, blocks P3-R1/P4-R1/P5-R1) preserving R8-R15 and the original R15 NO_GO. Candidate 3a12e068 uses the corrected evaluator bridge: it materializes the delivery candidate commit via isolated git archive, checks candidate commit and artifact digest, runs the sealed evaluator on the isolated copy and signs a result bound to that digest. Standard caps 5.00/1.00 USD, 5 h deadline, mandatory quota TTL 900 s/margin 10%, single-use lock, Standard-QoS launcher, 600 s verifier timeout, fail-closed quarantine and no automatic restart remain unchanged.

Targeted frozen order: `tests/benchmark/m5/run-order-t20-diagnostic-r16-p3p5.csv` (three rows: slot 1 P3-R1 P3, slot 2 P4-R1 P4, slot 3 P5-R1 P5, repetition 1, position 1, arm C).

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
