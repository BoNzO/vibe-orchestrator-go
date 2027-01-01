# M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R40

`python3 -B scripts/m5/t20_vm_lifecycle.py --preflight`

`python3 -B scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r40`

`python3 -B scripts/m5/run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r40`

Full development C-only diagnostic on P1-P5 (slots 1-5, blocks P1-R1..P5-R1) of frozen candidate 58073ad (I303 prior gate evidence preservation across repair reviews; I301 candidate scope boundary and missing-API rework advisory retained; I299 repair accounting retained; P1-P5 frozen recipes), preserving R8-R39. Protocol declares the candidate scope boundary retained from R39 and I303 prior gate evidence preservation across repair reviews: both reviewers receive bounded test identifiers from the last tested attempt of the same task and run across interrupted attempts, history is advisory only and cannot displace current proof or findings. Offline P3 compatibility was verified on the R16 reference candidate with the public incremental CLI count test and updated legacy CLI/binary count assertions (`go test ./...` green, Go 1.27.5, offline module cache); no contract conflict blocks R40. Standard caps 5.00 USD global / 1.00 USD per slot, 5 h deadline, mandatory quota TTL 900 s/margin 10%, single-use lock, Standard-QoS launcher, 600 s verifier timeout, fail-closed quarantine and no automatic restart.

Targeted frozen order: `tests/benchmark/m5/run-order-t20-diagnostic-r40.csv` (five rows: slots 1-5 P1-R1..P5-R1, repetition 1, positions 1-5, arm C).

- campaign `m5-t20-diagnostic-r40`
- candidate `58073ad129a08c850dd3683a35ea060ec6ff338a`
- packaging head `58073ad129a08c850dd3683a35ea060ec6ff338a`
- package `~/AIorchestrator/m5-t20-package-r40`
- manifest `9c2e9b5312ef2f4dd9b9748545d23bb8a9836934c02a3cc2a175426f41d375a2`
- configs `c652833f7de4d1c013e06f3f99e6ac626c03649fdcf4edb44aa294da14c3073b`
- order `d9dd97c23f01b707155e56b751bfd7872b174405f896e679425a2b0c9f3d9eee`
- capacity `2e3877ed1cd1a885e6b3ab6fce25977f1064ceadc35755bbce8ae677ad36bd73`
- evaluator `7e4cba949dae8aeaecbe59870cefcd2df4d7b28615c7931082a2fb3757a82cc7`
- isolation `d72f6e3918686fdd61e630b6e381121b99170ac36ad492041f034dfa2685d4d6`
- launcher `d6c2d042bf766963c9e69b57e602ef220e077df3339ba0724f42d101e1620850`
- policy `bc6b3d7e3abf374f404f9f28dc6fc16cc8d487ea9ac1fea3cdd54c121b0ac230`
- preflight `111cc1feb5f223b4521c0f32d945a80ee4fb11334181fd853067cb4950d7c962`
- protocol `146aaab1f1155143658ec45d1580f366a9361b27dd86f84ec70d9621b4ea46f7`
- renderer `8c4dfd58535b28a2bb31c944b62d1c8f8694ce54938ec7e936178f787ddaaca9`
- runner `1222fbe10415743d3e73702769fef8b5449ecee40fa3887f438b03962f4665a1`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `956a8b6c5e79358f3644d9f249465b3b58e7e78458693308c69f3956ba7ee6db`
