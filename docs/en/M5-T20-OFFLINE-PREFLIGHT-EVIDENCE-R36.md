# M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R36

`python3 -B scripts/m5/t20_vm_lifecycle.py --preflight`

`python3 -B scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r36`

`python3 -B scripts/m5/run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r36`

Prospective R36 full development C-only diagnostic on P1-P5 (slots 1-5, blocks P1-R1..P5-R1) of frozen candidate beb9cf89e698aafb05f04b3003df025a9130e6df with frozen P1-P5 recipes, preserving R8-R35. Standard caps 5.00 USD global / 1.00 USD per slot, 5 h deadline, mandatory quota TTL 900 s/margin 10%, single-use lock, Standard-QoS launcher, 600 s verifier timeout, fail-closed quarantine and no automatic restart. No root, DB, journal, VM, campaign lock or real owner GO is created by preparation.

Targeted frozen order: `tests/benchmark/m5/run-order-t20-diagnostic-r36.csv` (five rows: slots 1-5 P1-R1..P5-R1, repetition 1, positions 1-5, arm C).

- campaign `m5-t20-diagnostic-r36`
- candidate `beb9cf89e698aafb05f04b3003df025a9130e6df`
- package `~/AIorchestrator/m5-t20-package-r36`
- manifest `69ea430aaa96d5e5f6a9555c38042bd362c95956f61e63ebb67d8f47202b8a95`
- configs `36c3c4d3781563aa768abe6478f33ba2a494279a777cfef91ad6cb0732a9b939`
- order `d9dd97c23f01b707155e56b751bfd7872b174405f896e679425a2b0c9f3d9eee`
- capacity `2e3877ed1cd1a885e6b3ab6fce25977f1064ceadc35755bbce8ae677ad36bd73`
- evaluator `f57a246403edf172f778dca13696da41ccb829e0534cdd780fef077e3968b03a`
- isolation `135e110189311a7457b0cad5a1709ca271c80f3f6e81777e0a24fea49deab7aa`
- launcher `378326e8abdb015095e80937a1db37bf2480c4b9c9f7948b395cf26bb81d4ef1`
- policy `88bb0d9ca30863a91a08fbd647da88ffeab8893dfde7d4f8318058c3e976ea6f`
- preflight `4061eebab813839e63aeba82c324551ae5768fad08bdbb2f0d8f236c4fd2953c`
- protocol `4af5cac2700246791722be27f69d4166adc568d595ac675b224b624ee2c142d8`
- renderer `8c4dfd58535b28a2bb31c944b62d1c8f8694ce54938ec7e936178f787ddaaca9`
- runner `4e3ea9b0ea6dee292210c23e206e82f59f96a750bea85c2b6f8ad70ee2105c29`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `2cad42398901c2e2dc2ab792fb9b9ee0c3e17a57eed578802be6684cb56213fa`
