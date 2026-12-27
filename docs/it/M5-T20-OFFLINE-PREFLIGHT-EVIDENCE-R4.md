# M5 T20 R4 evidenza preflight offline e GO sintetico

Data: 2026-12-27. Solo verifica offline/ermetica; nessuna chiamata provider,
probe quota, spesa, init campagna, creazione VM o esecuzione arm C. Nessun
nuovo rehearsal VM Podman: R2 resta applicabile (`vm_lifecycle` e `subprocess`
invariati). Rehearsal reale canary launchd PASS registrato in
`M5-T20-R4-REHEARSAL.md`.

## Identità candidato/package

- Campaign ID: `m5-t20-diagnostic-r4`
- Candidato: `d953a792994a3dcd1a816f4cebcf2b3e8061e21d` (invariato)
- Package: `~/AIorchestrator/m5-t20-package-r4`
- Package manifest SHA-256: `8301f92e864fe28b6119085d9942351a7b174978713f84d0029300d8545e9d1f`
- Protocollo SHA-256: `430884fc5b95ef12b6ff622f313ec8ca93d10cc9f17d5e952a6afd250e280dad`
- Runner SHA-256: `9ea3f366916e00e5333e1aa57dae12461b6120e13e490fe4d6cb841f8f289e29`
- Launcher SHA-256: `a1015d1fc46301a8bf07b0677c14d2642dfc887a9c4f68c6167539a7b138e3e3`
- Policy SHA-256: `8b28a0e3f0dacf50895b748a71c4884f17fa598c1d3038a0d3af1a4e55d77140`
- Configs manifest SHA-256: `c5dc8da4f7940c7d6ed89c90da4636ae9bb173f9d7d3a3797e194eb737f90698`
- Recipe manifest SHA-256: `83c4ba7bca1d034726a66e7b28c2a08c217c394a4bf7e282048363ba44533f1c`

## Verifiche

- Suite ermetica launcher: `TestM5T20LauncherHermeticPath` PASS.
- Rehearsal reale launchd canary 720.196 s PASS; SIGTERM chiamante alle
  08:42:13Z sopravvissuto; start duplicato rifiutato; monitor read-only/
  riaperto; nessun processo residuo; nessun restart.
- R3 preservato e registrato come `T20_R3_INTERRUPTED_EXTERNAL_HARNESS_TIMEOUT`;
  R2 preservato; candidato prodotto invariato.
- `GOTOOLCHAIN=go1.27.5 make check`: GATE GREEN, 216 invarianti, coverage floor
  79%, nessuna funzione produttiva non eseguita.
- `t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r4`: **PASS**
  (worktree pulito a `de77e6e9135736c657ea43cdcde66b5906fd872a`, pin candidato/prodotto,
  package/protocollo/launcher/runner/policy/config/ricette/input/baseline/capacità/isolamento,
  nessun DB campagna; free bytes `66058797056`).
- `run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r4`:
  **PASS** (`offline_checks: PASS`, zero errori).
- Probe GO sintetico solo in fixture temporanea (non registrato):
  **GO_SCHEMA_VALIDATION_PASS**; binding candidato mutato rifiutato.
- Nessun GO live registrato; `M5-OWNER-DECISION-T20-R4-GO.md` resta NOT APPROVED.
- Readiness prospettica finale: **READY_FOR_OWNER_GO_T20_R4**.
