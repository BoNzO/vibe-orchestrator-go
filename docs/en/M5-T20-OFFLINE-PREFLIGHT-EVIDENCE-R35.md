# M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R35

`python3 -B scripts/m5/t20_vm_lifecycle.py --preflight`

`python3 scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r35`

`python3 scripts/m5/run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r35`

R35 is a concluding targeted single-slot C-only T20 diagnostic verification on P5 (slot 1, block P5-R1) of frozen candidate 368681c (I291 missing API evidence priority and rework effect-scope checks, P5 recipe v1.7.0 release gate) preserving R8-R34 under owner-accepted ADR 0053. Standard caps 5.00/1.00 USD, 5 h deadline, mandatory quota TTL 900 s/margin 10%, single-use lock, Standard-QoS launcher, 600 s verifier timeout, fail-closed quarantine and no automatic restart remain unchanged.

Targeted frozen order: `tests/benchmark/m5/run-order-t20-diagnostic-r35-p5.csv` (single row: slot 1 P5-R1 P5, repetition 1, position 1, arm C).

R8-R34 packages, evidence roots, verdicts, reevaluations, locks, VMs and sealed evaluator remain untouched.

- campaign `m5-t20-diagnostic-r35`
- candidate `368681c05ac25b279d8874ec7d021ea3ba176d1c`
- package `~/AIorchestrator/m5-t20-package-r35`
- manifest `3f24127e3ec5b3b439d1fbfd8bba37fdfa0b54b94b221a92d53f163254c175f3`
- configs `d45f4f39f05fe77cde3f0aaeb838f128ca86ce60249cab6801aae60e1c4a2a11`
- order `7f491f1f9ec5206c0f2456b8093477b68779edba493480a2ea605c56f96e23e0`
- capacity `2e3877ed1cd1a885e6b3ab6fce25977f1064ceadc35755bbce8ae677ad36bd73`
- evaluator `deca31af7329ad0a5a429a678539d6c6ebb8f70d6b93efa53531174334af4473`
- isolation `4f9aaa3355e9821ecb1ab71b490840ad7832331980e8ef8d6c3ead2479c63c3f`
- launcher `378326e8abdb015095e80937a1db37bf2480c4b9c9f7948b395cf26bb81d4ef1`
- policy `3a48173693e4b7d1b40042db255d2fb324f1eaf2eeae7437638a160d8bc2c19f`
- preflight `cd74e891d1601e943b5f9549d7016413534db0242925879c8765b8cb7ae88d15`
- protocol `1eec0ac8c22f711cfa9757a374e2d2ad9fb3a818a0980245c43c033d3e1754af`
- renderer `2965f2d243d405e4cb4cc67eb1a6eca6faf4daba8da81056969d57dd0d2d6cf3`
- runner `e2e16c38f6af090ecc0a198566e67445c7c19e8d2c7b82848f121fa3d43a4569`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `2cad42398901c2e2dc2ab792fb9b9ee0c3e17a57eed578802be6684cb56213fa`
