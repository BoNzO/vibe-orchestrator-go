# M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R38

`python3 -B scripts/m5/t20_vm_lifecycle.py --preflight`

`python3 -B scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r38`

`python3 -B scripts/m5/run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r38`

Full development C-only diagnostic on P1-P5 (slots 1-5, blocks P1-R1..P5-R1) of frozen candidate 90b20d2 (I299 atomic aggregate repair accounting; P1-P5 frozen recipes), preserving R8-R37. Protocol declares the bounded per-slot repair accounting: within unchanged 1 USD per-slot and 5 USD global caps, each newly admitted repair task receives its configured per-task allowance atomically with creation, aggregate cap = max(previous cap, productive attempts spent + per-task allowance), and a failed manifest cannot grant twice; wall, token, cycle and cost limits remain fixed. Standard caps 5.00 USD global / 1.00 USD per slot, 5 h deadline, mandatory quota TTL 900 s/margin 10%, single-use lock, Standard-QoS launcher, 600 s verifier timeout, fail-closed quarantine and no automatic restart.

Targeted frozen order: `tests/benchmark/m5/run-order-t20-diagnostic-r38.csv` (five rows: slots 1-5 P1-R1..P5-R1, repetition 1, positions 1-5, arm C).

Baseline quarantine note: two untracked `.DS_Store` files in persistent baseline P2/P5 were moved (reversible rename) to `~/AIorchestrator/m5-baseline-quarantine-r38-zujubidv/` after digest verification; `baseline_preflight.validate_baselines()` returned BASELINE_PREFLIGHT_PASS.

- campaign `m5-t20-diagnostic-r38`
- candidate `90b20d2af688763e307a3107a43f68aebd75dcbf`
- package `~/AIorchestrator/m5-t20-package-r38`
- manifest `afbf87cd9294ce4dbf03f812b6d15c809c2ae38c2f362dff145148aab6fb9c65`
- configs `0da449e6759267806e0c05c41deef57d1a134eb957b15fa88eb979653c70802a`
- order `d9dd97c23f01b707155e56b751bfd7872b174405f896e679425a2b0c9f3d9eee`
- capacity `2e3877ed1cd1a885e6b3ab6fce25977f1064ceadc35755bbce8ae677ad36bd73`
- evaluator `5b0e30381300c347ba70b37896a9ed5b39a8bfabf49e001d9f0774b1ebd1dae6`
- isolation `b60b11800b7f29f199dca98b6edf1e04ee5815d6da00f8460d58b94a9b01eb1a`
- launcher `d6c2d042bf766963c9e69b57e602ef220e077df3339ba0724f42d101e1620850`
- policy `396616766d1f8e5f249736fc9c5f5c02ab06ce4c96513833580eb2708ee11e20`
- preflight `55f141350ba2f7a67aafeb504f138038f0a337d870d373c3c44d4e32d5ec6c07`
- protocol `214c5c0482ca389de57c6ce4e85c4d7c0065a067543447b9b98e743a435d50c7`
- renderer `8c4dfd58535b28a2bb31c944b62d1c8f8694ce54938ec7e936178f787ddaaca9`
- runner `033ec93ec0239ba89e897d6ef611393205ed0a07cf176883e9044b8ecb127dd3`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `956a8b6c5e79358f3644d9f249465b3b58e7e78458693308c69f3956ba7ee6db`
