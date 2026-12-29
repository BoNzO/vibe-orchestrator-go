# M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R33

`python3 scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r33`

`python3 scripts/m5/run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r33`

R33 is a concluding targeted single-slot C-only T20 diagnostic verification on P5 (slot 1, block P5-R1) of frozen candidate 2c4f661 (worker length batching fix, P5 recipe v1.7.0 release gate) preserving R8-R32 under owner-accepted ADR 0053. Standard caps 5.00/1.00 USD, 5 h deadline, mandatory quota TTL 900 s/margin 10%, single-use lock, Standard-QoS launcher, 600 s verifier timeout, fail-closed quarantine and no automatic restart remain unchanged.

Targeted frozen order: `tests/benchmark/m5/run-order-t20-diagnostic-r33-p5.csv` (single row: slot 1 P5-R1 P5, repetition 1, position 1, arm C).

R8-R32 packages, evidence roots, verdicts, reevaluations and sealed evaluator remain untouched.

- campaign `m5-t20-diagnostic-r33`
- candidate `2c4f661ee7356b08bde191f76c532278fee2b9bd`
- package `~/AIorchestrator/m5-t20-package-r33`
- manifest `e4766911c9e468a1eacebb918ed0f983d38c86fbb79229994c031df62eb3121d`
- configs `7d9a8a9b94d4ad598e3357f075fc7d59e93fc9e0bfead80a0e57813800174390`
- order `7f491f1f9ec5206c0f2456b8093477b68779edba493480a2ea605c56f96e23e0`
- capacity `2e3877ed1cd1a885e6b3ab6fce25977f1064ceadc35755bbce8ae677ad36bd73`
- evaluator `af098d2a79b778703d5d21530ccc0e8c2573c64bc66ef0d4df8eb1e0007bd22a`
- isolation `bb3f1acd4fe1b85c6e9190efaf3945e05293969774a6ca03f71353db95530df2`
- launcher `378326e8abdb015095e80937a1db37bf2480c4b9c9f7948b395cf26bb81d4ef1`
- policy `85a83b1247b2126f083ec9f057667bed6c62160e727803022f9ba847f1b426c2`
- preflight `9f6e80036e0a60614039bdc53fae445e26496a74881a7ecbe09df4fe3b7e8bec`
- protocol `4c2c662a7ce59a865b37bb674c38cb2343307291ccf28619e833138793876db2`
- renderer `2965f2d243d405e4cb4cc67eb1a6eca6faf4daba8da81056969d57dd0d2d6cf3`
- runner `4ff06bf5074d9555d5fa9e548e05b4a4cb9801a3ada55bb46e8a38f10d5edb79`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5`
