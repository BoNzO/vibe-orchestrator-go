# M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R31

`python3 scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r31`

`python3 scripts/m5/run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r31`

R31 is a concluding targeted single-slot C-only T20 diagnostic verification on P5 (slot 1, block P5-R1) of frozen candidate 89e76b9 (P5 recipe v1.7.0, public release-reservations gate) preserving R8-R30 under owner-accepted ADR 0053. Standard caps 5.00/1.00 USD, 5 h deadline, mandatory quota TTL 900 s/margin 10%, single-use lock, Standard-QoS launcher, 600 s verifier timeout, fail-closed quarantine and no automatic restart remain unchanged.

Targeted frozen order: `tests/benchmark/m5/run-order-t20-diagnostic-r31-p5.csv` (single row: slot 1 P5-R1 P5, repetition 1, position 1, arm C).

R8-R30 packages, evidence roots, verdicts, reevaluations and sealed evaluator remain untouched.

- campaign `m5-t20-diagnostic-r31`
- candidate `89e76b9a3d16305a095307c5dd4ab4b25a9d7aac`
- package `~/AIorchestrator/m5-t20-package-r31`
- manifest `a7b2f282a6568c2858478eecb6e0c6b1a239089fb29fb74216b4583aca1fbd7c`
- configs `bb7a88cd1b19d877240dd54f2b4ad34fee49611d9142d4fb5fe6c7c0b41201ff`
- order `7f491f1f9ec5206c0f2456b8093477b68779edba493480a2ea605c56f96e23e0`
- capacity `2e3877ed1cd1a885e6b3ab6fce25977f1064ceadc35755bbce8ae677ad36bd73`
- evaluator `3fa1558f4d4c6f37ccdcd882300ebebc015c29c837b1b7866f64cddb5eac35cb`
- isolation `fbdd9d2b47b81da8f555ee55b6a3cf076958ee1ed96d2cc7a02eab520e8bf301`
- launcher `378326e8abdb015095e80937a1db37bf2480c4b9c9f7948b395cf26bb81d4ef1`
- policy `61c7141e8102ac53f6aa9533319f043e95ad0de1ab400b3540d82551ff52d595`
- preflight `ba43d8a8139bca9a9ccb2cad0ce2b50edca88c5cba53b92bdf4a4aeda10511ba`
- protocol `f73def13ceaf770f18ff3c58071e154557188ce032e2de0b867cfe148aa69afe`
- renderer `2965f2d243d405e4cb4cc67eb1a6eca6faf4daba8da81056969d57dd0d2d6cf3`
- runner `1b97bf5f7321fcd0a86e4c4089facd2bd122ff3ad2eed7d0c4de3d1971b535ee`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5`
