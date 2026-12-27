# M5 T20 R6 evidenza preflight offline e GO sintetico

Data: 2026-12-27. Solo offline/ermetico; nessun provider, probe quota, spesa,
init campagna, VM o arm C. Rehearsal launchd R4 e Podman R2 ancora applicabili
(digest moduli invariati); evidenza benchmark/heartbeat/prestazioni E in
`M5-T20-R6-REPAIR-REMEDIATION.md`.

- Campaign ID: `m5-t20-diagnostic-r6`
- Candidato: `3bb826aabe7fc1d435116fcce1ed0ae340ee3892`
- Package: `~/AIorchestrator/m5-t20-package-r6`
- Package manifest SHA-256: `76802755f92c2d319a76189da9bd7d9867f02076462848b12d2642cd6bf03ce4`
- Protocollo SHA-256: `f9e685e2fae43b72407aef736a6f127b304c68b7ea2340ec17b9577e7f0fe2a5`
- Runner SHA-256: `d9d4a26ade250f41a07a2611e11b1e62de8c7970c209ce3265fa6b7d2740ca84`
- Launcher SHA-256: `a1015d1fc46301a8bf07b0677c14d2642dfc887a9c4f68c6167539a7b138e3e3`
- Policy SHA-256: `2b75444cb7e9bc9814409bc20ee1c610707eb5ab6231dabad8f7ea19a0eb38ae`
- Configs manifest SHA-256: `db517aebf902cc1cc268e615267de5e56c66447f0dc450dc4c1b6fc5d04fb285`

Verifiche: R5 preservato e classificato `T20_R5_FAILED_RUN_REPAIR_PROMPT_BUDGET`;
duplicazione repair corretta (11299→9579); matrice prompt P1–P5/generico passa;
heartbeat flake baseline confermato (baseline=candidato con GOMAXPROCS=2, diff
candidato solo CLI); prestazioni produttivo-like 30.4 s vs diretto 32.1 s;
E2E repair ermetico positivo/esaurito coperto; gate verde (219 invarianti,
coverage floor invariato); preflight/validate-only e GO sintetico registrati
dopo freeze; nessun GO live; restano decisioni owner su policy flake baseline
fuori scope e rischio residuo amplificazione verifier live.

Preflight finale a HEAD pulito `cb074f1ab2f0283ad2191eeda92b58aad8694125`:
`t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r6` **PASS**
(zero errori; pin candidato/prodotto, package/protocollo/launcher/runner/policy/
config/ricette/input/baseline/capacità/isolamento, nessun DB campagna; free bytes
55948947456); `--validate-only` **PASS**; probe GO sintetico in fixture
temporanea (non registrato) **GO_SCHEMA_VALIDATION_PASS**, candidato mutato
rifiutato. Gate finale: GATE GREEN, 220 invarianti, coverage 79.7% (floor 79%).
Stato readiness: **READY_FOR_OWNER_GO_T20_R6** con le due decisioni owner
esplicite sopra richieste prima di qualsiasi GO live.
