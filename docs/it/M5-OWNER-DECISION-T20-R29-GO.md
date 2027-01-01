# M5-OWNER-DECISION-T20-R29-GO

**APPROVED — owner GO registered 2026-12-29**

Owner GO record: `~/AIorchestrator/m5-t20-diagnostic-r29-owner-go-20261229.json`
(SHA-256 `b5162f9bd34cda7724de79fca3d2758ef95e444a7b8a3502bbc76449cb2238a4`, sidecar `.sha256` 0600).
Owner: Francesco Marconi. Data decisione: 2026-12-29.
Campagna autorizzata: C-only singolo slot mirato P5 (slot 1, blocco P5-R1), cap globale 5,00 USD, cap per slot 1,00 USD,
deadline 5 ore, quota provider obbligatoria TTL 900 s / minimo libero 10%, lock monouso,
launcher launchd Standard QoS, timeout verifier 600 s invariato, quarantena fail-closed
invariata, nessun riavvio automatico. Manifest package `bb3c19a29ae1c047def22487b1c3334c1dabe713244ce44d48b765a6fc9fe51f` invariato.
R8–R28 e verdetti originali preservati e read-only; nessun trasferimento diagnostica→T21.


C-only targeted single slot P5 · USD 5.00 global / 1.00 per slot · 5 h · TTL 900 s · 10% · ADR 0050/0051/0052

R29 è una diagnostica mirata C-only su un singolo slot P5 (slot 1, blocco P5-R1) che preserva R8-R28, le evidenze storiche e i verdetti originali. Il candidato 149c137 implementa I275: planner, developer anche in rework ed entrambi i revisori P5 richiedono test di repository su migrazioni SQLite reali e conflitto senza mutazioni quando cambia la quantità a parità di hash del chiamante. Il bridge evaluator corretto materializza il commit candidato del delivery con git archive isolato e lega il risultato firmato al suo digest. Restano invariati cap 5,00/1,00 USD, deadline 5 h, quota obbligatoria TTL 900 s/margine 10%, lock monouso, launcher Standard QoS, timeout verifier 600 s, quarantena fail-closed e nessun riavvio automatico.

- campaign `m5-t20-diagnostic-r29`
- candidate `149c1377c7f89a86e2a7c8412a24702d4fa08af1`
- package `~/AIorchestrator/m5-t20-package-r29`
- manifest `bb3c19a29ae1c047def22487b1c3334c1dabe713244ce44d48b765a6fc9fe51f`
- configs `1b8542a924aef24ff3b363d9db0858a448cd9bcd35538b93e9cdee4b2178dd31`
- order `7f491f1f9ec5206c0f2456b8093477b68779edba493480a2ea605c56f96e23e0`
- capacity `2e3877ed1cd1a885e6b3ab6fce25977f1064ceadc35755bbce8ae677ad36bd73`
- evaluator `061d23f2c188c13bd67547a9e89fe4e72b178e22ca3339bae077a86e54d71300`
- isolation `d4d4bdcff88f7d2720e1a40188721600a57b461f2cf1686806bfe7c6aa0f4e8b`
- launcher `378326e8abdb015095e80937a1db37bf2480c4b9c9f7948b395cf26bb81d4ef1`
- policy `cd617a71d719af0060574ca3cc50019485a782bd63ea506379651d8f84427ead`
- preflight `73222d885292b2fac5e27df0f9ac4caec906a5c1c1257265f4eba6e5dc1d6fd8`
- protocol `1e62916ca5849e27c32ae28dd264dcb0aea2bc87054959f2a3ce313cadb4ad28`
- renderer `6487f7586f7d50efffe2bde0e5e2c9030f02cc603ca51c444a513ed9ce453a95`
- runner `0db5d2041373c823d4bc98ecd7f6d975d84c08f4d2d6ce82aaa9ad90a767f1f2`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5`
