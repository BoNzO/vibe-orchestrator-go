# M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R37

`python3 -B scripts/m5/t20_vm_lifecycle.py --preflight`

`python3 -B scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r37`

`python3 -B scripts/m5/run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r37`

Full development C-only diagnostic on P1-P5 (slots 1-5, blocks P1-R1..P5-R1) of unchanged frozen product candidate beb9cf8 with frozen P1-P5 recipes and R37 packaging at 0d2dba9, preserving R8-R36. Standard caps 5.00 USD global / 1.00 USD per slot, 5 h deadline, mandatory quota TTL 900 s/margin 10%, single-use lock, Standard-QoS launcher, 600 s verifier timeout, fail-closed quarantine and no automatic restart.

Targeted frozen order: `tests/benchmark/m5/run-order-t20-diagnostic-r37.csv` (five rows: slots 1-5 P1-R1..P5-R1, repetition 1, positions 1-5, arm C).

Real launchd infrastructure rehearsal (no provider/inference) PASS on 2026-12-29: report `~/AIorchestrator/m5-t20-rehearsal-report-r37-20261229T223859Z.json`, VM `vibe-t20-reh2-1229T223859` created/started/SSH/provisioned and removed with foreign VMs unchanged.

- campaign `m5-t20-diagnostic-r37`
- candidate `beb9cf89e698aafb05f04b3003df025a9130e6df`
- packaging head `0d2dba9d3d2b53b26180c381dc025afd6df2f7bf`
- package `~/AIorchestrator/m5-t20-package-r37`
- manifest `c689e43b1d6c9a082f62806abf02a8d42e09c8170757e1c58a7e54945d094892`
- configs `0b1a12e641a13b10b1a06755c438517d5bdeb1ef6fdc10c06573269746143d52`
- order `d9dd97c23f01b707155e56b751bfd7872b174405f896e679425a2b0c9f3d9eee`
- capacity `2e3877ed1cd1a885e6b3ab6fce25977f1064ceadc35755bbce8ae677ad36bd73`
- evaluator `7ed30f13eb73f4db9e6eb31c00feb235e01f6f8e94b9a0473d01cbbf57b861d2`
- isolation `cee43ab3e013912ec40128eef93f0310f4284ac2902b2286b28422c35ea3efd5`
- launcher `d6c2d042bf766963c9e69b57e602ef220e077df3339ba0724f42d101e1620850`
- policy `81cae61d81a28cd41caf747d418a195a36d0ddecf93418d6d527ff5e8665cd44`
- preflight `e5f6ba7d8536c146e0c17dae394bcb5bd575643c5da0e083eaea1efb3ffa240a`
- protocol `15cddc7d71777f8a0dd6f464454b4c1faeea1b1f6894ca1a13f214f14c32c07f`
- renderer `8c4dfd58535b28a2bb31c944b62d1c8f8694ce54938ec7e936178f787ddaaca9`
- runner `4913c9435b9ceb47ab1b5fff276f754570af582b77e39691db233ac1c3eda333`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `956a8b6c5e79358f3644d9f249465b3b58e7e78458693308c69f3956ba7ee6db`
