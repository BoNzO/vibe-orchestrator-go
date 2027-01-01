# M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R43

`python3 -B scripts/m5/t20_vm_lifecycle.py --preflight`

`python3 -B scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r43`

`python3 -B scripts/m5/run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r43`

Full development C-only diagnostic on P1-P5 (slots 1-5, blocks P1-R1..P5-R1) of frozen candidate 7832bc2 (I318-I320; P1-P5 frozen recipes; packaging fix 26263dd compact v2 prompt summaries), preserving R8-R42 including failed R42 evidence. R43 introduces new package/config identity and digests with explicit FR-01/FR-02 task-scope bindings and protected `*_functional_v2_test.go` files for P1-P5, including P4 config:upgrade; the full v2 test source is kept out of offline project prompts and compact binding summaries keep P1-P5 prompts within budget. R8-R42 historical evidence remains preserved and read-only. Standard caps 5.00 USD global / 1.00 USD per slot, 5 h deadline, mandatory quota TTL 900 s/margin 10%, single-use lock, Standard-QoS launcher, 600 s verifier timeout, fail-closed quarantine and no automatic restart.

Targeted frozen order: `tests/benchmark/m5/run-order-t20-diagnostic-r43.csv` (five rows: slots 1-5 P1-R1..P5-R1, repetition 1, positions 1-5, arm C).

- campaign `m5-t20-diagnostic-r43`
- candidate `7832bc229e5f1c52e668ba42ec97b66422ccc41d`
- packaging head `26263dd47056be3e0544f6407e0112ec1d3bd15e`
- package `~/AIorchestrator/m5-t20-package-r43`
- manifest `2204f0d9814950bf41668445f556146bb3e8e3e61680439ec032865d14b8123e`
- configs `a7fd221b7509669c6a29f9d1aed9bbae6cdfdb8019f309f8cc188875f36b9237`
- configs manifest.sha256 `0f4d33423208194c64f46eb5029bba85a81ec73f03e7a98282e9c4ba97f6567b`
- order `d9dd97c23f01b707155e56b751bfd7872b174405f896e679425a2b0c9f3d9eee`
- capacity `2e3877ed1cd1a885e6b3ab6fce25977f1064ceadc35755bbce8ae677ad36bd73`
- evaluator `0a8994ab5cb5c7c9ef61e45000f468bbeb76dba77f719a79da9ec710092d391a`
- isolation `39266b908958aa98376bebeef49f26b5b14d565dc9951ac912eda261dbc1fcd5`
- launcher `d6c2d042bf766963c9e69b57e602ef220e077df3339ba0724f42d101e1620850`
- policy `fc149208df580d143474336e5b13a88e3923ea452d21311fdb149adc4dd8bc24`
- preflight `ce2e1c382047f23cc001633a9e00599b6c130d665d7cd70942c6a9c4187bd746`
- functional_preflight `c474c12acdda7312feba00f36db9d0f3a095a36116a13a91072c45f2215d13c9`
- protocol `60e3cbadbbc4cd61596dd3902f8b521a42da5ee9d3ef1389a54c7a83b0d8177c`
- renderer `54c23ba5ff70335368897cb70b1e9ddc537a9a34bcad79aa48cec95fd15048ff`
- runner `c917034958138417fe5c346096dde31136eb7eb75d1e6f4632a96088a5e27117`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `956a8b6c5e79358f3644d9f249465b3b58e7e78458693308c69f3956ba7ee6db`
- functional manifest `2765bc4fb89d53ae35e483db4ab58c19d16d7e8cdec4926533f2a238ca3a8ced`
- functional package identity `m5-functional-v2`
