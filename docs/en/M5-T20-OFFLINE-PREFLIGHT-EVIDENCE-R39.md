# M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R39

`python3 -B scripts/m5/t20_vm_lifecycle.py --preflight`

`python3 -B scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r39`

`python3 -B scripts/m5/run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r39`

Full development C-only diagnostic on P1-P5 (slots 1-5, blocks P1-R1..P5-R1) of frozen candidate 9d6456b (I301 candidate scope and missing-API rework guidance; I299 retained; P1-P5 frozen recipes), preserving R8-R38. Protocol declares the candidate scope boundary: offline workers distinguish submitted edits from stage-only wiring on initial and length retries; only listed edits reach gates; missing gate APIs trigger fixed `candidate_scope` advisory without scope expansion or expectation changes. Standard caps 5.00 USD global / 1.00 USD per slot, 5 h deadline, mandatory quota TTL 900 s/margin 10%, single-use lock, Standard-QoS launcher, 600 s verifier timeout, fail-closed quarantine and no automatic restart.

Targeted frozen order: `tests/benchmark/m5/run-order-t20-diagnostic-r39.csv` (five rows: slots 1-5 P1-R1..P5-R1, repetition 1, positions 1-5, arm C).

- campaign `m5-t20-diagnostic-r39`
- candidate `9d6456b37e08c579116b12ffddbdc46316ac4cb4`
- package `~/AIorchestrator/m5-t20-package-r39`
- manifest `4e7634a0b14c760a6ad79e71ec7dd0398018476e5893984cc6e43cfc9d42dc1b`
- configs `59f8e112c338191d9b2fe4b1f91034c370b2f27cd813b280cf11fe103beb8129`
- order `d9dd97c23f01b707155e56b751bfd7872b174405f896e679425a2b0c9f3d9eee`
- capacity `2e3877ed1cd1a885e6b3ab6fce25977f1064ceadc35755bbce8ae677ad36bd73`
- evaluator `4e76308b9bbbc31020ce56005b61c454a487a8e8d9f76bb18dec8abda4a7e865`
- isolation `658f33f4c11b97678c53e4e3ed86507075af2dc53338564c04a0e7ff079517b6`
- launcher `d6c2d042bf766963c9e69b57e602ef220e077df3339ba0724f42d101e1620850`
- policy `14526996e2a1196759a93d126970459d0c121d5f0bc56b87e0308a5330098751`
- preflight `400138360f53dc09f4aefc63a97f00cf1ba63508bb7a5c09820737514d6a089d`
- protocol `86275306a9ccc66add6bdd0a8a410bb8f3100d11bff0cbac5405d499f129c401`
- renderer `8c4dfd58535b28a2bb31c944b62d1c8f8694ce54938ec7e936178f787ddaaca9`
- runner `d2c2ee6e11cd237e6e859ce48c8fcbe31e2eefb1a3bb082b26fa798e80570184`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `956a8b6c5e79358f3644d9f249465b3b58e7e78458693308c69f3956ba7ee6db`
