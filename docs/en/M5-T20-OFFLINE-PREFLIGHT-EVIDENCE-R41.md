# M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R41

`python3 -B scripts/m5/t20_vm_lifecycle.py --preflight`

`python3 -B scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r41`

`python3 -B scripts/m5/run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r41`

Full development C-only diagnostic on P1-P5 (slots 1-5, blocks P1-R1..P5-R1) of frozen candidate 0c36213 (I305 migration verification and schema failure recovery guidance; I303 retained; I301 retained; I299 retained; P1-P5 frozen recipes), preserving R8-R40. Protocol declares I305: migration tasks receive production schema and error-contract advice only within remaining base budget, missing schema gate feedback never authorizes suppressing storage failures or expanding scope, and prior reviewer test-identifier history remains advisory only. R8-R40 historical evidence manifests were verified 33/33 with valid SHA-256 sidecars and remain preserved. Standard caps 5.00 USD global / 1.00 USD per slot, 5 h deadline, mandatory quota TTL 900 s/margin 10%, single-use lock, Standard-QoS launcher, 600 s verifier timeout, fail-closed quarantine and no automatic restart.

Targeted frozen order: `tests/benchmark/m5/run-order-t20-diagnostic-r41.csv` (five rows: slots 1-5 P1-R1..P5-R1, repetition 1, positions 1-5, arm C).

- campaign `m5-t20-diagnostic-r41`
- candidate `0c36213b5e55e26b60d4856612e29de97519ba30`
- packaging head `0c36213b5e55e26b60d4856612e29de97519ba30`
- package `~/AIorchestrator/m5-t20-package-r41`
- manifest `60cbfefe3e840f3c2da3a0aca39ae715890c2b9220559b606bed2726d8b9c895`
- configs `16d033e4d2939a6ea88d8af07de35de35e4ff03a38df93e7630e92950d3abcd0`
- order `d9dd97c23f01b707155e56b751bfd7872b174405f896e679425a2b0c9f3d9eee`
- capacity `2e3877ed1cd1a885e6b3ab6fce25977f1064ceadc35755bbce8ae677ad36bd73`
- evaluator `6c9fab286d6260ead011ba41bd76471b0b595406433ed3251bbc3acc14404e5c`
- isolation `d3a44558e0e9c8993d89b9325b94c44d66a9fcae07b330154c926d8463ce1daa`
- launcher `d6c2d042bf766963c9e69b57e602ef220e077df3339ba0724f42d101e1620850`
- policy `31cefff030361f4a059919bcf55d4eec736e67f2ba8123c2d7a3257af1ec1ff8`
- preflight `a1a8f417acdcd543d61049cdd37610aeb11a78637a9ecbe217a93fd876c6f195`
- protocol `b7932b2d9e1f36150656d1b685b1e8e43eed02e12b2bca92649cf75e7f409ac9`
- renderer `8c4dfd58535b28a2bb31c944b62d1c8f8694ce54938ec7e936178f787ddaaca9`
- runner `a9a8f10d988ffc93ab3cd65fdeff2b31912ce9e6d09133e9fd4ca09dc89a39c0`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `956a8b6c5e79358f3644d9f249465b3b58e7e78458693308c69f3956ba7ee6db`
