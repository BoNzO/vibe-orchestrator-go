# M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R42

`python3 -B scripts/m5/t20_vm_lifecycle.py --preflight`

`python3 -B scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r42`

`python3 -B scripts/m5/run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r42`

Full development C-only diagnostic on P1-P5 (slots 1-5, blocks P1-R1..P5-R1) of frozen candidate 7832bc2 (versioned requirement-to-check functional binding I318 and v2 functional verification policies/public behavioral tests I319-I320; P1-P5 frozen recipes), preserving R8-R41. R42 introduces the new `m5-functional-v2` policy package with explicit FR-01/FR-02 task-scope bindings and protected `*_functional_v2_test.go` files for P1-P5, including P4 config:upgrade; generic go test or C1-to-FR mapping is not accepted, legacy policies remain readable without coverage attribution, and functional preflight rejects incomplete bindings before any campaign. R8-R41 historical evidence remains preserved and read-only. Standard caps 5.00 USD global / 1.00 USD per slot, 5 h deadline, mandatory quota TTL 900 s/margin 10%, single-use lock, Standard-QoS launcher, 600 s verifier timeout, fail-closed quarantine and no automatic restart.

Targeted frozen order: `tests/benchmark/m5/run-order-t20-diagnostic-r42.csv` (five rows: slots 1-5 P1-R1..P5-R1, repetition 1, positions 1-5, arm C).

- campaign `m5-t20-diagnostic-r42`
- candidate `7832bc229e5f1c52e668ba42ec97b66422ccc41d`
- packaging head `7832bc229e5f1c52e668ba42ec97b66422ccc41d`
- package `~/AIorchestrator/m5-t20-package-r42`
- manifest `9546297585788e288fc1d169ca8bc115e037c022c18a17518754472e2ddba933`
- configs `9f728d5971f3235c54727de2d639515aad10faae65fbb59a158f575739736e1c`
- configs manifest.sha256 `276d9a8695870a2be1cd168d634f606f73289efbb545d52919319c27afe04d20`
- order `d9dd97c23f01b707155e56b751bfd7872b174405f896e679425a2b0c9f3d9eee`
- capacity `2e3877ed1cd1a885e6b3ab6fce25977f1064ceadc35755bbce8ae677ad36bd73`
- evaluator `56c417605a921954d497dd7fb9ded9856a1cc402674c58c2690eb200250c0297`
- isolation `a99a01093e843da8619e5f102e492726619bfcd23c4da5deb1c0758e4e6bd515`
- launcher `d6c2d042bf766963c9e69b57e602ef220e077df3339ba0724f42d101e1620850`
- policy `ecacb6ff8e5832d60d59e04bf75232c3d3205bdc3920d590bab52c984eab8ca0`
- preflight `8922e2224b3325f4519d5429ae715ef16af001791687883a0d5707ade92e70fc`
- functional_preflight `c474c12acdda7312feba00f36db9d0f3a095a36116a13a91072c45f2215d13c9`
- protocol `c4df42e1e72afcb71e5be01291b0b3dbfe020cef0fbb020f776aebcc8eaf90af`
- renderer `9b08e3df99281afd3e63251d8fde0ffbe7b26dfd003b84e2ae552ac37df29aab`
- runner `cd16d51d9e060cce3bab2b1e5f234b8ef7dc01279e26e3ac42013af037881dde`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `956a8b6c5e79358f3644d9f249465b3b58e7e78458693308c69f3956ba7ee6db`
- functional manifest `2765bc4fb89d53ae35e483db4ab58c19d16d7e8cdec4926533f2a238ca3a8ced`
- functional package identity `m5-functional-v2`
