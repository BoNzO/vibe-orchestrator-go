# M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R15

`python3 scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r15`

`python3 scripts/m5/run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r15`

R15 is a targeted single-slot C-only diagnostic on P2 (slot 1, block P2-R1) preserving R8-R14. Candidate 127b51a3 uses fixed named criterion fields first-fourth for staged planner detail retries, deterministic reconstruction, rejection of fifth/duplicate/missing-intermediate/empty-or-long criteria, and existing retry budgets. Standard caps 5.00/1.00 USD, 5 h deadline, mandatory quota TTL 900 s/margin 10%, single-use lock, Standard-QoS launcher, 600 s verifier timeout, fail-closed quarantine and no automatic restart remain unchanged.

Targeted frozen order: `tests/benchmark/m5/run-order-t20-diagnostic-r15-p2.csv` (single row slot 1, block P2-R1, project P2, repetition 1, position 1, arm C).

- campaign `m5-t20-diagnostic-r15`
- candidate `127b51a3e8e57b99d0ff663cecc32531cdaadae5`
- package `~/AIorchestrator/m5-t20-package-r15`
- manifest `fc6816c409b8a4bd36f93c556eefbd3f26f86eda445d0848190cee63ca05d2c1`
- configs `8ca7b97cde3f78b0ee356e64f68fc320d48222a1bf0b0cccbcf4594bea0a47ed`
- order `4a4c4d313a77c45f3dc6648e4c92492661ebc8839b39a4d8378bc0394d3a7895`
- capacity `b882ed21d8c840e5d222174354d1d64f65527ceda80945642f8affce099bdce2`
- evaluator `703f23cb42a0a4ed9a6ae4c8d7b878be59f2c9f23cc7960d657afd8ef6af324d`
- isolation `343e91289bc453d25c38222c4f8c8680311630a16ceae26190545650231140b8`
- launcher `378326e8abdb015095e80937a1db37bf2480c4b9c9f7948b395cf26bb81d4ef1`
- policy `c601d82cbbc8cf705e481ac4f63d8c0d7e191874940432d24ace7f1869473240`
- preflight `5c1bbf963454806cc661a90b2fe75887e06d5cc56d754bc94c55f601e8dc9779`
- protocol `9b71fae3c3dd3103556ca43ec06fd8d30b55223cba2da4591191338de0c1552f`
- renderer `43d0cc0100443033b145355a0bcecb82e7d33c5711572c3f45372d20372f23ef`
- runner `40791d4a9f86d73eaf435c8016ccdb4856876f121d6791731ca159234f90a204`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5`
