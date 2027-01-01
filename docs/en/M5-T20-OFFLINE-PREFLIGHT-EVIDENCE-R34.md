# M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R34

`python3 -B scripts/m5/t20_vm_lifecycle.py --preflight`

`python3 scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r34`

`python3 scripts/m5/run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r34`

R34 is a concluding targeted single-slot C-only T20 diagnostic verification on P5 (slot 1, block P5-R1) of frozen product candidate 2c4f661 with R34 packaging at commit 9a3358d (I289 VM diagnostics/preflight, P5 recipe v1.7.0 release gate) preserving R8-R33 under owner-accepted ADR 0053. Standard caps 5.00/1.00 USD, 5 h deadline, mandatory quota TTL 900 s/margin 10%, single-use lock, Standard-QoS launcher, 600 s verifier timeout, fail-closed quarantine and no automatic restart remain unchanged.

Targeted frozen order: `tests/benchmark/m5/run-order-t20-diagnostic-r34-p5.csv` (single row: slot 1 P5-R1 P5, repetition 1, position 1, arm C).

R8-R33 packages, evidence roots, verdicts, reevaluations, locks, VMs and sealed evaluator remain untouched.

- campaign `m5-t20-diagnostic-r34`
- candidate `2c4f661ee7356b08bde191f76c532278fee2b9bd`
- packaging head `9a3358d1942977ad7dcc657ff455b947e3f908af`
- package `~/AIorchestrator/m5-t20-package-r34`
- manifest `0074a0a4944f3e2fb3c22e08393e089afdf6b3401db0f7f6d20c9c879f0b71a0`
- configs `66e61855cba04da77611e3f5123961ac6c71c881d3ba5e13ac490f2970add4ab`
- order `7f491f1f9ec5206c0f2456b8093477b68779edba493480a2ea605c56f96e23e0`
- capacity `2e3877ed1cd1a885e6b3ab6fce25977f1064ceadc35755bbce8ae677ad36bd73`
- evaluator `c1db3490bc18ff421fb57935b21e5f0af130834b41f565550c6dcd5de3bbef22`
- isolation `651f6fc4ff892265ee28e807e0ca92a2eeff6ae4fc63550a29366f071b650649`
- launcher `378326e8abdb015095e80937a1db37bf2480c4b9c9f7948b395cf26bb81d4ef1`
- policy `95529a392da189eb893840ba920a0e9d8913252e598a561a209c7f61b10965e8`
- preflight `0bba21fe099318b416f7d3eceb2d5d765f335fb0ef7b68de463038da48a529f3`
- protocol `b10f9e85fe7c9667a3afefd04bedef601bb19a15f3d41f559793626a2d5a8d61`
- renderer `2965f2d243d405e4cb4cc67eb1a6eca6faf4daba8da81056969d57dd0d2d6cf3`
- runner `70a91b53d992226ed3c022097695c75d09a0ecb981c96a6320bfce1dbf2bf8ee`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `2cad42398901c2e2dc2ab792fb9b9ee0c3e17a57eed578802be6684cb56213fa`
