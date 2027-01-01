# M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R32

`python3 scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r32`

`python3 scripts/m5/run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r32`

R32 is a concluding targeted single-slot C-only T20 diagnostic verification on P5 (slot 1, block P5-R1) of frozen candidate 3c65703 (supervisor review-feedback budget fix, P5 recipe v1.7.0 release gate) preserving R8-R31 under owner-accepted ADR 0053. Standard caps 5.00/1.00 USD, 5 h deadline, mandatory quota TTL 900 s/margin 10%, single-use lock, Standard-QoS launcher, 600 s verifier timeout, fail-closed quarantine and no automatic restart remain unchanged.

Targeted frozen order: `tests/benchmark/m5/run-order-t20-diagnostic-r32-p5.csv` (single row: slot 1 P5-R1 P5, repetition 1, position 1, arm C).

R8-R31 packages, evidence roots, verdicts, reevaluations and sealed evaluator remain untouched.

- campaign `m5-t20-diagnostic-r32`
- candidate `3c657036bded6a92d4158caf06df2d4083a6b582`
- package `~/AIorchestrator/m5-t20-package-r32`
- manifest `574e89d63eeb2523f6f1c84b26c38df865358f496534f5875c89e4a06e3b819c`
- configs `f0070037a2a9d02ccd2774fa4a2d026195b7604f09c18a506d444c227377afb0`
- order `7f491f1f9ec5206c0f2456b8093477b68779edba493480a2ea605c56f96e23e0`
- capacity `2e3877ed1cd1a885e6b3ab6fce25977f1064ceadc35755bbce8ae677ad36bd73`
- evaluator `4b32d9f56b41076d769fe8765fa0dd0150074bbfe518229bb87d1c4f280fcf4e`
- isolation `ef53dfe8cedf5c2baab7eaa0f4c700f0302fb176bbd86ab876c4f3720802d24b`
- launcher `378326e8abdb015095e80937a1db37bf2480c4b9c9f7948b395cf26bb81d4ef1`
- policy `8fed2fa5ca05da5679e3c7e729843705d287ecb8c40761741f2448306807f8a8`
- preflight `ff379f971c35f9529d5058f7faa9169d2f051f0799e4c3daa84a5863104eb4bd`
- protocol `1c12f8048b52f7bf43666e36ff5096ac6b72eccc65a6921ac550beb19ca77550`
- renderer `2965f2d243d405e4cb4cc67eb1a6eca6faf4daba8da81056969d57dd0d2d6cf3`
- runner `a3be2a5972723a465e608d745df067cc7a7e8c72c707b21da9af5e44f50dfd07`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5`
