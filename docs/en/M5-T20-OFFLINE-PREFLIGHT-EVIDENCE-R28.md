# M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R28

`python3 scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r28`

`python3 scripts/m5/run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r28`

R28 is a targeted single-slot C-only diagnostic on P5 (slot 1, block P5-R1) preserving R8-R27, historical evidence and original verdicts. Candidate ad88b82 implements I273: P5 planner scopes the atomic reservation port with implementation and tests, and developer/review paths preserve explicit service checks and require concrete transactional evidence before accepting delegated capacity enforcement. The corrected evaluator bridge materializes the delivery candidate commit via isolated git archive and binds the signed result to its digest. Standard caps 5.00/1.00 USD, 5 h deadline, mandatory quota TTL 900 s/margin 10%, single-use lock, Standard-QoS launcher, 600 s verifier timeout, fail-closed quarantine and no automatic restart remain unchanged.

Targeted frozen order: `tests/benchmark/m5/run-order-t20-diagnostic-r28-p5.csv` (single row: slot 1 P5-R1 P5, repetition 1, position 1, arm C).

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
