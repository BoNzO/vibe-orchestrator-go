# M5-OWNER-DECISION-T20-R26-GO

**APPROVED — owner GO registered 2026-12-29**

Owner GO record: `~/AIorchestrator/m5-t20-diagnostic-r26-owner-go-20261229.json`
(SHA-256 `937273eaa158c49b1603956e3640c52161d1b7173059fbeeb5bf823c2670201b`, sidecar `.sha256` 0600).
Owner: Francesco Marconi. Decision date: 2026-12-29.
Authorized campaign: C-only targeted single slot P5 (slot 1, block P5-R1), global cap 5.00 USD, per-slot cap 1.00 USD,
deadline 5 hours, mandatory provider quota TTL 900 s / minimum free 10%, single-use lock,
Standard-QoS launchd launcher, verifier 600 s timeout unchanged, fail-closed quarantine
unchanged, no automatic restart. Package manifest `b4b7b4f81e08ed8713e644f2b4fa5f647d334241b5fcaf434e1a8a74b8fc95a8` unchanged.
R8–R25 and original verdicts preserved and read-only; no diagnostic-to-T21 transfer.


C-only targeted single slot P5 · USD 5.00 global / 1.00 per slot · 5 h · TTL 900 s · 10% · ADR 0050/0051/0052

R26 is a targeted single-slot C-only diagnostic on P5 (slot 1, block P5-R1) preserving R8-R25, historical evidence and original verdicts. Candidate afa0616 implements I269: P5 recipe v1.4.0 enforces the stock detail balance contract with numeric capacity/occupied/reserved/remaining fields while preserving legacy used_capacity, via a digest-pinned run-only cmd/api/m5_public_test.go check injected at run scope. The corrected evaluator bridge materializes the delivery candidate commit via isolated git archive and binds the signed result to its digest. Standard caps 5.00/1.00 USD, 5 h deadline, mandatory quota TTL 900 s/margin 10%, single-use lock, Standard-QoS launcher, 600 s verifier timeout, fail-closed quarantine and no automatic restart remain unchanged.

- campaign `m5-t20-diagnostic-r26`
- candidate `afa06163bd3e47e3ef52d3f49efe5809d7f232f1`
- package `~/AIorchestrator/m5-t20-package-r26`
- manifest `b4b7b4f81e08ed8713e644f2b4fa5f647d334241b5fcaf434e1a8a74b8fc95a8`
- configs `caeb10b20b103a7f5f67df3c1514993aacbce6819032c8c0adb7a70c6d0dbe1a`
- order `7f491f1f9ec5206c0f2456b8093477b68779edba493480a2ea605c56f96e23e0`
- capacity `2e3877ed1cd1a885e6b3ab6fce25977f1064ceadc35755bbce8ae677ad36bd73`
- evaluator `5914fa6c703790fd71be029c2b0848faa15a9533f5c3854db65528d6ceb29b7a`
- isolation `fb614054ef48a480b4ef5274dfc4baff637584f80dfae4d1818cdcf2e92fd326`
- launcher `378326e8abdb015095e80937a1db37bf2480c4b9c9f7948b395cf26bb81d4ef1`
- policy `b1bd8d431ae064d35d253a7b365d14b5da5b7a1b15aa78e8adf527641592ed75`
- preflight `2b18a05a81bff4b3bf7d10323ec66d0618bdd595c37bbbd6d61f40e35eefdf69`
- protocol `6a078ca45fe8fc794e46dbcfccd48f930712700c130db4dd34bfdfb6e03f50e6`
- renderer `6487f7586f7d50efffe2bde0e5e2c9030f02cc603ca51c444a513ed9ce453a95`
- runner `8db43e7b2f0a3be841438da28ed8fc8bd85bfaf0f57db50f9fed5fa66ed57886`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5`
